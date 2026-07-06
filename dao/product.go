package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"example.com/tidb-crud-demo/models"
	"github.com/jmoiron/sqlx"
)

var (
	// ErrProductNotFound 表示找不到該筆商品的錯誤
	ErrProductNotFound = errors.New("dao: 找不到商品")
)

// ProductStore 負責封裝與商品相關的資料庫 CRUD 操作
type ProductStore struct {
	db *sqlx.DB // 資料庫連線實例 (sqlx)
}

// NewProductStore 建立並回傳 ProductStore 實例
func NewProductStore(db *sqlx.DB) *ProductStore {
	return &ProductStore{db: db}
}

// Create 建立商品，給予 Go 端當前時間，並直接調用 xo 自動生成之 Insert() 方法 (100% 原始碼生成寫入)
func (s *ProductStore) Create(ctx context.Context, p *models.Product) error {
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now

	if err := p.Insert(ctx, s.db); err != nil {
		return fmt.Errorf("dao: 建立商品失敗: %w", err)
	}
	return nil
}

// Get 根據 ID 查詢商品，呼叫 xo 自動生成之 ProductByID 方法
func (s *ProductStore) Get(ctx context.Context, id int) (*models.Product, error) {
	p, err := models.ProductByID(ctx, s.db, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: %w", ErrProductNotFound, err)
		}
		return nil, fmt.Errorf("dao: 查詢商品失敗: %w", err)
	}
	return p, nil
}

// List 查詢所有商品，並依照 ID 降冪 (30% 手寫部分，利用 sqlx 的 SelectContext 自動映射)
func (s *ProductStore) List(ctx context.Context) ([]models.Product, error) {
	var list []models.Product
	query := `SELECT id, name, price, quantity, created_at, updated_at FROM products ORDER BY id DESC`
	err := s.db.SelectContext(ctx, &list, query)
	if err != nil {
		return nil, fmt.Errorf("dao: 查詢商品列表失敗: %w", err)
	}
	return list, nil
}

// Update 更新商品資訊，呼叫 xo 自動生成之 Update 方法
func (s *ProductStore) Update(ctx context.Context, p *models.Product) error {
	// 先查詢出 DB 原本的資料，取得帶有 _exists = true 狀態的 models.Product 實例
	dbProd, err := models.ProductByID(ctx, s.db, p.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %w", ErrProductNotFound, err)
		}
		return fmt.Errorf("dao: 查詢商品失敗: %w", err)
	}

	// 覆寫欄位
	dbProd.Name = p.Name
	dbProd.Price = p.Price
	dbProd.Quantity = p.Quantity
	dbProd.UpdatedAt = time.Now() // 更新修改時間

	// 呼叫 xo 自動生成的 Update 方法
	if err := dbProd.Update(ctx, s.db); err != nil {
		return fmt.Errorf("dao: 更新商品失敗: %w", err)
	}
	return nil
}

// Delete 刪除商品，呼叫 xo 自動生成之 Delete 方法
func (s *ProductStore) Delete(ctx context.Context, id int) error {
	// 先查詢出 DB 原本的資料，以確保商品存在並能以 _exists = true 的狀態執行 Delete
	dbProd, err := models.ProductByID(ctx, s.db, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %w", ErrProductNotFound, err)
		}
		return fmt.Errorf("dao: 查詢商品失敗: %w", err)
	}

	// 呼叫 xo 自動生成的 Delete 方法
	if err := dbProd.Delete(ctx, s.db); err != nil {
		return fmt.Errorf("dao: 刪除商品失敗: %w", err)
	}
	return nil
}
