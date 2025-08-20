package di

import (
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/service"
	"gorm.io/gorm"
)

// Container 依赖注入容器
type Container struct {
	DB *gorm.DB

	// Repositories
	TaskRepository        repository.TaskRepository
	ApplicationRepository repository.ApplicationRepository

	// Services
	TaskService        service.TaskService
	ApplicationService service.ApplicationService

	// Handlers
	TaskHandler        *handler.TaskHandler
	ApplicationHandler *handler.ApplicationHandler

	HealthHandler *handler.HealthHandler
}

// NewContainer 创建依赖注入容器
func NewContainer(db *gorm.DB) *Container {
	c := &Container{DB: db}
	c.init()
	return c
}

// init 初始化依赖
func (c *Container) init() {
	c.HealthHandler = handler.NewHealthHandler()
	// 初始化仓库
	c.TaskRepository = repository.NewTaskRepository(c.DB)
	c.ApplicationRepository = repository.NewApplicationRepository(c.DB)

	// 初始化服务
	c.TaskService = service.NewTaskService(c.TaskRepository, c.ApplicationRepository)
	c.ApplicationService = service.NewApplicationService(c.ApplicationRepository, c.TaskRepository)

	// 初始化处理器
	c.TaskHandler = handler.NewTaskHandler(c.TaskService)
	c.ApplicationHandler = handler.NewApplicationHandler(c.ApplicationService)

}
