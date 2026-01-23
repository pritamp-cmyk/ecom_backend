package model

import "time"

type Payment struct {
	ID          int       `json:"id"`
	OrderID     int       `json:"order_id"`
	Amount      float64   `json:"amount"`
	Status      string    `json:"status"` // pending, success, failed
	PaymentDate time.Time `json:"payment_date"`
}
