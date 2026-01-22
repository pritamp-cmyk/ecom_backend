package model

type Subscription struct {
	ID        int    `json:"subscription_id"`
	UserID    int    `json:"user_id"`
	ProductID int    `json:"product_id"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date,omitempty"`
	Status    string `json:"status"`
}
