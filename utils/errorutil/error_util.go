package errorutil

import (
	"fmt"

	"github.com/pkg/errors"
)

type CustomError struct {
	Code  int
	Msg   string
	Args  []interface{}
	Stack error
}

type ErrorInfo struct {
	Code int
	Msg  string
	Args []interface{}
}

func (e CustomError) Error() string {
	return fmt.Sprint(e.Msg)
}

func NewError(code int, Msg string, args ...interface{}) error {
	err := errors.New(Msg)
	ceErr := CustomError{
		Code: code,
		Msg:  err.Error(),
		Args: args,
	}
	ceErr.WithStack(err)
	return ceErr
}

func NewErrorWrap(err error, code int, Msg string, args ...interface{}) error {
	wrapErr := errors.Wrap(err, Msg)
	msg := ""
	if wrapErr != nil {
		msg = wrapErr.Error()
	}
	ceErr := CustomError{
		Code: code,
		Msg:  msg,
		Args: args,
	}
	ceErr.WithStack(wrapErr)
	return ceErr
}

func (e CustomError) WithStack(err error) CustomError {
	e.Stack = errors.WithStack(err)
	return e
}

func GetFullErrorInfo(err error) string {
	ceError, ok := err.(CustomError)
	if !ok {
		return fmt.Sprintf("%+v", errors.WithStack(err))
	}
	return fmt.Sprintf("Code: %d, Msg: %s, Args: %+v, Stack: %+v", ceError.Code, ceError.Msg, ceError.Args, ceError.Stack)
}

func GetErrorInfo(err error) ErrorInfo {
	errorInfo := ErrorInfo{}
	ceError, ok := err.(CustomError)
	if !ok {
		errorInfo.Msg = err.Error()
		return errorInfo
	}
	errorInfo.Code = ceError.Code
	errorInfo.Msg = ceError.Msg
	errorInfo.Args = ceError.Args
	return errorInfo
}
