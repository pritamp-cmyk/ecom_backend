package router

import (
	"ecom/internal/api"

	"github.com/gorilla/mux"
)

func RegisterRoutes(r *mux.Router,
	UserHandler *api.UserHandler,
	storeHandler *api.StoreHandler,
	productHandler *api.ProductHandler,
	subscriptionHandler *api.SubscriptionHandler,
	orderHandler *api.OrderHandler,
	paymentHandler *api.PaymentHandler,
) {
	r.HandleFunc("/users", UserHandler.CreateUser).Methods("POST")
	r.HandleFunc("/users/{id}", UserHandler.FindByID).Methods("GET")
	r.HandleFunc("/stores", storeHandler.CreateStore).Methods("POST")
	r.HandleFunc("/stores", storeHandler.GetAll).Methods("GET")
	r.HandleFunc("/stores/{id}/status", storeHandler.UpdateStoreStatus).Methods("PATCH")
	// Products
	r.HandleFunc("/stores/{store_id}/products", productHandler.CreateProduct).Methods("POST")
	r.HandleFunc("/stores/{store_id}/products", productHandler.GetStoreProducts).Methods("GET")
	r.HandleFunc("/products/{id}", productHandler.GetProduct).Methods("GET")
	//subscriptions
	// Subscriptions
	r.HandleFunc("/subscriptions", subscriptionHandler.CreateSubscription).Methods("POST")
	r.HandleFunc("/users/{id}/subscriptions", subscriptionHandler.GetUserSubscriptions).Methods("GET")
	r.HandleFunc("/users/{id}/subscriptions/active", subscriptionHandler.GetActiveUserSubscriptions).Methods("GET")
	// Orders
	r.HandleFunc("/orders", orderHandler.CreateOrder).Methods("POST")
	r.HandleFunc("/orders/{id}", orderHandler.GetOrder).Methods("GET")
	r.HandleFunc("/users/{id}/orders", orderHandler.GetUserOrders).Methods("GET")
	// Payments
	r.HandleFunc("/payments", paymentHandler.ProcessPayment).Methods("POST")
	r.HandleFunc("/orders/{order_id}/payment", paymentHandler.GetPaymentByOrder).Methods("GET")

}
