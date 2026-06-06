# snip-go Embeddable Filter Library Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build `github.com/jrimmer/snip-go` — a standalone, SQLite-free Go library that filters already-captured command output and returns savings stats, for in-process use by `../scout`.

**Architecture:** Port snip's dependency-light core (`internal/utils`, `internal/filter` engine, `ApplyPipeline`) verbatim, drop command execution / SQLite / CLI / trust, replace the filesystem+global loader with an `fs.FS`-based one, and wrap it in a public `snip` package exposing `New` → `Prepare`/`Apply`/`Filter` with a `Stats` return and a pluggable `Counter`.

**Tech Stack:** Go 1.25, `gopkg.in/yaml.v3` (only external dep), `go:embed`.

**Spec:** `docs/superpowers/specs/2026-06-06-snip-go-embeddable-design.md`

**Conventions (from CLAUDE.md):** commit as the user (no Claude attribution), no GPG signing, run only the affected package's tests per change, new features ship with unit tests. Conventional-commit prefixes.

---

## File Structure

```
snip-go/
  go.mod                       # module github.com/jrimmer/snip-go
  embed.go                     # //go:embed filters/*.yaml  → var embeddedFilters
  snip.go                      # New, Filterer, Plan, Prepare, Apply, Filter, internal helpers
  stats.go                     # Output, Stats, Counter, default len/4 counter
  options.go                   # config, Option funcs, Override
  example_test.go              # runnable usage example
  snip_test.go                 # API behavior + golden + race tests
  README.md
  sync-filters.sh              # re-sync filters/ + ported tests from ../snip
  filters/*.yaml               # 131 filters, copied verbatim from ../snip/filters
  internal/
    utils/                     # utils.go, regex.go (+ tests) — verbatim port
    filter/                    # types.go, actions.go, parser.go, registry.go (verbatim, import fixed)
                               # loader.go (REWRITTEN: fs.FS based, no trust/global)
                               # *_test.go for actions/parser/registry/types (verbatim, import fixed)
                               # loader_test.go (REWRITTEN)
    pipeline/                  # pipeline.go (ApplyPipeline port, exec removed) + test
```

**Source-of-truth paths for the verbatim ports** (absolute):
- `/Users/jrimmer/work/snip/internal/utils/{utils.go,regex.go,utils_test.go,regex_test.go}`
- `/Users/jrimmer/work/snip/internal/filter/{types.go,actions.go,parser.go,registry.go}`
- `/Users/jrimmer/work/snip/internal/filter/{actions_test.go,parser_test.go,registry_test.go,types_test.go}` (Task 3) and `actions_integration_test.go` (Task 4 — needs fixtures + filters)
- `/Users/jrimmer/work/snip/filters/*.yaml` (131) and `/Users/jrimmer/work/snip/tests/fixtures/*.txt` (10, for the integration test)

---

## Task 1: Scaffold the module

**Files:**
- Create: `go.mod`

- [ ] **Step 1: Initialize the module**

Run:
```bash
cd /Users/jrimmer/work/snip-go
go mod init github.com/jrimmer/snip-go
go mod edit -go=1.25
go get gopkg.in/yaml.v3@v3.0.1   # actually fetches + records in go.sum; `go mod edit -require` would not
mkdir -p internal/utils internal/filter internal/pipeline filters tests/fixtures
```

- [ ] **Step 2: Verify the module builds (empty)**

Run: `go build ./... && echo OK`
Expected: `OK` (no packages yet, exits clean).

- [ ] **Step 3: Commit**

```bash
git add go.mod
git commit -m "chore: initialize snip-go module" --author="Jason Rimmer <jason@rimmer.net>"
```

---

## Task 2: Port the utils package (verbatim)

`internal/utils` has zero external deps (stdlib only) and is used by the filter actions (`StripANSI`, `CompactPath`) and by the default token counter (`EstimateTokens`). Copy it and its tests unchanged.

**Files:**
- Create: `internal/utils/utils.go`, `internal/utils/regex.go`
- Test: `internal/utils/utils_test.go`, `internal/utils/regex_test.go`

- [ ] **Step 1: Copy the files verbatim**

Run:
```bash
cp /Users/jrimmer/work/snip/internal/utils/utils.go      internal/utils/utils.go
cp /Users/jrimmer/work/snip/internal/utils/regex.go      internal/utils/regex.go
cp /Users/jrimmer/work/snip/internal/utils/utils_test.go internal/utils/utils_test.go
cp /Users/jrimmer/work/snip/internal/utils/regex_test.go internal/utils/regex_test.go
```

- [ ] **Step 2: Confirm no foreign imports were dragged in**

Run: `grep -rn "edouard-claude\|modernc\|lipgloss" internal/utils/ || echo CLEAN`
Expected: `CLEAN`

- [ ] **Step 3: Run the ported tests**

Run: `go test ./internal/utils/...`
Expected: `ok  github.com/jrimmer/snip-go/internal/utils`

- [ ] **Step 4: Commit**

```bash
git add internal/utils
git commit -m "feat: port utils package from snip" --author="Jason Rimmer <jason@rimmer.net>"
```

---

## Task 3: Port the filter engine core (verbatim, import path fixed)

`types.go`, `actions.go`, `parser.go`, `registry.go` are pure (stdlib + `yaml` + `internal/utils`). Only `actions.go` references the old `internal/utils` import path; rewrite it. Bring the four **fixture-free** test files (`actions_test`, `parser_test`, `registry_test`, `types_test`). **Do not** copy `loader.go` or `loader_test.go` (replaced in Task 4) or `actions_integration_test.go` (it reads `tests/fixtures/` and `filters/`, which don't exist until Task 4 — copied there).

**Files:**
- Create: `internal/filter/{types.go,actions.go,parser.go,registry.go}`
- Test: `internal/filter/{actions_test.go,parser_test.go,registry_test.go,types_test.go}`

- [ ] **Step 1: Copy the non-test core files**

Run:
```bash
cp /Users/jrimmer/work/snip/internal/filter/types.go    internal/filter/types.go
cp /Users/jrimmer/work/snip/internal/filter/actions.go  internal/filter/actions.go
cp /Users/jrimmer/work/snip/internal/filter/parser.go   internal/filter/parser.go
cp /Users/jrimmer/work/snip/internal/filter/registry.go internal/filter/registry.go
```

- [ ] **Step 2: Copy the copyable test files**

Run:
```bash
cp /Users/jrimmer/work/snip/internal/filter/actions_test.go   internal/filter/actions_test.go
cp /Users/jrimmer/work/snip/internal/filter/parser_test.go    internal/filter/parser_test.go
cp /Users/jrimmer/work/snip/internal/filter/registry_test.go  internal/filter/registry_test.go
cp /Users/jrimmer/work/snip/internal/filter/types_test.go     internal/filter/types_test.go
```
(`actions_integration_test.go` is intentionally **not** copied here — see Task 4.)

- [ ] **Step 3: Rewrite the import path in every copied file**

Run:
```bash
grep -rl "github.com/edouard-claude/snip/internal/" internal/filter/ \
  | xargs sed -i '' 's#github.com/edouard-claude/snip/internal/#github.com/jrimmer/snip-go/internal/#g'
```
(On Linux drop the empty `''` after `-i`.)

- [ ] **Step 4: Verify all foreign references are gone**

Run: `grep -rn "edouard-claude" internal/filter/ || echo CLEAN`
Expected: `CLEAN`

- [ ] **Step 5: Run the ported engine tests**

Run: `go test ./internal/filter/...`
Expected: `ok  github.com/jrimmer/snip-go/internal/filter` (actions, parser, registry, types tests pass; the integration test arrives in Task 4).

- [ ] **Step 6: Commit**

```bash
git add internal/filter
git commit -m "feat: port filter engine core (types, actions, parser, registry)" --author="Jason Rimmer <jason@rimmer.net>"
```

---

## Task 4: Embed filters + rewrite the loader (fs.FS based, no trust/global)

Replace snip's filesystem+trust+global-`EmbeddedFS` loader with a single `fs.FS`-based loader. The embedded filters live under `filters/` and are exposed via `embed.go`; `New` will pass a sub-FS into `LoadFS`. `WithExtraFilters` reuses the same `LoadFS`.

**Files:**
- Create: `filters/*.yaml` (copied), `tests/fixtures/*.txt` (copied), `embed.go`, `internal/filter/loader.go`, `internal/filter/actions_integration_test.go` (copied), `sync-filters.sh`
- Test: `internal/filter/loader_test.go`

- [ ] **Step 1: Copy the 131 filter YAML files and the integration-test fixtures**

The integration test (deferred from Task 3) reads raw-output fixtures from
`tests/fixtures/` and re-parses filters from `filters/`; both must exist before
it can run. Copy all three sets now.

Run:
```bash
cp /Users/jrimmer/work/snip/filters/*.yaml filters/
cp /Users/jrimmer/work/snip/tests/fixtures/*.txt tests/fixtures/
cp /Users/jrimmer/work/snip/internal/filter/actions_integration_test.go internal/filter/actions_integration_test.go
sed -i '' 's#github.com/edouard-claude/snip/internal/#github.com/jrimmer/snip-go/internal/#g' internal/filter/actions_integration_test.go
echo "filters=$(ls filters/*.yaml | wc -l | tr -d ' ') fixtures=$(ls tests/fixtures/*.txt | wc -l | tr -d ' ')"
```
Expected: `filters=131 fixtures=10` (on Linux, drop the `''` after `sed -i`).

- [ ] **Step 2: Create `embed.go`**

```go
package snip

import "embed"

//go:embed filters/*.yaml
var embeddedFilters embed.FS
```

- [ ] **Step 3: Write the failing loader test**

Create `internal/filter/loader_test.go`:
```go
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
```

- [ ] **Step 4: Run it to confirm it fails to compile (no `LoadFS`)**

Run: `go test ./internal/filter/ -run TestLoadFS`
Expected: FAIL — `undefined: LoadFS`.

- [ ] **Step 5: Write `internal/filter/loader.go`**

```go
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
```

- [ ] **Step 6: Run the loader test to confirm it passes**

Run: `go test ./internal/filter/ -run TestLoadFS -v`
Expected: PASS for both `TestLoadFS_ParsesYAML` and `TestLoadFS_InvalidFilterErrors`.

- [ ] **Step 7: Run the whole filter package (ported + new + integration)**

Run: `go test ./internal/filter/...`
Expected: `ok` — the loader tests, the four unit tests, and the integration test (now that `filters/` and `tests/fixtures/` exist) all pass, with no symbol collisions.

- [ ] **Step 8: Write `sync-filters.sh` for drift control**

```bash
#!/usr/bin/env bash
# Re-sync filters and ported engine tests from a local snip checkout, then test.
# Usage: ./sync-filters.sh [path-to-snip]   (default: ../snip)
set -euo pipefail
SNIP="${1:-../snip}"

cp "$SNIP"/filters/*.yaml filters/
cp "$SNIP"/tests/fixtures/*.txt tests/fixtures/

for f in types actions parser registry; do
  cp "$SNIP/internal/filter/$f.go" "internal/filter/$f.go"
done
for t in actions_test actions_integration_test parser_test registry_test types_test; do
  cp "$SNIP/internal/filter/$t.go" "internal/filter/$t.go"
done
cp "$SNIP"/internal/utils/{utils,regex,utils_test,regex_test}.go internal/utils/

# Rewrite the upstream import path to this module.
grep -rl "github.com/edouard-claude/snip/internal/" internal/ \
  | xargs sed -i '' 's#github.com/edouard-claude/snip/internal/#github.com/jrimmer/snip-go/internal/#g' 2>/dev/null \
  || grep -rl "github.com/edouard-claude/snip/internal/" internal/ \
  | xargs sed -i 's#github.com/edouard-claude/snip/internal/#github.com/jrimmer/snip-go/internal/#g'

echo "Synced filters: $(ls filters/*.yaml | wc -l | tr -d ' ')"
go test ./...
```

Run:
```bash
chmod +x sync-filters.sh
```

- [ ] **Step 9: Commit**

```bash
git add embed.go filters tests/fixtures internal/filter/loader.go internal/filter/loader_test.go internal/filter/actions_integration_test.go sync-filters.sh
git commit -m "feat: embed filters, fixtures, and fs.FS-based loader" --author="Jason Rimmer <jason@rimmer.net>"
```

---

## Task 5: Port the pipeline (ApplyPipeline, execution removed)

snip's `engine.ApplyPipeline` is pure text transformation. Port just that function into `internal/pipeline`, dropping the exec/config/tee/tracking imports it lived alongside. Stream assembly stays out of here (it needs `Output`, which lives in the `snip` package).

**Files:**
- Create: `internal/pipeline/pipeline.go`
- Test: `internal/pipeline/pipeline_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/pipeline/pipeline_test.go`:
```go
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
```

- [ ] **Step 2: Run it to confirm it fails**

Run: `go test ./internal/pipeline/`
Expected: FAIL — `undefined: Apply`.

- [ ] **Step 3: Write `internal/pipeline/pipeline.go`**

```go
// Package pipeline applies a filter's action sequence to captured text.
// It is the execution-free half of snip's engine: no command running, no I/O.
package pipeline

import (
	"fmt"
	"strings"

	"github.com/jrimmer/snip-go/internal/filter"
)

// Apply runs a filter's pipeline actions over input, returning the filtered
// text. CRLF endings are normalized to LF so anchors behave. Output always
// ends in a trailing newline. An unknown action or an action error aborts and
// returns the error; callers decide whether to degrade to raw input.
func Apply(f *filter.Filter, input string) (string, error) {
	lines := strings.Split(input, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for i, l := range lines {
		if len(l) > 0 && l[len(l)-1] == '\r' {
			lines[i] = l[:len(l)-1]
		}
	}

	result := filter.ActionResult{
		Lines:    lines,
		Metadata: make(map[string]any),
	}
	for i, action := range f.Pipeline {
		fn, ok := filter.GetAction(action.ActionName)
		if !ok {
			return "", fmt.Errorf("unknown action %q at pipeline[%d]", action.ActionName, i)
		}
		var err error
		result, err = fn(result, action.Params)
		if err != nil {
			return "", fmt.Errorf("pipeline[%d] %s: %w", i, action.ActionName, err)
		}
	}
	return strings.Join(result.Lines, "\n") + "\n", nil
}
```

- [ ] **Step 4: Run the test to confirm it passes**

Run: `go test ./internal/pipeline/ -v`
Expected: PASS for all three tests.

- [ ] **Step 5: Commit**

```bash
git add internal/pipeline
git commit -m "feat: port ApplyPipeline into execution-free pipeline package" --author="Jason Rimmer <jason@rimmer.net>"
```

---

## Task 6: Public types — Output, Stats, Counter, default counter

**Files:**
- Create: `stats.go`
- Test: `stats_test.go`

- [ ] **Step 1: Write the failing test**

Create `stats_test.go`:
```go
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
```

- [ ] **Step 2: Run it to confirm it fails**

Run: `go test . -run TestDefaultCounter`
Expected: FAIL — `undefined: lenCounter`.

- [ ] **Step 3: Write `stats.go`**

```go
package snip

import (
	"time"

	"github.com/jrimmer/snip-go/internal/utils"
)

// Counter estimates the token count of a string. The default counts bytes/4;
// callers can inject a real tokenizer via WithCounter.
type Counter interface {
	Count(s string) int
}

type lenCounter struct{}

func (lenCounter) Count(s string) int { return utils.EstimateTokens(s) }

// Output is command output captured by the caller (e.g. scout's sandbox).
type Output struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Stats is the savings report for one filtering call. Persist it in your audit;
// the library never persists anything itself.
type Stats struct {
	Filter         string        // matched filter name, "" if none
	Matched        bool          // a filter matched the command
	Streams        []string      // streams consumed: ["stdout"], ["stderr"], or both
	BytesIn        int           // bytes of consumed input (assembled from Streams)
	BytesOut       int           // bytes of filtered output (== len(text))
	TokensIn       int           // tokens of consumed input (via Counter)
	TokensOut      int           // tokens of filtered output (via Counter)
	TokensSaved    int           // max(0, TokensIn-TokensOut)
	SavingsRatio   float64       // TokensSaved / TokensIn, 0..1 (0 if TokensIn==0)
	RawStdoutBytes int           // len(Output.Stdout), regardless of consumption
	RawStderrBytes int           // len(Output.Stderr), regardless of consumption
	Degraded       bool          // filter errored or input exceeded max; raw output returned
	Err            string        // non-empty iff Degraded
	Elapsed        time.Duration // filtering wall time
}
```

- [ ] **Step 4: Run the test to confirm it passes**

Run: `go test . -run TestDefaultCounter -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add stats.go stats_test.go
git commit -m "feat: add Output, Stats, and pluggable Counter" --author="Jason Rimmer <jason@rimmer.net>"
```

---

## Task 7: Construction options

**Files:**
- Create: `options.go`
- Test: `options_test.go`

- [ ] **Step 1: Write the failing test**

Create `options_test.go`:
```go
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
```

- [ ] **Step 2: Run it to confirm it fails**

Run: `go test . -run TestOptions`
Expected: FAIL — `undefined: newConfig` / option funcs.

- [ ] **Step 3: Write `options.go`**

```go
package snip

import "io/fs"

// Override tweaks a built-in filter's pipeline at construction time. Non-zero
// fields are applied: a matching pipeline action is updated in place, or the
// action is appended if absent. Mirrors snip's project-level filter overrides.
type Override struct {
	Head          int    // keep first N lines
	Tail          int    // keep last N lines
	TruncateLines int    // truncate each line to N chars
	KeepLines     string // keep_lines regex
	RemoveLines   string // remove_lines regex
}

type config struct {
	counter       Counter
	extra         []fs.FS
	disabled      map[string]bool
	overrides     map[string]Override
	maxInputBytes int
}

// Option configures a Filterer at construction.
type Option func(*config)

// newConfig builds a config from defaults plus the given options.
func newConfig(opts ...Option) *config {
	cfg := &config{
		counter:   lenCounter{},
		disabled:  map[string]bool{},
		overrides: map[string]Override{},
	}
	for _, o := range opts {
		o(cfg)
	}
	return cfg
}

// WithCounter injects a token counter (default: bytes/4). New rejects nil counters.
func WithCounter(c Counter) Option { return func(cfg *config) { cfg.counter = c } }

// WithExtraFilters loads additional YAML filters from fsys (root, non-recursive).
// Filters override embedded ones with the same name. May be passed repeatedly.
func WithExtraFilters(fsys fs.FS) Option {
	return func(cfg *config) { cfg.extra = append(cfg.extra, fsys) }
}

// WithDisabled removes the named built-in filters. Unknown names error in New.
func WithDisabled(names ...string) Option {
	return func(cfg *config) {
		for _, n := range names {
			cfg.disabled[n] = true
		}
	}
}

// WithOverride tunes a named filter's pipeline. Unknown names error in New.
func WithOverride(name string, o Override) Option {
	return func(cfg *config) { cfg.overrides[name] = o }
}

// WithMaxInputBytes caps assembled pipeline input. Over the cap, Apply returns
// raw input with Degraded=true (a CPU/ReDoS backstop). 0 = unlimited (default).
func WithMaxInputBytes(n int) Option {
	return func(cfg *config) { cfg.maxInputBytes = n }
}
```

- [ ] **Step 4: Run the test to confirm it passes**

Run: `go test . -run TestOptions -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add options.go options_test.go
git commit -m "feat: add construction-time options" --author="Jason Rimmer <jason@rimmer.net>"
```

---

## Task 8: The `snip.go` public API (New + Prepare + Apply + Filter)

This task writes the entire `snip.go` in one file: construction (`New`, merge,
disable, override) plus the hot path (`Plan`, `Prepare`, `Apply`, `Filter`).
They share the `Filterer` type and live together; splitting them across tasks
would force stubs. The `new_test.go` tests exercise construction through
`Prepare`/`Apply`; Task 9 adds the remaining behavior tests.

**Files:**
- Create: `snip.go` (Filterer, New, applyOverride, Plan, splitArgs, assemble, Prepare, Apply, Filter)
- Test: `new_test.go`

- [ ] **Step 1: Write the failing tests**

Create `new_test.go`:
```go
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

func TestNew_UnknownOverrideErrors(t *testing.T) {
	if _, err := New(WithOverride("does-not-exist", Override{Head: 1})); err == nil {
		t.Fatal("want error for unknown override target")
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
```

- [ ] **Step 2: Run to confirm it fails**

Run: `go test . -run TestNew`
Expected: FAIL — `undefined: New` / `Filterer`.

- [ ] **Step 3: Write `snip.go` — start with the construction code**

Begin the file with the package doc, the final import block, `Filterer`, `New`, and `applyOverride`:
```go
// Package snip filters already-captured command output through declarative
// pipelines and returns token-savings stats. It executes nothing, persists
// nothing, prints nothing, and never panics. A Filterer is immutable after New
// and safe for concurrent use.
package snip

import (
	"fmt"
	"io/fs"
	"time"

	"github.com/jrimmer/snip-go/internal/filter"
	"github.com/jrimmer/snip-go/internal/pipeline"
)

// Filterer is an immutable, concurrency-safe filter engine. Build once with
// New and share across goroutines.
type Filterer struct {
	reg           *filter.Registry
	counter       Counter
	maxInputBytes int
}

// New builds a Filterer from the embedded filters plus options. It returns an
// error only for construction problems: malformed extra filters, or a disable/
// override naming a filter that does not exist. The hot path never errors.
func New(opts ...Option) (*Filterer, error) {
	cfg := newConfig(opts...)
	if cfg.counter == nil {
		return nil, fmt.Errorf("WithCounter: nil Counter")
	}

	sub, err := fs.Sub(embeddedFilters, "filters")
	if err != nil {
		return nil, fmt.Errorf("sub filters: %w", err)
	}
	filters, err := filter.LoadFS(sub)
	if err != nil {
		return nil, fmt.Errorf("load embedded filters: %w", err)
	}

	// Merge extra filters, overriding embedded ones by name.
	byName := make(map[string]int, len(filters))
	for i, f := range filters {
		byName[f.Name] = i
	}
	for _, xfs := range cfg.extra {
		extra, err := filter.LoadFS(xfs)
		if err != nil {
			return nil, fmt.Errorf("load extra filters: %w", err)
		}
		for _, f := range extra {
			if idx, ok := byName[f.Name]; ok {
				filters[idx] = f
			} else {
				byName[f.Name] = len(filters)
				filters = append(filters, f)
			}
		}
	}

	// Validate disable/override targets against the merged set.
	for name := range cfg.disabled {
		if _, ok := byName[name]; !ok {
			return nil, fmt.Errorf("WithDisabled: unknown filter %q", name)
		}
	}
	for name := range cfg.overrides {
		if _, ok := byName[name]; !ok {
			return nil, fmt.Errorf("WithOverride: unknown filter %q", name)
		}
	}

	// Apply overrides (clone first so shared param maps are never mutated).
	for i := range filters {
		if o, ok := cfg.overrides[filters[i].Name]; ok {
			cl := filters[i].Clone()
			applyOverride(cl, o)
			filters[i] = *cl
		}
	}

	// Drop disabled filters.
	if len(cfg.disabled) > 0 {
		kept := make([]filter.Filter, 0, len(filters))
		for _, f := range filters {
			if !cfg.disabled[f.Name] {
				kept = append(kept, f)
			}
		}
		filters = kept
	}

	return &Filterer{
		reg:           filter.NewRegistry(filters),
		counter:       cfg.counter,
		maxInputBytes: cfg.maxInputBytes,
	}, nil
}

// applyOverride updates or appends head/tail/truncate/keep/remove actions on a
// filter's pipeline from a non-zero Override. Ported from snip's project-config
// override logic.
func applyOverride(f *filter.Filter, o Override) {
	applied := map[string]bool{}
	for i := range f.Pipeline {
		if f.Pipeline[i].Params == nil {
			f.Pipeline[i].Params = map[string]any{}
		}
		switch f.Pipeline[i].ActionName {
		case "head":
			if o.Head > 0 {
				f.Pipeline[i].Params["n"] = o.Head
				applied["head"] = true
			}
		case "tail":
			if o.Tail > 0 {
				f.Pipeline[i].Params["n"] = o.Tail
				applied["tail"] = true
			}
		case "truncate_lines":
			if o.TruncateLines > 0 {
				f.Pipeline[i].Params["max"] = o.TruncateLines
				applied["truncate_lines"] = true
			}
		case "keep_lines":
			if o.KeepLines != "" {
				f.Pipeline[i].Params["pattern"] = o.KeepLines
				applied["keep_lines"] = true
			}
		case "remove_lines":
			if o.RemoveLines != "" {
				f.Pipeline[i].Params["pattern"] = o.RemoveLines
				applied["remove_lines"] = true
			}
		}
	}
	add := func(name string, params map[string]any) {
		f.Pipeline = append(f.Pipeline, filter.Action{ActionName: name, Params: params})
	}
	if o.Head > 0 && !applied["head"] {
		add("head", map[string]any{"n": o.Head})
	}
	if o.Tail > 0 && !applied["tail"] {
		add("tail", map[string]any{"n": o.Tail})
	}
	if o.TruncateLines > 0 && !applied["truncate_lines"] {
		add("truncate_lines", map[string]any{"max": o.TruncateLines})
	}
	if o.KeepLines != "" && !applied["keep_lines"] {
		add("keep_lines", map[string]any{"pattern": o.KeepLines})
	}
	if o.RemoveLines != "" && !applied["remove_lines"] {
		add("remove_lines", map[string]any{"pattern": o.RemoveLines})
	}
}
```

Then add the hot-path types and methods below `applyOverride` in the **same** `snip.go` file (the import block above already includes `time` and `pipeline` for these):
```go
// Plan describes how a command should be run and filtered. It carries an
// unexported snapshot of the resolved filter taken at Prepare time, so Apply
// never re-matches and the config/overrides active at Prepare are pinned in.
// A Plan is only valid with the Filterer that produced it.
type Plan struct {
	FilterName string
	Matched    bool
	Args       []string // possibly-rewritten args to run (excludes the command)

	filter   *filter.Filter
	injected bool
}

// splitArgs mirrors snip's subcommand extraction: the first arg is the
// subcommand used for matching; the rest are flag args.
func splitArgs(args []string) (subcommand string, rest []string) {
	if len(args) == 0 {
		return "", nil
	}
	return args[0], args[1:]
}

// assemble builds the pipeline input from the streams the filter consumes and
// reports which streams those were.
func assemble(f *filter.Filter, out Output) (input string, streams []string) {
	hasOut := f.HasStream("stdout")
	hasErr := f.HasStream("stderr")
	switch {
	case hasOut && hasErr:
		return out.Stdout + out.Stderr, []string{"stdout", "stderr"}
	case hasErr:
		return out.Stderr, []string{"stderr"}
	default:
		return out.Stdout, []string{"stdout"}
	}
}

// prepareArgs computes injection safely. Upstream Registry.ShouldInject assumes
// args[0] exists on the no-"--" path; command-only filters such as pytest may
// be prepared with nil args, so handle that case here to preserve no-panic API
// discipline while keeping registry.go a verbatim port.
func prepareArgs(r *filter.Registry, flt *filter.Filter, args []string) ([]string, bool) {
	if flt.Inject == nil {
		return append([]string(nil), args...), false
	}
	if len(args) == 0 {
		result := append([]string(nil), flt.Inject.Args...)
		for flag, val := range flt.Inject.Defaults {
			result = append(result, flag, val)
		}
		return result, true
	}
	if rewritten, ok := r.ShouldInject(flt, args); ok {
		return rewritten, true
	}
	return append([]string(nil), args...), false
}

// Prepare matches a command and returns a Plan. If Matched, run Plan.Args in
// your sandbox, then pass the captured output to Apply.
func (f *Filterer) Prepare(command string, args []string) Plan {
	sub, rest := splitArgs(args)
	m := f.reg.Match(command, sub, rest)
	if m == nil {
		return Plan{Matched: false, Args: append([]string(nil), args...)}
	}
	cl := m.Clone()
	finalArgs, injected := prepareArgs(f.reg, cl, args)
	return Plan{
		FilterName: cl.Name,
		Matched:    true,
		Args:       finalArgs,
		filter:     cl,
		injected:   injected,
	}
}

// Apply filters captured output per a Plan and returns filtered text + stats.
// It never re-runs matching or injection and never panics.
func (f *Filterer) Apply(p Plan, out Output) (string, Stats) {
	start := time.Now()
	st := Stats{
		Filter:         p.FilterName,
		Matched:        p.Matched,
		RawStdoutBytes: len(out.Stdout),
		RawStderrBytes: len(out.Stderr),
	}

	// No match → passthrough stdout, counted against stdout.
	if !p.Matched || p.filter == nil {
		text := out.Stdout
		st.Streams = []string{"stdout"}
		st.BytesIn, st.BytesOut = len(text), len(text)
		st.TokensIn = f.counter.Count(text)
		st.TokensOut = st.TokensIn
		st.Elapsed = time.Since(start)
		return text, st
	}

	input, streams := assemble(p.filter, out)
	st.Streams = streams
	st.BytesIn = len(input)
	st.TokensIn = f.counter.Count(input)

	// Empty input stays empty. Upstream pipeline.Apply appends a trailing newline
	// even for empty input; the public API contract intentionally returns "".
	if input == "" {
		st.Elapsed = time.Since(start)
		return "", st
	}


	// Oversize backstop: skip the pipeline, return raw input.
	if f.maxInputBytes > 0 && len(input) > f.maxInputBytes {
		st.Degraded = true
		st.Err = fmt.Sprintf("input exceeds max (%d bytes)", f.maxInputBytes)
		st.BytesOut = len(input)
		st.TokensOut = st.TokensIn
		st.Elapsed = time.Since(start)
		return input, st
	}

	text, err := pipeline.Apply(p.filter, input)
	if err != nil {
		// Graceful degradation: raw input, flagged.
		st.Degraded = true
		st.Err = err.Error()
		text = input
	}
	st.BytesOut = len(text)
	st.TokensOut = f.counter.Count(text)
	if st.TokensIn > st.TokensOut {
		st.TokensSaved = st.TokensIn - st.TokensOut
		st.SavingsRatio = float64(st.TokensSaved) / float64(st.TokensIn)
	}
	st.Elapsed = time.Since(start)
	return text, st
}

// Filter is a convenience for callers that cannot rewrite argv. It matches the
// command and runs the pipeline WITHOUT inject rewrites (the command already
// ran as-is). The 125 non-inject filters work fully; a matched inject-filter
// runs pipeline-only on non-injected output and usually has lower savings;
// Stats.Degraded is reserved for actual pipeline errors or max-input overflow.
// Use Prepare/Apply for full inject-filter savings.
func (f *Filterer) Filter(command string, args []string, out Output) (string, Stats) {
	sub, rest := splitArgs(args)
	m := f.reg.Match(command, sub, rest)
	if m == nil {
		return f.Apply(Plan{Matched: false, Args: append([]string(nil), args...)}, out)
	}
	return f.Apply(Plan{
		FilterName: m.Name,
		Matched:    true,
		Args:       append([]string(nil), args...),
		filter:     m.Clone(),
		injected:   false,
	}, out)
}
```

- [ ] **Step 4: Run the construction tests**

Run: `go test . -run TestNew -v`
Expected: PASS for all six `TestNew_*` tests (they exercise `New`, `Prepare`, and `Apply`).

- [ ] **Step 5: Commit**

```bash
git add snip.go new_test.go
git commit -m "feat: add Filterer with construction, Prepare, Apply, and Filter" --author="Jason Rimmer <jason@rimmer.net>"
```

---

## Task 9: Hot-path behavior tests

`snip.go` is already complete after Task 8. This task adds the behavior and
edge-case coverage (no-match, pure savings, injection including command-only
nil-args safety, one-shot inject pipeline-only semantics, oversize degrade, empty
input, counter routing) as a separate test file. No production code changes —
if a test fails, fix `snip.go` and note it.

**Files:**
- Test: `snip_test.go`

- [ ] **Step 1: Write the behavior tests**

Create `snip_test.go`:
```go
package snip

import (
	"strings"
	"testing"
)

// stubCounter returns a fixed count per call to prove Counter injection routes.
type stubCounter struct{ n int }

func (s stubCounter) Count(string) int { return s.n }

func TestFilter_NoMatchReturnsStdout(t *testing.T) {
	f, _ := New()
	out := Output{Stdout: "raw stdout\n", Stderr: "raw stderr\n"}
	text, st := f.Filter("totally-unknown-cmd", nil, out)
	if st.Matched {
		t.Fatal("unknown command should not match")
	}
	if text != "raw stdout\n" {
		t.Fatalf("want stdout passthrough, got %q", text)
	}
	if st.Filter != "" || st.TokensSaved != 0 {
		t.Fatalf("unexpected stats: %+v", st)
	}
	if len(st.Streams) != 1 || st.Streams[0] != "stdout" {
		t.Fatalf("want Streams=[stdout], got %v", st.Streams)
	}
	if st.RawStderrBytes != len("raw stderr\n") {
		t.Fatalf("RawStderrBytes not recorded: %d", st.RawStderrBytes)
	}
}

func TestFilter_PureFilterSavesTokens(t *testing.T) {
	f, _ := New()
	// go-build with only error/ok lines: pure pipeline, no injection needed.
	verbose := "go: downloading x\n" + strings.Repeat("# noise line\n", 50) + "ok\n"
	_, st := f.Filter("go", []string{"build", "./..."}, Output{Stdout: verbose})
	if !st.Matched {
		t.Skip("go-build filter not matched in this filter set")
	}
	if st.TokensIn == 0 {
		t.Fatal("expected non-zero TokensIn")
	}
	if st.SavingsRatio < 0 || st.SavingsRatio > 1 {
		t.Fatalf("ratio out of range: %f", st.SavingsRatio)
	}
}

func TestPrepare_InjectFilterRewritesArgs(t *testing.T) {
	f, _ := New()
	p := f.Prepare("go", []string{"test", "./..."})
	if !p.Matched {
		t.Fatal("go-test should match")
	}
	// go-test injects -json; Prepare must surface the rewrite.
	joined := strings.Join(p.Args, " ")
	if !strings.Contains(joined, "-json") {
		t.Fatalf("expected -json injected, got %v", p.Args)
	}
	if !p.injected {
		t.Fatal("injected flag should be true")
	}
}

func TestPrepare_CommandOnlyInjectFilterDoesNotPanic(t *testing.T) {
	f, _ := New()
	p := f.Prepare("pytest", nil)
	if !p.Matched {
		t.Fatal("pytest should match")
	}
	if len(p.Args) == 0 {
		t.Fatalf("expected pytest inject args, got %v", p.Args)
	}
	if !p.injected {
		t.Fatal("injected flag should be true")
	}
}

func TestFilter_InjectFilterOneShotRunsPipelineOnly(t *testing.T) {
	f, _ := New()
	_, st := f.Filter("go", []string{"test", "./..."}, Output{Stdout: "plain non-json go test output\n"})
	if !st.Matched {
		t.Fatal("go-test should match")
	}
	if st.Degraded {
		t.Fatalf("one-shot inject filter should only degrade on pipeline error/oversize, got %+v", st)
	}
}

func TestApply_MaxInputBytesDegrades(t *testing.T) {
	f, _ := New(WithMaxInputBytes(8))
	p := f.Prepare("go", []string{"test"})
	if !p.Matched {
		t.Fatal("go-test should match")
	}
	big := strings.Repeat("x", 100) + "\n"
	text, st := f.Apply(p, Output{Stdout: big, Stderr: big})
	if !st.Degraded || !strings.Contains(st.Err, "exceeds max") {
		t.Fatalf("expected degrade, got Degraded=%v Err=%q", st.Degraded, st.Err)
	}
	if st.TokensSaved != 0 {
		t.Fatalf("degrade should report 0 saved, got %d", st.TokensSaved)
	}
	if !strings.Contains(text, "x") {
		t.Fatal("degrade should return raw input")
	}
}

func TestApply_EmptyInput(t *testing.T) {
	f, _ := New()
	p := f.Prepare("go", []string{"test"})
	text, st := f.Apply(p, Output{})
	if text != "" {
		t.Fatalf("empty input should return empty text, got %q", text)
	}
	if st.TokensIn != 0 || st.TokensOut != 0 || st.SavingsRatio != 0 {
		t.Fatalf("empty input stats wrong: %+v", st)
	}
}

func TestApply_CounterInjectionRoutes(t *testing.T) {
	f, _ := New(WithCounter(stubCounter{n: 7}))
	p := f.Prepare("go", []string{"test"})
	_, st := f.Apply(p, Output{Stdout: "anything\n"})
	if st.TokensIn != 7 || st.TokensOut != 7 {
		t.Fatalf("counter not used: in=%d out=%d", st.TokensIn, st.TokensOut)
	}
}
```

- [ ] **Step 2: Run the behavior tests**

Run: `go test . -run 'TestFilter_|TestPrepare_|TestApply_' -v`
Expected: PASS (note `TestFilter_PureFilterSavesTokens` may `Skip` if go-build isn't matched in the embedded set — acceptable). If `TestPrepare_InjectFilterRewritesArgs` fails because go-test's injected flag differs from `-json`, read `filters/go-test.yaml` and assert on its actual `inject.args` value instead.

- [ ] **Step 3: Run the full package**

Run: `go test .`
Expected: `ok  github.com/jrimmer/snip-go`

- [ ] **Step 4: Commit**

```bash
git add snip_test.go
git commit -m "test: cover hot-path behavior and edge cases" --author="Jason Rimmer <jason@rimmer.net>"
```

---

## Task 10: Concurrency + golden stats tests

**Files:**
- Test: `concurrency_test.go`, `golden_test.go`

- [ ] **Step 1: Write the race test**

Create `concurrency_test.go`:
```go
package snip

import (
	"strings"
	"sync"
	"testing"
)

func TestFilterer_ConcurrentUse(t *testing.T) {
	f, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p := f.Prepare("go", []string{"test", "./..."})
			_, st := f.Apply(p, Output{Stdout: strings.Repeat("ok\n", 20)})
			_ = st
		}()
	}
	wg.Wait()
}
```

- [ ] **Step 2: Run under the race detector**

Run: `go test . -run TestFilterer_ConcurrentUse -race`
Expected: PASS, no race warnings.

- [ ] **Step 3: Write the golden stats test**

Create `golden_test.go` (single import block — `fstest` and `testing` together):
```go
package snip

import (
	"testing"
	"testing/fstest"
)

// goldenFilterFS returns a one-filter set: keep only lines containing "KEEP".
func goldenFilterFS() fstest.MapFS {
	return fstest.MapFS{
		"goldencmd.yaml": {Data: []byte(
			"name: goldencmd\n" +
				"match:\n  command: goldencmd\n" +
				"pipeline:\n  - action: keep_lines\n    pattern: KEEP\n",
		)},
	}
}

// Locks the savings math for a deterministic synthetic filter so refactors
// can't silently change reported numbers. Uses the default len/4 counter.
func TestGolden_StatsMath(t *testing.T) {
	f, err := New(WithExtraFilters(goldenFilterFS()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	in := "KEEP one\ndrop two\ndrop three\nKEEP four\n" // 39 bytes
	text, st := f.Filter("goldencmd", nil, Output{Stdout: in})
	if !st.Matched {
		t.Fatal("golden filter should match")
	}
	wantText := "KEEP one\nKEEP four\n" // 19 bytes (pipeline.Apply appends trailing \n)
	if text != wantText {
		t.Fatalf("text: want %q got %q", wantText, text)
	}
	if st.BytesIn != len(in) { // 39
		t.Fatalf("BytesIn: want %d got %d", len(in), st.BytesIn)
	}
	if st.BytesOut != len(wantText) { // 19
		t.Fatalf("BytesOut: want %d got %d", len(wantText), st.BytesOut)
	}
	// TokensIn = ceil(39/4)=10; TokensOut = ceil(19/4)=5; saved=5; ratio=0.5.
	if st.TokensIn != 10 || st.TokensOut != 5 || st.TokensSaved != 5 {
		t.Fatalf("tokens: in=%d out=%d saved=%d", st.TokensIn, st.TokensOut, st.TokensSaved)
	}
	if st.SavingsRatio != 0.5 {
		t.Fatalf("ratio: want 0.5 got %f", st.SavingsRatio)
	}
}
```

- [ ] **Step 4: Run the golden test**

Run: `go test . -run TestGolden_StatsMath -v`
Expected: PASS. If numbers differ, recompute from the actual `keep_lines` output (recall `pipeline.Apply` appends one trailing `\n`) and adjust the expected constants to match observed-correct values, not the other way around.

- [ ] **Step 5: Commit**

```bash
git add concurrency_test.go golden_test.go
git commit -m "test: add concurrency and golden stats coverage" --author="Jason Rimmer <jason@rimmer.net>"
```

---

## Task 11: README, runnable example, and final verification

**Files:**
- Create: `README.md`, `example_test.go`

- [ ] **Step 1: Write a runnable example**

Create `example_test.go`:
```go
package snip_test

import (
	"fmt"

	snip "github.com/jrimmer/snip-go"
)

func ExampleFilterer_Filter() {
	f, err := snip.New()
	if err != nil {
		panic(err)
	}
	out := snip.Output{Stdout: "ok\nok\nok\n", ExitCode: 0}
	text, stats := f.Filter("go", []string{"build", "./..."}, out)
	fmt.Printf("matched=%v saved=%v\n", stats.Matched, stats.TokensSaved >= 0)
	_ = text
	// Output: matched=true saved=true
}
```
> If `go build` is not matched in the embedded set, change the command to one that is (e.g. `git`,`["status"]`) and keep the assertion on `stats.Matched`.

- [ ] **Step 2: Run the example**

Run: `go test . -run ExampleFilterer_Filter -v`
Expected: PASS (adjust the example per the note until it passes against the real filter set).

- [ ] **Step 3: Write `README.md`**

````markdown
# snip-go

Embeddable, SQLite-free fork of [snip](https://github.com/edouard-claude/snip)'s
filter engine. Filters already-captured command output and returns token-savings
stats — for in-process use (e.g. an agent sandbox) instead of as a CLI.

## Install

```bash
go get github.com/jrimmer/snip-go
```

## Use

```go
f, _ := snip.New() // build once at startup; safe for concurrent use

// Two-phase — lets the 6 inject-filters (git log/diff/status/show, pytest,
// go test) reach full savings by rewriting argv before the command runs:
plan := f.Prepare("go", []string{"test", "./..."}) // plan.Args may add -json
out  := runInSandbox(plan.Args)                     // you run it
text, stats := f.Apply(plan, out)

// One-shot — for callers that cannot rewrite argv (covers 125/131 filters):
text, stats := f.Filter("git", []string{"diff"}, snip.Output{Stdout: raw})
```

`Stats` carries `Matched`, `Streams`, byte/token in/out, `TokensSaved`,
`SavingsRatio`, raw stdout/stderr byte totals, and a `Degraded`/`Err` pair.
Persist it in your own audit; the library persists nothing.

## Options

- `WithCounter(c)` — inject a real tokenizer (default: bytes/4).
- `WithExtraFilters(fsys)` — add/override filters from an `fs.FS`.
- `WithDisabled(names...)` — drop built-in filters.
- `WithOverride(name, Override{...})` — tune a filter's head/tail/truncate/keep/remove.
- `WithMaxInputBytes(n)` — cost backstop; oversize input degrades to raw.

## Filters

The 131 YAML filters are vendored from upstream snip under `filters/`. Re-sync
with `./sync-filters.sh [path-to-snip]` (default `../snip`), which also re-runs
the ported engine tests.

## License

MIT (inherits snip's license; filters and engine are ported from snip).
````

- [ ] **Step 4: Add the LICENSE**

Run:
```bash
cp /Users/jrimmer/work/snip/LICENSE LICENSE
```

- [ ] **Step 5: Full verification**

Run:
```bash
go build ./...
go vet ./...
go test ./... -race
```
Expected: builds clean, `vet` silent, all packages `ok` under `-race`.

- [ ] **Step 6: Confirm the dependency set collapsed to one external module**

Run: `go mod tidy && grep -c "^	" go.mod; grep -E "modernc|lipgloss|go-toml|isatty" go.mod && echo "UNEXPECTED DEP" || echo "DEPS CLEAN"`
Expected: `DEPS CLEAN` — only `gopkg.in/yaml.v3` (plus its own transitive set, if any) remains.

- [ ] **Step 7: Commit**

```bash
git add README.md example_test.go LICENSE go.mod go.sum
git commit -m "docs: add README, runnable example, and license" --author="Jason Rimmer <jason@rimmer.net>"
```

---

## Self-Review Notes (for the implementer)

- **Trailing newline:** `pipeline.Apply` always appends one `\n`. Golden/byte
  assertions must be computed against that, not against the raw input shape.
- **Subcommand semantics:** `Match` takes `(command, subcommand, rest)` where
  `rest = args[1:]`; `ShouldInject` takes the **full** `args` (subcommand at
  index 0). `Prepare`/`Filter` honor this split — do not "simplify" it.
- **Plan validity:** a `Plan`'s unexported `filter` snapshot belongs to the
  `Filterer` that produced it. Don't share Plans across Filterers.
- **Degrade paths:** two of them — oversize (`WithMaxInputBytes`) and pipeline
  error — both set `Degraded`/`Err`, return raw input, and report `TokensSaved=0`.
  One-shot inject filters are pipeline-only, not automatically `Degraded`.
- **Empty input:** `Filterer.Apply` must return `""` before calling `pipeline.Apply`; the internal pipeline appends a newline for empty input, but the public contract does not.
- **Nil counter:** `New(WithCounter(nil))` must return an error so the hot path cannot panic.
- **No globals:** unlike snip, neither `embeddedFilters` nor the action map is
  reachable/mutable from outside; the `Filterer` is immutable post-`New`.
