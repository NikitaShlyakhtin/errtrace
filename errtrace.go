package errtrace

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
)

// Wrap wraps an error with the function call trace.
// Returns nil if the given error is nil.
func Wrap(err error) error {
	// If the error is nil, we don't need to do anything.
	if err == nil {
		return nil
	}

	// Get the function call stack.
	// Skip the first two frames, which are runtime.Callers and errtrace.Wrap itself.
	programCounters := make([]uintptr, 15)
	functionsCalled := runtime.Callers(2, programCounters)

	// Get the function names from the program counters.
	frames := runtime.CallersFrames(programCounters[:functionsCalled])
	functionNames := make([]string, 0, functionsCalled)

	for frame, more := frames.Next(); more; frame, more = frames.Next() {
		functionNames = append(functionNames, frame.Function)
	}

	// The call stack is in reverse order, so we need to reverse it back.
	slices.Reverse(functionNames)

	// Build the error string with the function call trace.
	result := strings.Join(functionNames, ": ")

	// Return the wrapped error.
	return fmt.Errorf("%s: %w", result, err)
}
