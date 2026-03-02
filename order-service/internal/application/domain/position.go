package domain

import "github.com/shopspring/decimal"

type Position struct {
	Item     *Item
	Size     *Size
	Quantity int32
	Toppings []Topping
}

func (p Position) GetPrice() decimal.Decimal {

	topPrice := decimal.NewFromInt(0)
	for _, top := range p.Toppings {
		topPrice = topPrice.Add(top.GetPrice())
	}
	priceDiff := p.Size.GetPriceDifference()

	itemPrice := p.Item.GetPrice().Add(priceDiff).Add(topPrice)

	return itemPrice.Mul(decimal.NewFromInt32(p.Quantity))
}
