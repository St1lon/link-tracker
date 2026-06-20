package errs

import "fmt"

type OperationalError interface {
	error
	GetMsg() string
	GetOp() string
}

type OpError struct {
	msg   string
	op    string
	cause error
}

func (e *OpError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.op, e.msg, e.cause)
	}
	return fmt.Sprintf("%s: %s", e.op, e.msg)
}

func (e *OpError) GetMsg() string { return e.msg }
func (e *OpError) GetOp() string  { return e.op }

func (e *OpError) Unwrap() error { return e.cause }

func (e *OpError) Is(target error) bool {
	t, ok := target.(*OpError)
	if !ok {
		return false
	}
	return e.op == t.op && e.msg == t.msg
}

func New(op, msg string) *OpError {
	return &OpError{msg: msg, op: op}
}

func WrapErr(sentinel *OpError, err error) error {
	if err == nil {
		return nil
	}
	return &OpError{op: sentinel.op, msg: sentinel.msg, cause: err}
}

// OperationalHTTPError represents an HTTP operational error.
type OperationalHTTPError interface {
	error
	GetMsg() string
	GetOp() string
	GetCode() int
}

// OpHTTPError is a concrete HTTP error type.
type OpHTTPError struct {
	msg  string
	op   string
	code int
}

// NewHTTPError creates a new OpHTTPError.
func NewHTTPError(op, msg string, code int) *OpHTTPError {
	return &OpHTTPError{msg: msg, op: op, code: code}
}

func (e *OpHTTPError) Error() string {
	return fmt.Sprintf("%s: %s with code %d", e.op, e.msg, e.code)
}

func (e *OpHTTPError) GetMsg() string { return e.msg }
func (e *OpHTTPError) GetOp() string  { return e.op }
func (e *OpHTTPError) GetCode() int   { return e.code }
