package repository

import (
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"gorm.io/gorm"
)

// LiveRoomRepository 直播间仓库接口
type LiveRoomRepository interface {
	Create(room *model.LiveRoom) error
	GetByID(id uint) (*model.LiveRoom, error)
	GetByRoomID(roomID string) (*model.LiveRoom, error)
	GetByStreamKey(streamKey string) (*model.LiveRoom, error)
	GetByUserID(userID uint) ([]*model.LiveRoom, error)
	Update(room *model.LiveRoom) error
	Delete(id uint) error
	List(page, pageSize int, status string) ([]*model.LiveRoom, int64, error)
	GetLiveRooms(page, pageSize int) ([]*model.LiveRoom, int64, error)
	GetUserLiveRooms(userID uint, page, pageSize int) ([]*model.LiveRoom, int64, error)
	UpdateViewerCount(roomID string, count int) error
	IncrementLikeCount(roomID string) error
	IncrementShareCount(roomID string) error
	GetActiveByUserID(userID uint64) (*model.LiveRoom, error)
}

// liveRoomRepository 直播间仓库实现
type liveRoomRepository struct {
	db *gorm.DB
}

// NewLiveRoomRepository 创建直播间仓库实例
func NewLiveRoomRepository(db *gorm.DB) LiveRoomRepository {
	return &liveRoomRepository{db: db}
}

// Create 创建直播间
func (r *liveRoomRepository) Create(room *model.LiveRoom) error {
	return r.db.Create(room).Error
}

// GetByID 根据ID获取直播间
func (r *liveRoomRepository) GetByID(id uint) (*model.LiveRoom, error) {
	var room model.LiveRoom
	err := r.db.Preload("User").Where("id = ?", id).First(&room).Error
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// GetByRoomID 根据RoomID获取直播间
func (r *liveRoomRepository) GetByRoomID(roomID string) (*model.LiveRoom, error) {
	var room model.LiveRoom
	err := r.db.Preload("User").Where("room_id = ?", roomID).First(&room).Error
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// GetByStreamKey 根据推流密钥获取直播间
func (r *liveRoomRepository) GetByStreamKey(streamKey string) (*model.LiveRoom, error) {
	var room model.LiveRoom
	err := r.db.Preload("User").Where("stream_key = ?", streamKey).First(&room).Error
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// GetByUserID 根据用户ID获取直播间列表

// GetActiveByUserID 获取用户的活跃直播间
func (r *liveRoomRepository) GetActiveByUserID(userID uint64) (*model.LiveRoom, error) {
	var room model.LiveRoom
	// 模拟查询用户的活跃直播间
	// 在实际实现中，应该查询数据库中状态为活跃的直播间
	err := r.db.Where("user_id = ? AND status IN (?)", userID, []string{model.LiveRoomStatusIdle, model.LiveRoomStatusLive}).First(&room).Error
	if err != nil {
		return nil, err
	}
	return &room, nil
}
func (r *liveRoomRepository) GetByUserID(userID uint) ([]*model.LiveRoom, error) {
	var rooms []*model.LiveRoom
	err := r.db.Preload("User").Where("user_id = ?", userID).Order("created_at DESC").Find(&rooms).Error
	return rooms, err
}

// Update 更新直播间
func (r *liveRoomRepository) Update(room *model.LiveRoom) error {
	return r.db.Save(room).Error
}

// Delete 删除直播间（软删除）
func (r *liveRoomRepository) Delete(id uint) error {
	return r.db.Delete(&model.LiveRoom{}, id).Error
}

// List 获取直播间列表
func (r *liveRoomRepository) List(page, pageSize int, status string) ([]*model.LiveRoom, int64, error) {
	var rooms []*model.LiveRoom
	var total int64

	query := r.db.Model(&model.LiveRoom{}).Preload("User")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&rooms).Error

	return rooms, total, err
}

// GetLiveRooms 获取正在直播的房间
func (r *liveRoomRepository) GetLiveRooms(page, pageSize int) ([]*model.LiveRoom, int64, error) {
	return r.List(page, pageSize, "live")
}

// GetUserLiveRooms 获取用户的直播间列表
func (r *liveRoomRepository) GetUserLiveRooms(userID uint, page, pageSize int) ([]*model.LiveRoom, int64, error) {
	var rooms []*model.LiveRoom
	var total int64

	query := r.db.Model(&model.LiveRoom{}).Preload("User").Where("user_id = ?", userID)

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&rooms).Error

	return rooms, total, err
}

// UpdateViewerCount 更新观看人数
func (r *liveRoomRepository) UpdateViewerCount(roomID string, count int) error {
	return r.db.Model(&model.LiveRoom{}).Where("room_id = ?", roomID).Update("viewer_count", count).Error
}

// IncrementLikeCount 增加点赞数
func (r *liveRoomRepository) IncrementLikeCount(roomID string) error {
	return r.db.Model(&model.LiveRoom{}).Where("room_id = ?", roomID).Update("like_count", gorm.Expr("like_count + ?", 1)).Error
}

// IncrementShareCount 增加分享数
func (r *liveRoomRepository) IncrementShareCount(roomID string) error {
	return r.db.Model(&model.LiveRoom{}).Where("room_id = ?", roomID).Update("share_count", gorm.Expr("share_count + ?", 1)).Error
}
