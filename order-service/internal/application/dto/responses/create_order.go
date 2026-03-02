package responses

import "github.com/google/uuid"

type OrderCreationResponse struct {
	OrderID uuid.UUID
}
