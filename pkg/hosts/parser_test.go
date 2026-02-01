package hosts

import (
	"testing"
)

func TestParseHostsLine(t *testing.T) {
	tests := []struct {
		name      string
		line      string
		wantIP    string
		wantHosts []string
		wantErr   bool
	}{
		{
			name:      "simple entry",
			line:      "192.168.1.1 example.com",
			wantIP:    "192.168.1.1",
			wantHosts: []string{"example.com"},
			wantErr:   false,
		},
		{
			name:      "multiple hostnames",
			line:      "192.168.1.1 example.com www.example.com",
			wantIP:    "192.168.1.1",
			wantHosts: []string{"example.com", "www.example.com"},
			wantErr:   false,
		},
		{
			name:      "with inline comment",
			line:      "192.168.1.1 example.com # my server",
			wantIP:    "192.168.1.1",
			wantHosts: []string{"example.com"},
			wantErr:   false,
		},
		{
			name:      "tabs as separator",
			line:      "192.168.1.1\texample.com\twww.example.com",
			wantIP:    "192.168.1.1",
			wantHosts: []string{"example.com", "www.example.com"},
			wantErr:   false,
		},
		{
			name:      "mixed whitespace",
			line:      "192.168.1.1   example.com\t\twww.example.com",
			wantIP:    "192.168.1.1",
			wantHosts: []string{"example.com", "www.example.com"},
			wantErr:   false,
		},
		{
			name:    "only IP",
			line:    "192.168.1.1",
			wantErr: true,
		},
		{
			name:    "empty line",
			line:    "",
			wantErr: false, // Returns nil, nil
		},
		{
			name:    "only comment",
			line:    "# this is a comment",
			wantErr: false, // Returns nil, nil after stripping comment
		},
		{
			name:      "IPv6 address",
			line:      "::1 localhost",
			wantIP:    "::1",
			wantHosts: []string{"localhost"},
			wantErr:   false,
		},
		{
			name:      "localhost entry",
			line:      "127.0.0.1 localhost localhost.localdomain",
			wantIP:    "127.0.0.1",
			wantHosts: []string{"localhost", "localhost.localdomain"},
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := parseHostsLine(tt.line)

			if tt.wantErr {
				if err == nil {
					t.Errorf("parseHostsLine() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("parseHostsLine() unexpected error: %v", err)
				return
			}

			// Handle nil entry case (empty lines, comment-only lines)
			if entry == nil {
				if tt.wantIP != "" {
					t.Errorf("parseHostsLine() got nil entry, want IP=%s", tt.wantIP)
				}
				return
			}

			if entry.IP != tt.wantIP {
				t.Errorf("parseHostsLine() IP = %v, want %v", entry.IP, tt.wantIP)
			}

			if len(entry.Hostnames) != len(tt.wantHosts) {
				t.Errorf("parseHostsLine() Hostnames count = %v, want %v", len(entry.Hostnames), len(tt.wantHosts))
				return
			}

			for i, host := range entry.Hostnames {
				if host != tt.wantHosts[i] {
					t.Errorf("parseHostsLine() Hostname[%d] = %v, want %v", i, host, tt.wantHosts[i])
				}
			}
		})
	}
}

func TestParseHostsLineComment(t *testing.T) {
	line := "192.168.1.1 example.com # production server"
	entry, err := parseHostsLine(line)

	if err != nil {
		t.Fatalf("parseHostsLine() unexpected error: %v", err)
	}

	if entry.Comment != "production server" {
		t.Errorf("parseHostsLine() Comment = %v, want %v", entry.Comment, "production server")
	}
}
