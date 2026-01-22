package model

type Order struct {
	ID     int         `json:"order_id"`
	UserID int         `json:"user_id"`
	Status string      `json:"status"`
	Items  []OrderItem `json:"items,omitempty"`
}
