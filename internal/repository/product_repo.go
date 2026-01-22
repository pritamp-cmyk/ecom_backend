package repository

import (
	"database/sql"
	"ecom/internal/model"
)

type ProductRepo struct {
	DB *sql.DB
}

func NewProductRepo(db *sql.DB) *ProductRepo {
	return &ProductRepo{DB: db}
}

func (r *ProductRepo) Create(product *model.Product) error {
	query := `
		INSERT INTO products (store_id, name, price, availability)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	return r.DB.QueryRow(
		query,
		product.StoreID,
		product.Name,
		product.Price,
		product.Availability,
	).Scan(&product.ID)
}

func (r *ProductRepo) FindByID(id int) (*model.Product, error) {
	product := &model.Product{}
	query := `
		SELECT id, store_id, name, price, availability
		FROM products
		WHERE id = $1
	`
	err := r.DB.QueryRow(query, id).
		Scan(&product.ID, &product.StoreID, &product.Name, &product.Price, &product.Availability)

	return product, err
}
