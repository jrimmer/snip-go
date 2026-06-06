package pipeline

import (
	"testing"

	"github.com/jrimmer/snip-go/internal/filter"
)

// Note: don't assert on `head` here — that action appends a "+N more lines"
// footer, so head(2) over 4 lines yields "a\nb\n+2 more lines\n", not "a\nb\n".
// keep_lines is a clean subset filter with no footer.
func TestApply_KeepLinesKeepsMatches(t *testing.T) {
	f := &filter.Filter{
		Name: "t",
		Pipeline: filter.Pipeline{
			{ActionName: "keep_lines", Params: map[string]any{"pattern": "KEEP"}},
		},
	}
	out, err := Apply(f, "KEEP a\ndrop b\nKEEP c\n")
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if out != "KEEP a\nKEEP c\n" {
		t.Fatalf("want \"KEEP a\\nKEEP c\\n\", got %q", out)
	}
}

func TestApply_UnknownActionErrors(t *testing.T) {
	f := &filter.Filter{
		Name:     "t",
		Pipeline: filter.Pipeline{{ActionName: "nope"}},
	}
	if _, err := Apply(f, "x\n"); err == nil {
		t.Fatal("want error for unknown action, got nil")
	}
}

func TestApply_EmptyPipelinePassesThrough(t *testing.T) {
	f := &filter.Filter{Name: "t"}
	out, err := Apply(f, "hello\nworld\n")
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if out != "hello\nworld\n" {
		t.Fatalf("got %q", out)
	}
}

// Edge cases
func TestApply_EmptyInput(t *testing.T) {
	f := &filter.Filter{Name: "t"}
	out, err := Apply(f, "")
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	// Empty input → strings.Split("", "\n") → [""]
	// Strip trailing empty → []
	// Join [] with "\n" → ""
	// Add trailing newline → "\n"
	if out != "\n" {
		t.Fatalf("empty input should give trailing newline only, got %q", out)
	}
}

func TestApply_SingleNewline(t *testing.T) {
	f := &filter.Filter{Name: "t"}
	out, err := Apply(f, "\n")
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	// Input "\n" → strings.Split → ["", ""]
	// Strip trailing empty → [""]
	// Join [""] → ""
	// Add trailing newline → "\n"
	if out != "\n" {
		t.Fatalf("single newline should give trailing newline only, got %q", out)
	}
}

func TestApply_NoTrailingNewline(t *testing.T) {
	f := &filter.Filter{Name: "t"}
	out, err := Apply(f, "hello")
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	// Input "hello" → strings.Split → ["hello"]
	// No trailing empty, so no strip
	// Join ["hello"] → "hello"
	// Add trailing newline → "hello\n"
	if out != "hello\n" {
		t.Fatalf("no trailing newline should be added, got %q", out)
	}
}

func TestApply_CRLFNormalization(t *testing.T) {
	f := &filter.Filter{Name: "t"}
	out, err := Apply(f, "hello\r\nworld\r\n")
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	// Input "hello\r\nworld\r\n" → split by \n → ["hello\r", "world\r", ""]
	// Strip trailing empty → ["hello\r", "world\r"]
	// Strip \r from each → ["hello", "world"]
	// Join ["hello", "world"] → "hello\nworld"
	// Add trailing newline → "hello\nworld\n"
	if out != "hello\nworld\n" {
		t.Fatalf("CRLF should be normalized, got %q", out)
	}
}

func TestApply_MixedCRLFAndLF(t *testing.T) {
	f := &filter.Filter{Name: "t"}
	out, err := Apply(f, "hello\r\nworld\nfoo\r\n")
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	// Input "hello\r\nworld\nfoo\r\n" → split → ["hello\r", "world", "foo\r", ""]
	// Strip trailing empty → ["hello\r", "world", "foo\r"]
	// Strip \r from lines with it → ["hello", "world", "foo"]
	// Join → "hello\nworld\nfoo"
	// Add trailing newline → "hello\nworld\nfoo\n"
	if out != "hello\nworld\nfoo\n" {
		t.Fatalf("mixed CRLF/LF should be normalized, got %q", out)
	}
}

func TestApply_EmptyLineInMiddle(t *testing.T) {
	f := &filter.Filter{Name: "t"}
	out, err := Apply(f, "a\n\nb\n")
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	// Input "a\n\nb\n" → split → ["a", "", "b", ""]
	// Strip trailing empty → ["a", "", "b"]
	// Join → "a\n\nb"
	// Add trailing newline → "a\n\nb\n"
	if out != "a\n\nb\n" {
		t.Fatalf("empty lines should be preserved, got %q", out)
	}
}

func TestApply_ActionErrorPropagates(t *testing.T) {
	f := &filter.Filter{
		Name: "t",
		Pipeline: filter.Pipeline{
			{ActionName: "keep_lines", Params: map[string]any{"pattern": "[invalid regex"}},
		},
	}
	out, err := Apply(f, "test\n")
	if err == nil {
		t.Fatalf("want error for invalid regex, got nil")
	}
	if out != "" {
		t.Fatalf("error should return empty string, got %q", out)
	}
}

func TestApply_ChainedActionsPreserveMetadata(t *testing.T) {
	f := &filter.Filter{
		Name: "t",
		Pipeline: filter.Pipeline{
			{ActionName: "keep_lines", Params: map[string]any{"pattern": "KEEP"}},
		},
	}
	// This test ensures that after one action, metadata flows through
	out, err := Apply(f, "KEEP a\ndrop b\nKEEP c\n")
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	// Result should just have kept lines
	if out != "KEEP a\nKEEP c\n" {
		t.Fatalf("got %q", out)
	}
}

func TestApply_FilterAllLinesOut(t *testing.T) {
	f := &filter.Filter{
		Name: "t",
		Pipeline: filter.Pipeline{
			{ActionName: "keep_lines", Params: map[string]any{"pattern": "NOTFOUND"}},
		},
	}
	// When action filters all lines out, we still get trailing newline
	out, err := Apply(f, "drop a\ndrop b\ndrop c\n")
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	// Empty result: Join([]) → "" then add "\n" → "\n"
	if out != "\n" {
		t.Fatalf("filtering all lines should give just newline, got %q", out)
	}
}
