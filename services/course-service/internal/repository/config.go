package repository

import (
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
)

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	OrderServiceDB  string
	UserServiceDB   string
	CourseServiceDB string
}

// NewDatabaseConfig 创建数据库配置实例
func NewDatabaseConfig() *DatabaseConfig {
	return &DatabaseConfig{
		OrderServiceDB:  "order_service",
		UserServiceDB:   "user_service",
		CourseServiceDB: "course_service",
	}
}

// RepositoryFactory 仓库工厂
type RepositoryFactory struct {
	dbConfig *DatabaseConfig
}

// NewRepositoryFactory 创建仓库工厂实例
func NewRepositoryFactory() *RepositoryFactory {
	return &RepositoryFactory{
		dbConfig: NewDatabaseConfig(),
	}
}

// GetOrderRepository 获取订单仓库
func (f *RepositoryFactory) GetOrderRepository() model.OrderRepository {
	return model.NewOrderRepository(f.dbConfig.OrderServiceDB)
}

// GetUserRepository 获取用户仓库
func (f *RepositoryFactory) GetUserRepository() model.UserRepository {
	return model.NewUserRepository(f.dbConfig.UserServiceDB)
}

// GetDatabaseConfig 获取数据库配置
func (f *RepositoryFactory) GetDatabaseConfig() *DatabaseConfig {
	return f.dbConfig
}
