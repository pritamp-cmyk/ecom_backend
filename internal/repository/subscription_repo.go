package repository

import (
	"database/sql"
	"ecom/internal/model"
)

type SubscriptionRepo struct {
	DB *sql.DB
}

func NewSubscriptionRepo(db *sql.DB) *SubscriptionRepo {
	return &SubscriptionRepo{DB: db}
}

func (r *SubscriptionRepo) Create(sub *model.Subscription) error {
	query := `
		INSERT INTO subscriptions (user_id, product_id, start_date, end_date, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	return r.DB.QueryRow(
		query,
		sub.UserID,
		sub.ProductID,
		sub.StartDate,
		sub.EndDate,
		sub.Status,
	).Scan(&sub.ID)
}

func (r *SubscriptionRepo) GetByUserID(userID int) ([]model.Subscription, error) {
	query := `
		SELECT id, user_id, product_id, start_date, end_date, status
		FROM subscriptions
		WHERE user_id = $1
	`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subs := []model.Subscription{}
	for rows.Next() {
		var s model.Subscription
		rows.Scan(&s.ID, &s.UserID, &s.ProductID, &s.StartDate, &s.EndDate, &s.Status)
		subs = append(subs, s)
	}
	return subs, nil
}

func (r *SubscriptionRepo) GetActiveByUserID(userID int) ([]model.Subscription, error) {
	query := `
		SELECT id, user_id, product_id, start_date, end_date, status
		FROM subscriptions
		WHERE user_id = $1 AND status = 'active'
	`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subs := []model.Subscription{}
	for rows.Next() {
		var s model.Subscription
		rows.Scan(&s.ID, &s.UserID, &s.ProductID, &s.StartDate, &s.EndDate, &s.Status)
		subs = append(subs, s)
	}
	return subs, nil
}
