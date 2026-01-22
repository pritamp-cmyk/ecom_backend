package model

type OrderItem struct {
	ID        int `json:"order_item_id"`
	OrderID   int `json:"order_id"`
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}
