package repository

import (
	"database/sql"
	"ecom/internal/model"
)

type PaymentRepo struct {
	DB *sql.DB
}

func NewPaymentRepo(db *sql.DB) *PaymentRepo {
	return &PaymentRepo{DB: db}
}

func (r *PaymentRepo) Create(payment *model.Payment) error {
	query := `
		INSERT INTO payments (order_id, amount, status, payment_date)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	return r.DB.QueryRow(
		query,
		payment.OrderID,
		payment.Amount,
		payment.Status,
		payment.PaymentDate,
	).Scan(&payment.ID)
}

func (r *PaymentRepo) FindByOrderID(orderID int) (*model.Payment, error) {
	payment := &model.Payment{}
	query := `
		SELECT id, order_id, amount, status, payment_date
		FROM payments
		WHERE order_id = $1
	`
	err := r.DB.QueryRow(query, orderID).
		Scan(&payment.ID, &payment.OrderID, &payment.Amount, &payment.Status, &payment.PaymentDate)
	if err != nil {
		return nil, err
	}
	return payment, nil
}
