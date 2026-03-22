package dao

import (
	"strings"

	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/model/entity"
	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/store"
	"gorm.io/gorm"
)

// ConfigDAO 配置数据访问对象
type ConfigDAO struct {
	db *gorm.DB
}

// NewConfigDAO 创建配置DAO实例
func NewConfigDAO() *ConfigDAO {
	return &ConfigDAO{
		db: store.GetDB(),
	}
}

// GetOllamaServers 从数据库中获取Ollama服务器配置
func (c *ConfigDAO) GetOllamaServers() []string {
	if c.db == nil {
		return nil
	}

	var config entity.Config
	result := c.db.Where("name = ?", "ollama_servers").First(&config)
	if result.Error != nil {
		return nil
	}

	// 解析配置值
	value, ok := config.Value.(string)
	if !ok {
		return nil
	}

	return strings.Split(value, ",")
}

// GetOllamaModels 从数据库中获取Ollama模型配置
func (c *ConfigDAO) GetOllamaModels() []string {
	if c.db == nil {
		return nil
	}

	var config entity.Config
	result := c.db.Where("name = ?", "ollama_models").First(&config)
	if result.Error != nil {
		return nil
	}

	// 解析配置值
	value, ok := config.Value.(string)
	if !ok {
		return nil
	}

	return strings.Split(value, ",")
}

// GetOllamaSpecialModels 从数据库中获取Ollama特殊模型配置
func (c *ConfigDAO) GetOllamaSpecialModels() []string {
	if c.db == nil {
		return nil
	}

	var config entity.Config
	result := c.db.Where("name = ?", "ollama_special_models").First(&config)
	if result.Error != nil {
		return nil
	}

	// 解析配置值
	value, ok := config.Value.(string)
	if !ok {
		return nil
	}

	return strings.Split(value, ",")
}

// GetOllamaConfig 从数据库中获取完整的Ollama配置
func (c *ConfigDAO) GetOllamaConfig() ([]string, []string, []string) {
	servers := c.GetOllamaServers()
	models := c.GetOllamaModels()
	specialModels := c.GetOllamaSpecialModels()

	// 检查是否所有配置都获取成功
	if servers == nil || models == nil || specialModels == nil {
		return nil, nil, nil
	}

	return servers, models, specialModels
}
