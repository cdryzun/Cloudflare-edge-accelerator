// Package speedtest provides Cloudflare speed test functionality.
package speedtest

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/internal/utils"
)

// CFSTManager manages the CloudflareSpeedTest binary lifecycle.
type CFSTManager struct {
	version   string
	binPath   string
	stateDir  string
	timeout   time.Duration
	resultDir string
}

// NewCFSTManager creates a new CFST binary manager.
func NewCFSTManager(version, binPath, stateDir string, timeout time.Duration) *CFSTManager {
	if timeout == 0 {
		timeout = 5 * time.Minute
	}

	return &CFSTManager{
		version:   version,
		binPath:   binPath,
		stateDir:  stateDir,
		timeout:   timeout,
		resultDir: stateDir,
	}
}

// EnsureInstalled ensures the CFST binary and config files are installed and up-to-date.
func (m *CFSTManager) EnsureInstalled(ctx context.Context) error {
	// Create state directory if needed
	if err := utils.EnsureDir(m.stateDir); err != nil {
		return fmt.Errorf("failed to create state directory: %w", err)
	}

	// Check if binary exists and version matches
	needDownload := false
	ipFile := filepath.Join(m.stateDir, "ip.txt")

	if !utils.FileExists(m.binPath) {
		needDownload = true
	} else if !utils.FileExists(ipFile) {
		// Binary exists but ip.txt is missing
		needDownload = true
	} else {
		// Check version file to see if we need to update
		versionFile := filepath.Join(m.stateDir, ".cfst_version")
		if utils.FileExists(versionFile) {
			data, err := os.ReadFile(versionFile)
			if err == nil && strings.TrimSpace(string(data)) != m.version {
				needDownload = true
				fmt.Printf("CFST version changed from %s to %s, updating...\n", strings.TrimSpace(string(data)), m.version)
			}
		} else {
			// No version file, assume outdated
			needDownload = true
		}
	}

	if !needDownload {
		return nil
	}

	// Download and install
	if err := m.download(ctx); err != nil {
		return err
	}

	// Save version file
	versionFile := filepath.Join(m.stateDir, ".cfst_version")
	if err := os.WriteFile(versionFile, []byte(m.version), 0644); err != nil {
		fmt.Printf("Warning: failed to save version file: %v\n", err)
	}

	return nil
}

// GetVersion returns the current CFST version.
func (m *CFSTManager) GetVersion() (string, error) {
	if !utils.FileExists(m.binPath) {
		return "", fmt.Errorf("CFST binary not found at %s", m.binPath)
	}

	// Try to get version from the binary
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, m.binPath, "-v")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Some versions don't support -v flag
		return m.version, nil
	}

	return strings.TrimSpace(string(output)), nil
}

// Execute runs the CFST binary and returns the result.
func (m *CFSTManager) Execute(ctx context.Context, args []string) (*Result, error) {
	if !utils.FileExists(m.binPath) {
		return nil, fmt.Errorf("CFST binary not found at %s", m.binPath)
	}

	// Create a timeout context
	ctx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()

	// Prepare result file path
	resultFile := filepath.Join(m.resultDir, "result.csv")

	// Build args with output file
	execArgs := make([]string, 0, len(args)+2)
	hasOutputFlag := false
	for i, arg := range args {
		if arg == "-o" && i+1 < len(args) {
			hasOutputFlag = true
			execArgs = append(execArgs, arg, resultFile)
			// Skip next arg as we replaced it
			continue
		}
		if i > 0 && args[i-1] == "-o" {
			continue // Skip the original output path
		}
		execArgs = append(execArgs, arg)
	}

	if !hasOutputFlag {
		execArgs = append(execArgs, "-o", resultFile)
	}

	// Add ip.txt path if not specified
	hasIPFlag := false
	for _, arg := range execArgs {
		if arg == "-f" || arg == "-ip" {
			hasIPFlag = true
			break
		}
	}
	if !hasIPFlag {
		ipFile := filepath.Join(m.stateDir, "ip.txt")
		if utils.FileExists(ipFile) {
			execArgs = append(execArgs, "-f", ipFile)
		}
	}

	// Execute in state directory
	cmd := exec.CommandContext(ctx, m.binPath, execArgs...)
	cmd.Dir = m.stateDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("CFST execution failed: %w, output: %s", err, string(output))
	}

	// Parse result file
	return m.parseResultFile(resultFile)
}

// download downloads and installs the CFST binary.
func (m *CFSTManager) download(ctx context.Context) error {
	// Determine download URL based on OS and architecture
	url, isZip := m.getDownloadURL()

	fmt.Printf("Downloading CFST from: %s\n", url)

	// Download the archive
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download CFST: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %s", resp.Status)
	}

	// Read entire response body (needed for zip)
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// Extract the binary based on archive type
	if isZip {
		return m.extractZip(data)
	}
	return m.extractTarGz(bytes.NewReader(data))
}

// getDownloadURL returns the download URL and whether it's a zip file.
func (m *CFSTManager) getDownloadURL() (string, bool) {
	osName := runtime.GOOS
	arch := runtime.GOARCH

	// Map architecture
	cfstArch := arch
	switch arch {
	case "amd64":
		cfstArch = "amd64"
	case "arm64":
		cfstArch = "arm64"
	case "386":
		cfstArch = "386"
	}

	// Determine file extension and naming based on OS
	// macOS and Windows use .zip with "cfst_" prefix
	// Linux uses .tar.gz with "CloudflareST_" prefix
	var filename string
	var isZip bool

	switch osName {
	case "darwin":
		// macOS uses zip format: cfst_darwin_amd64.zip
		filename = fmt.Sprintf("cfst_darwin_%s.zip", cfstArch)
		isZip = true
	case "windows":
		// Windows uses zip format: cfst_windows_amd64.zip
		filename = fmt.Sprintf("cfst_windows_%s.zip", cfstArch)
		isZip = true
	default:
		// Linux uses tar.gz format: cfst_linux_amd64.tar.gz
		filename = fmt.Sprintf("cfst_linux_%s.tar.gz", cfstArch)
		isZip = false
	}

	url := fmt.Sprintf(
		"https://github.com/XIU2/CloudflareSpeedTest/releases/download/%s/%s",
		m.version, filename,
	)

	return url, isZip
}

// extractZip extracts the CFST binary and config files from a zip archive.
func (m *CFSTManager) extractZip(data []byte) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("failed to create zip reader: %w", err)
	}

	// ZIP archives use "cfst" as binary name (not "CloudflareST")
	binName := "cfst"
	if runtime.GOOS == "windows" {
		binName = "cfst.exe"
	}

	// Files to extract: binary and config files
	configFiles := map[string]bool{
		"ip.txt":   true,
		"ipv6.txt": true,
	}

	foundBinary := false

	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}

		name := filepath.Base(file.Name)

		// Extract binary
		if name == binName {
			if err := m.extractFileFromZip(file, m.binPath, 0755); err != nil {
				return err
			}
			fmt.Printf("CFST binary installed to: %s\n", m.binPath)
			foundBinary = true
			continue
		}

		// Extract config files to state directory
		if configFiles[name] {
			destPath := filepath.Join(m.stateDir, name)
			if err := m.extractFileFromZip(file, destPath, 0644); err != nil {
				return err
			}
			fmt.Printf("CFST config file extracted to: %s\n", destPath)
		}
	}

	if !foundBinary {
		return fmt.Errorf("CFST binary not found in archive")
	}

	return nil
}

// extractFileFromZip extracts a single file from a zip archive.
func (m *CFSTManager) extractFileFromZip(file *zip.File, destPath string, perm os.FileMode) error {
	rc, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file in zip: %w", err)
	}
	defer rc.Close()

	// Ensure directory exists
	if err := utils.EnsureDir(filepath.Dir(destPath)); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Create temporary file
	tmpPath := destPath + ".tmp"
	outFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	if _, err := io.Copy(outFile, rc); err != nil {
		outFile.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("failed to write file: %w", err)
	}
	outFile.Close()

	// Rename to final path
	if err := os.Rename(tmpPath, destPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to install file: %w", err)
	}

	return nil
}

// extractTarGz extracts the CFST binary and config files from a tar.gz archive.
func (m *CFSTManager) extractTarGz(r io.Reader) error {
	gzr, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)

	// Binary name is "cfst" (not "CloudflareST")
	binName := "cfst"
	if runtime.GOOS == "windows" {
		binName = "cfst.exe"
	}

	// Config files to extract
	configFiles := map[string]bool{
		"ip.txt":   true,
		"ipv6.txt": true,
	}

	foundBinary := false

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read tar: %w", err)
		}

		if header.Typeflag != tar.TypeReg {
			continue
		}

		name := filepath.Base(header.Name)

		// Extract binary
		if name == binName {
			if err := m.extractFileFromTar(tr, m.binPath, 0755); err != nil {
				return err
			}
			fmt.Printf("CFST binary installed to: %s\n", m.binPath)
			foundBinary = true
			continue
		}

		// Extract config files
		if configFiles[name] {
			destPath := filepath.Join(m.stateDir, name)
			if err := m.extractFileFromTar(tr, destPath, 0644); err != nil {
				return err
			}
			fmt.Printf("CFST config file extracted to: %s\n", destPath)
		}
	}

	if !foundBinary {
		return fmt.Errorf("CFST binary not found in archive")
	}

	return nil
}

// extractFileFromTar extracts a single file from a tar archive.
func (m *CFSTManager) extractFileFromTar(tr *tar.Reader, destPath string, perm os.FileMode) error {
	// Ensure directory exists
	if err := utils.EnsureDir(filepath.Dir(destPath)); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Create temporary file
	tmpPath := destPath + ".tmp"
	outFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	if _, err := io.Copy(outFile, tr); err != nil {
		outFile.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("failed to write file: %w", err)
	}
	outFile.Close()

	// Rename to final path
	if err := os.Rename(tmpPath, destPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to install file: %w", err)
	}

	return nil
}

// ExecuteAll runs the CFST binary and returns all results.
func (m *CFSTManager) ExecuteAll(ctx context.Context, args []string) ([]Result, error) {
	if !utils.FileExists(m.binPath) {
		return nil, fmt.Errorf("CFST binary not found at %s", m.binPath)
	}

	// Create a timeout context
	ctx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()

	// Prepare result file path
	resultFile := filepath.Join(m.resultDir, "result.csv")

	// Build args with output file
	execArgs := make([]string, 0, len(args)+2)
	hasOutputFlag := false
	for i, arg := range args {
		if arg == "-o" && i+1 < len(args) {
			hasOutputFlag = true
			execArgs = append(execArgs, arg, resultFile)
			continue
		}
		if i > 0 && args[i-1] == "-o" {
			continue
		}
		execArgs = append(execArgs, arg)
	}

	if !hasOutputFlag {
		execArgs = append(execArgs, "-o", resultFile)
	}

	// Add ip.txt path if not specified
	hasIPFlag := false
	for _, arg := range execArgs {
		if arg == "-f" || arg == "-ip" {
			hasIPFlag = true
			break
		}
	}
	if !hasIPFlag {
		ipFile := filepath.Join(m.stateDir, "ip.txt")
		if utils.FileExists(ipFile) {
			execArgs = append(execArgs, "-f", ipFile)
		}
	}

	// Execute in state directory
	cmd := exec.CommandContext(ctx, m.binPath, execArgs...)
	cmd.Dir = m.stateDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("CFST execution failed: %w, output: %s", err, string(output))
	}

	// Parse all results
	return m.parseAllResults(resultFile)
}

// parseResultFile parses the CFST result CSV file (returns first result only).
func (m *CFSTManager) parseResultFile(path string) (*Result, error) {
	results, err := m.parseAllResults(path)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("no results in result file")
	}
	return &results[0], nil
}

// parseAllResults parses all results from the CFST result CSV file.
func (m *CFSTManager) parseAllResults(path string) ([]Result, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open result file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// Skip header line
	if !scanner.Scan() {
		return nil, fmt.Errorf("result file is empty")
	}

	var results []Result
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		fields := strings.Split(line, ",")
		if len(fields) < 1 {
			continue
		}

		ip := strings.TrimSpace(fields[0])
		if ip == "" {
			continue
		}

		results = append(results, Result{
			IP:        ip,
			Timestamp: time.Now(),
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading result file: %w", err)
	}

	return results, nil
}
