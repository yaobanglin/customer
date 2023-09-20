package utils

type CustomError struct {
	msg  string
	code int
}

func NewCustomError(code int, msg string) *CustomError {
	return &CustomError{
		msg:  msg,
		code: code,
	}
}

func (e *CustomError) Error() string {
	return e.msg
}

func (e *CustomError) Code() int {
	return e.code
}
