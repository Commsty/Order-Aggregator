package errors

import "errors"

var ErrUnknown = errors.New("unknown error")

// Client errors

// Validation errors group (aligned with api-gateway for consistent gRPC responses)
var (
	ErrIncorrectUserIDFormat    = errors.New("incorrect user id format")
	ErrIncorrectCafeIDFormat    = errors.New("incorrect cafe id format")
	ErrNoPositionsInOrder       = errors.New("no positions in order request")
	ErrIncorrectItemIDFormat    = errors.New("incorrect item id format")
	ErrIncorrectOrderIDFormat   = errors.New("incorrect order id format")
	ErrIncorrectToppingIDFormat = errors.New("incorrect topping id format")
	ErrEmptyPortion             = errors.New("no portion parameter in topping description")
	ErrIncorrectPortion         = errors.New("topping portion value must be positive integer")
	ErrIncorrectSizeIDFormat    = errors.New("incorrect size id format")
	ErrNoQuantity               = errors.New("no quantity in position description")
	ErrIncorrectQuantity        = errors.New("item quantity must be positive integer")
)

// Request errors group
var (
	ErrClientTimeout = errors.New("request timeout too short")
)

// NotFound group (menu-service returned not found for item/size/topping)
var (
	ErrMenuItemNotFound       = errors.New("menu item not found")
	ErrSizeNotFound           = errors.New("size not found")
	ErrToppingNotFound        = errors.New("topping not found")
	ErrIdempotencyKeyNotFound = errors.New("idempotency key not found")
)

// Database errors
var (
	ErrUniqueValue = errors.New("unique constraint violation")
)

// Server errors

// Internal errors group
var (
	ErrInternal      = errors.New("internal error")
	ErrLogic         = errors.New("business logic error")
	ErrNilPointer    = errors.New("no nil pointer is required")
	ErrStructMarshal = errors.New("failed to marshal data structure")
	ErrTypeAssertion = errors.New("type assertion failed")
)
