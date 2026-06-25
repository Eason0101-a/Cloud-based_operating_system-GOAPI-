# 雲端作業繳交與評分系統 - 後端 API

一個使用 Go 原生 `net/http` + MariaDB 建立的 RESTful API 系統。

## 📋 功能概述

### 核心功能
1. **自動建表** - 程式啟動時自動建立 `submissions` 表
2. **作業管理** - 支援新增、查詢、更新作業繳交記錄
3. **CORS 支援** - 允許跨域請求
4. **錯誤處理** - 妥善處理資料庫和 JSON 解析錯誤

### 資料表結構
```sql
CREATE TABLE submissions (
    id INT AUTO_INCREMENT PRIMARY KEY,
    student_id VARCHAR(20) NOT NULL,
    course_name VARCHAR(50) NOT NULL,
    assignment_name VARCHAR(50) NOT NULL,
    github_url VARCHAR(255),
    grade INT DEFAULT -1,
    status VARCHAR(20) DEFAULT '未批改',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## 🚀 快速開始

### 前置需求
- Go 1.21 以上版本
- MariaDB/MySQL 資料庫
- 基本的命令行知識

### 安裝步驟

1. **安裝依賴套件**
   ```bash
   go mod download
   ```

2. **建立 MariaDB 資料庫**（可選，程式會自動建表）
   ```sql
   CREATE DATABASE cloud_assignment_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```

3. **修改資料庫連接設定**
   
   編輯 `main.go` 中的第 225 行：
   ```go
   dsn := "root:password@tcp(127.0.0.1:3306)/cloud_assignment_db"
   ```
   
   修改為你的實際連接資訊：
   - `root` - MariaDB 使用者名稱
   - `password` - MariaDB 密碼
   - `127.0.0.1:3306` - MariaDB 主機和連接埠
   - `cloud_assignment_db` - 資料庫名稱

4. **執行程式**
   ```bash
   go run main.go
   ```

   成功啟動後會看到：
   ```
   ✓ 成功連接到 MariaDB
   ✓ submissions 表已準備完畢
   🚀 伺服器正在監聽 http://127.0.0.1:8080
   ```

## 📡 API 端點說明

### 1. GET /api/submissions - 撈取所有作業

**請求方式**
```bash
curl http://127.0.0.1:8080/api/submissions
```

**回應範例** (200 OK)
```json
[
  {
    "id": 1,
    "student_id": "STU001",
    "course_name": "Web 開發",
    "assignment_name": "期末專案",
    "github_url": "https://github.com/user/project",
    "grade": 95,
    "status": "已批改",
    "created_at": "2024-06-01 10:30:45"
  }
]
```

---

### 2. POST /api/submissions - 新增作業

**請求方式**
```bash
curl -X POST http://127.0.0.1:8080/api/submissions \
  -F "student_id=STU001" \
  -F "course_name=Web 開發" \
  -F "assignment_name=期末專案" \
  -F "github_url=https://github.com/user/project" \
  -F "file=@/path/to/your/file.zip"
```

**請求體欄位**
| 欄位 | 型態 | 必填 | 說明 |
|------|------|------|------|
| student_id | string | ✓ | 學生學號 |
| course_name | string | ✓ | 課程名稱 |
| assignment_name | string | ✓ | 作業名稱 |
| github_url | string | ✗ | GitHub 提交連結 |

**回應範例** (201 Created)
```json
{
  "message": "作業已成功新增",
  "id": 1
}
```

**錯誤回應** (400 Bad Request)
```json
{"error":"student_id, course_name, assignment_name 為必填"}
```

---

### 3. PUT /api/submissions/{id} - 更新作業成績與狀態

**請求方式**
```bash
curl -X PUT http://127.0.0.1:8080/api/submissions/1 \
  -H "Content-Type: application/json" \
  -d '{
    "grade": 95,
    "status": "已批改"
  }'
```

**請求體欄位**
| 欄位 | 型態 | 必填 | 說明 |
|------|------|------|------|
| grade | int | ✓ | 成績（0-100 或 -1 表示未批改） |
| status | string | ✓ | 狀態（如："未批改", "已批改", "待補正"） |

**回應範例** (200 OK)
```json
{
  "message": "作業已成功更新",
  "id": 1
}
```

**錯誤回應** (404 Not Found)
```json
{"error":"找不到指定 ID 的作業"}
```

---

## 🔧 程式碼架構

### 主要函數

| 函數 | 說明 |
|------|------|
| `initDatabase()` | 初始化資料庫連接 |
| `createSubmissionsTable()` | 建立 submissions 表 |
| `corsMiddleware()` | CORS 中間件 |
| `getAllSubmissions()` | GET 處理器 |
| `createSubmission()` | POST 處理器 |
| `updateSubmission()` | PUT 處理器 |

### 資料模型
```go
type Submission struct {
    ID             int
    StudentID      string
    CourseName     string
    AssignmentName string
    GithubURL      string
    Grade          int
    Status         string
    CreatedAt      string
}
```

## 🐛 常見問題

### Q: 如何修改監聽的連接埠？
A: 編輯 `main.go` 第 224 行，將 `port := ":8080"` 改為你需要的連接埠。

### Q: 資料庫連接失敗？
A: 檢查以下項目：
- MariaDB 服務是否運行中
- 使用者名稱和密碼是否正確
- 資料庫是否存在（可自動建立）
- 防火牆是否阻擋了連接

### Q: 如何重新建立表？
A: 在 MariaDB 中執行：
```sql
DROP TABLE submissions;
```
然後重新啟動程式會自動重新建表。

## 📝 使用建議

1. **開發環境** - 使用預設設定即可
2. **生產環境** - 建議使用環境變數管理資料庫連接資訊
3. **安全性** - 生產環境應移除 `Access-Control-Allow-Origin: *` 並設定具體的允許域名

## 🔐 CORS 設定

目前設定允許所有來源的跨域請求。生產環境建議修改為：
```go
w.Header().Set("Access-Control-Allow-Origin", "https://yourdomain.com")
```

## 📚 相關資源

- [Go database/sql 文件](https://golang.org/pkg/database/sql/)
- [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql)
- [Go net/http 文件](https://golang.org/pkg/net/http/)

---

**開發者**: Cloud Assignment System Team  
**最後更新**: 2026-06-02
