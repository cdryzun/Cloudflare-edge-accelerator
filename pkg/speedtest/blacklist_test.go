package speedtest

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewBlacklist(t *testing.T) {
	stateDir := "/tmp/test-cea"
	bl := NewBlacklist(stateDir)

	if bl == nil {
		t.Fatal("NewBlacklist() returned nil")
	}

	expectedPath := filepath.Join(stateDir, "blacklist.txt")
	if bl.path != expectedPath {
		t.Errorf("NewBlacklist() path = %v, want %v", bl.path, expectedPath)
	}

	if bl.entries == nil {
		t.Error("NewBlacklist() entries map is nil")
	}
}

func TestBlacklistAddAndContains(t *testing.T) {
	bl := NewBlacklist("/tmp/test-cea")

	// Initially empty
	if bl.Contains("192.168.1.1") {
		t.Error("Contains() should return false for empty blacklist")
	}

	// Add an IP
	bl.Add("192.168.1.1", "example.com", "test reason")

	// Should now contain the IP
	if !bl.Contains("192.168.1.1") {
		t.Error("Contains() should return true after Add()")
	}

	// Should not contain other IPs
	if bl.Contains("192.168.1.2") {
		t.Error("Contains() should return false for non-added IP")
	}
}

func TestBlacklistRemove(t *testing.T) {
	bl := NewBlacklist("/tmp/test-cea")

	bl.Add("192.168.1.1", "example.com", "test")
	bl.Add("192.168.1.2", "example.com", "test")

	if bl.Count() != 2 {
		t.Errorf("Count() = %v, want 2", bl.Count())
	}

	bl.Remove("192.168.1.1")

	if bl.Contains("192.168.1.1") {
		t.Error("Contains() should return false after Remove()")
	}

	if !bl.Contains("192.168.1.2") {
		t.Error("Contains() should still return true for non-removed IP")
	}

	if bl.Count() != 1 {
		t.Errorf("Count() = %v, want 1", bl.Count())
	}
}

func TestBlacklistClear(t *testing.T) {
	bl := NewBlacklist("/tmp/test-cea")

	bl.Add("192.168.1.1", "example.com", "test")
	bl.Add("192.168.1.2", "example.com", "test")
	bl.Add("192.168.1.3", "example.com", "test")

	if bl.Count() != 3 {
		t.Errorf("Count() = %v, want 3", bl.Count())
	}

	bl.Clear()

	if bl.Count() != 0 {
		t.Errorf("Count() after Clear() = %v, want 0", bl.Count())
	}

	if bl.Contains("192.168.1.1") {
		t.Error("Contains() should return false after Clear()")
	}
}

func TestBlacklistList(t *testing.T) {
	bl := NewBlacklist("/tmp/test-cea")

	bl.Add("192.168.1.1", "example.com", "reason1")
	bl.Add("192.168.1.2", "cdn.example.com", "reason2")

	entries := bl.List()

	if len(entries) != 2 {
		t.Errorf("List() length = %v, want 2", len(entries))
	}

	// Check that entries contain expected data
	found := make(map[string]bool)
	for _, entry := range entries {
		found[entry.IP] = true
	}

	if !found["192.168.1.1"] || !found["192.168.1.2"] {
		t.Error("List() missing expected entries")
	}
}

func TestBlacklistFilterResults(t *testing.T) {
	bl := NewBlacklist("/tmp/test-cea")

	bl.Add("192.168.1.2", "example.com", "blacklisted")

	results := []Result{
		{IP: "192.168.1.1", Latency: 10 * time.Millisecond},
		{IP: "192.168.1.2", Latency: 5 * time.Millisecond}, // blacklisted
		{IP: "192.168.1.3", Latency: 15 * time.Millisecond},
	}

	filtered := bl.FilterResults(results)

	if len(filtered) != 2 {
		t.Errorf("FilterResults() length = %v, want 2", len(filtered))
	}

	for _, r := range filtered {
		if r.IP == "192.168.1.2" {
			t.Error("FilterResults() should not contain blacklisted IP")
		}
	}
}

func TestBlacklistSaveAndLoad(t *testing.T) {
	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "cea-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create and populate blacklist
	bl := NewBlacklist(tmpDir)
	bl.Add("192.168.1.1", "example.com", "test reason 1")
	bl.Add("192.168.1.2", "cdn.example.com", "test reason 2")

	// Save
	if err := bl.Save(); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	// Create new blacklist and load
	bl2 := NewBlacklist(tmpDir)
	if err := bl2.Load(); err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	// Verify loaded data
	if bl2.Count() != 2 {
		t.Errorf("Load() Count() = %v, want 2", bl2.Count())
	}

	if !bl2.Contains("192.168.1.1") {
		t.Error("Load() should contain 192.168.1.1")
	}

	if !bl2.Contains("192.168.1.2") {
		t.Error("Load() should contain 192.168.1.2")
	}

	// Verify entry details
	entries := bl2.List()
	for _, entry := range entries {
		if entry.IP == "192.168.1.1" {
			if entry.Domain != "example.com" {
				t.Errorf("Load() entry domain = %v, want example.com", entry.Domain)
			}
			if entry.Reason != "test reason 1" {
				t.Errorf("Load() entry reason = %v, want 'test reason 1'", entry.Reason)
			}
		}
	}
}

func TestBlacklistLoadNonExistent(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cea-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	bl := NewBlacklist(tmpDir)

	// Load should succeed even if file doesn't exist
	if err := bl.Load(); err != nil {
		t.Errorf("Load() should not error for non-existent file: %v", err)
	}

	if bl.Count() != 0 {
		t.Errorf("Count() after loading non-existent file = %v, want 0", bl.Count())
	}
}

func TestBlacklistConcurrency(t *testing.T) {
	bl := NewBlacklist("/tmp/test-cea")

	// Run concurrent operations
	done := make(chan bool)

	// Writer goroutine
	go func() {
		for i := 0; i < 100; i++ {
			bl.Add("192.168.1.1", "example.com", "test")
			bl.Remove("192.168.1.1")
		}
		done <- true
	}()

	// Reader goroutine
	go func() {
		for i := 0; i < 100; i++ {
			bl.Contains("192.168.1.1")
			bl.Count()
			bl.List()
		}
		done <- true
	}()

	// Wait for both goroutines
	<-done
	<-done

	// If we get here without deadlock or panic, the test passes
}
