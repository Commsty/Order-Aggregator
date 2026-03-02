package error

import (
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ErrorGroup string

const (
	InternalGroup ErrorGroup = "internal"
)

type AppErr struct {
	Group ErrorGroup
	Err   error
}

func (a *AppErr) Error() string {
	return a.Err.Error()
}

func (e *AppErr) ToGRPC() error {
	if e.Err == nil {
		return nil
	}

	metadata := make(map[string]string)

	metadata["group"] = string(e.Group)
	metadata["message"] = e.Error()

	status := status.New(toGRPCCode(e.Group), "error")

	detalizedStatus, err := status.WithDetails(
		&errdetails.ErrorInfo{
			Reason:   status.Code().String(),
			Domain:   "menu-service",
			Metadata: metadata,
		},
	)
	if err != nil {
		return status.Err()
	}

	return detalizedStatus.Err()
}

func toGRPCCode(group ErrorGroup) codes.Code {
	switch group {
	case InternalGroup:
		return codes.Internal
	default:
		return codes.Internal
	}
}
