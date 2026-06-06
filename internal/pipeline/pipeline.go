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
