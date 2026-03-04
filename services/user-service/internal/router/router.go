package router

import (
	"net/http"
	"time"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/service"
	"github.com/gin-gonic/gin"
)

// InitRouter 初始化路由
func InitRouter(cfg *config.Config, userService service.UserService, teacherService service.TeacherService, studentService service.StudentService) *gin.Engine {
	// 创建路由引擎
	r := gin.Default()

	// 初始化处理器
	userHandler := handler.NewUserHandler(userService)
	teacherHandler := handler.NewTeacherHandler(teacherService)
	studentHandler := handler.NewStudentHandler(studentService)
	// 这里需要注入teacherCourseStatsService，但目前缺少相关依赖，暂时注释
	// teacherCourseStatsHandler := handler.NewTeacherCourseStatsHandler(teacherCourseStatsService)

	// 注册中间件
	r.Use(gin.Recovery())
	// 跨域中间件
	// if cfg.Server.Mode == "dev" {
	r.Use(middleware.Cors())
	// }

	// 健康检查端点
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Format(time.RFC3339),
			"version":   "1.0.0",
		})
	})

	// 公共路由组
	public := r.Group("/api/v1")
	{
		// 用户注册
		public.POST("/users/register", userHandler.Register)
		// 用户登录
		public.POST("/users/login", userHandler.Login)
		// 教师列表
		public.GET("/teachers", teacherHandler.ListTeachers)
		// 教师详情
		public.GET("/teachers/:id", teacherHandler.GetTeacherByID)
		public.GET("/teachers/:id/profile", teacherHandler.GetTeacherProfile)

	}

	// 需要认证的路由组
	auth := r.Group("/api/v1")
	auth.Use(middleware.Auth(cfg))
	{
		// 获取登录用户信息
		auth.GET("/users/profile", userHandler.GetUserProfile)
		// 用户信息
		auth.GET("/users/:id", userHandler.GetUserInfo)
		auth.PUT("/users/:id", userHandler.UpdateUserInfo)
		auth.POST("/users/:id/avatar", userHandler.UploadAvatar)
		auth.DELETE("/users/:id", userHandler.DeleteUser)
		auth.GET("/users", userHandler.ListUsers)

		// 教师相关路由
		auth.POST("/teachers/certification", teacherHandler.Certification)
		auth.PUT("/teachers/:id/profile", teacherHandler.UpdateTeacherProfile)
		auth.PUT("/teachers/:id/verification", teacherHandler.UpdateTeacherVerificationStatus)
		auth.GET("/teachers/certifications/pending", teacherHandler.GetPendingTeacherCertifications)
		// 老师和学生关联管理
		auth.POST("/teachers/:id/students", teacherHandler.AddStudent)
		auth.DELETE("/teachers/:id/students/:studentId", teacherHandler.RemoveStudent)
		auth.PUT("/teachers/:id/students/:studentId/status", teacherHandler.UpdateStudentRelationStatus)

		// 学生相关路由
		auth.GET("/students/:id/profile", studentHandler.GetStudentProfile)
		auth.PUT("/students/:id/profile", studentHandler.UpdateStudentProfile)
		auth.GET("/students", studentHandler.ListStudents)
		// 根据老师ID获取学生列表
		auth.GET("/teachers/:id/students", studentHandler.ListStudentsByTeacherID)
	}

	return r
}
