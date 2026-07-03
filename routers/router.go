package routers

import (
	"net/http"

	"example.com/tidb-crud-demo/handler"
)

// NewRouter 建立並初始化 HTTP 路由多工器 (ServeMux)，並綁定商品 API 端點
func NewRouter(h *handler.ProductHandler) *http.ServeMux {
	mux := http.NewServeMux()

	// 綁定各 API 路由 (使用 Go 1.22+ 支援的 method 與路徑參數語法)
	mux.HandleFunc("POST /v1/products", h.CreateProduct)      // 新增商品
	mux.HandleFunc("GET /v1/products", h.ListProducts)        // 查詢商品清單
	mux.HandleFunc("GET /v1/products/{id}", h.GetProduct)     // 查詢單一商品
	mux.HandleFunc("PUT /v1/products/{id}", h.UpdateProduct)  // 更新商品
	mux.HandleFunc("DELETE /v1/products/{id}", h.DeleteProduct) // 刪除商品

	return mux
}
