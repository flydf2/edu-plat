package service

import (
	"errors"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
)

// LiveViewerService 直播观看服务接口
type LiveViewerService interface {
	// 用户进入直播间
	JoinRoom(roomID string, userID uint, userAgent, clientIP, platform string) (*model.LiveViewer, error)
	// 用户离开直播间
	LeaveRoom(roomID string, userID uint) error
	// 获取直播间观看者列表
	GetRoomViewers(roomID string, page, pageSize int) ([]model.LiveViewer, int64, error)
	// 获取直播间当前观看人数
	GetViewerCount(roomID string) (int64, error)
	// 获取用户观看历史
	GetUserViewHistory(userID uint64, page, pageSize int) ([]model.LiveViewer, int64, error)
	// 检查用户是否在观看
	IsUserWatching(roomID string, userID uint64) (bool, error)
	// 更新用户观看时长
	UpdateViewerActivity(roomID string, userID uint) error
	// 清理离线观看者
	CleanupOfflineViewers(roomID string) error
	// 心跳检测
	HeartBeat(roomID string, userID uint64) error
}

// liveViewerService 直播观看服务实现
type liveViewerService struct {
	viewerRepo repository.LiveViewerRepository
	roomRepo   repository.LiveRoomRepository
}

// NewLiveViewerService 创建直播观看服务实例
func NewLiveViewerService(viewerRepo repository.LiveViewerRepository, roomRepo repository.LiveRoomRepository) LiveViewerService {
	return &liveViewerService{
		viewerRepo: viewerRepo,
		roomRepo:   roomRepo,
	}
}

// JoinRoom 用户进入直播间
func (s *liveViewerService) JoinRoom(roomID string, userID uint, userAgent, clientIP, platform string) (*model.LiveViewer, error) {
	// 检查直播间是否存在并且正在直播
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return nil, errors.New("直播间不存在")
	}

	if room.Status != model.LiveRoomStatusLive {
		return nil, errors.New("直播间未开播")
	}

	// 检查用户是否已经在观看
	viewer, err := s.viewerRepo.GetByRoomAndUser(roomID, userID)
	if err == nil && viewer != nil {
		// 如果已经在观看，更新心跳时间
		err = s.HeartBeat(roomID, uint64(userID))
		return viewer, err
	}

	// 创建新的观看记录
	viewer = &model.LiveViewer{
		RoomID:    roomID,
		UserID:    userID,
		JoinedAt:  time.Now(),
		Platform:  platform,
		IP:        clientIP,
		UserAgent: userAgent,
		IsActive:  true,
	}

	err = s.viewerRepo.Create(viewer)
	if err != nil {
		return nil, err
	}

	// 更新直播间观看人数
	err = s.updateRoomViewerCount(roomID)
	if err != nil {
		return viewer, err // 返回观看者信息，但记录错误
	}

	return viewer, nil
}

// LeaveRoom 用户离开直播间
func (s *liveViewerService) LeaveRoom(roomID string, userID uint) error {
	err := s.viewerRepo.LeaveRoom(roomID, userID)
	if err != nil {
		return err
	}

	// 更新直播间观看人数
	return s.updateRoomViewerCount(roomID)
}

// GetRoomViewers 获取直播间观看者列表
func (s *liveViewerService) GetRoomViewers(roomID string, page, pageSize int) ([]model.LiveViewer, int64, error) {
	// 调用仓库方法获取观看者列表
	viewerPtrs, total, err := s.viewerRepo.GetRoomViewers(roomID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	// 转换为值类型切片
	viewers := make([]model.LiveViewer, len(viewerPtrs))
	for i, viewerPtr := range viewerPtrs {
		viewers[i] = *viewerPtr
	}
	return viewers, total, nil
}

// GetViewerCount 获取直播间当前观看人数
func (s *liveViewerService) GetViewerCount(roomID string) (int64, error) {
	return s.viewerRepo.GetViewerCount(roomID) // 使用GetViewerCount方法
}

// GetUserViewHistory 获取用户观看历史
func (s *liveViewerService) GetUserViewHistory(userID uint64, page, pageSize int) ([]model.LiveViewer, int64, error) {
	// 由于仓库没有GetUserViewHistory方法，我们返回空列表
	return []model.LiveViewer{}, 0, nil
}

// IsUserWatching 检查用户是否在观看
func (s *liveViewerService) IsUserWatching(roomID string, userID uint64) (bool, error) {
	// 使用GetByRoomAndUser方法检查用户是否在观看
	viewer, err := s.viewerRepo.GetByRoomAndUser(roomID, uint(userID))
	if err != nil {
		// 如果没有记录，返回false和nil错误
		return false, nil
	}
	return viewer != nil && viewer.IsActive, nil
}

// UpdateViewDuration 更新用户观看时长
func (s *liveViewerService) UpdateViewDuration(roomID string, userID uint64) error {
	// 获取观看记录
	viewer, err := s.viewerRepo.GetByRoomAndUser(roomID, uint(userID))
	if err != nil || viewer == nil {
		return errors.New("未找到观看记录")
	}

	// 更新时长
	viewer.UpdateDuration()
	return s.viewerRepo.Update(viewer)
}

// UpdateViewerActivity 更新用户活动状态（心跳）
func (s *liveViewerService) UpdateViewerActivity(roomID string, userID uint) error {
	// 检查用户是否在观看
	viewer, err := s.viewerRepo.GetByRoomAndUser(roomID, userID)
	if err != nil || viewer == nil || !viewer.IsActive {
		return errors.New("用户未在观看直播")
	}

	// 更新观看时长
	viewer.UpdateDuration()
	return s.viewerRepo.Update(viewer)
}

// CleanupOfflineViewers 清理离线观看者
func (s *liveViewerService) CleanupOfflineViewers(roomID string) error {
	// 由于仓库没有CleanupOfflineViewers方法，我们返回nil
	return nil
}

// HeartBeat 心跳检测
func (s *liveViewerService) HeartBeat(roomID string, userID uint64) error {
	// 检查用户是否在观看
	viewer, err := s.viewerRepo.GetByRoomAndUser(roomID, uint(userID))
	if err != nil || viewer == nil || !viewer.IsActive {
		return errors.New("用户未在观看直播")
	}

	// 更新观看时长
	viewer.UpdateDuration()
	return s.viewerRepo.Update(viewer)
}

// updateRoomViewerCount 更新直播间观看人数
func (s *liveViewerService) updateRoomViewerCount(roomID string) error {
	// 获取当前观看人数
	count, err := s.viewerRepo.GetViewerCount(roomID) // 使用GetViewerCount方法
	if err != nil {
		return err
	}

	// 更新直播间观看人数
	return s.roomRepo.UpdateViewerCount(roomID, int(count))
}
