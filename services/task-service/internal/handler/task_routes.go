package handler

import (
	"github.com/flydf2/edu-plat/services/task-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

// TaskRoutes 定义任务相关的路由
func (h *TaskHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	tasks := router.Group("/tasks")
	{
		// 公开接口
		tasks.GET("", h.GetTaskList)
		tasks.GET("/:id", h.GetTask)
		tasks.GET("/search", h.SearchTasks)
		tasks.GET("/recommend", h.GetRecommendations)
		tasks.GET("/popular", h.GetPopularTasks)
		tasks.GET("/stats", h.GetTaskStats)

		// 需要认证的路由
		tasks.Use(authMiddleware.JWTAuth())
		{
			tasks.POST("", h.CreateTask)
			tasks.PUT("/:id", h.UpdateTask)
			tasks.DELETE("/:id", h.DeleteTask)
			tasks.POST("/:id/status", h.UpdateTaskStatus)
			tasks.GET("/my", h.GetMyTasks)
			tasks.POST("/batch", h.BatchUpdateTaskStatus)

			// 检查接单资格
			tasks.GET("/:id/eligibility", h.CheckEligibility)

			// 教师任务统计
			teacher := tasks.Group("/teacher")
			{
				teacher.GET("/stats", h.GetTeacherTaskStats)
			}

			// 教师学生任务
			tasks.GET("/teachers/:teacher_id/students/:student_id", h.GetTeacherStudentTasks)

			// 任务草稿相关路由
			drafts := tasks.Group("/drafts")
			{
				drafts.POST("", h.SaveTaskDraft)
				drafts.GET("", h.ListTaskDrafts)
				drafts.GET("/:id", h.GetTaskDraft)
				drafts.DELETE("/:id", h.DeleteTaskDraft)
			}

			// 任务模板相关路由
			templates := tasks.Group("/templates")
			{
				templates.POST("", h.SaveTaskTemplate)
				templates.GET("", h.ListTaskTemplates)
				templates.GET("/:id", h.GetTaskTemplate)
				templates.DELETE("/:id", h.DeleteTaskTemplate)
			}

			// 任务复制和从模板创建
			tasks.POST("/copy", h.CopyTask)
			tasks.POST("/from-template", h.CreateTaskFromTemplate)
		}
	}

	// 管理员路由（单独定义，避免中间件重复执行）
	admin := router.Group("/tasks/admin")
	admin.Use(authMiddleware.AdminAuth())
	{
		// 获取所有任务（管理员）
		admin.GET("", h.GetAllTasks)
		// 管理员更新任意任务状态
		admin.POST("/:id/status", h.AdminUpdateTaskStatus)
		// 管理员删除任意任务
		admin.DELETE("/:id", h.AdminDeleteTask)
		// 管理员批量操作任务
		admin.POST("/batch", h.AdminBatchUpdateTaskStatus)
	}
}

// RegisterTaskRoutes 注册任务路由的便捷函数
func RegisterTaskRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware, taskHandler *TaskHandler) {
	taskHandler.RegisterRoutes(router, authMiddleware)
}
