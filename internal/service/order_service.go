package service

import (
	"ecom/internal/model"
	"ecom/internal/repository"
	"errors"
)

type OrderService struct {
	repo *repository.OrderRepo
}

func NewOrderService(repo *repository.OrderRepo) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) CreateOrder(order *model.Order) error {
	if order.UserID == 0 {
		return errors.New("user_id is required")
	}
	if len(order.Items) == 0 {
		return errors.New("order must have at least one item")
	}

	order.Status = "created"

	// create order
	if err := s.repo.Create(order); err != nil {
		return err
	}

	// create order items
	for _, item := range order.Items {
		item.OrderID = order.ID
		if err := s.repo.AddItem(&item); err != nil {
			return err
		}
	}
	return nil
}

func (s *OrderService) GetOrder(id int) (*model.Order, error) {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	items, err := s.repo.GetItems(order.ID)
	if err != nil {
		return nil, err
	}
	order.Items = items
	return order, nil
}

func (s *OrderService) GetOrdersByUser(userID int) ([]model.Order, error) {
	orders, err := s.repo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	for i := range orders {
		items, err := s.repo.GetItems(orders[i].ID)
		if err == nil {
			orders[i].Items = items
		}
	}
	return orders, nil
}
