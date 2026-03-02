package domain

import "github.com/shopspring/decimal"

type Size struct {
	Name            string
	PriceDifference decimal.Decimal
}

func (s Size) GetPriceDifference() decimal.Decimal {
	return s.PriceDifference
}
