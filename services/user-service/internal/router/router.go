package router

import (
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

	// 公共路由组
	public := r.Group("/api/v1")
	{
		// 用户注册
		public.POST("/users/register", userHandler.Register)
		// 用户登录
		public.POST("/users/login", userHandler.Login)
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
		auth.POST("/teachers/:id/certification", teacherHandler.Certification)
		auth.GET("/teachers/:id/profile", teacherHandler.GetTeacherProfile)
		auth.PUT("/teachers/:id/profile", teacherHandler.UpdateTeacherProfile)
		auth.GET("/teachers", teacherHandler.ListTeachers)
		auth.PUT("/teachers/:id/verification", teacherHandler.UpdateTeacherVerificationStatus)
		auth.GET("/teachers/:id", teacherHandler.GetTeacherByID)

		// 教师课程统计相关路由
		auth.POST("/teachers/:teacher_id/course-stats", func(c *gin.Context) {
			c.JSON(http.StatusNotImplemented, gin.H{"message": "课程统计功能开发中"})
		})
		auth.GET("/teachers/:teacher_id/course-stats", func(c *gin.Context) {
			c.JSON(http.StatusNotImplemented, gin.H{"message": "课程统计功能开发中"})
		})
		auth.PUT("/course-stats/:id", func(c *gin.Context) {
			c.JSON(http.StatusNotImplemented, gin.H{"message": "课程统计功能开发中"})
		})
		auth.DELETE("/course-stats/:id", func(c *gin.Context) {
			c.JSON(http.StatusNotImplemented, gin.H{"message": "课程统计功能开发中"})
		})
		auth.GET("/course-stats/:id", func(c *gin.Context) {
			c.JSON(http.StatusNotImplemented, gin.H{"message": "课程统计功能开发中"})
		})

		// 学生相关路由
		auth.GET("/students/:id/profile", studentHandler.GetStudentProfile)
		auth.PUT("/students/:id/profile", studentHandler.UpdateStudentProfile)
		auth.GET("/students", studentHandler.ListStudents)
	}

	return r
}
