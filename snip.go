// Package snip filters already-captured command output through declarative
// pipelines and returns token-savings stats. It executes nothing, persists
// nothing, prints nothing, and never panics. A Filterer is immutable after New
// and safe for concurrent use.
package snip

import (
	"fmt"
	"io/fs"
	"sort"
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
		if xfs == nil {
			return nil, fmt.Errorf("WithExtraFilters: nil fs.FS")
		}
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

// Injected reports whether Prepare rewrote Args for a matched inject filter.
func (p Plan) Injected() bool { return p.injected }

// Rewritten reports whether Prepare changed the command args.
func (p Plan) Rewritten() bool { return p.injected }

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
	// Upstream ShouldInject assumes args[0] is a subcommand. For command-only
	// filters (pytest), inject before the full arg list instead of after args[0].
	if flt.Match.Subcommand == "" {
		return injectCommandOnly(flt, args)
	}
	if rewritten, ok := r.ShouldInject(flt, args); ok {
		return rewritten, true
	}
	return append([]string(nil), args...), false
}

func injectCommandOnly(flt *filter.Filter, args []string) ([]string, bool) {
	for _, skip := range flt.Inject.SkipIfPresent {
		for _, arg := range args {
			if len(arg) >= len(skip) && arg[:len(skip)] == skip {
				return append([]string(nil), args...), false
			}
		}
	}

	dashDashIdx := -1
	for i, a := range args {
		if a == "--" {
			dashDashIdx = i
			break
		}
	}
	before, after := args, []string(nil)
	if dashDashIdx >= 0 {
		before = args[:dashDashIdx]
		after = args[dashDashIdx:]
	}

	result := make([]string, 0, len(args)+len(flt.Inject.Args)+len(flt.Inject.Defaults)*2)
	result = append(result, flt.Inject.Args...)
	defaultKeys := make([]string, 0, len(flt.Inject.Defaults))
	for flag := range flt.Inject.Defaults {
		found := false
		for _, arg := range before {
			if len(arg) >= len(flag) && arg[:len(flag)] == flag {
				found = true
				break
			}
		}
		if !found {
			defaultKeys = append(defaultKeys, flag)
		}
	}
	sort.Strings(defaultKeys)
	for _, flag := range defaultKeys {
		result = append(result, flag, flt.Inject.Defaults[flag])
	}
	result = append(result, before...)
	result = append(result, after...)
	return result, true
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
		st.BytesOut = 0
		st.TokensOut = 0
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
