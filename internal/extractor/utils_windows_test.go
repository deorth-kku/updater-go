//go:build windows

package extractor

import "testing"

// TestSafePath_ForwardSlashDest reproduces the nvidia_driver_cn failure:
// config paths may use forward slashes ("D:/temp/nv"), and on Windows
// filepath.Join normalizes the target to backslashes, so dest must be
// normalized the same way before the prefix comparison.
func TestSafePath_ForwardSlashDest(t *testing.T) {
	tests := []struct {
		target string
		dest   string
		want   bool
	}{
		{`D:\temp\nv\Display.Driver`, "D:/temp/nv", true},
		{`D:\temp\nv\Display.Driver\driver.inf`, "D:/temp/nv", true},
		{`C:\other\Display.Driver`, "D:/temp/nv", false},
	}
	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			if got := safePath(tt.target, tt.dest); got != tt.want {
				t.Errorf("safePath(%q, %q) = %v, want %v", tt.target, tt.dest, got, tt.want)
			}
		})
	}
}
