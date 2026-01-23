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

func (r *ProductRepo) FindByStoreID(storeID int) ([]model.Product, error) {
	query := `
		SELECT id, store_id, name, price, availability
		FROM products
		WHERE store_id = $1
	`
	rows, err := r.DB.Query(query, storeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.StoreID, &p.Name, &p.Price, &p.Availability); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}
