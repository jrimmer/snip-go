package filter

import (
	"fmt"
	"io/fs"
	"strings"
)

// isYAMLFile reports whether name has a YAML extension.
func isYAMLFile(name string) bool {
	return strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")
}

// LoadFS parses every YAML filter file in the root of fsys (non-recursive).
// A parse or validation error on any file is returned (fail-closed): callers
// embed a known-good filter set, and a bad extra set should surface loudly.
func LoadFS(fsys fs.FS) ([]Filter, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read filter fs: %w", err)
	}
	var filters []Filter
	for _, entry := range entries {
		if entry.IsDir() || !isYAMLFile(entry.Name()) {
			continue
		}
		data, err := fs.ReadFile(fsys, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read filter %s: %w", entry.Name(), err)
		}
		f, err := ParseFilter(data)
		if err != nil {
			return nil, fmt.Errorf("parse filter %s: %w", entry.Name(), err)
		}
		filters = append(filters, *f)
	}
	return filters, nil
}
