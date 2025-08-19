package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/router"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/user-service/pkg/database"
	"github.com/edt-platform/service-edt-plat/services/user-service/pkg/logger"
	"github.com/edt-platform/service-edt-plat/services/user-service/pkg/redis"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// 测试环境配置
var (
	cfg        *config.Config
	db         *gorm.DB
	redisClient *redis.Client
	router     *gin.Engine
)

// TestMain 测试主函数，用于初始化测试环境
func TestMain(m *testing.M) {
	// 加载配置
	var err error
	cfg, err = config.LoadConfig("../../configs/config.yaml")
	if err != nil {
		logger.Fatalf("Failed to load configuration: %v", err)
	}

	// 初始化日志
	logger.InitLogger("DEBUG", "text", "stdout")

	// 初始化数据库
	db, err = database.InitMySQL(cfg.Database)
	if err != nil {
		logger.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close(db)

	// 初始化Redis
	redisClient, err = redis.InitRedis(cfg.Redis)
	if err != nil {
		logger.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer redis.Close(redisClient)

	// 迁移数据库（创建测试表）
	db.AutoMigrate(model.User{}, model.TeacherProfile{}, model.StudentProfile{})

	// 初始化仓库
	userRepo := repository.NewUserRepository(db)
	teacherRepo := repository.NewTeacherRepository(db)
	studentRepo := repository.NewStudentRepository(db)

	// 初始化服务
	userService := service.NewUserService(userRepo, teacherRepo, studentRepo, redisClient)

	// 初始化路由
	router = router.InitRouter(cfg, userService)

	// 运行测试
	code := m.Run()

	// 清理数据库
	db.DropTable(model.User{}, model.TeacherProfile{}, model.StudentProfile{})

	// 退出
	logger.Info("Test completed")
	os.Exit(code)
}

// TestRegister 测试用户注册
func TestRegister(t *testing.T) {
	// 测试数据
	testCases := []struct {
		name           string
		username       string
		email          string
		password       string
		phone          string
		role           string
		expectedStatus int
		expectedError  bool
	}{
		{
			name:           "正常注册",
			username:       "testuser",
			email:          "test@example.com",
			password:       "password123",
			phone:          "13800138000",
			role:           "student",
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:           "用户名太短",
			username:       "ab",
			email:          "test2@example.com",
			password:       "password123",
			phone:          "13800138001",
			role:           "student",
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name:           "邮箱格式错误",
			username:       "testuser3",
			email:          "invalidemail",
			password:       "password123",
			phone:          "13800138002",
			role:           "student",
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 创建请求体
			reqBody := map[string]interface{}{
				"username": tc.username,
				"email":    tc.email,
				"password": tc.password,
				"phone":    tc.phone,
				"role":     tc.role,
			}
			jsonBody, _ := json.Marshal(reqBody)

			// 创建请求
			req, err := http.NewRequest("POST", "/users/register", bytes.NewBuffer(jsonBody))
			if err != nil {
				t.Fatalf("创建请求失败: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")

			// 发送请求
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// 检查响应状态码
			if w.Code != tc.expectedStatus {
				t.Errorf("期望状态码 %d，实际得到 %d", tc.expectedStatus, w.Code)
			}

			// 解析响应体
			var response map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("解析响应失败: %v", err)
			}

			// 检查是否有错误
			if tc.expectedError {
				if _, ok := response["error"]; !ok {
					t.Error("期望有错误信息，但未找到")
				}
			} else {
				if data, ok := response["data"]; ok {
					userData := data.(map[string]interface{})
					if userData["username"] != tc.username {
						t.Errorf("期望用户名 %s，实际得到 %s", tc.username, userData["username"])
					}
					if userData["email"] != tc.email {
						t.Errorf("期望邮箱 %s，实际得到 %s", tc.email, userData["email"])
					}
					if userData["role"] != tc.role {
						t.Errorf("期望角色 %s，实际得到 %s", tc.role, userData["role"])
					}
				} else {
					t.Error("期望有数据，但未找到")
				}
			}
		})
	}
}

// TestLogin 测试用户登录
func TestLogin(t *testing.T) {
	// 先注册一个用户
	username := "testlogin"
	email := "login@example.com"
	password := "password123"

	// 注册用户
	registerReq := map[string]interface{}{
		"username": username,
		"email":    email,
		"password": password,
		"phone":    "13800138003",
		"role":     "student",
	}
	jsonRegister, _ := json.Marshal(registerReq)
	req, _ := http.NewRequest("POST", "/users/register", bytes.NewBuffer(jsonRegister))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 测试数据
	testCases := []struct {
		name           string
		username       string
		password       string
		expectedStatus int
		expectedError  bool
	}{
		{
			name:           "正常登录",
			username:       username,
			password:       password,
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:           "用户名错误",
			username:       "nonexistent",
			password:       password,
			expectedStatus: http.StatusUnauthorized,
			expectedError:  true,
		},
		{
			name:           "密码错误",
			username:       username,
			password:       "wrongpassword",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 创建请求体
			reqBody := map[string]interface{}{
				"username": tc.username,
				"password": tc.password,
			}
			jsonBody, _ := json.Marshal(reqBody)

			// 创建请求
			req, err := http.NewRequest("POST", "/users/login", bytes.NewBuffer(jsonBody))
			if err != nil {
				t.Fatalf("创建请求失败: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")

			// 发送请求
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// 检查响应状态码
			if w.Code != tc.expectedStatus {
				t.Errorf("期望状态码 %d，实际得到 %d", tc.expectedStatus, w.Code)
			}

			// 解析响应体
			var response map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("解析响应失败: %v", err)
			}

			// 检查是否有错误
			if tc.expectedError {
				if _, ok := response["error"]; !ok {
					t.Error("期望有错误信息，但未找到")
				}
			} else {
				if data, ok := response["data"]; ok {
					dataMap := data.(map[string]interface{})
					if _, ok := dataMap["token"]; !ok {
						t.Error("期望有token，但未找到")
					}
					if userData, ok := dataMap["user"]; ok {
						userMap := userData.(map[string]interface{})
						if userMap["username"] != tc.username {
							t.Errorf("期望用户名 %s，实际得到 %s", tc.username, userMap["username"])
						}
					}
				} else {
					t.Error("期望有数据，但未找到")
				}
			}
		})
	}
}