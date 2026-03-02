package domain

import "github.com/shopspring/decimal"

type Topping struct {
	Name  string
	Price decimal.Decimal
}

func (t Topping) GetPrice() decimal.Decimal {
	return t.Price
}
