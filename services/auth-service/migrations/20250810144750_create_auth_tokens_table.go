package migrations

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// CreateAuthTokensTable 创建认证令牌表
func CreateAuthTokensTable(ctx context.Context, db *gorm.DB) error {
	// 定义表结构
	sql := `
CREATE TABLE IF NOT EXISTS auth_tokens (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	user_id BIGINT NOT NULL,
	token_hash VARCHAR(255) NOT NULL,
	token_type ENUM('access', 'refresh') NOT NULL,
	expires_at DATETIME NOT NULL,
	is_active BOOLEAN DEFAULT TRUE,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	deleted_at DATETIME NULL,
	INDEX idx_user_id (user_id),
	INDEX idx_token_hash (token_hash),
	INDEX idx_expires_at (expires_at),
	INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`

	// 执行SQL
	return db.WithContext(ctx).Exec(sql).Error
}

// DropAuthTokensTable 删除认证令牌表（用于回滚）
func DropAuthTokensTable(ctx context.Context, db *gorm.DB) error {
	sql := `DROP TABLE IF EXISTS auth_tokens`
	return db.WithContext(ctx).Exec(sql).Error
}