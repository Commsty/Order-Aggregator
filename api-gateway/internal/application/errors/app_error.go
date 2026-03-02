package errors

import (
	"fmt"
	"strings"
)

type AppError struct {
	Group    ErrorGroup
	Err      error
	Metadata map[string]string
}

func (e *AppError) Error() string {
	if e.Metadata != nil {
		var responseText strings.Builder
		fmt.Fprintf(&responseText, "%s\ndetails:\n", e.Err.Error())

		for key, val := range e.Metadata {
			fmt.Fprintf(&responseText, "\t%s: %s\n", key, val)
		}

		return responseText.String()
	}

	return e.Err.Error()
}
