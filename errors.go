package agenticgo

import "fmt"

type ErrorCode string

const (
	ErrInvalidArgument ErrorCode = "invalid_argument"
	ErrInvalidConfig   ErrorCode = "invalid_config"
	ErrUnsupported     ErrorCode = "unsupported"
	ErrModelFailure    ErrorCode = "model_failure"
	ErrToolFailure     ErrorCode = "tool_failure"
	ErrMemoryFailure   ErrorCode = "memory_failure"
	ErrWorkflowFailure ErrorCode = "workflow_failure"
	ErrInternal        ErrorCode = "internal"
)

type Error struct {
	Op      string
	Code    ErrorCode
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%s): %v", e.Op, e.Message, e.Code, e.Err)
	}
	return fmt.Sprintf("%s: %s (%s)", e.Op, e.Message, e.Code)
}

func (e *Error) Unwrap() error { return e.Err }

func NewError(op string, code ErrorCode, message string) *Error {
	return &Error{Op: op, Code: code, Message: message}
}

func WrapError(op string, code ErrorCode, err error, message string) *Error {
	return &Error{Op: op, Code: code, Message: message, Err: err}
}
