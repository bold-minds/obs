package internal

// Exception represents a structured exception with code and message
// This is a simple interface to replace the bold-minds/ex dependency
type Exception interface {
	Code() int
	Message() string
	Error() string
}

// SimpleException is a basic implementation of Exception
type SimpleException struct {
	code    int
	message string
}

// NewException creates a new simple exception
func NewException(code int, message string) Exception {
	return &SimpleException{
		code:    code,
		message: message,
	}
}

// Code returns the exception code
func (e *SimpleException) Code() int {
	return e.code
}

// Message returns the exception message
func (e *SimpleException) Message() string {
	return e.message
}

// Error returns the error string
func (e *SimpleException) Error() string {
	return e.message
}
