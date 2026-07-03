package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/tidb-crud-demo/conf"
	"example.com/tidb-crud-demo/dao"
	"example.com/tidb-crud-demo/handler"
	"example.com/tidb-crud-demo/routers"
	"github.com/go-sql-driver/mysql" // 載入 MySQL 驅動程式以解析 DSN 並註冊驅動
	"github.com/jmoiron/sqlx"
)

func main() {
	// 初始化日誌記錄器，輸出至標準輸出並帶有專案標記及微秒級時間戳記
	logger := log.New(os.Stdout, "[tidb-crud-demo] ", log.LstdFlags|log.Lmicroseconds)

	// 載入應用程式配置資訊
	cfg, err := conf.Load()
	if err != nil {
		logger.Fatalf("無法載入配置設定: %v", err)
	}

	// 解析 DSN，以便安全地在 Log 中僅記錄 Host 與 DBName，不洩漏敏感的密碼資訊
	mysqlCfg, err := mysql.ParseDSN(cfg.Database.TiDB.DSN)
	if err != nil {
		logger.Fatalf("解析 DSN 失敗: %v", err)
	}
	logger.Printf("正在連線至 TiDB: Addr=%s, DBName=%s", mysqlCfg.Addr, mysqlCfg.DBName)

	// 使用 ConnectContext 配合 Timeout 機制，防止因資料庫無法連線而長時間掛起
	connCtx, cancelConn := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelConn()

	db, err := sqlx.ConnectContext(connCtx, "mysql", cfg.Database.TiDB.DSN)
	if err != nil {
		logger.Fatalf("連線至 TiDB 失敗: %v", err)
	}
	defer db.Close() // 確保主程式結束時關閉資料庫連線

	// 配置資料庫連線池以優化連線重用與並發處理效能
	db.SetMaxOpenConns(100)                 // 最大開啟連線數
	db.SetMaxIdleConns(10)                  // 最大閒置連線數
	db.SetConnMaxLifetime(30 * time.Minute) // 連線最大生命週期
	logger.Printf("TiDB 連線成功，已配置連線池")

	// 執行資料庫結構自動遷移 (Auto Migrate)，在開發環境中使用，正式環境應使用CI/CD整合 Migration 工具。
	// 針對高並發寫入場景，主鍵採用 BIGINT AUTO_RANDOM 以避免傳統 AUTO_INCREMENT 的單點寫入熱點 (Hotspot)
	logger.Printf("正在執行資料庫結構自動遷移...")
	schema := `CREATE TABLE IF NOT EXISTS products (
		id          BIGINT AUTO_RANDOM,
		name        VARCHAR(255) NOT NULL,
		price       DECIMAL(10, 2) NOT NULL,
		quantity    INT NOT NULL DEFAULT 0,
		created_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`

	if _, err := db.Exec(schema); err != nil {
		logger.Fatalf("執行 Schema 遷移失敗: %v", err)
	}
	logger.Printf("Schema 準備就緒")

	// 初始化資料存取層 (DAO)、請求處理器 (Handler) 以及路由 (Router)
	store := dao.NewProductStore(db)
	prodHandler := handler.NewProductHandler(store, logger)
	router := routers.NewRouter(prodHandler)

	// 1. 建立並設定 HTTP 伺服器實例
	server := &http.Server{
		Addr:    cfg.Server.Addr,
		Handler: router,
	}

	// 2. 建立監聽作業系統訊號的 Context
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	// 3. 在背景的 Goroutine 中啟動伺服器，避免阻塞主執行緒
	go func() {
		logger.Printf("正在啟動伺服器，監聽埠為 %s...", cfg.Server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("伺服器運行失敗: %v", err)
		}
	}()

	// 4. 阻塞等待關閉訊號 (例如 Ctrl+C 或 kill 指令)
	<-ctx.Done()
	logger.Printf("接收到關機訊號，正在啟動優雅關機程序...")

	// 5. 設定優雅關閉的超時時間（例如 10 秒），允許進行中的請求處理完畢
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Printf("優雅關機程序失敗: %v", err)
	} else {
		logger.Printf("伺服器已成功優雅關機")
	}
}
