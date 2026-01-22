package main

import (
	"ecom/internal/api"
	"ecom/internal/db"
	"ecom/internal/repository"
	"ecom/internal/router"
	"ecom/internal/service"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	dbConn := db.ConnectDB()
	//for user
	userRepo := repository.NewUserRepo(dbConn)
	userService := service.NewUserService(userRepo)
	UserHandler := api.NewUserHandler(userService)
	//for stores
	storeRepo := repository.NewStoreRepo(dbConn)
	storeService := service.NewStoreService(storeRepo)
	storeHandler := api.NewStoreHandler(storeService)

	//for products
	productRepo := repository.NewProductRepo(dbConn)
	productService := service.NewProductService(productRepo)
	productHandler := api.NewProductHandler(productService)

	//for subscription
	subscriptionRepo := repository.NewSubscriptionRepo(dbConn)
	subscriptionService := service.NewSubscriptionService(subscriptionRepo)
	subscriptionHandler := api.NewSubscriptionHandler(subscriptionService)

	orderRepo := repository.NewOrderRepo(dbConn)
	orderService := service.NewOrderService(orderRepo)
	orderHandler := api.NewOrderHandler(orderService)

	// router
	r := mux.NewRouter()
	router.RegisterRoutes(r, UserHandler, storeHandler, productHandler, subscriptionHandler, orderHandler)

	http.ListenAndServe(":8080", r)
}
