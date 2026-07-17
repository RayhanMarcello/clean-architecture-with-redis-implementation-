package router

import (
	"clean-architecture-cache-redis/internal/handler"
	"net/http"
)

func NewRouter(prodHandler *handler.ProductHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /products/{id}", prodHandler.GetProductById)
	mux.HandleFunc("POST /products", prodHandler.CreateProduct)
	mux.HandleFunc("PUT /products/{id}", prodHandler.UpdateProductById)
	return mux
}
