package apperror

import (
	"fmt"
)

type ErrorCode uint

type Error struct {
	orig error
	code ErrorCode
	msg  string
}

func (e *Error) Error() string {
	if e.orig != nil {
		return fmt.Sprintf("%s: %v", e.msg, e.orig)
	}

	return fmt.Sprintf("%s", e.msg)
}

func (e *Error) Unwrap() error {
	return e.orig
}

func (e *Error) Code() ErrorCode {
	return e.code
}

func WrapErrorf(orig error, code ErrorCode, format string, a ...any) error {
	return &Error{
		code: code,
		orig: orig,

		msg: fmt.Sprintf(format, a...),
	}
}

func NewErrorf(code ErrorCode, format string, a ...any) error {
	return WrapErrorf(nil, code, format, a...)
}
