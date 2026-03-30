package errors

import "fmt"

type OperationalError interface {
	error
	GetMsg() string
	GetOp() string
}

type OpError struct {
	msg string
	op  string
}

func (e *OpError) Error() string {
	return fmt.Sprintf("%s: %s", e.op, e.msg)
}

func (e *OpError) GetMsg() string { return e.msg }
func (e *OpError) GetOp() string  { return e.op }

// Is позволяет errors.Is сравнивать OpError по значению (op + msg),
// а не по адресу указателя. Это необходимо, когда ошибка
// пересекает границу сервисов (например, через HTTP-клиент).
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

type OperationalHttpError interface {
	error
	GetMsg() string
	GetOp() string
	GetCode() int
}

type OpHttpError struct {
	msg  string
	op   string
	code int
}

func (e *OpHttpError) Error() string {
	return fmt.Sprintf("%s: %s with code %d", e.op, e.msg, e.code)
}

func (e *OpHttpError) GetMsg() string { return e.msg }
func (e *OpHttpError) GetOp() string  { return e.op }
func (e *OpHttpError) GetCode() int   { return e.code }

func NewHttpError(op, msg string, code int) *OpHttpError {
	return &OpHttpError{msg: msg, op: op, code: code}
}
