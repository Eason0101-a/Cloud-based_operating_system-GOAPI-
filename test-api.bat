@echo off
REM 雲端作業繳交與評分系統 - API 測試腳本 (Windows)
REM 使用 curl 測試 API 端點

setlocal enabledelayedexpansion

set BASE_URL=http://127.0.0.1:8080
set API_PREFIX=%BASE_URL%/api/submissions

echo ================================
echo 雲端作業繳交系統 - API 測試
echo ================================
echo.

REM 1. 新增作業 (POST)
echo 1^^ 測試 POST /api/submissions - 新增作業
echo ---
curl -X POST "%API_PREFIX%" ^
  -F "student_id=STU001" ^
  -F "course_name=Web 開發" ^
  -F "assignment_name=期末專案" ^
  -F "github_url=https://github.com/user1/web-project" 2>nul
echo.
echo.

REM 2. 新增第二份作業
echo 2^^ 新增第二份作業
echo ---
curl -X POST "%API_PREFIX%" ^
  -F "student_id=STU002" ^
  -F "course_name=Python 程式設計" ^
  -F "assignment_name=作業 1" ^
  -F "github_url=https://github.com/user2/python-hw" 2>nul
echo.
echo.

REM 3. 撈取所有作業 (GET)
echo 3^^ 測試 GET /api/submissions - 撈取所有作業
echo ---
curl "%API_PREFIX%" 2>nul
echo.
echo.

REM 4. 更新作業成績與狀態 (PUT)
echo 4^^ 測試 PUT /api/submissions/1 - 更新作業
echo ---
curl -X PUT "%API_PREFIX%/1" ^
  -H "Content-Type: application/json" ^
  -d "{\"grade\": 95, \"status\": \"已批改\"}" 2>nul
echo.
echo.

REM 5. 更新第二份作業
echo 5^^ 更新第二份作業
echo ---
curl -X PUT "%API_PREFIX%/2" ^
  -H "Content-Type: application/json" ^
  -d "{\"grade\": 88, \"status\": \"已批改\"}" 2>nul
echo.
echo.

REM 6. 再次查詢所有作業
echo 6^^ 最終查詢所有作業
echo ---
curl "%API_PREFIX%" 2>nul
echo.
echo.

echo ================================
echo ✓ 測試完成！
echo ================================
pause
