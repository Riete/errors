package errors

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"strings"
)

func isNilError(value error) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.UnsafePointer, reflect.Interface, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

type Error interface {
	Error() string
	Stack() string
	Trace(string) Error
	Tracef(string, ...any) Error
	TraceErr(error) Error
}

type err struct {
	msg    string
	stacks []string
}

func (e *err) Error() string {
	return e.msg
}

func (e *err) Stack() string {
	var stacks []string
	var prefix strings.Builder
	for _, msg := range e.stacks {
		prefix.WriteString(" ")
		stacks = append(stacks, fmt.Sprintf("%s|- %s", prefix.String(), msg))
	}
	return fmt.Sprintf("[ERROR]: %s\nTraceback:\n%s", e.msg, strings.Join(stacks, "\n"))
}

func (e *err) tryConvertMsgToStacks() {
	for msg := range strings.SplitSeq(e.msg, "|- ") {
		if strings.HasPrefix(msg, "[ERROR]: ") {
			e.msg = strings.TrimPrefix(strings.Split(msg, "\n")[0], "[ERROR]: ")
			continue
		}
		e.stacks = append(e.stacks, strings.Trim(msg, "\n "))
	}
}

func (e *err) trace(msg string) Error {
	e.msg = msg
	if strings.Contains(e.msg, "Traceback:\n") {
		e.tryConvertMsgToStacks()
	} else {
		e.stacks = append(e.stacks, fmt.Sprintf("%s %s", e.caller(3), msg))
	}
	return e
}

func (e *err) Trace(msg string) Error {
	return e.trace(msg)
}

func (e *err) Tracef(format string, v ...any) Error {
	return e.trace(fmt.Sprintf(format, v...))
}

func (e *err) TraceErr(err error) Error {
	if isNilError(err) {
		return e
	}
	var se Error
	if errors.As(err, &se) && !isNilError(se) {
		return e.trace(se.Stack())
	}
	return e.trace(err.Error())
}

func (e *err) caller(skip int) string {
	_, file, line, _ := runtime.Caller(skip)
	return fmt.Sprintf("%s:%d", file, line)
}

func New(msg string) Error {
	e := new(err)
	return e.trace(msg)
}

func Newf(format string, a ...any) Error {
	return New(fmt.Sprintf(format, a...))
}

func NewFromErr(errs ...error) Error {
	if len(errs) == 0 {
		return nil
	}
	var e *err
	for _, i := range errs {
		if isNilError(i) {
			continue
		}
		if e == nil {
			e = new(err)
		}
		var se Error
		if errors.As(i, &se) && !isNilError(se) {
			_ = e.trace(se.Stack())
		} else {
			_ = e.trace(i.Error())
		}
	}
	if e == nil {
		return nil
	}
	return e
}
