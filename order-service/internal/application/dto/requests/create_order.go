package requests

import "github.com/google/uuid"

type OrderCreationRequest struct {
	UserID         uuid.UUID  `json:"-" validate:"required"`
	CafeID         uuid.UUID  `json:"-" validate:"required"`
	IdempotencyKey string     `json:"idempotency_key"`
	Positions      []Position `json:"positions" validate:"required,min=1,dive"`
}

type Topping struct {
	ToppingID uuid.UUID `json:"topping_id" validate:"required"`
	Portion   int32     `json:"portion" validate:"required,gt=0"`
}

type Position struct {
	MenuItemID uuid.UUID `json:"item_id" validate:"required"`
	Toppings   []Topping `json:"toppings" validate:"omitempty,dive"`
	SizeID     uuid.UUID `json:"size_id" validate:"required"`
	Quantity   int32     `json:"quantity" validate:"required,gt=0"`
}
