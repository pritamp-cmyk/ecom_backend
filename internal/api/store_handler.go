package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ecom/internal/model"
	"ecom/internal/service"

	"github.com/gorilla/mux"
)

type StoreHandler struct {
	service *service.StoreService
}

func NewStoreHandler(service *service.StoreService) *StoreHandler {
	return &StoreHandler{service: service}
}

// POST /stores
func (h *StoreHandler) CreateStore(w http.ResponseWriter, r *http.Request) {
	var store model.Store
	if err := json.NewDecoder(r.Body).Decode(&store); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := h.service.CreateStore(&store); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(store)
}

func (h *StoreHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	stores, err := h.service.GetAll()
	if err != nil {
		http.Error(w, "failed to fetch stores", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(stores)

}

func (h *StoreHandler) UpdateStoreStatus(w http.ResponseWriter, r *http.Request) {
	// read store id
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid store id", http.StatusBadRequest)
		return
	}

	// read body
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	// call service
	if err := h.service.UpdateStoreStatus(id, body.Status); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("store status updated"))
}
