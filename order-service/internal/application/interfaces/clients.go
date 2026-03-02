package interfaces

import (
	"order-service/internal/application/domain"

	"github.com/google/uuid"
)

type MenuClient interface {
	ItemByID(id uuid.UUID) (*domain.Item, error)
	SizeByID(id uuid.UUID) (*domain.Size, error)
	ToppingByID(id uuid.UUID) (*domain.Topping, error)
}
