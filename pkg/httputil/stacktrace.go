package httputil

import (
	"fmt"
	"runtime"
)

// GetStackTrace возвращает текущий стек вызовов в виде строк формата "func (file:line)".
func GetStackTrace() []string {
	const depth = 32
	var pcs [depth]uintptr
	n := runtime.Callers(3, pcs[:]) // Пропускаем 3 фрейма: Callers, GetStackTrace, вызывающий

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
