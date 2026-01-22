package model

type Product struct {
	ID           int     `json:"product_id"`
	StoreID      int     `json:"store_id"`
	Name         string  `json:"name"`
	Price        float64 `json:"price"`
	Availability bool    `json:"availability"`
}
