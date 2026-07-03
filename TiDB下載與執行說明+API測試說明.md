# TiDB 下載與執行說明 + API 測試說明

本說明文件旨在引導您於本地環境下載並啟動 TiDB 資料庫，執行已編譯完成的 `tidb-crud-demo.exe` 應用程式，並進行商品 API 的 CRUD 功能測試。

---

## 第一部分：TiDB 資料庫下載與執行說明

若您本地已裝有 TiDB 或 MySQL，可直接檢查埠號（預設為 `4000`）並跳過下載步驟。

### 1. 執行 TiDB 的兩種方式（任選其一）

#### 方式 A：使用 Docker 啟動（最為便利，推薦）

若您的 Windows 系統已安裝 Docker，請開啟終端機（PowerShell 或 CMD）並輸入以下指令：

```bash
docker run -d --name tidb-local -p 4000:4000 -p 10080:10080 pingcap/tidb:latest
```

*這條指令會在背景啟動一個 TiDB 實例，並將資料庫的 `4000` 埠映射到您本地的 `4000` 埠，不需額外設定。*

#### 方式 B：使用 TiUP 於 Windows WSL (Windows Subsystem for Linux) 啟動

若您有安裝 WSL (Ubuntu 等)，可以開啟 WSL 終端機並執行以下官方快速啟動指令：

```bash
# 1. 下載並安裝 TiUP 工具
curl --proto '=https' --tlsv1.2 -sSf https://tiup-mirrors.pingcap.com/install.sh | sh

# 2. 重新加載環境變數
source ~/.bashrc

# 3. 在本地啟動一個測試級叢集（包含 TiDB, TiKV, PD 節點）
tiup playground
```

*啟動後，本地的 `4000` 埠即會提供 TiDB 的資料庫連線服務。*

---

### 2. 檢查連線埠 (Port) 是否被佔用

在執行前，建議確認 `4000` 連線埠未被其他應用程式佔用：

1. 以系統管理員權限開啟 PowerShell 或 CMD。
2. 執行以下指令：
   ```powershell
   netstat -ano | findstr 4000
   ```
3. 若**無**任何顯示資料，代表連線埠未被佔用，可以正常使用。
4. 若有顯示資料（最右側欄位為進程 PID），則代表已被佔用。建議使用「工作管理員」尋找對應的 PID 並將其終止，再重新檢查。

---

## 第二部分：tidb-crud-demo.exe 執行說明

1. **確認連線設定**：
   確認同目錄下的 `config.yaml` 中，`database.tidb.dsn` 的設定與您啟動的資料庫相符（預設為 `root:@tcp(127.0.0.1:4000)/test?parseTime=true&charset=utf8mb4`）。
2. **執行檔案**：
   雙擊執行 `tidb-crud-demo.exe`
3. *注意：若看見 Windows 系統跳出「Windows 已保護您的電腦」之安全性防護提示，請點選**「其他資訊」**，然後按下**「仍要執行」**即可。*
4. 執行成功後，視窗會印出連線資訊與自動遷移的狀態，並顯示 `[tidb-crud-demo] 正在啟動伺服器，監聽埠為 :8081...`。

---

## 第三部分：API CRUD 測試說明

伺服器啟動後，您可以使用以下兩種方法對商品（Product）新增、查詢、修改、刪除（CRUD）進行功能驗證。

### 方法一：一鍵自動化測試（使用 PowerShell 腳本）

專案中附帶了測試驗證腳本 [test.ps1]
保持伺服器運行，在專案目錄下開啟另一個 PowerShell 視窗中執行：

```powershell
powershell -ExecutionPolicy Bypass -File ./test.ps1
```

*腳本會自動模擬「新增商品 ➔ 列表查詢 ➔ 單一查詢 ➔ 修改欄位 ➔ 刪除商品 ➔ 驗證刪除」的完整端點生命週期，若全部通過，終端機會顯示綠色的驗證成功訊息。*

---

### 方法二：手動 API 測試指令說明

如果您想要手動以指令測試，以下提供 **PowerShell** 與 **curl (CMD/Bash)** 版本的操作範例：

#### 1. 建立商品 (Create)

* **PowerShell**:
  ```powershell
  $body = @{ name = "TiDB 高級指南"; price = 850.00; quantity = 50 } | ConvertTo-Json
  Invoke-RestMethod -Uri "http://127.0.0.1:8081/v1/products" -Method Post -Body $body -ContentType "application/json"
  ```
* **curl**:
  ```bash
  curl -X POST -H "Content-Type: application/json" -d "{\"name\":\"TiDB 高級指南\",\"price\":850.00,\"quantity\":50}" http://127.0.0.1:8081/v1/products
  ```

#### 2. 查詢所有商品 (List)

* **PowerShell**:
  ```powershell
  Invoke-RestMethod -Uri "http://127.0.0.1:8081/v1/products" -Method Get
  ```
* **curl**:
  ```bash
  curl -X GET http://127.0.0.1:8081/v1/products
  ```

#### 3. 查詢單一商品 (Get)

* *請將以下指令中的 `{id}` 替換為實際建立商品後返回的 ID（例如：`374692738491`）*
* **PowerShell**:
  ```powershell
  Invoke-RestMethod -Uri "http://127.0.0.1:8081/v1/products/{id}" -Method Get
  ```
* **curl**:
  ```bash
  curl -X GET http://127.0.0.1:8081/v1/products/{id}
  ```

#### 4. 修改商品 (Update)

* *修改指定 ID 商品的名稱、價格與庫存數量*
* **PowerShell**:
  ```powershell
  $updateBody = @{ name = "TiDB 高級指南 (第二版)"; price = 900.50; quantity = 45 } | ConvertTo-Json
  Invoke-RestMethod -Uri "http://127.0.0.1:8081/v1/products/{id}" -Method Put -Body $updateBody -ContentType "application/json"
  ```
* **curl**:
  ```bash
  curl -X PUT -H "Content-Type: application/json" -d "{\"name\":\"TiDB 高級指南 (第二版)\",\"price\":900.50,\"quantity\":45}" http://127.0.0.1:8081/v1/products/{id}
  ```

#### 5. 刪除商品 (Delete)

* **PowerShell**:
  ```powershell
  Invoke-RestMethod -Uri "http://127.0.0.1:8081/v1/products/{id}" -Method Delete
  ```
* **curl**:
  ```bash
  curl -X DELETE http://127.0.0.1:8081/v1/products/{id}
  ```

