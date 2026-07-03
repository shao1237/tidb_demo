# TiDB CRUD Demo

本專案是一個使用 Go 語言，並透過 `sqlx` 連線至 TiDB 資料庫進行 `Product` (商品) 資料 CRUD 操作的簡單 HTTP REST API Demo。

本專案採用了模組化分層架構（Modular Tiered Architecture）進行設計。

## 專案結構

```text
tidb-crud-demo/
  ├── cmd/
  │   └── server/
  │       └── main.go       # 入口：加載配置、連接 TiDB、AutoMigrate、啟動 Server
  ├── conf/
  │   └── config.go         # 設定檔加載（Viper，巢狀結構）
  ├── config.yaml           # TiDB 連線與伺服器設定檔
  ├── models/
  │   └── product.go        # Product 資料模型
  ├── dao/
  │   └── product.go        # 資料存取層（使用 sqlx，處理 CRUD 與 Sentinel 錯誤）
  ├── handler/
  │   └── product.go        # HTTP 控制器（JSON 解碼安全防護、錯誤處理與 Context 傳遞）
  ├── routers/
  │   └── router.go         # 路由定義（Go 1.22+ 原生 Mux）
  ├── go.mod                # Go Module 描述檔
  ├── test.ps1              # 自動化 API 驗證腳本
  └── README.md             # 本說明文件
```

## 系統需求

- Go 1.22 或以上版本
- 執行中的 TiDB 實例 (亦可使用原生 MySQL 替代)

## 安裝與設定

1. 確保已開啟 TiDB 服務。
2. 檢查 `config.yaml` 內之資料庫連線 DSN (預設為 `root:@tcp(127.0.0.1:4000)/test?parseTime=true&charset=utf8mb4`)。

## 啟動服務

於專案根目錄下執行：

```bash
go run cmd/server/main.go
```

## 測試驗證

啟動服務後，可使用專案根目錄下的 PowerShell 腳本來驗證 API 端點的完整生命週期（Create, Read List, Read Single, Update, Delete）：

```powershell
powershell -ExecutionPolicy Bypass -File ./test.ps1
```
