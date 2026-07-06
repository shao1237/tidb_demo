package routers

import (
	"net/http"

	"example.com/tidb-crud-demo/handler"
)

// NewRouter 建立並初始化 HTTP 路由多工器 (ServeMux)，並綁定商品 API 端點
func NewRouter(h *handler.ProductHandler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /v1/products", h.CreateProduct)
	mux.HandleFunc("GET /v1/products", h.ListProducts)
	mux.HandleFunc("GET /v1/products/{id}", h.GetProduct)
	mux.HandleFunc("PUT /v1/products/{id}", h.UpdateProduct)
	mux.HandleFunc("DELETE /v1/products/{id}", h.DeleteProduct)

	return mux
}
