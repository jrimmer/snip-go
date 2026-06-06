package filter

import (
	"testing"
	"testing/fstest"
)

func TestLoadFS_ParsesYAML(t *testing.T) {
	fsys := fstest.MapFS{
		"a.yaml": {Data: []byte("name: a\nmatch:\n  command: foo\npipeline:\n  - action: head\n    n: 1\n")},
		"b.yml":  {Data: []byte("name: b\nmatch:\n  command: bar\n")},
		"skip.txt": {Data: []byte("not a filter")},
		"sub":    {Mode: 0o755 | 1<<31}, // dir entry, ignored
	}
	filters, err := LoadFS(fsys)
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	if len(filters) != 2 {
		t.Fatalf("want 2 filters, got %d", len(filters))
	}
}

func TestLoadFS_InvalidFilterErrors(t *testing.T) {
	fsys := fstest.MapFS{
		"bad.yaml": {Data: []byte("match:\n  command: foo\n")}, // missing name
	}
	if _, err := LoadFS(fsys); err == nil {
		t.Fatal("want error for filter missing name, got nil")
	}
}
