package internal

// Exception represents a structured exception with code and message.
// Types implementing this interface get richer error attributes in spans.
type Exception interface {
	Code() int
	Message() string
	Error() string
}
