package errtrace

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
)

// config is a configuration for Wrap function.
type config struct {
	// hideFullPaths hide full paths in the function call trace.
	hideFullPaths bool
	// hidePackageNames hide package names in the function call trace.
	hidePackageNames bool
	// delimiter delimiter for the function call trace.
	delimiter string
}

// Option is a functional option for Wrap function.
type Option func(*config)

// WithHideFullPaths hide full paths in the function call trace.
func WithHideFullPaths() Option {
	return func(c *config) {
		c.hideFullPaths = true
	}
}

// WithHidePackageNames hide package names in the function call trace.
func WithHidePackageNames() Option {
	return func(c *config) {
		c.hidePackageNames = true
	}
}

// WithDelimiter override the default delimiter in the function call trace.
func WithDelimiter(delimiter string) Option {
	return func(c *config) {
		c.delimiter = delimiter
	}
}

// Wrap wraps an error with the function call trace.
// Returns nil if the given error is nil.
func Wrap(err error, opts ...Option) error {
	if err == nil {
		return nil
	}

	cfg := &config{
		delimiter: ": ",
	}
	for _, opt := range opts {
		opt(cfg)
	}

	// Get the function call stack.
	// Skip the first two frames, which are runtime.Callers and errtrace.Wrap itself.
	programCounters := make([]uintptr, 15)
	functionsCalled := runtime.Callers(2, programCounters)

	// Get the function names from the program counters.
	frames := runtime.CallersFrames(programCounters[:functionsCalled])
	functionNames := make([]string, 0, functionsCalled)

	for frame, more := frames.Next(); more; frame, more = frames.Next() {
		functionName := frame.Function

		if cfg.hideFullPaths {
			parts := strings.Split(functionName, "/")
			functionName = parts[len(parts)-1]
		}
		if cfg.hidePackageNames {
			parts := strings.Split(functionName, ".")
			functionName = parts[len(parts)-1]
		}

		functionNames = append(functionNames, functionName)
	}

	slices.Reverse(functionNames)

	result := strings.Join(functionNames, cfg.delimiter)

	return fmt.Errorf("%s: %w", result, err)
}
