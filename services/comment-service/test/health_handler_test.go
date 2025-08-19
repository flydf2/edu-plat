package test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/handler"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHealthHandler(t *testing.T) {
	// 创建测试路由器
	router := gin.Default()

	// 初始化健康检查处理器
	healthHandler := handler.NewHealthHandler()
	// 注册路由
	healthHandler.RegisterRoutes(router.Group("/api/v1"))

	// 创建测试请求
	req, err := http.NewRequest("GET", "/api/v1/health", nil)
	assert.NoError(t, err)

	// 记录响应
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"status":"UP","message":"Comment service is running normally"}`, w.Body.String())

	// 测试另一个健康检查端点
	req, err = http.NewRequest("GET", "/api/v1/courses/health", nil)
	assert.NoError(t, err)

	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"status":"UP","message":"Comment service is running normally"}`, w.Body.String())
}