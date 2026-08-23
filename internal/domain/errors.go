package domain

import "fmt"

type ErrorKind string

const (
	KindValidation ErrorKind = "validation"
	KindNotFound   ErrorKind = "not_found"
	KindConflict   ErrorKind = "conflict"
	KindState      ErrorKind = "state"
)

type DomainError struct {
	Kind    ErrorKind
	Message string
}

func (e *DomainError) Error() string { return e.Message }
func NewError(kind ErrorKind, message string) error {
	return &DomainError{Kind: kind, Message: message}
}
func Validation(message string) error   { return NewError(KindValidation, message) }
func NotFound(message string) error     { return NewError(KindNotFound, message) }
func Conflict(message string) error     { return NewError(KindConflict, message) }
func InvalidState(message string) error { return NewError(KindState, message) }
func Wrap(kind ErrorKind, message string, cause error) error {
	return &DomainError{Kind: kind, Message: fmt.Sprintf("%s: %v", message, cause)}
}

type WrappedError struct {
	kind    ErrorKind
	message string
	cause   error
}

func (e *WrappedError) Error() string   { return fmt.Sprintf("%s: %v", e.message, e.cause) }
func (e *WrappedError) Unwrap() error   { return e.cause }
func (e *WrappedError) Kind() ErrorKind { return e.kind }
