package domain

import "github.com/shopspring/decimal"

type Item struct {
	Name  string
	Price decimal.Decimal
}

func (i Item) GetPrice() decimal.Decimal {
	return i.Price
}
