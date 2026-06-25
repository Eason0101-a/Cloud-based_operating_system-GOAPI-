#!/bin/bash

# 雲端作業繳交與評分系統 - API 測試腳本
# 使用 curl 測試 API 端點

BASE_URL="http://127.0.0.1:8080"
API_PREFIX="$BASE_URL/api/submissions"

echo "================================"
echo "雲端作業繳交系統 - API 測試"
echo "================================"
echo ""

# 1. 新增作業 (POST)
echo "1️⃣  測試 POST /api/submissions - 新增作業"
echo "---"
RESPONSE=$(curl -X POST "$API_PREFIX" \
  -H "Content-Type: application/json" \
  -d '{
    "student_id": "STU001",
    "course_name": "Web 開發",
    "assignment_name": "期末專案",
    "github_url": "https://github.com/user1/web-project"
  }' 2>/dev/null)

echo "$RESPONSE" | jq .
FIRST_ID=$(echo "$RESPONSE" | jq -r '.id')
echo ""

# 2. 新增第二份作業
echo "2️⃣  新增第二份作業"
echo "---"
RESPONSE=$(curl -X POST "$API_PREFIX" \
  -H "Content-Type: application/json" \
  -d '{
    "student_id": "STU002",
    "course_name": "Python 程式設計",
    "assignment_name": "作業 1",
    "github_url": "https://github.com/user2/python-hw"
  }' 2>/dev/null)

echo "$RESPONSE" | jq .
SECOND_ID=$(echo "$RESPONSE" | jq -r '.id')
echo ""

# 3. 撈取所有作業 (GET)
echo "3️⃣  測試 GET /api/submissions - 撈取所有作業"
echo "---"
curl -s "$API_PREFIX" | jq .
echo ""

# 4. 更新作業成績與狀態 (PUT)
echo "4️⃣  測試 PUT /api/submissions/$FIRST_ID - 更新作業"
echo "---"
curl -X PUT "$API_PREFIX/$FIRST_ID" \
  -H "Content-Type: application/json" \
  -d '{
    "grade": 95,
    "status": "已批改"
  }' 2>/dev/null | jq .
echo ""

# 5. 更新第二份作業
echo "5️⃣  更新第二份作業"
echo "---"
curl -X PUT "$API_PREFIX/$SECOND_ID" \
  -H "Content-Type: application/json" \
  -d '{
    "grade": 88,
    "status": "已批改"
  }' 2>/dev/null | jq .
echo ""

# 6. 再次查詢所有作業
echo "6️⃣  最終查詢所有作業"
echo "---"
curl -s "$API_PREFIX" | jq .
echo ""

echo "================================"
echo "✅ 測試完成！"
echo "================================"
