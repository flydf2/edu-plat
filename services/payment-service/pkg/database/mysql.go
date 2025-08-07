package database

import (
	"fmt"

	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NewMySQLDB 创建MySQL数据库连接
func NewMySQLDB(conf config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		conf.MySQL.Username,
		conf.MySQL.Password,
		conf.MySQL.Host,
		conf.MySQL.Port,
		conf.MySQL.Database,
	)

	DB, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return DB, nil
}
