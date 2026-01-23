package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ecom/internal/model"
	"ecom/internal/service"

	"github.com/gorilla/mux"
)

type SubscriptionHandler struct {
	service *service.SubscriptionService
}

func NewSubscriptionHandler(service *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: service}
}

// POST /subscriptions
func (h *SubscriptionHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var sub model.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := h.service.Create(&sub); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

// GET /users/{id}/subscriptions
func (h *SubscriptionHandler) GetUserSubscriptions(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	userID, _ := strconv.Atoi(idStr)

	subs, err := h.service.GetUserSubscriptions(userID)
	if err != nil {
		http.Error(w, "failed to fetch subscriptions", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(subs)
}

// GET /users/{id}/subscriptions/active
func (h *SubscriptionHandler) GetActiveUserSubscriptions(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	userID, _ := strconv.Atoi(idStr)

	subs, err := h.service.GetActiveUserSubscriptions(userID)
	if err != nil {
		http.Error(w, "failed to fetch subscriptions", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(subs)
}
