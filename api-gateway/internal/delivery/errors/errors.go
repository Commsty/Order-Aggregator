package errors

import "errors"

var (
	ErrIncorrectRequestStructure = errors.New("incorrect request structure")
	ErrInvalidAuthHeaderFormat   = errors.New("invalid authorization header format")
	ErrInvalidTokenFormat        = errors.New("invalid access token format")
	ErrTimeoutTooShort           = errors.New("user timeout too short")
	ErrDamagedTokenPayload       = errors.New("damaged access token payload")
	ErrTokenPayloadParseFailed   = errors.New("failed to parse token payload")
	ErrEmptyUserID               = errors.New("user id not set in access token")
	ErrIdempotencyKeyNotSet      = errors.New("idempotency key not set")
)
