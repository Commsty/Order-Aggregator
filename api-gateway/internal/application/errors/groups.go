package errors

type ErrorGroup int

const (
	Unknown ErrorGroup = iota
	Validation
	RequestTimeout
	Internal
)
