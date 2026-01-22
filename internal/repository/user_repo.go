package repository

import (
	"database/sql"
	"ecom/internal/model"
)

type UserRepo struct {
	DB *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{DB: db}
}

func (r *UserRepo) CreateUser(user *model.User) error {
	query := `INSERT INTO users (name,email)
	VALUES ($1,$2)
	RETURNING id
	`
	return r.DB.QueryRow(
		query,
		user.Name,
		user.Email,
	).Scan(&user.ID)
}

func (r *UserRepo) FindByID(id int) (*model.User, error) {
	user := &model.User{}
	query := `
	SELECT id,name,email FROM users WHERE id=$1
	`
	err := r.DB.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email)
	return user, err
}
