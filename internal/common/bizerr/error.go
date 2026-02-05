//nolint:revive
package bizerr

import (
	resultcode "eggtart-backend/internal/common/code"
	"errors"
	"fmt"
)

type Error interface {
	error
	Code() resultcode.ResultCode
	Msg() string
	Is(error) bool
	Unwrap() error
	Wrap(msg string) Error
}

type bizErr struct {
	err  error
	code resultcode.ResultCode
	msg  string
}

func (e *bizErr) Unwrap() error {
	return e.err
}

func (e *bizErr) Is(target error) bool {
	var err Error

	ok := errors.As(target, &err)

	if !ok {
		return errors.Is(e.err, target)
	}

	return errors.Is(e.err, err.Unwrap())
}

func (e *bizErr) Wrap(msg string) Error {
	return &bizErr{
		err:  fmt.Errorf("%s %w", msg, e.err),
		code: e.code,
		msg:  e.msg,
	}
}

func (e *bizErr) Msg() string {
	if e.msg != "" {
		return e.msg
	}

	if e.err != nil {
		return e.err.Error()
	}

	return e.code.String()
}

func (e *bizErr) Code() resultcode.ResultCode {
	return e.code
}

func (e *bizErr) Error() string {
	if e.err != nil {
		return fmt.Sprintf("code: %s, msg: %s, err:\n%s", e.code, e.msg, e.err)
	}

	return fmt.Sprintf("code: %s, msg: %s", e.code, e.msg)
}

func New(code resultcode.ResultCode, err error, msg string) Error {
	return &bizErr{code: code, err: err, msg: msg}
}

func NewWithCode(code resultcode.ResultCode) Error {
	return &bizErr{code: code}
}

func NewWithErr(code resultcode.ResultCode, err error) Error {
	return &bizErr{
		err:  err,
		code: code,
	}
}

func NewWithMsg(code resultcode.ResultCode, msg string) Error {
	return &bizErr{
		msg:  msg,
		code: code,
	}
}

func NewInternalError(err error) Error {
	return &bizErr{
		err:  err,
		code: resultcode.InternalError,
	}
}

func NewInterErrorMsg(msg string) Error {
	return &bizErr{
		msg:  msg,
		code: resultcode.InternalError,
	}
}

func NewInterErrorMsgf(format string, args ...any) Error {
	return &bizErr{
		msg:  fmt.Sprintf(format, args...),
		code: resultcode.InternalError,
	}
}

func GetCode(err error) resultcode.ResultCode {
	if bizE, ok := err.(*bizErr); ok { //nolint:errorlint
		return bizE.code
	}

	return resultcode.InternalError
}
