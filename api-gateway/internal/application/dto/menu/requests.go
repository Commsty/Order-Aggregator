package menudto

type MenuItemCreationRequest struct {
	CafeID     string `json:"-"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	BasePrice  string `json:"base_price"`
	BaseVolume int32  `json:"base_volume"`
	Sizes      []struct {
		Name            string `json:"size_name"`
		Volume          int32  `json:"volume"`
		PriceDifference string `json:"price_diff"`
	} `json:"sizes"`
	Photo []byte `json:"photo"`
}

type ToppingCreationRequest struct {
	CafeID      string `json:"-"`
	CategoryID  string `json:"-"`
	Name        string `json:"name"`
	Subcategory string `json:"subcategory"`
	ExtraPrice  string `json:"extra_price"`
}
