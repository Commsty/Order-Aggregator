package errors

import "errors"

var ErrUnknown = errors.New("unknown error")

// client errors
// validation errors group
var (
	// order creation request errors
	ErrIncorrectUserIDFormat    = errors.New("incorrect user id format")
	ErrIncorrectCafeIDFormat    = errors.New("incorrect cafe id format")
	ErrNoPositionsInOrder       = errors.New("no positions in order request")
	ErrIncorrectItemIDFormat    = errors.New("incorrect item id format")
	ErrIncorrectToppingIDFormat = errors.New("incorrect topping id format")
	ErrEmptyPortion             = errors.New("no portion parameter in topping description")
	ErrIncorrectPortion         = errors.New("topping portion value must be positive integer")
	ErrIncorrectSizeIDFormat    = errors.New("incorrect size id format")
	ErrNoQuantity               = errors.New("no quantity in position description")
	ErrIncorrectQuantity        = errors.New("item quantity must be positive integer")
)

// request errors group
var (
	ErrClientTimeout = errors.New("request timeout too short")
)

// server errors
// internal errors group
var (
	ErrInternal = errors.New("internal error")
)
