package errors

import (
	apperr "order-service/internal/application/errors"
	errpb "order-service/pb/errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toErrorCode(group apperr.ErrorGroup) codes.Code {
	switch group {
	case apperr.Validation:
		return codes.InvalidArgument
	case apperr.RequestTimeout:
		return codes.DeadlineExceeded
	case apperr.NotFound:
		return codes.NotFound
	case apperr.Internal:
		return codes.Internal
	default:
		return codes.Unknown
	}
}

func toProtoGroup(group apperr.ErrorGroup) errpb.ErrorGroup {
	switch group {
	case apperr.Validation:
		return errpb.ErrorGroup_VALIDATION
	case apperr.RequestTimeout:
		return errpb.ErrorGroup_REQUEST_TIMEOUT
	case apperr.Internal, apperr.NotFound:
		return errpb.ErrorGroup_INTERNAL
	default:
		return errpb.ErrorGroup_UNKNOWN
	}
}

func ToGRPCError(e error) error {
	appErr, ok := e.(*apperr.AppError)
	if !ok {
		message := e.Error()

		st, err := status.New(codes.Internal, message).WithDetails(
			&errpb.ServiceError{
				Group:   errpb.ErrorGroup_UNKNOWN,
				Message: message,
			})
		if err != nil {
			return status.Error(codes.Internal, message)
		}

		return st.Err()
	}

	code := toErrorCode(appErr.Group)
	protoGroup := toProtoGroup(appErr.Group)
	msg := appErr.ClientError.Error()
	meta := appErr.Metadata

	st, err := status.New(code, msg).WithDetails(
		&errpb.ServiceError{
			Group:   protoGroup,
			Message: msg,
			Meta:    meta,
		})
	if err != nil {
		return status.Error(code, msg)
	}

	return st.Err()
}

type logError struct {
	Op            string            `json:"op"`
	InternalError string            `json:"internal_error"`
	Group         apperr.ErrorGroup `json:"group"`
	ClientError   string            `json:"client_error"`
	Metadata      map[string]string `json:"details"`
}

func ToLogError(e error) *logError {
	const op = "errors.ToLogError"

	appErr, ok := e.(*apperr.AppError)
	if !ok {
		return &logError{
			Op:            op,
			InternalError: apperr.ErrUnknown.Error(),
			Group:         apperr.Unknown,
			ClientError:   apperr.ErrUnknown.Error(),
			Metadata: map[string]string{
				"message": e.Error(),
			},
		}
	}

	return &logError{
		Op:            appErr.Op,
		InternalError: appErr.InternalError.Error(),
		Group:         appErr.Group,
		ClientError:   appErr.ClientError.Error(),
		Metadata:      appErr.Metadata,
	}
}
