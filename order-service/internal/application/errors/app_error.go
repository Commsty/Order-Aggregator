package errors

import (
	"errors"
	"fmt"
	"strings"
)

type AppError struct {
	Op            string
	InternalError error
	Group         ErrorGroup
	ClientError   error
	Metadata      map[string]string
}

func (e *AppError) Error() string {
	if e.Metadata != nil {
		var b strings.Builder
		fmt.Fprintf(&b, "%s\ndetails:\n", e.InternalError.Error())
		for k, v := range e.Metadata {
			fmt.Fprintf(&b, "\t%s: %s\n", k, v)
		}
		return b.String()
	}
	return e.InternalError.Error()
}

func (e *AppError) Unwrap() error {
	return e.InternalError
}

func (e *AppError) Is(target error) bool {

	if target == e {
		return true
	}

	if targetApp, ok := target.(*AppError); ok {
		return errors.Is(e.InternalError, targetApp.InternalError)
	}

	return errors.Is(e.InternalError, target)
}
