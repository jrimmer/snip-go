package utils

import (
	"testing"
)

func TestStripANSI(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"no ansi", "hello", "hello"},
		{"color", "\x1b[31mred\x1b[0m", "red"},
		{"bold", "\x1b[1mbold\x1b[0m", "bold"},
		{"mixed", "normal \x1b[32mgreen\x1b[0m normal", "normal green normal"},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StripANSI(tt.s)
			if got != tt.want {
				t.Errorf("StripANSI(%q) = %q, want %q", tt.s, got, tt.want)
			}
		})
	}
}

func TestEstimateTokens(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{"empty", "", 0},
		{"4 chars", "abcd", 1},
		{"5 chars", "abcde", 2},
		{"8 chars", "abcdefgh", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EstimateTokens(tt.s)
			if got != tt.want {
				t.Errorf("EstimateTokens(%q) = %d, want %d", tt.s, got, tt.want)
			}
		})
	}
}

func TestCompactPath(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"src/main.go", "main.go"},
		{"lib/utils.js", "utils.js"},
		{"internal/foo/bar.go", "foo/bar.go"},
		{"main.go", "main.go"},
		{"vendor/pkg/mod.go", "pkg/mod.go"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := CompactPath(tt.path)
			if got != tt.want {
				t.Errorf("CompactPath(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
