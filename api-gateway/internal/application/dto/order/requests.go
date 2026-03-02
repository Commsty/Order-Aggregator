package orderdto

type OrderCreationRequest struct {
	IdempotencyKey string `json:"-"`
	UserID         string `json:"-" validate:"required,uuid4"`
	CafeID         string `json:"-" validate:"required,uuid4"`
	Positions      []struct {
		MenuItemID string `json:"item_id" validate:"required,uuid4"`
		Toppings   []struct {
			ToppingID string `json:"topping_id" validate:"required,uuid4"`
			Portion   int32  `json:"portion" validate:"required,gt=0"`
		} `json:"toppings" validate:"omitempty,dive"`
		SizeID   string `json:"size_id" validate:"required,uuid4"`
		Quantity int32  `json:"quantity" validate:"required,gt=0"`
	} `json:"positions" validate:"required,min=1,dive"`
}
