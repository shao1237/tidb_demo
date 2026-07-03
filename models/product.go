package models

import "time"

// Product 定義了商品的資料模型，包含資料庫對應欄位 (db) 及 JSON 序列化標籤 (json)
type Product struct {
	ID        int64     `db:"id" json:"id"`                 // 商品唯一識別碼 (主鍵，AUTO_RANDOM)
	Name      string    `db:"name" json:"name"`             // 商品名稱
	Price     float64   `db:"price" json:"price"`           // 商品價格
	Quantity  int       `db:"quantity" json:"quantity"`     // 商品庫存數量
	CreatedAt time.Time `db:"created_at" json:"created_at"` // 建立時間
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"` // 最後更新時間
}
