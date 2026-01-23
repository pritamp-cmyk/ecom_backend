package service

import (
	"ecom/internal/db"
	"ecom/internal/model"
	"ecom/internal/repository"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type ProductService struct {
	repo *repository.ProductRepo
}

func NewProductService(repo *repository.ProductRepo) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) CreateProduct(product *model.Product) error {
	if product.Name == "" {
		return errors.New("product name is required")
	}
	if product.Price <= 0 {
		return errors.New("price must be greater than zero")
	}
	// default availability
	product.Availability = true

	return s.repo.Create(product)
}

func (s *ProductService) GetProduct(id int) (*model.Product, error) {
	cacheKey := fmt.Sprintf("product:%d", id)

	// 1️TRY REDIS (CACHE HIT)
	if db.RedisClient != nil {
		val, err := db.RedisClient.Get(db.Ctx, cacheKey).Result()
		if err == nil {
			var product model.Product
			if err := json.Unmarshal([]byte(val), &product); err == nil {
				return &product, nil
			}
		} else if err != redis.Nil {
			// Redis error (not cache miss)
			fmt.Println("redis error:", err)
		}
	}

	//  FETCH FROM DATABASE

	product, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// STORE IN REDIS

	if db.RedisClient != nil {
		data, err := json.Marshal(product)
		if err == nil {
			_ = db.RedisClient.Set(
				db.Ctx,
				cacheKey,
				data,
				10*time.Minute,
			).Err()
		}
	}

	return product, nil
}

func (s *ProductService) GetProductsByStore(storeID int) ([]model.Product, error) {
	return s.repo.FindByStoreID(storeID)
}
