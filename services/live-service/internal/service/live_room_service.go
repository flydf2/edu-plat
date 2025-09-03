package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/utils"
)

// LiveRoomService 直播间服务接口
type LiveRoomService interface {
	// 创建直播间
	CreateRoom(userID uint64, title, description, category string) (*model.LiveRoom, error)
	// 获取直播间信息
	GetRoom(roomID string) (*model.LiveRoom, error)
	// 根据流密钥获取房间
	GetRoomByStreamKey(streamKey string) (*model.LiveRoom, error)
	// 更新直播间信息
	UpdateRoom(roomID string, userID uint64, title, description, category string) error
	// 开始直播
	StartLive(roomID string, userID uint64) error
	// 结束直播
	StopLive(roomID string, userID uint64) error
	// 暂停直播
	PauseLive(roomID string, userID uint64) error
	// 恢复直播
	ResumeLive(roomID string, userID uint64) error
	// 获取用户的直播间列表
	GetUserRooms(userID uint64) ([]model.LiveRoom, error)
	// 获取正在直播的房间列表
	GetLiveRooms(page, pageSize int) ([]model.LiveRoom, int64, error)
	// 根据分类获取直播间
	GetRoomsByCategory(category string, page, pageSize int) ([]model.LiveRoom, int64, error)
	// 搜索直播间
	SearchRooms(keyword string, page, pageSize int) ([]model.LiveRoom, int64, error)
	// 删除直播间
	DeleteRoom(roomID string, userID uint64) error
	// 生成推流地址
	GenerateStreamURL(roomID string, userID uint64) (string, error)
	// 生成播放地址
	GeneratePlayURL(roomID string) (string, error)
	// 更新观看人数
	UpdateViewerCount(roomID string) error
	// 点赞直播间
	LikeRoom(roomID string) error
	// 分享直播间
	ShareRoom(roomID string) error
	// 获取直播间统计
	GetRoomStats(roomID string) (*model.LiveStats, error)
	// 获取所有房间列表
	GetAllRooms() ([]model.LiveRoom, error)
}

// liveRoomService 直播间服务实现
type liveRoomService struct {
	roomRepo   repository.LiveRoomRepository
	viewerRepo repository.LiveViewerRepository
}

// NewLiveRoomService 创建直播间服务实例
func NewLiveRoomService(roomRepo repository.LiveRoomRepository, viewerRepo repository.LiveViewerRepository) LiveRoomService {
	return &liveRoomService{
		roomRepo:   roomRepo,
		viewerRepo: viewerRepo,
	}
}

// CreateRoom 创建直播间
func (s *liveRoomService) CreateRoom(userID uint64, title, description, category string) (*model.LiveRoom, error) {
	// 验证标题长度
	if !utils.IsValidRoomName(title) {
		return nil, errors.New("直播间标题不合法")
	}

	// 检查用户是否已有活跃的直播间
	activeRoom, err := s.roomRepo.GetActiveByUserID(userID)
	if err == nil && activeRoom != nil {
		return nil, errors.New("您已有正在进行的直播间")
	}

	// 生成直播间ID和推流密钥
	roomID := utils.GenerateLiveRoomID()
	streamKey := utils.GenerateStreamKey(userID)

	room := &model.LiveRoom{
		RoomID:      roomID,
		UserID:      uint(userID), // 转换为uint类型
		Title:       title,
		Description: description,
		Category:    category,
		Status:      model.LiveRoomStatusIdle,
		StreamKey:   streamKey,
		ViewerCount: 0,
		LikeCount:   0,
		ShareCount:  0,
		IsRecording: false,
	}

	err = s.roomRepo.Create(room)
	if err != nil {
		return nil, err
	}

	return room, nil
}

// GetRoom 获取直播间信息
func (s *liveRoomService) GetRoom(roomID string) (*model.LiveRoom, error) {
	return s.roomRepo.GetByRoomID(roomID)
}

// GetRoomByStreamKey 根据流密钥获取房间
func (s *liveRoomService) GetRoomByStreamKey(streamKey string) (*model.LiveRoom, error) {
	return s.roomRepo.GetByStreamKey(streamKey)
}

// UpdateRoom 更新直播间信息
func (s *liveRoomService) UpdateRoom(roomID string, userID uint64, title, description, category string) error {
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return err
	}

	// 验证权限
	if room.UserID != uint(userID) {
		return errors.New("无权限操作此直播间")
	}

	// 验证标题
	if !utils.IsValidRoomName(title) {
		return errors.New("直播间标题不合法")
	}

	room.Title = title
	room.Description = description
	room.Category = category

	return s.roomRepo.Update(room)
}

// StartLive 开始直播
func (s *liveRoomService) StartLive(roomID string, userID uint64) error {
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return err
	}

	// 验证权限
	if uint64(room.UserID) != userID {
		return errors.New("无权限操作此直播间")
	}

	// 检查状态
	if room.Status == model.LiveRoomStatusLive {
		return errors.New("直播已开始")
	}

	// 生成推流和播放地址
	streamURL, err := s.GenerateStreamURL(roomID, userID)
	if err != nil {
		return err
	}

	playURL, err := s.GeneratePlayURL(roomID)
	if err != nil {
		return err
	}

	// 更新房间信息
	tNow := time.Now()
	room.Status = model.LiveRoomStatusLive
	room.StreamURL = streamURL
	room.PlayURL = playURL
	room.StartedAt = &tNow
	room.EndedAt = nil

	return s.roomRepo.Update(room)
}

// StopLive 结束直播
func (s *liveRoomService) StopLive(roomID string, userID uint64) error {
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return err
	}

	// 验证权限
	if uint64(room.UserID) != userID {
		return errors.New("无权限操作此直播间")
	}

	// 检查状态
	if room.Status != model.LiveRoomStatusLive && room.Status != model.LiveRoomStatusPaused {
		return errors.New("直播未开始")
	}

	// 计算直播时长
	if room.StartedAt != nil {
		duration := time.Since(*room.StartedAt).Seconds()
		room.Duration = int(duration) // 转换为int
	}

	// 更新状态
	tNow := time.Now()
	room.Status = model.LiveRoomStatusEnded // 使用已定义的常量
	room.EndedAt = &tNow

	return s.roomRepo.Update(room)
}

// PauseLive 暂停直播
func (s *liveRoomService) PauseLive(roomID string, userID uint64) error {
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return err
	}

	// 验证权限
	if uint64(room.UserID) != userID {
		return errors.New("无权限操作此直播间")
	}

	// 检查状态
	if room.Status != model.LiveRoomStatusLive {
		return errors.New("直播未开始")
	}

	// 更新状态
	room.Status = model.LiveRoomStatusPaused
	return s.roomRepo.Update(room)
}

// ResumeLive 恢复直播
func (s *liveRoomService) ResumeLive(roomID string, userID uint64) error {
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return err
	}

	// 验证权限
	if uint64(room.UserID) != userID {
		return errors.New("无权限操作此直播间")
	}

	// 检查状态
	if room.Status != model.LiveRoomStatusPaused {
		return errors.New("直播未暂停")
	}

	// 更新状态
	room.Status = model.LiveRoomStatusLive
	return s.roomRepo.Update(room)
}

// GetUserRooms 获取用户的直播间列表
func (s *liveRoomService) GetUserRooms(userID uint64) ([]model.LiveRoom, error) {
	// 调用仓库方法获取房间列表
	roomPtrs, err := s.roomRepo.GetByUserID(uint(userID))
	if err != nil {
		return nil, err
	}

	// 转换为值类型切片
	rooms := make([]model.LiveRoom, len(roomPtrs))
	for i, roomPtr := range roomPtrs {
		rooms[i] = *roomPtr
	}
	return rooms, nil
}

// GetLiveRooms 获取正在直播的房间列表
func (s *liveRoomService) GetLiveRooms(page, pageSize int) ([]model.LiveRoom, int64, error) {
	// 调用仓库方法获取房间列表
	roomPtrs, total, err := s.roomRepo.GetLiveRooms(page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	// 转换为值类型切片
	rooms := make([]model.LiveRoom, len(roomPtrs))
	for i, roomPtr := range roomPtrs {
		rooms[i] = *roomPtr
	}
	return rooms, total, nil
}

// GetRoomsByCategory 根据分类获取直播间
func (s *liveRoomService) GetRoomsByCategory(category string, page, pageSize int) ([]model.LiveRoom, int64, error) {
	// 由于仓库没有GetByCategory方法，我们使用List方法并传入分类条件
	// 这里使用一个简化实现
	roomPtrs, _, err := s.roomRepo.List(page, pageSize, "") // 使用下划线忽略未使用的变量
	if err != nil {
		return nil, 0, err
	}

	// 过滤出指定分类的房间
	var filteredRooms []*model.LiveRoom
	for _, room := range roomPtrs {
		if room.Category == category {
			filteredRooms = append(filteredRooms, room)
		}
	}

	// 转换为值类型切片
	rooms := make([]model.LiveRoom, len(filteredRooms))
	for i, roomPtr := range filteredRooms {
		rooms[i] = *roomPtr
	}
	return rooms, int64(len(filteredRooms)), nil
}

// SearchRooms 搜索直播间
func (s *liveRoomService) SearchRooms(keyword string, page, pageSize int) ([]model.LiveRoom, int64, error) {
	if keyword == "" {
		return s.GetLiveRooms(page, pageSize)
	}

	// 由于仓库没有Search方法，我们使用List方法并手动过滤
	roomPtrs, _, err := s.roomRepo.List(page, pageSize, "")
	if err != nil {
		return nil, 0, err
	}

	// 简单的关键词匹配
	var filteredRooms []*model.LiveRoom
	for _, room := range roomPtrs {
		// 这里可以使用更复杂的匹配逻辑
		if contains(room.Title, keyword) || contains(room.Description, keyword) {
			filteredRooms = append(filteredRooms, room)
		}
	}

	// 转换为值类型切片
	rooms := make([]model.LiveRoom, len(filteredRooms))
	for i, roomPtr := range filteredRooms {
		rooms[i] = *roomPtr
	}
	return rooms, int64(len(filteredRooms)), nil
}

// contains 简单的字符串包含检查辅助函数
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// DeleteRoom 删除直播间
func (s *liveRoomService) DeleteRoom(roomID string, userID uint64) error {
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return err
	}

	// 验证权限
	if uint64(room.UserID) != userID {
		return errors.New("无权限操作此直播间")
	}

	// 检查状态，正在直播的房间不能删除
	if room.Status == model.LiveRoomStatusLive || room.Status == model.LiveRoomStatusPaused {
		return errors.New("正在直播的房间不能删除")
	}

	return s.roomRepo.Delete(room.ID)
}

// GenerateStreamURL 生成推流地址
func (s *liveRoomService) GenerateStreamURL(roomID string, userID uint64) (string, error) {
	// 这里应该根据实际的流媒体服务器配置生成推流地址
	// 示例：rtmp://localhost:1935/live/roomID_streamKey
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return "", err
	}

	streamURL := fmt.Sprintf("rtmp://localhost:1935/live/%s_%s", roomID, room.StreamKey)
	return streamURL, nil
}

// GeneratePlayURL 生成播放地址
func (s *liveRoomService) GeneratePlayURL(roomID string) (string, error) {
	// 这里应该根据实际的流媒体服务器配置生成播放地址
	// 使用新的路由结构: /live/roomID/index.m3u8
	playURL := fmt.Sprintf("http://localhost:8098/api/v1/live/live/%s/index.m3u8", roomID)
	return playURL, nil
}

// UpdateViewerCount 更新观看人数
func (s *liveRoomService) UpdateViewerCount(roomID string) error {
	count, err := s.viewerRepo.GetViewerCount(roomID)
	if err != nil {
		return err
	}

	return s.roomRepo.UpdateViewerCount(roomID, int(count))
}

// LikeRoom 点赞直播间
func (s *liveRoomService) LikeRoom(roomID string) error {
	return s.roomRepo.IncrementLikeCount(roomID)
}

// ShareRoom 分享直播间
func (s *liveRoomService) ShareRoom(roomID string) error {
	return s.roomRepo.IncrementShareCount(roomID)
}

// GetRoomStats 获取直播间统计
func (s *liveRoomService) GetRoomStats(roomID string) (*model.LiveStats, error) {
	// 获取直播间基本信息
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return nil, err
	}

	// 获取观看人数
	viewerCount, err := s.viewerRepo.GetViewerCount(roomID)
	if err != nil {
		return nil, err
	}

	// 创建统计数据
	stats := &model.LiveStats{
		RoomID:         roomID,
		UserID:         room.UserID,
		Date:           time.Now(),
		TotalViewers:   int(viewerCount),
		MaxViewers:     room.MaxViewers,
		AverageViewers: int(viewerCount), // 简化处理，实际应该计算平均值
		Duration:       room.Duration,
		LikeCount:      room.LikeCount,
		ShareCount:     room.ShareCount,
		CommentCount:   0, // 需要从评论服务获取
		GiftCount:      0, // 需要从礼物服务获取
		GiftValue:      0, // 需要从礼物服务获取
		NewFollowers:   0, // 需要从关注服务获取
		Revenue:        0, // 需要从收益服务获取
	}

	return stats, nil
}

// GetAllRooms 获取所有房间列表
func (s *liveRoomService) GetAllRooms() ([]model.LiveRoom, error) {
	roomPtrs, _, err := s.roomRepo.List(1, 10000, "") // 获取所有房间，忽略总数
	if err != nil {
		return nil, err
	}

	rooms := make([]model.LiveRoom, len(roomPtrs))
	for i, roomPtr := range roomPtrs {
		rooms[i] = *roomPtr
	}
	return rooms, nil
}
