package httpx

import (
	"fmt"
	"runtime"
)

// GetStackTrace возвращает текущий стек вызовов в виде строк формата "func (file:line)".
func GetStackTrace() []string {
	const (
		depth      = 32
		skipFrames = 3
	)
	var pcs [depth]uintptr
	n := runtime.Callers(skipFrames, pcs[:])

	frames := runtime.CallersFrames(pcs[:n])
	stacktrace := make([]string, 0, n)

	for {
		frame, more := frames.Next()
		stacktrace = append(stacktrace, fmt.Sprintf("%s (%s:%d)", frame.Function, frame.File, frame.Line))
		if !more {
			break
		}
	}

	return stacktrace
}
