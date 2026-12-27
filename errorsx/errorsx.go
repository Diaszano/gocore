// Package errorsx records where an error started, keeping it usable with the standard errors package.
// Declare sentinel errors with errors.New, so their stack points to where they are returned and wrapped.
package errorsx

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
)

const maxDepth = 32

type stackError struct {
	error
	pcs []uintptr
}

func (e *stackError) Unwrap() error {
	return e.error
}

// New returns an error with the given message and the caller's stack.
func New(message string) error {
	return trace(errors.New(message))
}

// Errorf is like [fmt.Errorf], adding the caller's stack unless a wrapped error already has one.
func Errorf(format string, args ...any) error {
	return trace(fmt.Errorf(format, args...))
}

// Wrap adds the caller's stack to err, unless it already has one. Wrap(nil) returns nil.
func Wrap(err error) error {
	return trace(err)
}

// Stack returns the stack recorded in err's chain, one function and file:line per frame.
// It returns "" if there is none.
func Stack(err error) string {
	traced, ok := errors.AsType[*stackError](err)
	if !ok {
		return ""
	}

	var b strings.Builder
	frames := runtime.CallersFrames(traced.pcs)
	for {
		frame, more := frames.Next()
		fmt.Fprintf(&b, "%s\n\t%s:%d\n", frame.Function, frame.File, frame.Line)
		if !more {
			return b.String()
		}
	}
}

func trace(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*stackError](err); ok {
		return err
	}
	pcs := make([]uintptr, maxDepth)
	n := runtime.Callers(3, pcs)
	return &stackError{error: err, pcs: pcs[:n]}
}
