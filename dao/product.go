package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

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

// Create 建立商品，並回填生成的自動遞增 ID (AUTO_RANDOM)
func (s *ProductStore) Create(ctx context.Context, p *models.Product) error {
	// 使用 NamedExecContext 以便直接使用結構體欄位名稱綁定參數
	query := `INSERT INTO products (name, price, quantity) VALUES (:name, :price, :quantity)`
	res, err := s.db.NamedExecContext(ctx, query, p)
	if err != nil {
		return fmt.Errorf("dao: 建立商品失敗: %w", err)
	}
	// 取得自動生成的 ID 欄位值
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("dao: 取得新增商品之自動生成 ID 失敗: %w", err)
	}
	p.ID = id // 回填 ID 至結構體中
	return nil
}

// Get 根據 ID 查詢商品，若查無資料會回傳 ErrProductNotFound
func (s *ProductStore) Get(ctx context.Context, id int64) (*models.Product, error) {
	var p models.Product
	query := `SELECT id, name, price, quantity, created_at, updated_at FROM products WHERE id = ?`
	err := s.db.GetContext(ctx, &p, query, id)
	if err != nil {
		// 若查無資料，回傳 ErrProductNotFound 並包裝原始錯誤
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: %w", ErrProductNotFound, err)
		}
		return nil, fmt.Errorf("dao: 查詢商品失敗: %w", err)
	}
	return &p, nil
}

// List 查詢所有商品，並依照 ID 降冪 (由新到舊) 排序
func (s *ProductStore) List(ctx context.Context) ([]models.Product, error) {
	var list []models.Product
	query := `SELECT id, name, price, quantity, created_at, updated_at FROM products ORDER BY id DESC`
	err := s.db.SelectContext(ctx, &list, query)
	if err != nil {
		return nil, fmt.Errorf("dao: 查詢商品列表失敗: %w", err)
	}
	return list, nil
}

// Update 更新商品資訊，若查無此 ID 則回傳 ErrProductNotFound
func (s *ProductStore) Update(ctx context.Context, p *models.Product) error {
	query := `UPDATE products SET name = :name, price = :price, quantity = :quantity WHERE id = :id`
	res, err := s.db.NamedExecContext(ctx, query, p)
	if err != nil {
		return fmt.Errorf("dao: 更新商品失敗: %w", err)
	}
	// 檢查受影響的行數是否為 0
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("dao: 取得更新受影響行數失敗: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: 更新影響行數為 0，ID 可能不存在", ErrProductNotFound)
	}
	return nil
}

// Delete 刪除商品，若查無此 ID 則回傳 ErrProductNotFound
func (s *ProductStore) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM products WHERE id = ?`
	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("dao: 刪除商品失敗: %w", err)
	}
	// 檢查受影響的行數是否為 0
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("dao: 取得刪除受影響行數失敗: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: 刪除影響行數為 0，ID 可能不存在", ErrProductNotFound)
	}
	return nil
}
