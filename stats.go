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
