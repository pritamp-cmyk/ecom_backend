package repository

import (
	"database/sql"
	"ecom/internal/model"
)

type StoreRepo struct {
	DB *sql.DB
}

func NewStoreRepo(db *sql.DB) *StoreRepo {
	return &StoreRepo{DB: db}
}

func (r *StoreRepo) CreateStore(store *model.Store) error {
	query := `
	INSERT INTO stores (name, status)
	VALUES ($1,$2) RETURNING id
	`
	return r.DB.QueryRow(
		query,
		store.Name,
		store.Status,
	).Scan(&store.ID)
}

func (r *StoreRepo) GetAll() ([]model.Store, error) {
	query := `
	SELECT id, name, status FROM stores ORDER BY id
	`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stores := []model.Store{}
	for rows.Next() {
		var s model.Store
		if err := rows.Scan(&s.ID, &s.Name, &s.Status); err != nil {
			return nil, err
		}
		stores = append(stores, s)
	}
	return stores, nil

}

func (r *StoreRepo) GetStatusById(id int) (string, error) {
	var status string
	query := `
	SELECT status FROM stores WHERE id=$1
	`
	err := r.DB.QueryRow(query, id).Scan(&status)
	return status, err
}

func (r *StoreRepo) UpdateStoreStatus(id int, status string) error {
	query := `
	UPDATE stores
	SET status = $1 WHERE id = $2
	`
	_, err := r.DB.Exec(query, status, id)
	return err
}
