package pipeline

import (
	"context"
	"sync"
)

// ToolFn is a function that calls a single MCP tool and returns its text output.
type ToolFn func(ctx context.Context) (string, error)

// FanOut runs all fns concurrently and returns results in the same order.
// If any fn errors, its slot contains an empty string and the error is collected.
func FanOut(ctx context.Context, fns []ToolFn) ([]string, []error) {
	results := make([]string, len(fns))
	errs := make([]error, len(fns))
	var wg sync.WaitGroup
	for i, fn := range fns {
		wg.Add(1)
		go func(idx int, f ToolFn) {
			defer wg.Done()
			results[idx], errs[idx] = f(ctx)
		}(i, fn)
	}
	wg.Wait()
	return results, errs
}
