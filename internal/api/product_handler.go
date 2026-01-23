package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ecom/internal/model"
	"ecom/internal/service"

	"github.com/gorilla/mux"
)

type ProductHandler struct {
	service *service.ProductService
}

func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

// POST /stores/{store_id}/products
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	storeIDStr := mux.Vars(r)["store_id"]
	storeID, err := strconv.Atoi(storeIDStr)
	if err != nil {
		http.Error(w, "invalid store id", http.StatusBadRequest)
		return
	}

	var product model.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	product.StoreID = storeID

	if err := h.service.CreateProduct(&product); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(product)
}

// GET /products/{id}
func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, _ := strconv.Atoi(idStr)

	product, err := h.service.GetProduct(id)
	if err != nil {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(product)
}

// GET /stores/{store_id}/products
func (h *ProductHandler) GetStoreProducts(w http.ResponseWriter, r *http.Request) {
	storeIDStr := mux.Vars(r)["store_id"]
	storeID, err := strconv.Atoi(storeIDStr)
	if err != nil {
		http.Error(w, "invalid store id", http.StatusBadRequest)
		return
	}

	products, err := h.service.GetProductsByStore(storeID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(products)
}
