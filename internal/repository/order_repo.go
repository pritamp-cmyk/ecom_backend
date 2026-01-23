package repository

import (
	"database/sql"
	"ecom/internal/model"
)

type OrderRepo struct {
	DB *sql.DB
}

func NewOrderRepo(db *sql.DB) *OrderRepo {
	return &OrderRepo{DB: db}
}

func (r *OrderRepo) Create(order *model.Order) error {
	query := `
		INSERT INTO orders (user_id, status)
		VALUES ($1, $2)
		RETURNING id
	`
	return r.DB.QueryRow(query, order.UserID, order.Status).Scan(&order.ID)
}

func (r *OrderRepo) AddItem(item *model.OrderItem) error {
	query := `
		INSERT INTO order_items (order_id, product_id, quantity)
		VALUES ($1, $2, $3)
	`
	_, err := r.DB.Exec(query, item.OrderID, item.ProductID, item.Quantity)
	return err
}

func (r *OrderRepo) FindByID(id int) (*model.Order, error) {
	order := &model.Order{}
	query := `
		SELECT id, user_id, status
		FROM orders
		WHERE id = $1
	`
	err := r.DB.QueryRow(query, id).
		Scan(&order.ID, &order.UserID, &order.Status)
	return order, err
}

func (r *OrderRepo) GetItems(orderID int) ([]model.OrderItem, error) {
	query := `
		SELECT id, order_id, product_id, quantity
		FROM order_items
		WHERE order_id = $1
	`
	rows, err := r.DB.Query(query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.OrderItem{}
	for rows.Next() {
		var i model.OrderItem
		rows.Scan(&i.ID, &i.OrderID, &i.ProductID, &i.Quantity)
		items = append(items, i)
	}
	return items, nil
}

func (r *OrderRepo) FindByUserID(userID int) ([]model.Order, error) {
	query := `
		SELECT id, user_id, status
		FROM orders
		WHERE user_id = $1
	`
	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func (r *OrderRepo) UpdateStatus(id int, status string) error {
	query := `UPDATE orders SET status = $1 WHERE id = $2`
	_, err := r.DB.Exec(query, status, id)
	return err
}
