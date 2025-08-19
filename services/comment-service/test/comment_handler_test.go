package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// 为了简化测试，我们创建一个辅助函数来设置测试环境
func setupTest(t *testing.T) (*gin.Engine, *gorm.DB, *middleware.AuthMiddleware, *config.JWTConfig) {
	// 创建内存数据库
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	assert.NoError(t, err)

	// 迁移表结构
	err = db.AutoMigrate(&model.Comment{}, &model.RatingSummary{})
	if err != nil {
		// 如果是索引已存在的错误，我们可以忽略它
		if !strings.Contains(err.Error(), "index idx_course_id already exists") {
			assert.NoError(t, err)
		}
	}

	// 创建测试用的JWT配置
	jwtConfig := &config.JWTConfig{
		Secret:    "test-secret",
		ExpiresIn: 24 * time.Hour,
		SkipPaths: []string{},
	}

	// 创建认证中间件
	authMiddleware := middleware.NewAuthMiddleware(jwtConfig)

	// 创建路由器
	router := gin.Default()

	return router, db, authMiddleware, jwtConfig
}

// 生成测试用JWT
func generateTestToken(userID int64, jwtSecret string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

// 测试创建评论
func TestCreateComment(t *testing.T) {
	router, db, authMiddleware, jwtConfig := setupTest(t)

	// 注意：在这个测试中，我们不提前插入评论数据，因为我们要测试创建评论的功能

	// 插入测试数据
	comment := model.Comment{
		CourseID: 1,
		UserID:   1,
		Content:  "测试评论1",
		Rating:   4.5,
	}
	db.Create(&comment)

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 生成测试token
	token, err := generateTestToken(1, jwtConfig.Secret)
	assert.NoError(t, err)

	// 创建测试评论
	newComment := model.Comment{
		CourseID: 1,
		UserID:   1,
		Content:  "测试评论内容",
		Rating:   4.5,
	}

	// 转换为JSON
	var jsonData []byte
	var marshalErr error
	jsonData, marshalErr = json.Marshal(newComment)
	assert.NoError(t, marshalErr)
	t.Log("Request body:", string(jsonData))

	// 创建测试请求
	req, err := http.NewRequest("POST", "/api/v1/comments", bytes.NewBuffer(jsonData))
	assert.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	t.Log("Request headers:", req.Header)

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 打印响应信息
	t.Log("Response status code:", w.Code)
	t.Log("Response headers:", w.Header())
	responseBody := w.Body.String()
	t.Log("Response body:", responseBody)

	// 验证响应
	assert.Equal(t, http.StatusCreated, w.Code)

	// 解析响应体
	var response struct {
		Code    int         `json:"code"`
		Message string      `json:"message"`
		Data    interface{} `json:"data"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// 验证响应内容
	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "success", response.Message)

	// 解析数据字段
	data := response.Data.(map[string]interface{})
	assert.Equal(t, float64(1), data["course_id"])
	assert.Equal(t, "测试评论内容", data["content"])
	assert.Equal(t, 4.5, data["rating"])
	assert.Equal(t, float64(1), data["user_id"])
}

// 测试获取课程评论
func TestGetCommentsByCourseID(t *testing.T) {
	router, db, authMiddleware, _ := setupTest(t)

	// 插入测试数据
	comment := model.Comment{
		CourseID: 1,
		UserID:   1,
		Content:  "测试评论1",
		Rating:   5,
	}
	err := db.Create(&comment).Error
	assert.NoError(t, err)
	if err == nil {
		t.Log("Successfully inserted test comment with ID:", comment.ID)
	}

	// 验证数据是否已插入
	var insertedComment model.Comment
	db.First(&insertedComment, comment.ID)
	assert.Equal(t, "测试评论1", insertedComment.Content)
	t.Log("Retrieved comment from database:", insertedComment)

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 创建测试请求
	req, err := http.NewRequest("GET", "/api/v1/comments/course/1?page=1&page_size=10", nil)
	assert.NoError(t, err)

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 打印响应信息
	t.Log("Response status code:", w.Code)
	responseBody := w.Body.String()
	t.Log("Response body:", responseBody)

	// 解析响应体前先检查是否为空
	if len(responseBody) == 0 {
		t.Error("Response body is empty")
		return
	}

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应体
	var response struct {
		Code int    `json:"code"`
		Message string `json:"message"`
		Data struct {
			List []*model.Comment `json:"list"`
			Total int64        `json:"total"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &response)

	// 验证数据
	assert.Equal(t, 3, len(response.Data.List))
	assert.Equal(t, int64(3), response.Data.Total)
	assert.Equal(t, "测试评论1", response.Data.List[0].Content)
}

// 测试获取评论详情
func TestGetCommentByID(t *testing.T) {
	router, db, authMiddleware, _ := setupTest(t)

	// 插入测试数据
	comment := model.Comment{
		CourseID:  1,
		UserID:    1,
		Content:   "测试评论",
		Rating:    5,
	}
	err := db.Create(&comment).Error
	assert.NoError(t, err)
	if err == nil {
		t.Log("Successfully inserted test comment with ID:", comment.ID)
	}

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 创建测试请求，使用实际生成的ID
	req, err := http.NewRequest("GET", fmt.Sprintf("/api/v1/comments/%d", comment.ID), nil)
	assert.NoError(t, err)

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 打印响应信息
	t.Log("Response status code:", w.Code)
	responseBody := w.Body.String()
	t.Log("Response body:", responseBody)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应体
	var response struct {
		Code int    `json:"code"`
		Message string `json:"message"`
		Data *model.Comment `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &response)

	// 验证数据
	assert.NotNil(t, response.Data)
	assert.Equal(t, comment.ID, response.Data.ID)
	assert.Equal(t, "测试评论", response.Data.Content)
}

// 测试获取用户评论
func TestGetCommentsByUserID(t *testing.T) {
	router, db, authMiddleware, jwtConfig := setupTest(t)

	// 插入测试数据
comment := model.Comment{
	CourseID:  1,
	UserID:    1,
	Content:   "测试评论1",
	Rating:    5,
}
if err := db.Create(&comment).Error; err != nil {
	t.Fatalf("Failed to insert test comment: %v", err)
}
	t.Logf("Successfully inserted test comment with ID: %d", comment.ID)

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 生成测试token
	token, err := generateTestToken(1, jwtConfig.Secret)
	assert.NoError(t, err)

	// 创建测试请求
req, err := http.NewRequest("GET", "/api/v1/comments/user?page=1&page_size=10", nil)
assert.NoError(t, err)
req.Header.Set("Authorization", "Bearer "+token)

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 打印响应体
t.Logf("Response body: %s", w.Body.String())

// 解析响应体
var response struct {
	Code int `json:"code"`
	Message  string `json:"message"`
	Data struct {
		List []*model.Comment `json:"list"`
		Total int64 `json:"total"`
	} `json:"data"`
}
json.Unmarshal(w.Body.Bytes(), &response)

// 打印解析后的数据
t.Logf("Parsed response: list length=%d, total=%d", len(response.Data.List), response.Data.Total)

// 验证数据
assert.Greater(t, len(response.Data.List), 0, "Expected at least 1 comment, got %d", len(response.Data.List))
assert.Greater(t, response.Data.Total, int64(0), "Expected total > 0, got %d", response.Data.Total)

// 检查是否包含我们刚插入的评论
found := false
for _, c := range response.Data.List {
	if c.Content == "测试评论1" {
		found = true
		break
	}
}
assert.True(t, found, "Test comment not found in response")
}

// 测试更新评论
func TestUpdateComment(t *testing.T) {
	router, db, authMiddleware, jwtConfig := setupTest(t)

	// 插入测试数据
	comment := model.Comment{
		ID:        1,
		CourseID:  1,
		UserID:    1,
		Content:   "测试评论",
		Rating:    5,
	}
	db.Create(&comment)

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 生成测试token
	token, err := generateTestToken(1, jwtConfig.Secret)
	assert.NoError(t, err)

	// 准备更新数据
	updatedComment := model.Comment{
		ID:        1,
		Content:   "更新后的评论",
		Rating:    4,
	}

	// 转换为JSON
	jsonData, err := json.Marshal(updatedComment)
	assert.NoError(t, err)

	// 创建测试请求
	req, err := http.NewRequest("PUT", "/api/v1/comments/1", bytes.NewBuffer(jsonData))
	assert.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 验证数据库中的数据是否已更新
	var updated model.Comment
	db.First(&updated, 1)
	assert.Equal(t, "更新后的评论", updated.Content)
	assert.Equal(t, 4.0, updated.Rating)
}

// 测试删除评论
func TestDeleteComment(t *testing.T) {
	router, db, authMiddleware, jwtConfig := setupTest(t)

	// 插入测试数据
	comment := model.Comment{
		ID:        1,
		CourseID:  1,
		UserID:    1,
		Content:   "测试评论",
		Rating:    5,
	}
	db.Create(&comment)

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 生成测试token
	token, err := generateTestToken(1, jwtConfig.Secret)
	assert.NoError(t, err)

	// 创建测试请求
	req, err := http.NewRequest("DELETE", "/api/v1/comments/1", nil)
	assert.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 验证数据库中的数据是否已删除
	var count int64
	db.Model(&model.Comment{}).Count(&count)
	assert.Equal(t, int64(0), count)
}

// 测试创建回复
func TestCreateReply(t *testing.T) {
	router, db, authMiddleware, jwtConfig := setupTest(t)

	// 插入测试数据（父评论）
	parentComment := model.Comment{
		ID:        1,
		CourseID:  1,
		UserID:    1,
		Content:   "测试评论",
		Rating:    5,
	}
	db.Create(&parentComment)

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 生成测试token
	token, err := generateTestToken(2, jwtConfig.Secret)
	assert.NoError(t, err)

	// 准备回复数据
	reply := model.Comment{
		CourseID:  1,
		UserID:    2,
		Content:   "测试回复",
		ParentID:  1,
	}

	// 转换为JSON
	jsonData, err := json.Marshal(reply)
	assert.NoError(t, err)

	// 创建测试请求
req, err := http.NewRequest("POST", "/api/v1/comments/replies", bytes.NewBuffer(jsonData))
	assert.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusCreated, w.Code)

	// 验证数据库中是否有回复数据
	var replies []model.Comment
	db.Where("parent_id = ?", 1).Find(&replies)
	assert.Equal(t, 1, len(replies))
	assert.Equal(t, "测试回复", replies[0].Content)
}

// 测试获取评论回复
func TestGetRepliesByCommentID(t *testing.T) {
	router, db, authMiddleware, _ := setupTest(t)

	// 插入测试数据（父评论和回复）
	parentComment := model.Comment{
		ID:        1,
		CourseID:  1,
		UserID:    1,
		Content:   "测试评论",
		Rating:    5,
	}
	db.Create(&parentComment)

	reply := model.Comment{
		ID:        2,
		CourseID:  1,
		UserID:    2,
		Content:   "测试回复",
		ParentID:  1,
	}
	db.Create(&reply)

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 创建测试请求
	req, err := http.NewRequest("GET", "/api/v1/comments/1/replies?page=1&page_size=10", nil)
	assert.NoError(t, err)

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应体
	var response struct {
		Code int    `json:"code"`
		Message string `json:"message"`
		Data struct {
			List []*model.Comment `json:"list"`
			Total int64        `json:"total"`
		} `json:"data"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// 验证数据
	assert.Equal(t, 1, len(response.Data.List))
	assert.Equal(t, int64(1), response.Data.Total)
	assert.Equal(t, int64(2), response.Data.List[0].ID)
	assert.Equal(t, "测试回复", response.Data.List[0].Content)
}

// 测试获取带回复的课程评论
func TestGetCommentsWithRepliesByCourseID(t *testing.T) {
	router, db, authMiddleware, _ := setupTest(t)

	// 插入测试数据（评论和回复）
	comment := model.Comment{
		ID:        1,
		CourseID:  1,
		UserID:    1,
		Content:   "测试评论",
		Rating:    5,
	}
	db.Create(&comment)

	reply := model.Comment{
		ID:        2,
		CourseID:  1,
		UserID:    2,
		Content:   "测试回复",
		ParentID:  1,
	}
	db.Create(&reply)

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 创建测试请求
	req, err := http.NewRequest("GET", "/api/v1/comments/course/1/with-replies?page=1&page_size=10", nil)
	assert.NoError(t, err)

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应体
	var response struct {
		Code int           `json:"code"`
		Msg  string        `json:"msg"`
		Data []*model.Comment `json:"data"`
		Total int64        `json:"total"`
	}
	json.Unmarshal(w.Body.Bytes(), &response)

	// 验证数据
	assert.Equal(t, 1, len(response.Data))
	assert.Equal(t, int64(1), response.Total)
	assert.Equal(t, int64(1), response.Data[0].ID)
	assert.Equal(t, 1, len(response.Data[0].Replies))
	assert.Equal(t, "测试回复", response.Data[0].Replies[0].Content)
}

// 测试获取课程评分
func TestGetCourseRating(t *testing.T) {
	router, db, authMiddleware, _ := setupTest(t)

	// 插入测试数据（评论和评分汇总）
	comment1 := model.Comment{
		CourseID:  1,
		UserID:    1,
		Content:   "测试评论1",
		Rating:    5,
	}
	comment2 := model.Comment{
		CourseID:  1,
		UserID:    2,
		Content:   "测试评论2",
		Rating:    4,
	}
	db.Create(&comment1)
	db.Create(&comment2)

	ratingSummary := model.RatingSummary{
		CourseID:    1,
		Average:     4.5,
		Count:       2,
		FiveStar:    1,
		FourStar:    1,
		ThreeStar:   0,
		TwoStar:     0,
		OneStar:     0,
	}
	db.Create(&ratingSummary)

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 创建测试请求
	req, err := http.NewRequest("GET", "/api/v1/comments/course/1/rating", nil)
	assert.NoError(t, err)

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应体
	var response struct {
		Code int              `json:"code"`
		Msg  string           `json:"msg"`
		Data *model.RatingSummary `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &response)

	// 验证数据
	assert.Equal(t, int64(1), response.Data.CourseID)
	assert.Equal(t, 4.5, response.Data.Average)
	assert.Equal(t, int64(2), response.Data.Count)
}

// 测试无效评论ID错误处理
func TestInvalidCommentID(t *testing.T) {
	router, db, authMiddleware, _ := setupTest(t)

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 创建测试请求
	req, err := http.NewRequest("GET", "/api/v1/comments/999", nil)
	assert.NoError(t, err)

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusNotFound, w.Code)

	// 解析响应体
	var response struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	json.Unmarshal(w.Body.Bytes(), &response)

	// 验证数据
	assert.Equal(t, "评论不存在", response.Msg)
}

// 测试未授权访问错误处理
func TestUnauthorizedAccess(t *testing.T) {
	router, db, authMiddleware, _ := setupTest(t)

	// 初始化存储层和服务层
	commentRepo := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepo)

	// 注册路由
	commentHandler := handler.NewCommentHandler(commentService)
	commentHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 创建测试请求（不带token）
	req, err := http.NewRequest("POST", "/api/v1/comments", bytes.NewBuffer([]byte("{}")))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// 解析响应体
	var response struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	json.Unmarshal(w.Body.Bytes(), &response)

	// 验证数据
	assert.Equal(t, "未授权访问", response.Msg)
}