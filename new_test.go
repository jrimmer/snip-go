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

func TestNew_OverrideTailUpdatesExisting(t *testing.T) {
	extra := fstest.MapFS{
		"tailcmd.yaml": {Data: []byte(
			"name: tailcmd\nmatch:\n  command: tailcmd\npipeline:\n  - action: tail\n    n: 100\n",
		)},
	}
	f, err := New(WithExtraFilters(extra), WithOverride("tailcmd", Override{Tail: 3}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	in := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n"
	text, _ := f.Filter("tailcmd", nil, Output{Stdout: in})
	// After override tail:100 → tail:3, only the last 3 lines should appear.
	if strings.Contains(text, "1\n") || strings.Contains(text, "7\n") {
		t.Fatalf("Override did not cap tail to 3: got %q", text)
	}
}

func TestNew_OverrideTruncateLinesUpdatesExisting(t *testing.T) {
	extra := fstest.MapFS{
		"trunccmd.yaml": {Data: []byte(
			"name: trunccmd\nmatch:\n  command: trunccmd\npipeline:\n  - action: truncate_lines\n    max: 200\n",
		)},
	}
	f, err := New(WithExtraFilters(extra), WithOverride("trunccmd", Override{TruncateLines: 10}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	long := strings.Repeat("x", 50)
	text, _ := f.Filter("trunccmd", nil, Output{Stdout: long + "\n"})
	// After override truncate_lines:200 → truncate_lines:10, long line is cut.
	if strings.Contains(text, long) {
		t.Fatalf("Override did not cap truncate_lines to 10: got %q", text)
	}
}

func TestNew_OverrideKeepLinesUpdatesExisting(t *testing.T) {
	extra := fstest.MapFS{
		"keepcmd.yaml": {Data: []byte(
			"name: keepcmd\nmatch:\n  command: keepcmd\npipeline:\n  - action: keep_lines\n    pattern: \"^ERROR\"\n",
		)},
	}
	f, err := New(WithExtraFilters(extra), WithOverride("keepcmd", Override{KeepLines: "^WARN"}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	in := "ERROR: something\nWARN: other\nDEBUG: noise\n"
	text, _ := f.Filter("keepcmd", nil, Output{Stdout: in})
	// After override keep_lines pattern:^ERROR → ^WARN, only WARN lines remain.
	if strings.Contains(text, "ERROR") {
		t.Fatalf("keep_lines override should match WARN not ERROR: %q", text)
	}
	if !strings.Contains(text, "WARN") {
		t.Fatalf("keep_lines override should keep WARN lines: %q", text)
	}
}

func TestNew_OverrideRemoveLinesUpdatesExisting(t *testing.T) {
	extra := fstest.MapFS{
		"rmcmd.yaml": {Data: []byte(
			"name: rmcmd\nmatch:\n  command: rmcmd\npipeline:\n  - action: remove_lines\n    pattern: \"^DEBUG\"\n",
		)},
	}
	f, err := New(WithExtraFilters(extra), WithOverride("rmcmd", Override{RemoveLines: "^INFO"}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	in := "INFO: noise\nDEBUG: kept\nOTHER: kept\n"
	text, _ := f.Filter("rmcmd", nil, Output{Stdout: in})
	// After override remove_lines pattern:^DEBUG → ^INFO, INFO is dropped, DEBUG is kept.
	if strings.Contains(text, "INFO") {
		t.Fatalf("remove_lines override should remove INFO (changed pattern): %q", text)
	}
	if !strings.Contains(text, "DEBUG") {
		t.Fatalf("remove_lines override should keep DEBUG (pattern changed away from it): %q", text)
	}
}

func TestNew_OverrideAppendsActionsIfAbsent(t *testing.T) {
	// A filter with only strip_ansi exercises all five "if !applied" append branches.
	extra := fstest.MapFS{
		"bare.yaml": {Data: []byte(
			"name: bare\nmatch:\n  command: bare\npipeline:\n  - action: strip_ansi\n",
		)},
	}
	f, err := New(WithExtraFilters(extra), WithOverride("bare", Override{
		Head:          3,
		Tail:          2,
		TruncateLines: 80,
		KeepLines:     ".",
		RemoveLines:   "ZZZZ",
	}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// head:3 is appended first; 8-line input should be capped to 3 lines.
	in := "1\n2\n3\n4\n5\n6\n7\n8\n"
	text, _ := f.Filter("bare", nil, Output{Stdout: in})
	if strings.Contains(text, "4") || strings.Contains(text, "8") {
		t.Fatalf("Appended head:3 should cap output; got: %q", text)
	}
}
