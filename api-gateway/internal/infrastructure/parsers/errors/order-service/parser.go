package parsers

import (
	apperr "api-gateway/internal/application/errors"
	errpb "api-gateway/pb/errors"
	"errors"

	"google.golang.org/grpc/status"
)

type ErrorParser struct {
	registry map[errpb.ErrorGroup]apperr.ErrorGroup
}

func newErrorParser() *ErrorParser {
	return &ErrorParser{
		registry: make(map[errpb.ErrorGroup]apperr.ErrorGroup),
	}
}

func NewOrderErrorParser() *ErrorParser {
	parser := newErrorParser()
	registerErrorMappings(parser)
	return parser
}

func (e *ErrorParser) InsertErrorPair(protoGroup errpb.ErrorGroup, group apperr.ErrorGroup) {
	e.registry[protoGroup] = group
}

func registerErrorMappings(parser *ErrorParser) {
	parser.InsertErrorPair(errpb.ErrorGroup_UNKNOWN, apperr.Unknown)
	parser.InsertErrorPair(errpb.ErrorGroup_VALIDATION, apperr.Validation)
	parser.InsertErrorPair(errpb.ErrorGroup_REQUEST_TIMEOUT, apperr.RequestTimeout)
	parser.InsertErrorPair(errpb.ErrorGroup_INTERNAL, apperr.Internal)
}

func (r *ErrorParser) ToDomainError(e error) *apperr.AppError {
	status, ok := status.FromError(e)
	if !ok {
		return &apperr.AppError{
			Group:    apperr.Unknown,
			Err:      apperr.ErrUnknown,
			Metadata: map[string]string{"error": e.Error()},
		}
	}

	for _, detail := range status.Details() {
		if errInfo, ok := detail.(*errpb.ServiceError); ok {
			domainGroup, ok := r.registry[errInfo.Group]
			if !ok {
				return &apperr.AppError{
					Group:    apperr.Internal,
					Err:      apperr.ErrInternal,
					Metadata: errInfo.GetMeta(),
				}
			}

			return &apperr.AppError{
				Group:    domainGroup,
				Err:      errors.New(errInfo.Message),
				Metadata: errInfo.GetMeta(),
			}
		}
	}

	return &apperr.AppError{
		Group:    apperr.Internal,
		Err:      status.Err(),
		Metadata: map[string]string{"error": status.Message()},
	}
}
