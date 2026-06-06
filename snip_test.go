package snip

import (
	"strings"
	"testing"
	"testing/fstest"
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
	if !p.injected || !p.Injected() {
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

func TestPrepare_CommandOnlyInjectFilterPreservesFlagValues(t *testing.T) {
	f, _ := New()
	p := f.Prepare("pytest", []string{"-k", "foo", "tests/"})
	if !p.Matched {
		t.Fatal("pytest should match")
	}
	want := []string{"--tb=line", "-q", "-k", "foo", "tests/"}
	if strings.Join(p.Args, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("pytest args: want %v got %v", want, p.Args)
	}
}

func TestPrepare_CommandOnlyInjectFilterRespectsDashDash(t *testing.T) {
	f, _ := New()
	p := f.Prepare("pytest", []string{"tests/", "--", "-k", "literal"})
	want := []string{"--tb=line", "-q", "tests/", "--", "-k", "literal"}
	if strings.Join(p.Args, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("pytest args: want %v got %v", want, p.Args)
	}
}

func TestPrepare_CommandOnlyInjectFilterSkipIfPresent(t *testing.T) {
	f, _ := New()
	p := f.Prepare("pytest", []string{"-q", "tests/"})
	want := []string{"-q", "tests/"}
	if p.injected {
		t.Fatal("injected flag should be false when skip flag is present")
	}
	if strings.Join(p.Args, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("pytest args: want %v got %v", want, p.Args)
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

func TestFilter_StderrOnlyStream(t *testing.T) {
	extra := fstest.MapFS{
		"errcmd.yaml": {Data: []byte(
			"name: errcmd\nmatch:\n  command: errcmd\nstreams:\n  - stderr\npipeline:\n  - action: head\n    n: 5\n",
		)},
	}
	f, err := New(WithExtraFilters(extra))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	out := Output{Stdout: "stdout content\n", Stderr: "errline1\nerrline2\n"}
	text, st := f.Filter("errcmd", nil, out)
	if len(st.Streams) != 1 || st.Streams[0] != "stderr" {
		t.Fatalf("expected Streams=[stderr], got %v", st.Streams)
	}
	if !strings.Contains(text, "errline1") {
		t.Fatalf("expected stderr content in output, got %q", text)
	}
	if strings.Contains(text, "stdout content") {
		t.Fatalf("stdout should not appear for stderr-only filter, got %q", text)
	}
}

func TestFilter_BothStreams(t *testing.T) {
	extra := fstest.MapFS{
		"bothcmd.yaml": {Data: []byte(
			"name: bothcmd\nmatch:\n  command: bothcmd\nstreams:\n  - stdout\n  - stderr\npipeline:\n  - action: head\n    n: 10\n",
		)},
	}
	f, err := New(WithExtraFilters(extra))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	out := Output{Stdout: "stdline\n", Stderr: "errline\n"}
	text, st := f.Filter("bothcmd", nil, out)
	if len(st.Streams) != 2 {
		t.Fatalf("expected 2 streams, got %v", st.Streams)
	}
	if !strings.Contains(text, "stdline") || !strings.Contains(text, "errline") {
		t.Fatalf("expected both streams in output, got %q", text)
	}
}

func TestFilter_BothStreamsNoTrailingNewline(t *testing.T) {
	// If stdout has no trailing newline, assemble must insert one before
	// appending stderr so the last stdout line and first stderr line don't merge.
	extra := fstest.MapFS{
		"bothcmd2.yaml": {Data: []byte(
			"name: bothcmd2\nmatch:\n  command: bothcmd2\nstreams:\n  - stdout\n  - stderr\npipeline:\n  - action: keep_lines\n    pattern: \".\"\n",
		)},
	}
	f, err := New(WithExtraFilters(extra))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	out := Output{Stdout: "stdout line", Stderr: "stderr line\n"}
	text, _ := f.Filter("bothcmd2", nil, out)
	got := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(got) != 2 {
		t.Fatalf("expected 2 distinct lines, got %d: %q", len(got), text)
	}
}

func TestPrepare_CommandOnlyInjectFilterWithDefaults(t *testing.T) {
	extra := fstest.MapFS{
		"mytool.yaml": {Data: []byte(
			"name: mytool\nmatch:\n  command: mytool\ninject:\n  args:\n    - \"--verbose\"\n  defaults:\n    \"--format\": plain\n    \"--timeout\": \"30\"\n",
		)},
	}
	f, err := New(WithExtraFilters(extra))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// No user args: both inject.args and defaults should be injected.
	p := f.Prepare("mytool", nil)
	if !p.Matched || !p.injected {
		t.Fatalf("expected match+injection, got Matched=%v injected=%v", p.Matched, p.injected)
	}
	joined := strings.Join(p.Args, " ")
	if !strings.Contains(joined, "--verbose") {
		t.Errorf("missing --verbose in args: %v", p.Args)
	}
	if !strings.Contains(joined, "--format") || !strings.Contains(joined, "plain") {
		t.Errorf("missing --format default: %v", p.Args)
	}
	if !strings.Contains(joined, "--timeout") || !strings.Contains(joined, "30") {
		t.Errorf("missing --timeout default: %v", p.Args)
	}

	// User-supplied --format= should suppress the default.
	p2 := f.Prepare("mytool", []string{"--format=json"})
	joined2 := strings.Join(p2.Args, " ")
	if !strings.Contains(joined2, "--format=json") {
		t.Errorf("user's --format=json should survive: %v", p2.Args)
	}
	if strings.Count(joined2, "--format") > 1 {
		t.Errorf("default --format should not duplicate user-supplied flag: %v", p2.Args)
	}
}
