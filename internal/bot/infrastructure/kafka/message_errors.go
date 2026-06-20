package kafka

import "errors"

type messageProcessingError struct {
	err       error
	retryable bool
}

func (e *messageProcessingError) Error() string {
	if e == nil || e.err == nil {
		return ""
	}
	return e.err.Error()
}

func (e *messageProcessingError) Unwrap() error { return e.err }

func RetryableError(err error) error {
	if err == nil {
		return nil
	}
	return &messageProcessingError{err: err, retryable: true}
}

func NonRetryableError(err error) error {
	if err == nil {
		return nil
	}
	return &messageProcessingError{err: err, retryable: false}
}

func IsRetryableError(err error) bool {
	if err == nil {
		return true
	}
	var mpe *messageProcessingError
	if errors.As(err, &mpe) {
		return mpe.retryable
	}
	return true
}
