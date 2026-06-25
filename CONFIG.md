# 設定指南

## 資料庫連接參數修改

### 1. 修改 DSN (Data Source Name)

編輯 `main.go` 的第 225 行：

```go
dsn := "root:password@tcp(127.0.0.1:3306)/cloud_assignment_db"
```

### DSN 格式說明

```
username:password@tcp(host:port)/database
```

| 部分 | 說明 | 範例 |
|------|------|------|
| `username` | MariaDB 使用者名稱 | `root`, `admin` |
| `password` | MariaDB 密碼 | `mypassword123` |
| `host` | 資料庫伺服器位址 | `127.0.0.1`, `localhost`, `db.example.com` |
| `port` | 資料庫連接埠 | `3306` (預設) |
| `database` | 資料庫名稱 | `cloud_assignment_db` |

### 常見設定範例

#### 本地開發環境
```go
dsn := "root:@tcp(localhost:3306)/cloud_assignment_db"
```

#### 遠端伺服器
```go
dsn := "admin:secure_password@tcp(192.168.1.100:3306)/cloud_assignment_db"
```

#### 含特殊字符的密碼（需要 URL 編碼）
```go
// 原始密碼：p@ssw0rd!
// URL 編碼後：p%40ssw0rd%21
dsn := "root:p%40ssw0rd%21@tcp(127.0.0.1:3306)/cloud_assignment_db"
```

### 常見 URL 編碼

| 字符 | 編碼 |
|------|------|
| `@` | `%40` |
| `#` | `%23` |
| `:` | `%3A` |
| `/` | `%2F` |
| `?` | `%3F` |
| `&` | `%26` |

---

## 2. 修改監聽的連接埠

編輯 `main.go` 的第 224 行：

```go
port := ":8080"
```

修改為你需要的連接埠，例如：
- `:3000` - 監聽連接埠 3000
- `:5000` - 監聽連接埠 5000
- `:80` - 監聽 HTTP 預設連接埠

---

## 3. 建立 MariaDB 資料庫

### 方式 1：使用 MySQL Client

```bash
mysql -u root -p
```

輸入密碼後，執行：

```sql
CREATE DATABASE cloud_assignment_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 方式 2：使用 phpMyAdmin

1. 登入 phpMyAdmin
2. 點選「新增」或「建立資料庫」
3. 資料庫名稱輸入：`cloud_assignment_db`
4. 排序方式選擇：`utf8mb4_unicode_ci`
5. 點選「建立」

### 方式 3：讓程式自動建立

程式會在啟動時自動建立資料庫和表（如果使用者有權限）

---

## 4. 環境變數管理 (進階)

若要使用環境變數管理敏感資訊，可參考以下步驟：

### 安裝 godotenv
```bash
go get github.com/joho/godotenv
```

### 在 main.go 中修改
```go
import (
    "github.com/joho/godotenv"
)

func main() {
    // 載入 .env 檔案
    godotenv.Load()
    
    dsn := os.Getenv("DB_DSN")
    if dsn == "" {
        dsn = "root:password@tcp(127.0.0.1:3306)/cloud_assignment_db"
    }
    // ...
}
```

### 建立 .env 檔案
```
DB_DSN=root:password@tcp(127.0.0.1:3306)/cloud_assignment_db
PORT=:8080
```

---

## 5. 故障排除

### 問題：`connection refused`
**原因**：MariaDB 未運行或連接埠錯誤
**解決**：
- 確保 MariaDB 服務已啟動
- 檢查連接埠是否正確（預設 3306）
- 嘗試使用 `127.0.0.1` 代替 `localhost`

### 問題：`Access denied for user`
**原因**：使用者名稱或密碼錯誤
**解決**：
- 驗證 MariaDB 使用者名稱和密碼
- 確保使用者有建立資料庫和表的權限

### 問題：`database not found`
**原因**：資料庫不存在
**解決**：
- 手動建立資料庫（見上文）
- 或確保使用者有自動建立資料庫的權限

### 問題：字符編碼錯誤
**原因**：資料庫使用 UTF-8 之外的編碼
**解決**：
- 建立資料庫時指定 `CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci`
- 或在 DSN 中加入：`?charset=utf8mb4`

---

## 6. 生產環境建議

### 安全性設定
1. **不要使用 root 帳號** - 建立專用的應用帳號
2. **使用強密碼** - 至少 12 字符，包含大小寫字母、數字和特殊字符
3. **限制 CORS** - 修改 `corsMiddleware()` 中的 `Access-Control-Allow-Origin`
4. **使用 HTTPS** - 考慮使用 nginx 反向代理

### 資料庫帳號管理
```sql
-- 建立應用專用帳號
CREATE USER 'app_user'@'localhost' IDENTIFIED BY 'strong_password_here';

-- 授予必要的權限
GRANT SELECT, INSERT, UPDATE, DELETE ON cloud_assignment_db.* TO 'app_user'@'localhost';

-- 刷新權限
FLUSH PRIVILEGES;
```

### 效能優化
1. 在常查詢的欄位上建立索引
```sql
CREATE INDEX idx_student_id ON submissions(student_id);
CREATE INDEX idx_status ON submissions(status);
```

2. 設定連接池參數
```go
db.SetMaxOpenConns(25)  // 最大連接數
db.SetMaxIdleConns(5)   // 最大空閒連接數
```

---

更新日期：2026-06-02
