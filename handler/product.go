package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"example.com/tidb-crud-demo/dao"
	"example.com/tidb-crud-demo/models"
)

// ProductHandler 負責接收與處理商品相關的 HTTP 請求
type ProductHandler struct {
	store  *dao.ProductStore // 資料存取實例
	logger *log.Logger       // 日誌記錄器
}

// NewProductHandler 建立並回傳 ProductHandler 實例
func NewProductHandler(store *dao.ProductStore, logger *log.Logger) *ProductHandler {
	return &ProductHandler{
		store:  store,
		logger: logger,
	}
}

// CreateProduct 處理 POST /v1/products 請求，新增一筆商品資料
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	// 限制 Request Body 最大為 10KB，防止惡意超大 Payload 導致的拒絕服務攻擊 (DoS)
	r.Body = http.MaxBytesReader(w, r.Body, 10*1024)

	var p models.Product
	// 解析 JSON 請求內容至 Product 結構體
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		h.respondError(w, http.StatusBadRequest, "無效的請求內容格式")
		return
	}

	// 欄位基本驗證：名稱不可為空，價格需大於 0，庫存數量不可小於 0
	if p.Name == "" || p.Price <= 0 || p.Quantity < 0 {
		h.respondError(w, http.StatusBadRequest, "缺少名稱欄位，或價格/數量格式不正確")
		return
	}

	// 呼叫 DAO 層寫入資料庫
	if err := h.store.Create(r.Context(), &p); err != nil {
		h.logger.Printf("建立商品失敗: %v", err)
		h.respondError(w, http.StatusInternalServerError, "無法建立商品，請稍後再試")
		return
	}

	// 為了能顯示由資料庫產生的正確時間戳記 (CreatedAt/UpdatedAt)，重新從資料庫查詢一次
	dbProduct, err := h.store.Get(r.Context(), p.ID)
	if err != nil {
		h.logger.Printf("警告: 建立商品成功，但重新從資料庫取得商品資料以更新時間戳記失敗: %v", err)
	} else {
		p = *dbProduct
	}

	// 回傳 201 Created 狀態與商品資料
	h.respondJSON(w, http.StatusCreated, p)
}

// GetProduct 處理 GET /v1/products/{id} 請求，根據 ID 查詢單一商品
func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	// 取得路徑參數中的 id 並轉換為 64 位元整數 (防止 AUTO_RANDOM 溢出)
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "無效的商品 ID 格式")
		return
	}

	// 呼交 DAO 層查詢商品
	p, err := h.store.Get(r.Context(), id)
	if err != nil {
		// 若為查無資料的特定錯誤，回傳 404 Not Found
		if errors.Is(err, dao.ErrProductNotFound) {
			h.respondError(w, http.StatusNotFound, "找不到該商品")
		} else {
			h.logger.Printf("查詢商品 ID %d 失敗: %v", id, err)
			h.respondError(w, http.StatusInternalServerError, "系統內部錯誤")
		}
		return
	}

	// 回傳 200 OK 與商品資料
	h.respondJSON(w, http.StatusOK, p)
}

// ListProducts 處理 GET /v1/products 請求，回傳所有商品清單
func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	// 呼叫 DAO 層取得所有商品
	list, err := h.store.List(r.Context())
	if err != nil {
		h.logger.Printf("查詢商品清單失敗: %v", err)
		h.respondError(w, http.StatusInternalServerError, "無法取得商品清單")
		return
	}

	// 回傳 200 OK 與商品陣列
	h.respondJSON(w, http.StatusOK, list)
}

// UpdateProduct 處理 PUT /v1/products/{id} 請求，根據 ID 更新商品資訊
func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	// 取得並解析路徑中的 id 參數為 64 位元整數
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "無效的商品 ID 格式")
		return
	}

	// 限制 Request Body 最大為 10KB，防止 DoS
	r.Body = http.MaxBytesReader(w, r.Body, 10*1024)

	var p models.Product
	// 解析 JSON 請求內容
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		h.respondError(w, http.StatusBadRequest, "無效的請求內容格式")
		return
	}
	p.ID = id // 將路徑中的 ID 設定至結構體

	// 欄位基本驗證
	if p.Name == "" || p.Price <= 0 || p.Quantity < 0 {
		h.respondError(w, http.StatusBadRequest, "缺少名稱欄位，或價格/數量格式不正確")
		return
	}

	// 呼叫 DAO 層更新商品
	if err := h.store.Update(r.Context(), &p); err != nil {
		if errors.Is(err, dao.ErrProductNotFound) {
			h.respondError(w, http.StatusNotFound, "找不到該商品")
		} else {
			h.logger.Printf("更新商品 ID %d 失敗: %v", id, err)
			h.respondError(w, http.StatusInternalServerError, "系統內部錯誤")
		}
		return
	}

	// 重新查詢資料庫以取得更新後的時間戳記
	dbProduct, err := h.store.Get(r.Context(), id)
	if err != nil {
		h.logger.Printf("警告: 更新商品成功，但重新從資料庫取得商品資料以更新時間戳記失敗: %v", err)
	} else {
		p = *dbProduct
	}

	// 回傳 200 OK 與更新後的商品資料
	h.respondJSON(w, http.StatusOK, p)
}

// DeleteProduct 處理 DELETE /v1/products/{id} 請求，根據 ID 刪除商品
func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	// 取得並解析路徑中的 id 參數為 64 位元整數
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "無效的商品 ID 格式")
		return
	}

	// 呼叫 DAO 層進行刪除
	if err := h.store.Delete(r.Context(), id); err != nil {
		if errors.Is(err, dao.ErrProductNotFound) {
			h.respondError(w, http.StatusNotFound, "找不到該商品")
		} else {
			h.logger.Printf("刪除商品 ID %d 失敗: %v", id, err)
			h.respondError(w, http.StatusInternalServerError, "系統內部錯誤")
		}
		return
	}

	// 刪除成功，回傳提示訊息
	h.respondJSON(w, http.StatusOK, map[string]string{"message": "商品已成功刪除"})
}

// respondJSON 輔助函數：將資料結構以 JSON 格式序列化並寫入 HTTP 回應
func (h *ProductHandler) respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// respondError 輔助函數：回傳統一格式的 JSON 錯誤訊息
func (h *ProductHandler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, map[string]string{"error": message})
}
