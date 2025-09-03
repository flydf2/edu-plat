package repository

import "github.com/edt-platform/service-edt-plat/services/live-service/internal/model"

// mockStreamRepository 直播流仓库的模拟实现，用于临时解决编译错误
type mockStreamRepository struct {
	// 这里可以添加存储模拟数据的结构
}

// NewMockStreamRepository 创建模拟的直播流仓库实例
func NewMockStreamRepository() StreamRepository {
	return &mockStreamRepository{}
}

// GetStreamByRoomID 根据房间ID获取直播流信息
func (r *mockStreamRepository) GetStreamByRoomID(roomID uint) (*model.LiveRoom, error) {
	// 模拟实现，返回空房间或错误
	return nil, nil
}

// UpdateStreamStatus 更新直播流状态
func (r *mockStreamRepository) UpdateStreamStatus(roomID uint, isLive bool) error {
	// 模拟实现，直接返回nil
	return nil
}

// GetActiveStreams 获取活跃的直播流列表
func (r *mockStreamRepository) GetActiveStreams(limit, offset int) ([]*model.LiveRoom, error) {
	// 模拟实现，返回空列表
	return []*model.LiveRoom{}, nil
}

// GetStreamStats 获取直播流统计信息
func (r *mockStreamRepository) GetStreamStats(roomID uint) (*model.LiveStats, error) {
	// 模拟实现，返回空统计信息
	return nil, nil
}

// CreateRecord 创建流记录
func (r *mockStreamRepository) CreateRecord(record *model.StreamRecord) error {
	// 模拟实现，直接返回nil
	return nil
}
