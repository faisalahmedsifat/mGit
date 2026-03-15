package errors

import (
	"fmt"
)

// UserError represents an error caused by invalid user input or repository state.
// These are printed cleanly without a stack trace.
type UserError struct {
	Message string
}

func (e *UserError) Error() string {
	return e.Message
}

// ConflictError represents a partial merge with conflicts.
// These cause the CLI to exit with code 3.
type ConflictError struct {
	Message string
}

func (e *ConflictError) Error() string {
	return e.Message
}

// InternalError represents an unexpected system failure.
// These are printed with context and the underlying cause.
type InternalError struct {
	Message string
	Cause   error
}

func (e *InternalError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}
