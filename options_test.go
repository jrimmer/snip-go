package snip

import (
	"testing"
	"testing/fstest"
)

func TestOptions_PopulateConfig(t *testing.T) {
	extra := fstest.MapFS{"x.yaml": {Data: []byte("name: x\nmatch:\n  command: x\n")}}
	cfg := newConfig(
		WithCounter(lenCounter{}),
		WithExtraFilters(extra),
		WithDisabled("git-log", "go-test"),
		WithOverride("go-build", Override{Head: 5}),
		WithMaxInputBytes(1024),
	)
	if cfg.counter == nil {
		t.Fatal("counter not set")
	}
	if len(cfg.extra) != 1 {
		t.Fatalf("want 1 extra fs, got %d", len(cfg.extra))
	}
	if !cfg.disabled["git-log"] || !cfg.disabled["go-test"] {
		t.Fatal("disabled names not recorded")
	}
	if cfg.overrides["go-build"].Head != 5 {
		t.Fatal("override not recorded")
	}
	if cfg.maxInputBytes != 1024 {
		t.Fatalf("want 1024, got %d", cfg.maxInputBytes)
	}

	cfg = newConfig(WithCounter(nil))
	if cfg.counter != nil {
		t.Fatal("nil counter option should be recorded for New to reject")
	}
}
