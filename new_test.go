package snip

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestNew_LoadsEmbeddedFilters(t *testing.T) {
	f, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// go-test is a known built-in; Prepare should match it.
	if p := f.Prepare("go", []string{"test", "./..."}); !p.Matched {
		t.Fatal("expected embedded go-test filter to match")
	}
}

func TestNew_DisableRemovesFilter(t *testing.T) {
	f, err := New(WithDisabled("go-test"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if p := f.Prepare("go", []string{"test", "./..."}); p.Matched {
		t.Fatal("go-test should have been disabled")
	}
}

func TestNew_UnknownDisableErrors(t *testing.T) {
	if _, err := New(WithDisabled("does-not-exist")); err == nil {
		t.Fatal("want error for unknown disabled filter")
	}
}

func TestNew_NilCounterErrors(t *testing.T) {
	if _, err := New(WithCounter(nil)); err == nil {
		t.Fatal("want error for nil counter")
	}
}

func TestNew_NilExtraFiltersErrors(t *testing.T) {
	if _, err := New(WithExtraFilters(nil)); err == nil {
		t.Fatal("want error for nil extra filter fs")
	}
}

func TestNew_UnknownOverrideErrors(t *testing.T) {
	if _, err := New(WithOverride("does-not-exist", Override{Head: 1})); err == nil {
		t.Fatal("want error for unknown override target")
	}
}

func TestNew_OverrideChangesFilterBehavior(t *testing.T) {
	extra := fstest.MapFS{
		"headcmd.yaml": {Data: []byte(
			"name: headcmd\nmatch:\n  command: headcmd\npipeline:\n  - action: head\n    n: 100\n",
		)},
	}
	f, err := New(WithExtraFilters(extra), WithOverride("headcmd", Override{Head: 2}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	in := "line1\nline2\nline3\nline4\n"
	text, _ := f.Filter("headcmd", nil, Output{Stdout: in})
	// After override head:100 → head:2, only 2 lines + footer should appear.
	if strings.Contains(text, "line3") || strings.Contains(text, "line4") {
		t.Fatalf("Override did not cap head: got %q", text)
	}
}

func TestNew_ExtraFilterOverridesByName(t *testing.T) {
	// Replace go-test with a no-pipeline passthrough of the same name.
	extra := fstest.MapFS{
		"go-test.yaml": {Data: []byte("name: go-test\nmatch:\n  command: go\n  subcommand: test\n")},
	}
	f, err := New(WithExtraFilters(extra))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	p := f.Prepare("go", []string{"test"})
	if !p.Matched {
		t.Fatal("override filter should match")
	}
	// No pipeline → output is unchanged input.
	out, _ := f.Apply(p, Output{Stdout: "line1\nline2\n"})
	if !strings.Contains(out, "line1") {
		t.Fatalf("expected passthrough, got %q", out)
	}
}
