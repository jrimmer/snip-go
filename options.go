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
