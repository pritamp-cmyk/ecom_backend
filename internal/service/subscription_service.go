package service

import (
	"ecom/internal/model"
	"ecom/internal/repository"
	"errors"
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepo
}

func NewSubscriptionService(repo *repository.SubscriptionRepo) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Create(sub *model.Subscription) error {
	if sub.UserID == 0 || sub.ProductID == 0 {
		return errors.New("user_id and product_id are required")
	}

	if sub.StartDate == "" {
		return errors.New("start_date is required")
	}

	if sub.Status == "" {
		sub.Status = "active"
	}

	if sub.Status != "active" && sub.Status != "paused" && sub.Status != "cancelled" {
		return errors.New("invalid subscription status")
	}

	return s.repo.Create(sub)
}

func (s *SubscriptionService) GetUserSubscriptions(userID int) ([]model.Subscription, error) {
	return s.repo.GetByUserID(userID)
}

func (s *SubscriptionService) GetActiveUserSubscriptions(userID int) ([]model.Subscription, error) {
	return s.repo.GetActiveByUserID(userID)
}
