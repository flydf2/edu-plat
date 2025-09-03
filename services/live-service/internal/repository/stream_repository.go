package repository

import "github.com/edt-platform/service-edt-plat/services/live-service/internal/model"

// StreamRepository 直播流仓库接口
type StreamRepository interface {
	// GetStreamByRoomID 根据房间ID获取直播流信息
	GetStreamByRoomID(roomID uint) (*model.LiveRoom, error)

	// UpdateStreamStatus 更新直播流状态
	UpdateStreamStatus(roomID uint, isLive bool) error

	// GetActiveStreams 获取活跃的直播流列表
	GetActiveStreams(limit, offset int) ([]*model.LiveRoom, error)

	// GetStreamStats 获取直播流统计信息
	GetStreamStats(roomID uint) (*model.LiveStats, error)

	// CreateRecord 创建流记录
	CreateRecord(record *model.StreamRecord) error
}
