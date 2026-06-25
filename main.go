package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// ======================== 資料模型定義 ========================

// Submission 代表一份作業繳交紀錄
type Submission struct {
	ID             int    `json:"id"`
	StudentID      string `json:"student_id"`
	CourseName     string `json:"course_name"`
	AssignmentName string `json:"assignment_name"`
	GithubURL      string `json:"github_url"`
	Content        string `json:"content"`
	FileUrl        string `json:"file_url"`
	Grade          int    `json:"grade"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
}

// Assignment 代表發布的作業題目
type Assignment struct {
	ID               int      `json:"id"`
	CourseName       string   `json:"course_name"`
	AssignmentName   string   `json:"assignment_name"`
	TeacherName      string   `json:"teacher_name"`
	TargetStudentIds []string `json:"target_student_ids"`
	CreatedAt        string   `json:"created_at"`
}

// User 代表回傳的使用者資訊
type User struct {
	ID   string `json:"id"`   // 對應資料庫的 username (學號/工號)
	Name string `json:"name"` // 姓名
	Role string `json:"role"` // 角色 (student/teacher)
}

// ======================== 全域變數 ========================

// db 是資料庫連接池的全域指標
var db *sql.DB

// ======================== 資料庫初始化函數 ========================

// initDatabase 初始化資料庫連接並建立表
func initDatabase(dsn string) error {
	// 建立資料庫連接
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("資料庫連接失敗: %v", err)
	}

	// 測試連接是否成功
	err = db.Ping()
	if err != nil {
		return fmt.Errorf("資料庫 Ping 失敗: %v", err)
	}

	log.Println("✓ 成功連接到 MariaDB")

	// 建立 submissions 表
	err = createSubmissionsTable()
	if err != nil {
		return fmt.Errorf("建立表失敗: %v", err)
	}

	// 建立 users 表並初始化測試資料
	err = createUsersTable()
	if err != nil {
		return fmt.Errorf("建立 users 表失敗: %v", err)
	}

	// 建立 assignments 表
	err = createAssignmentsTable()
	if err != nil {
		return fmt.Errorf("建立 assignments 表失敗: %v", err)
	}

	return nil
}

// createSubmissionsTable 自動建立 submissions 表 (如果不存在)
func createSubmissionsTable() error {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS submissions (
		id INT AUTO_INCREMENT PRIMARY KEY,
		student_id VARCHAR(20) NOT NULL,
		course_name VARCHAR(50) NOT NULL,
		assignment_name VARCHAR(50) NOT NULL,
		github_url VARCHAR(255),
		content TEXT,
		file_url TEXT,
		grade INT DEFAULT -1,
		status VARCHAR(20) DEFAULT '未批改',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	_, err := db.Exec(createTableSQL)
	if err != nil {
		return fmt.Errorf("執行 CREATE TABLE 失敗: %v", err)
	}

	// 嘗試自動修正舊表缺少 content 欄位的問題
	// 若欄位已經存在，此指令會返回錯誤，但我們在此直接忽略它以確保流程繼續
	_, _ = db.Exec("ALTER TABLE submissions ADD COLUMN content TEXT AFTER github_url")
	_, _ = db.Exec("ALTER TABLE submissions ADD COLUMN file_url VARCHAR(255) AFTER content")
	_, _ = db.Exec("ALTER TABLE submissions CHANGE file_path file_url VARCHAR(255)")
	// 升級：將欄位改為 TEXT，以容納較長的 JSON 陣列字串 (多檔案上傳)
	_, _ = db.Exec("ALTER TABLE submissions MODIFY COLUMN file_url TEXT")

	log.Println("✓ submissions 表已準備完畢")
	return nil
}

// createUsersTable 自動建立 users 表並初始化測試帳號
func createUsersTable() error {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INT AUTO_INCREMENT PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL,
		name VARCHAR(50) NOT NULL,
		role VARCHAR(20) NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	_, err := db.Exec(createTableSQL)
	if err != nil {
		return fmt.Errorf("執行 CREATE TABLE users 失敗: %v", err)
	}

	log.Println("✓ users 表已準備完畢")

	// 使用 INSERT IGNORE 確保測試帳號存在，若帳號已存在則會自動忽略
	insertSQL := `
	INSERT IGNORE INTO users (username, password, name, role) VALUES 
	('1113405019', 'password123', '方柏森', 'student'),
	('student2', 'password123', '學生二', 'student'),
	('teacher', 'password123', '教授', 'teacher'),
	('teacher2', 'password123', '教授二', 'teacher'),
	('teacher3', 'password123', '教授三', 'teacher')
	`
	if _, err := db.Exec(insertSQL); err != nil {
		log.Printf("寫入測試帳號時發生錯誤: %v\n", err)
	} else {
		log.Println("✓ 確保測試帳號存在 (2名學生, 3名教師)")
	}

	return nil
}

// createAssignmentsTable 自動建立 assignments 表 (如果不存在)
func createAssignmentsTable() error {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS assignments (
		id INT AUTO_INCREMENT PRIMARY KEY,
		course_name VARCHAR(50) NOT NULL,
		assignment_name VARCHAR(50) NOT NULL,
		teacher_name VARCHAR(50) NOT NULL,
		target_student_ids TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	_, err := db.Exec(createTableSQL)
	if err != nil {
		return fmt.Errorf("執行 CREATE TABLE assignments 失敗: %v", err)
	}

	// 嘗試自動修正舊表缺少 target_student_ids 欄位的問題
	_, _ = db.Exec("ALTER TABLE assignments CHANGE target_student_id target_student_ids TEXT")
	_, _ = db.Exec("ALTER TABLE assignments ADD COLUMN target_student_ids TEXT AFTER teacher_name")

	log.Println("✓ assignments 表已準備完畢")
	return nil
}

// ======================== 中間件：CORS 支援 ========================

// corsMiddleware 為所有回應加入 CORS Header
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 設定 CORS Headers，允許所有來源存取
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// 關鍵修正：如果是下載檔案，則由 ServeFile 自動判斷類型，不強制給 JSON
		if !strings.HasPrefix(r.URL.Path, "/uploads/") {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		}

		// 處理 CORS preflight 請求
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ======================== API 處理器 ========================

// handleSubmissions 處理 GET 和 POST /api/submissions
// GET: 撈取所有作業清單
// POST: 新增作業
func handleSubmissions(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		getAllSubmissions(w, r)
	} else if r.Method == http.MethodPost {
		createSubmission(w, r)
	} else {
		http.Error(w, `{"error":"僅允許 GET 或 POST 方法"}`, http.StatusMethodNotAllowed)
	}
}

// getAllSubmissions 處理 GET /api/submissions - 撈取所有作業清單
func getAllSubmissions(w http.ResponseWriter, r *http.Request) {
	// 查詢所有作業記錄
	rows, err := db.Query(`
		SELECT id, student_id, course_name, assignment_name, COALESCE(github_url, ''), COALESCE(content, ''), COALESCE(file_url, ''), grade, status, created_at
		FROM submissions
		ORDER BY created_at DESC
	`)
	if err != nil {
		log.Printf("資料庫查詢錯誤: %v\n", err)
		http.Error(w, `{"error":"資料庫查詢失敗"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// 掃描結果並組建切片
	submissions := []Submission{}
	for rows.Next() {
		var s Submission
		err := rows.Scan(
			&s.ID,
			&s.StudentID,
			&s.CourseName,
			&s.AssignmentName,
			&s.GithubURL,
			&s.Content,
			&s.FileUrl,
			&s.Grade,
			&s.Status,
			&s.CreatedAt,
		)
		if err != nil {
			log.Printf("掃描行結果錯誤: %v\n", err)
			http.Error(w, `{"error":"資料解析失敗"}`, http.StatusInternalServerError)
			return
		}
		submissions = append(submissions, s)
	}

	// 檢查是否有迴圈錯誤
	if err = rows.Err(); err != nil {
		log.Printf("行迴圈錯誤: %v\n", err)
		http.Error(w, `{"error":"資料讀取失敗"}`, http.StatusInternalServerError)
		return
	}

	// 回傳 JSON 陣列
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(submissions)
}

// createSubmission 處理 POST /api/submissions - 新增作業
func createSubmission(w http.ResponseWriter, r *http.Request) {
	// 設定最大記憶體 100MB，解析 multipart/form-data
	err := r.ParseMultipartForm(100 << 20)
	if err != nil {
		log.Printf("解析表單失敗: %v\n", err)
		http.Error(w, `{"error":"解析表單失敗或檔案過大"}`, http.StatusBadRequest)
		return
	}

	// 提取一般表單文字欄位
	studentID := r.FormValue("student_id")
	courseName := r.FormValue("course_name")
	assignmentName := r.FormValue("assignment_name")
	githubURL := r.FormValue("github_url")
	content := r.FormValue("content")

	// 驗證必填欄位
	if studentID == "" || courseName == "" || assignmentName == "" {
		http.Error(w, `{"error":"student_id, course_name, assignment_name 為必填"}`, http.StatusBadRequest)
		return
	}

	// 處理多檔案上傳
	var fileUrls []string

	// 從 MultipartForm 獲取檔案陣列 (支援 "files", "file" 或 "attachment" 多種命名)
	fileHeaders := r.MultipartForm.File["files"]
	if len(fileHeaders) == 0 {
		fileHeaders = r.MultipartForm.File["file"]
	}
	if len(fileHeaders) == 0 {
		fileHeaders = r.MultipartForm.File["attachment"]
	}

	if len(fileHeaders) > 0 {
		os.MkdirAll("./uploads", os.ModePerm) // 確保 uploads 資料夾存在

		for _, handler := range fileHeaders {
			file, err := handler.Open()
			if err != nil {
				log.Printf("無法開啟上傳檔案 %s: %v\n", handler.Filename, err)
				continue
			}

			ext := filepath.Ext(handler.Filename)
			newFilename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
			filePathStr := filepath.Join("uploads", newFilename)

			dst, err := os.Create(filePathStr)
			if err != nil {
				log.Printf("建立實體檔案失敗: %v\n", err)
				file.Close()
				continue
			}

			if _, err := io.Copy(dst, file); err != nil {
				log.Printf("寫入檔案失敗: %v\n", err)
			} else {
				fileUrls = append(fileUrls, filepath.ToSlash(filePathStr))
			}

			dst.Close()
			file.Close()
		}
	}

	// 將檔案網址陣列轉換為 JSON 字串
	var fileUrlJSON string
	if len(fileUrls) > 0 {
		jsonBytes, err := json.Marshal(fileUrls)
		if err == nil {
			fileUrlJSON = string(jsonBytes)
		} else {
			log.Printf("JSON 編碼失敗: %v\n", err)
		}
	}

	// 執行 INSERT 語句
	result, err := db.Exec(
		"INSERT INTO submissions (student_id, course_name, assignment_name, github_url, content, file_url) VALUES (?, ?, ?, ?, ?, ?)",
		studentID,
		courseName,
		assignmentName,
		githubURL,
		content,
		fileUrlJSON,
	)
	if err != nil {
		log.Printf("資料庫插入錯誤: %v\n", err)
		http.Error(w, `{"error":"資料庫插入失敗"}`, http.StatusInternalServerError)
		return
	}

	// 獲取新增的 ID
	newID, err := result.LastInsertId()
	if err != nil {
		log.Printf("獲取新 ID 錯誤: %v\n", err)
		http.Error(w, `{"error":"無法獲取新 ID"}`, http.StatusInternalServerError)
		return
	}

	// 回傳 201 Created 和新增的 ID
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "作業已成功新增",
		"id":      newID,
	})
}

// updateSubmission 處理 PUT /api/submissions/{id} - 更新作業成績與狀態
func updateSubmission(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, `{"error":"僅允許 PUT 方法"}`, http.StatusMethodNotAllowed)
		return
	}

	// 從 URL 提取 ID
	// 預期路由為: /api/submissions/{id}
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, `{"error":"無效的 URL 格式"}`, http.StatusBadRequest)
		return
	}

	idStr := pathParts[3]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error":"ID 必須是整數"}`, http.StatusBadRequest)
		return
	}

	// 定義請求體結構
	var req struct {
		Grade  int    `json:"grade"`
		Status string `json:"status"`
	}

	// 解析 JSON 請求體
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("JSON 解析錯誤: %v\n", err)
		http.Error(w, `{"error":"JSON 解析失敗"}`, http.StatusBadRequest)
		return
	}

	// 當狀態為「退回重做」時，將分數重置為 -1 (預設值)
	if req.Status == "退回重做" {
		req.Grade = -1
	}

	// 執行 UPDATE 語句
	result, err := db.Exec(
		"UPDATE submissions SET grade = ?, status = ? WHERE id = ?",
		req.Grade,
		req.Status,
		id,
	)
	if err != nil {
		log.Printf("資料庫更新錯誤: %v\n", err)
		http.Error(w, `{"error":"資料庫更新失敗"}`, http.StatusInternalServerError)
		return
	}

	// 檢查是否有受影響的行
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("獲取受影響行數錯誤: %v\n", err)
		http.Error(w, `{"error":"無法確認更新狀態"}`, http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, `{"error":"找不到指定 ID 的作業"}`, http.StatusNotFound)
		return
	}

	// 回傳更新成功訊息
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "作業已成功更新",
		"id":      id,
	})
}

// loginHandler 處理 POST /api/login - 使用者登入
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"僅允許 POST 方法"}`, http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close() // 確保解析完畢後釋放請求本體的資源

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"JSON 解析失敗"}`, http.StatusBadRequest)
		return
	}

	var name, username, role string
	err := db.QueryRow("SELECT name, username, role FROM users WHERE username = ? AND password = ?", req.Username, req.Password).Scan(&name, &username, &role)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error":"帳號或密碼錯誤"}`, http.StatusUnauthorized)
			return
		}
		log.Printf("登入查詢錯誤: %v\n", err)
		http.Error(w, `{"error":"伺服器錯誤"}`, http.StatusInternalServerError)
		return
	}

	log.Printf("✓ 使用者登入成功: %s (%s)\n", name, role) // 在伺服器端紀錄登入狀態

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"name":     name,
		"username": username,
		"role":     role,
	})
}

// ======================== 使用者管理 API (users) ========================

// handleUsers 處理 GET /api/users - 撈取所有使用者清單
func handleUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"僅允許 GET 方法"}`, http.StatusMethodNotAllowed)
		return
	}

	roleFilter := r.URL.Query().Get("role")
	var query string
	var args []interface{}

	if roleFilter != "" {
		query = "SELECT username, name, role FROM users WHERE role = ?"
		args = append(args, roleFilter)
	} else {
		query = "SELECT username, name, role FROM users"
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		log.Printf("資料庫查詢錯誤: %v\n", err)
		http.Error(w, `{"error":"資料庫查詢失敗"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Role); err != nil {
			log.Printf("掃描行結果錯誤: %v\n", err)
			http.Error(w, `{"error":"資料解析失敗"}`, http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}

	if err = rows.Err(); err != nil {
		log.Printf("行迴圈錯誤: %v\n", err)
		http.Error(w, `{"error":"資料讀取失敗"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(users)
}

// ======================== 發布作業 API (assignments) ========================

// handleAssignments 處理 GET 和 POST /api/assignments
// GET: 撈取所有發布的作業清單
// POST: 新增發布作業 (教授端使用)
func handleAssignments(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		getAllAssignments(w, r)
	} else if r.Method == http.MethodPost {
		createAssignment(w, r)
	} else {
		http.Error(w, `{"error":"僅允許 GET 或 POST 方法"}`, http.StatusMethodNotAllowed)
	}
}

// getAllAssignments 處理 GET /api/assignments - 學生端撈取作業清單
func getAllAssignments(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT id, course_name, assignment_name, teacher_name, COALESCE(target_student_ids, '["all"]'), created_at
		FROM assignments
		ORDER BY created_at DESC
	`)
	if err != nil {
		log.Printf("資料庫查詢錯誤: %v\n", err)
		http.Error(w, `{"error":"資料庫查詢失敗"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	assignments := []Assignment{}
	for rows.Next() {
		var a Assignment
		var targetStudentIdsJSON string
		err := rows.Scan(
			&a.ID,
			&a.CourseName,
			&a.AssignmentName,
			&a.TeacherName,
			&targetStudentIdsJSON,
			&a.CreatedAt,
		)
		if err != nil {
			log.Printf("掃描行結果錯誤: %v\n", err)
			http.Error(w, `{"error":"資料解析失敗"}`, http.StatusInternalServerError)
			return
		}

		// 將 JSON 陣列字串解析回字串切片，相容舊有非 JSON 的單一字串結構 (例如: "all")
		if err := json.Unmarshal([]byte(targetStudentIdsJSON), &a.TargetStudentIds); err != nil {
			a.TargetStudentIds = []string{targetStudentIdsJSON}
		}

		assignments = append(assignments, a)
	}

	if err = rows.Err(); err != nil {
		log.Printf("行迴圈錯誤: %v\n", err)
		http.Error(w, `{"error":"資料讀取失敗"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(assignments)
}

// createAssignment 處理 POST /api/assignments - 教授端發布新作業
func createAssignment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CourseName       string    `json:"course_name"`
		AssignmentName   string    `json:"assignment_name"`
		TeacherName      string    `json:"teacher_name"`
		TargetStudentIds *[]string `json:"target_student_ids"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("JSON 解析錯誤: %v\n", err)
		http.Error(w, `{"error":"JSON 解析失敗"}`, http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// 驗證必填欄位
	if req.CourseName == "" || req.AssignmentName == "" || req.TeacherName == "" {
		http.Error(w, `{"error":"course_name, assignment_name, teacher_name 為必填"}`, http.StatusBadRequest)
		return
	}

	var finalStudentIds []string
	if req.TargetStudentIds == nil {
		// 若完全沒有提供該欄位，預設為 ["all"]
		finalStudentIds = []string{"all"}
	} else {
		// 若有提供 (即使是空陣列 [])，就使用提供的值
		finalStudentIds = *req.TargetStudentIds
	}

	targetStudentIdsJSON, err := json.Marshal(finalStudentIds)
	if err != nil {
		log.Printf("JSON 編碼錯誤: %v\n", err)
		http.Error(w, `{"error":"資料處理失敗"}`, http.StatusInternalServerError)
		return
	}

	result, err := db.Exec(
		"INSERT INTO assignments (course_name, assignment_name, teacher_name, target_student_ids) VALUES (?, ?, ?, ?)",
		req.CourseName, req.AssignmentName, req.TeacherName, string(targetStudentIdsJSON),
	)
	if err != nil {
		log.Printf("資料庫插入錯誤: %v\n", err)
		http.Error(w, `{"error":"資料庫插入失敗"}`, http.StatusInternalServerError)
		return
	}

	newID, _ := result.LastInsertId()
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "作業發布成功",
		"id":      newID,
	})
}

// handleAssignmentByID 處理 PUT 與 DELETE /api/assignments/{id} - 更新或刪除發布的作業
func handleAssignmentByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete && r.Method != http.MethodPut {
		http.Error(w, `{"error":"僅允許 PUT 或 DELETE 方法"}`, http.StatusMethodNotAllowed)
		return
	}

	// 從 URL 提取 ID
	// 預期路由為: /api/assignments/{id}
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, `{"error":"無效的 URL 格式"}`, http.StatusBadRequest)
		return
	}

	idStr := pathParts[3]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error":"ID 必須是整數"}`, http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodDelete {
		result, err := db.Exec("DELETE FROM assignments WHERE id = ?", id)
		if err != nil {
			log.Printf("資料庫刪除錯誤: %v\n", err)
			http.Error(w, `{"error":"資料庫刪除失敗"}`, http.StatusInternalServerError)
			return
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil || rowsAffected == 0 {
			log.Printf("找不到指定的作業或無變更: ID %d\n", id)
			http.Error(w, `{"error":"找不到指定 ID 的作業或無法刪除"}`, http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "作業已成功刪除",
			"id":      id,
		})
	} else if r.Method == http.MethodPut {
		var req struct {
			CourseName       string   `json:"course_name"`
			AssignmentName   string   `json:"assignment_name"`
			TargetStudentIds []string `json:"target_student_ids"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("JSON 解析錯誤: %v\n", err)
			http.Error(w, `{"error":"JSON 解析失敗"}`, http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		if len(req.TargetStudentIds) == 0 {
			req.TargetStudentIds = []string{"all"}
		}

		targetStudentIdsJSON, err := json.Marshal(req.TargetStudentIds)
		if err != nil {
			log.Printf("JSON 編碼錯誤: %v\n", err)
			http.Error(w, `{"error":"資料處理失敗"}`, http.StatusInternalServerError)
			return
		}

		_, err = db.Exec(
			"UPDATE assignments SET course_name = ?, assignment_name = ?, target_student_ids = ? WHERE id = ?",
			req.CourseName, req.AssignmentName, string(targetStudentIdsJSON), id,
		)
		if err != nil {
			log.Printf("資料庫更新錯誤: %v\n", err)
			http.Error(w, `{"error":"資料庫更新失敗"}`, http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "作業已成功更新",
			"id":      id,
		})
	}
}

// downloadFileHandler 處理 /uploads/ 路由，強制瀏覽器下載檔案
func downloadFileHandler(w http.ResponseWriter, r *http.Request) {
	// 擷取請求的檔案名稱，例如 "/uploads/123.jpg" -> "123.jpg"
	fileName := strings.TrimPrefix(r.URL.Path, "/uploads/")

	// 簡單防範路徑穿越攻擊 (Path Traversal)
	if fileName == "" || strings.Contains(fileName, "..") {
		http.Error(w, `{"error":"無效的檔案路徑"}`, http.StatusBadRequest)
		return
	}

	// 組合出實體檔案的相對路徑
	filePath := filepath.Join(".", "uploads", fileName)

	// 檢查檔案是否存在，避免 serveFile 回傳制式的 404 頁面，而是回傳 JSON 格式錯誤
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		http.Error(w, `{"error":"找不到檔案"}`, http.StatusNotFound)
		return
	}

	// 設定 Header，強制下載行為並指定下載時的預設檔名
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(fileName)))

	// 讓 Go 標準庫接手處理檔案傳輸，包含 MIME 類型辨識與斷點續傳支援
	http.ServeFile(w, r, filePath)
}

// ======================== 主程式進入點 ========================

func main() {
	// ============ 資料庫連接配置 ============
	// 根據你的 MariaDB 設定調整以下參數
	// 注意: root 硬面扱的密码是哦刻製設定的密码
	dsn := "root:111305019@tcp(192.168.1.105:3306)/cloud_assignment_db"
	// 格式: username:password@tcp(host:port)/database
	// 如果 MariaDB 有密碼，改為: root:your_password@tcp(...)

	// 初始化資料庫
	err := initDatabase(dsn)
	if err != nil {
		log.Fatalf("初始化資料庫失敗: %v", err)
	}

	// 確保程式結束時關閉資料庫連接
	defer db.Close()

	// ============ 設定 HTTP 路由 ============
	mux := http.NewServeMux()

	// 註冊 API 端點
	// handleSubmissions 會根據 r.Method 判斷是 GET 或 POST
	mux.HandleFunc("/api/submissions", handleSubmissions)
	mux.HandleFunc("/api/submissions/", updateSubmission)
	mux.HandleFunc("/api/login", loginHandler)
	mux.HandleFunc("/api/users", handleUsers)
	mux.HandleFunc("/api/assignments", handleAssignments)
	mux.HandleFunc("/api/assignments/", handleAssignmentByID)

	// 檔案下載伺服器 - 強制附件下載
	mux.HandleFunc("/uploads/", downloadFileHandler)

	// 使用 CORS 中間件包裝 mux
	handler := corsMiddleware(mux)

	// ============ 啟動 HTTP 伺服器 ============
	port := "0.0.0.0:8080"
	log.Printf("🚀 伺服器已啟動並監聽 0.0.0.0:8080\n")
	log.Printf("可用的端點:\n")
	log.Printf("  GET  /api/submissions      - 撈取所有作業\n")
	log.Printf("  POST /api/submissions      - 新增作業\n")
	log.Printf("  PUT  /api/submissions/{id} - 更新作業成績與狀態\n")
	log.Printf("  POST /api/login            - 使用者登入\n")
	log.Printf("  GET  /api/users            - 撈取所有使用者清單\n")
	log.Printf("  GET  /api/assignments      - 撈取所有發布的作業\n")
	log.Printf("  POST /api/assignments      - 教授發布新作業\n")
	log.Printf("  PUT  /api/assignments/{id} - 更新指定的作業\n")
	log.Printf("  DELETE /api/assignments/{id} - 刪除指定的作業\n")

	err = http.ListenAndServe(port, handler)
	if err != nil {
		log.Fatalf("伺服器啟動失敗: %v", err)
	}
}
