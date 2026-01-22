package service

import (
	"ecom/internal/model"
	"ecom/internal/repository"
	"errors"
)

type StoreService struct {
	repo *repository.StoreRepo
}

func NewStoreService(repo *repository.StoreRepo) *StoreService {
	return &StoreService{repo: repo}
}

func (s *StoreService) CreateStore(store *model.Store) error {
	if store.Name == "" {
		return errors.New("store name is required")
	}
	if store.Status == "" {
		store.Status = "active" // default
	}
	if store.Status != "active" && store.Status != "inactive" {
		return errors.New("invalid status of store")
	}
	return s.repo.CreateStore(store)
}

func (s *StoreService) GetAll() ([]model.Store, error) {
	return s.repo.GetAll()
}
func (s *StoreService) UpdateStoreStatus(id int, newStatus string) error {
	if newStatus != "active" && newStatus != "inactive" {
		return errors.New("invalid store status")
	}
	//use helper func to get status by id
	currenStatus, err := s.repo.GetStatusById(id)
	if err != nil {
		return errors.New("store not found")
	}
	if currenStatus == newStatus {
		return nil
	}
	return s.repo.UpdateStoreStatus(id, newStatus)

}
