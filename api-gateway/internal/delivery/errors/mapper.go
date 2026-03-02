package errors

import (
	apperr "api-gateway/internal/application/errors"
	"net/http"
)

func ToHTTPCode(e error) int {
	var appErr *apperr.AppError
	var ok bool
	if appErr, ok = e.(*apperr.AppError); !ok {
		return http.StatusInternalServerError
	}
	switch appErr.Group {
	case apperr.Validation:
		return http.StatusBadRequest
	case apperr.RequestTimeout:
		return http.StatusGatewayTimeout
	case apperr.Internal, apperr.Unknown:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

type ErrorResponse struct {
	Error   string            `json:"error"`
	Details map[string]string `json:"details,omitempty"`
}

func ToErrorResponse(e error) *ErrorResponse {
	if appErr, ok := e.(*apperr.AppError); ok {
		if appErr.Metadata == nil {
			return &ErrorResponse{
				Error: appErr.Err.Error(),
			}
		}
		return &ErrorResponse{
			Error:   appErr.Err.Error(),
			Details: appErr.Metadata,
		}
	}

	return &ErrorResponse{
		Error: e.Error(),
	}
}
