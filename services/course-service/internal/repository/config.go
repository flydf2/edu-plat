package repository

import (
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
)

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	OrderServiceDB  string
	UserServiceDB   string
	CourseServiceDB string
}

// NewDatabaseConfig 创建数据库配置实例
func NewDatabaseConfig(cfg config.Config) *DatabaseConfig {
	return &DatabaseConfig{
		OrderServiceDB:  cfg.Database.MySQL.OrderServiceDB,
		UserServiceDB:   cfg.Database.MySQL.UserServiceDB,
		CourseServiceDB: cfg.Database.MySQL.Database,
	}
}

// RepositoryFactory 仓库工厂
type RepositoryFactory struct {
	dbConfig *DatabaseConfig
}

// NewRepositoryFactory 创建仓库工厂实例
func NewRepositoryFactory(cfg config.Config) *RepositoryFactory {
	return &RepositoryFactory{
		dbConfig: NewDatabaseConfig(cfg),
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
