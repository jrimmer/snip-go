package snip

import "testing"

func TestDefaultCounter_IsLenOver4(t *testing.T) {
	c := lenCounter{}
	// "abcd" = 4 bytes → ceil(4/4) = 1 token.
	if got := c.Count("abcd"); got != 1 {
		t.Fatalf("want 1, got %d", got)
	}
	// "abcde" = 5 bytes → ceil(5/4) = 2 tokens.
	if got := c.Count("abcde"); got != 2 {
		t.Fatalf("want 2, got %d", got)
	}
	if got := c.Count(""); got != 0 {
		t.Fatalf("want 0 for empty, got %d", got)
	}
}
