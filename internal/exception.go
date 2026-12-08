// Package internal holds types shared by the obs packages.
package internal

// Exception represents a structured exception with code and message.
// Errors implementing it get error.code and error.message attributes from
// TraceError instead of the generic ones.
type Exception interface {
	Code() int
	Message() string
	Error() string
}
