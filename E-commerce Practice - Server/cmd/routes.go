package cmd

import (
	"e-commerce-practice/handlers"
	"e-commerce-practice/middleware"
	"fmt"
	"net/http"
)

func initRoutes(mux *http.ServeMux, manager *middleware.Manager) {
	mux.Handle("GET /arif", manager.With(http.HandlerFunc(handlers.Test)))

	mux.Handle("GET /rabby", manager.With(http.HandlerFunc(handlers.Test)))

	mux.Handle("GET /products", manager.With(http.HandlerFunc(handlers.GetProducts)))

	mux.Handle("POST /create-products", manager.With(http.HandlerFunc(handlers.CreateProduct)))

	mux.Handle("GET /products/{productId}", manager.With(http.HandlerFunc(handlers.GetProductByID)))

	fmt.Println("Server running on :8080")

}
