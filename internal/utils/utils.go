package utils

import (
	"math"
	"strings"
)

var ansiRe = NewLazyRegex(`\x1b\[[0-9;]*[a-zA-Z]`)

// StripANSI removes ANSI escape codes from s.
func StripANSI(s string) string {
	return ansiRe.Re().ReplaceAllString(s, "")
}

// EstimateTokens estimates token count using ~4 chars/token heuristic.
func EstimateTokens(s string) int {
	n := len(s)
	if n == 0 {
		return 0
	}
	return int(math.Ceil(float64(n) / 4.0))
}

// CompactPath strips common prefixes like src/, lib/, internal/ from a path.
func CompactPath(path string) string {
	prefixes := []string{"src/", "lib/", "internal/", "pkg/", "vendor/"}
	for _, p := range prefixes {
		if strings.HasPrefix(path, p) {
			return path[len(p):]
		}
	}
	return path
}
