package repository

import (
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"gorm.io/gorm"
)

// LiveViewerRepository 直播观看记录仓库接口
type LiveViewerRepository interface {
	Create(viewer *model.LiveViewer) error
	GetByRoomAndUser(roomID string, userID uint) (*model.LiveViewer, error)
	Update(viewer *model.LiveViewer) error
	GetActiveViewers(roomID string) ([]*model.LiveViewer, error)
	GetViewerCount(roomID string) (int64, error)
	GetRoomViewers(roomID string, page, pageSize int) ([]*model.LiveViewer, int64, error)
	UpdateActiveStatus(roomID string, userID uint, isActive bool) error
	LeaveRoom(roomID string, userID uint) error
}

// liveViewerRepository 直播观看记录仓库实现
type liveViewerRepository struct {
	db *gorm.DB
}

// NewLiveViewerRepository 创建直播观看记录仓库实例
func NewLiveViewerRepository(db *gorm.DB) LiveViewerRepository {
	return &liveViewerRepository{db: db}
}

// Create 创建观看记录
func (r *liveViewerRepository) Create(viewer *model.LiveViewer) error {
	return r.db.Create(viewer).Error
}

// GetByRoomAndUser 根据房间ID和用户ID获取观看记录
func (r *liveViewerRepository) GetByRoomAndUser(roomID string, userID uint) (*model.LiveViewer, error) {
	var viewer model.LiveViewer
	err := r.db.Where("room_id = ? AND user_id = ? AND is_active = ?", roomID, userID, true).First(&viewer).Error
	if err != nil {
		return nil, err
	}
	return &viewer, nil
}

// Update 更新观看记录
func (r *liveViewerRepository) Update(viewer *model.LiveViewer) error {
	return r.db.Save(viewer).Error
}

// GetActiveViewers 获取房间活跃观众
func (r *liveViewerRepository) GetActiveViewers(roomID string) ([]*model.LiveViewer, error) {
	var viewers []*model.LiveViewer
	err := r.db.Preload("User").Where("room_id = ? AND is_active = ?", roomID, true).Find(&viewers).Error
	return viewers, err
}

// GetViewerCount 获取房间观看人数
func (r *liveViewerRepository) GetViewerCount(roomID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.LiveViewer{}).Where("room_id = ? AND is_active = ?", roomID, true).Count(&count).Error
	return count, err
}

// GetRoomViewers 获取房间观众列表（分页）
func (r *liveViewerRepository) GetRoomViewers(roomID string, page, pageSize int) ([]*model.LiveViewer, int64, error) {
	var viewers []*model.LiveViewer
	var total int64

	query := r.db.Model(&model.LiveViewer{}).Preload("User").Where("room_id = ?", roomID)

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("joined_at DESC").Find(&viewers).Error

	return viewers, total, err
}

// UpdateActiveStatus 更新活跃状态
func (r *liveViewerRepository) UpdateActiveStatus(roomID string, userID uint, isActive bool) error {
	return r.db.Model(&model.LiveViewer{}).
		Where("room_id = ? AND user_id = ?", roomID, userID).
		Update("is_active", isActive).Error
}

// LeaveRoom 离开房间
func (r *liveViewerRepository) LeaveRoom(roomID string, userID uint) error {
	return r.db.Model(&model.LiveViewer{}).
		Where("room_id = ? AND user_id = ? AND is_active = ?", roomID, userID, true).
		Updates(map[string]interface{}{
			"is_active": false,
			"left_at":   gorm.Expr("NOW()"),
			"duration":  gorm.Expr("TIMESTAMPDIFF(SECOND, joined_at, NOW())"),
		}).Error
}
