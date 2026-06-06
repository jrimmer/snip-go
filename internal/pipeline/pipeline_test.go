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
