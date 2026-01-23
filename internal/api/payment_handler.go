package api

import (
	"ecom/internal/model"
	"ecom/internal/service"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type PaymentHandler struct {
	service *service.PaymentService
}

func NewPaymentHandler(service *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

// POST /payments
func (h *PaymentHandler) ProcessPayment(w http.ResponseWriter, r *http.Request) {
	var payment model.Payment
	if err := json.NewDecoder(r.Body).Decode(&payment); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := h.service.ProcessPayment(&payment); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(payment)
}

// GET /orders/{order_id}/payment
func (h *PaymentHandler) GetPaymentByOrder(w http.ResponseWriter, r *http.Request) {
	orderIDStr := mux.Vars(r)["order_id"]
	orderID, _ := strconv.Atoi(orderIDStr)

	payment, err := h.service.GetPaymentByOrderID(orderID)
	if err != nil {
		http.Error(w, "payment not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(payment)
}
