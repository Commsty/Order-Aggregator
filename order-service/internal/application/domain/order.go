package domain

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Order struct {
	UserID         uuid.UUID
	IdempotencyKey string
	CafeID         uuid.UUID
	Positions      []Position
	TotalPrice     decimal.Decimal
}
