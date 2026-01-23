package service

import (
	"ecom/internal/model"
	"ecom/internal/repository"
	"errors"
	"time"
)

type PaymentService struct {
	paymentRepo *repository.PaymentRepo
	orderRepo   *repository.OrderRepo
}

func NewPaymentService(paymentRepo *repository.PaymentRepo, orderRepo *repository.OrderRepo) *PaymentService {
	return &PaymentService{
		paymentRepo: paymentRepo,
		orderRepo:   orderRepo,
	}
}

func (s *PaymentService) ProcessPayment(payment *model.Payment) error {
	if payment.OrderID == 0 {
		return errors.New("order_id is required")
	}
	if payment.Amount <= 0 {
		return errors.New("amount must be greater than zero")
	}

	payment.PaymentDate = time.Now()

	// In a real system, we'd call a payment gateway here.
	// For this assignment, we'll assume success if requested.
	if payment.Status == "" {
		payment.Status = "success"
	}

	if err := s.paymentRepo.Create(payment); err != nil {
		return err
	}

	if payment.Status == "success" {
		return s.orderRepo.UpdateStatus(payment.OrderID, "paid")
	}

	return nil
}

func (s *PaymentService) GetPaymentByOrderID(orderID int) (*model.Payment, error) {
	return s.paymentRepo.FindByOrderID(orderID)
}
