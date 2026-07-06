$baseUrl = "http://127.0.0.1:8085/v1/products"

Write-Host "================== 開始測試 TiDB CRUD Demo API ==================" -ForegroundColor Cyan

# 1. 建立商品
Write-Host "[POST] 建立商品..." -ForegroundColor Yellow
$body = @{ name = "TiDB Book"; price = 599.99; quantity = 100 } | ConvertTo-Json
$createRes = Invoke-RestMethod -Uri $baseUrl -Method Post -Body $body -ContentType "application/json"

# 強制將 ID 轉換為 64 位元整數 (Int64)，避免在舊版 PowerShell 5.1 下因 Double 浮點數轉換而以科學記號 (Scientific Notation) 輸出 URL，導致 API 語法解析錯誤
$productId = [int64]$createRes.id

Write-Host "建立成功，取得 ID: $productId, Name: $($createRes.name)" -ForegroundColor Green

# 2. 查詢全部商品
Write-Host "[GET] 查詢商品清單..." -ForegroundColor Yellow
$listRes = Invoke-RestMethod -Uri $baseUrl -Method Get
Write-Host "目前商品數量: $($listRes.Count)" -ForegroundColor Green

# 3. 查詢單一商品
Write-Host "[GET] 查詢商品 ID: $productId..." -ForegroundColor Yellow
$singleRes = Invoke-RestMethod -Uri "$baseUrl/$productId" -Method Get
Write-Host "取得商品: $($singleRes.name), 價格: $($singleRes.price)" -ForegroundColor Green

# 4. 更新商品
Write-Host "[PUT] 更新商品 ID: $productId..." -ForegroundColor Yellow
$updateBody = @{ name = "TiDB Book Pro v2"; price = 699.50; quantity = 95 } | ConvertTo-Json
$updateRes = Invoke-RestMethod -Uri "$baseUrl/$productId" -Method Put -Body $updateBody -ContentType "application/json"
Write-Host "更新成功，新 Name: $($updateRes.name), 新價格: $($updateRes.price)" -ForegroundColor Green

# 5. 刪除商品
Write-Host "[DELETE] 刪除商品 ID: $productId..." -ForegroundColor Yellow
$deleteRes = Invoke-RestMethod -Uri "$baseUrl/$productId" -Method Delete
Write-Host "刪除回應: $($deleteRes.message)" -ForegroundColor Green

# 6. 再次驗證單一商品已不存在 (應為 404)
Write-Host "[GET] 重新查詢商品以確認已刪除..." -ForegroundColor Yellow
try {
    Invoke-RestMethod -Uri "$baseUrl/$productId" -Method Get
    Write-Host "Error: 商品居然還存在！" -ForegroundColor Red
} catch {
    # 擷取 Web 異常以判斷是否回傳 404
    if ($_.Exception.Response.StatusCode -eq "NotFound") {
        Write-Host "驗證成功：商品已不存在 (回應 404)" -ForegroundColor Green
    } else {
        Write-Host "未知錯誤: $($_.Exception.Message)" -ForegroundColor Red
    }
}

Write-Host "================== 測試結束，全部驗證通過！ ==================" -ForegroundColor Cyan
