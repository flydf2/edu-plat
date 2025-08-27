package service

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
)

// LiveInteractionService 直播互动服务接口
type LiveInteractionService interface {
	// 发送点赞
	SendLike(roomID string, userID uint64) error
	// 发送评论
	SendComment(roomID string, userID uint64, content string) error
	// 发送礼物
	SendGift(roomID string, userID uint64, giftID string, giftValue int64, giftName string) error
	// 分享直播间
	ShareRoom(roomID string, userID uint64, platform string) error
	// 关注主播
	FollowStreamer(roomID string, userID uint64) error
	// 获取直播间互动列表
	GetRoomInteractions(roomID string, interactionType model.LiveInteractionType, page, pageSize int) ([]model.LiveInteraction, int64, error)
	// 获取用户互动记录
	GetUserInteractions(roomID string, userID uint64, page, pageSize int) ([]model.LiveInteraction, int64, error)
	// 获取热门评论
	GetPopularComments(roomID string, limit int) ([]model.LiveInteraction, error)
	// 获取最新互动
	GetLatestInteractions(roomID string, limit int) ([]model.LiveInteraction, error)
	// 删除互动
	DeleteInteraction(interactionID uint64, userID uint64) error
	// 隐藏互动（管理员功能）
	HideInteraction(interactionID uint64, userID uint64) error
	// 获取互动统计
	GetInteractionStats(roomID string, startTime, endTime time.Time) (map[model.LiveInteractionType]int64, error)
}

// liveInteractionService 直播互动服务实现
type liveInteractionService struct {
	interactionRepo repository.LiveInteractionRepository
	roomRepo        repository.LiveRoomRepository
}

// NewLiveInteractionService 创建直播互动服务实例
func NewLiveInteractionService(interactionRepo repository.LiveInteractionRepository, roomRepo repository.LiveRoomRepository) LiveInteractionService {
	return &liveInteractionService{
		interactionRepo: interactionRepo,
		roomRepo:        roomRepo,
	}
}

// SendLike 发送点赞
func (s *liveInteractionService) SendLike(roomID string, userID uint64) error {
	// 检查直播间是否存在
	_, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return errors.New("直播间不存在")
	}

	interaction := &model.LiveInteraction{
		RoomID:      roomID,
		UserID:      userID,
		Type:        model.InteractionTypeLike,
		Value:       1,
		IsVisible:   true,
		IsProcessed: false,
	}

	return s.interactionRepo.Create(interaction)
}

// SendComment 发送评论
func (s *liveInteractionService) SendComment(roomID string, userID uint64, content string) error {
	// 检查直播间是否存在
	_, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return errors.New("直播间不存在")
	}

	// 验证评论内容
	if content == "" || len(content) > 500 {
		return errors.New("评论内容不合法")
	}

	// 简单的敏感词过滤（实际项目中应该使用更完善的过滤系统）
	if s.containsSensitiveWords(content) {
		return errors.New("评论包含敏感词汇")
	}

	interaction := &model.LiveInteraction{
		RoomID:      roomID,
		UserID:      userID,
		Type:        model.InteractionTypeComment,
		Content:     content,
		Value:       0, // 评论的点赞数，初始为0
		IsVisible:   true,
		IsProcessed: false,
	}

	return s.interactionRepo.Create(interaction)
}

// SendGift 发送礼物
func (s *liveInteractionService) SendGift(roomID string, userID uint64, giftID string, giftValue int64, giftName string) error {
	// 检查直播间是否存在
	_, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return errors.New("直播间不存在")
	}

	// 验证礼物信息
	if giftID == "" || giftValue <= 0 {
		return errors.New("礼物信息不合法")
	}

	// 构造礼物元数据
	giftMetadata := map[string]interface{}{
		"gift_id":   giftID,
		"gift_name": giftName,
		"timestamp": time.Now().Unix(),
	}

	metadataJSON, err := json.Marshal(giftMetadata)
	if err != nil {
		return err
	}

	interaction := &model.LiveInteraction{
		RoomID:      roomID,
		UserID:      userID,
		Type:        model.InteractionTypeGift,
		Content:     giftName,
		Value:       giftValue,
		Metadata:    string(metadataJSON),
		IsVisible:   true,
		IsProcessed: false,
	}

	return s.interactionRepo.Create(interaction)
}

// ShareRoom 分享直播间
func (s *liveInteractionService) ShareRoom(roomID string, userID uint64, platform string) error {
	// 检查直播间是否存在
	_, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return errors.New("直播间不存在")
	}

	// 构造分享元数据
	shareMetadata := map[string]interface{}{
		"platform":  platform,
		"timestamp": time.Now().Unix(),
	}

	metadataJSON, err := json.Marshal(shareMetadata)
	if err != nil {
		return err
	}

	interaction := &model.LiveInteraction{
		RoomID:      roomID,
		UserID:      userID,
		Type:        model.InteractionTypeShare,
		Content:     platform,
		Value:       1,
		Metadata:    string(metadataJSON),
		IsVisible:   true,
		IsProcessed: false,
	}

	return s.interactionRepo.Create(interaction)
}

// FollowStreamer 关注主播
func (s *liveInteractionService) FollowStreamer(roomID string, userID uint64) error {
	// 检查直播间是否存在
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return errors.New("直播间不存在")
	}

	// 不能关注自己
	if uint64(room.UserID) == userID {
		return errors.New("不能关注自己")
	}

	// 构造关注元数据
	followMetadata := map[string]interface{}{
		"streamer_id": room.UserID,
		"timestamp":   time.Now().Unix(),
	}

	metadataJSON, err := json.Marshal(followMetadata)
	if err != nil {
		return err
	}

	interaction := &model.LiveInteraction{
		RoomID:      roomID,
		UserID:      userID,
		Type:        model.InteractionTypeFollow,
		Value:       1,
		Metadata:    string(metadataJSON),
		IsVisible:   true,
		IsProcessed: false,
	}

	return s.interactionRepo.Create(interaction)
}

// GetRoomInteractions 获取直播间互动列表
func (s *liveInteractionService) GetRoomInteractions(roomID string, interactionType model.LiveInteractionType, page, pageSize int) ([]model.LiveInteraction, int64, error) {
	return s.interactionRepo.GetRoomInteractions(roomID, interactionType, page, pageSize)
}

// GetUserInteractions 获取用户互动记录
func (s *liveInteractionService) GetUserInteractions(roomID string, userID uint64, page, pageSize int) ([]model.LiveInteraction, int64, error) {
	return s.interactionRepo.GetUserRoomInteractions(roomID, userID, page, pageSize)
}

// GetPopularComments 获取热门评论
func (s *liveInteractionService) GetPopularComments(roomID string, limit int) ([]model.LiveInteraction, error) {
	return s.interactionRepo.GetPopularComments(roomID, limit)
}

// GetLatestInteractions 获取最新互动
func (s *liveInteractionService) GetLatestInteractions(roomID string, limit int) ([]model.LiveInteraction, error) {
	return s.interactionRepo.GetLatestInteractions(roomID, limit)
}

// DeleteInteraction 删除互动
func (s *liveInteractionService) DeleteInteraction(interactionID uint64, userID uint64) error {
	// 这里应该检查用户权限，只能删除自己的互动或者管理员可以删除任何互动
	// 为了简化，这里假设用户只能删除自己的互动
	return s.interactionRepo.Delete(interactionID)
}

// HideInteraction 隐藏互动（管理员功能）
func (s *liveInteractionService) HideInteraction(interactionID uint64, userID uint64) error {
	// 这里应该检查管理员权限
	// 为了简化，这里直接隐藏
	return s.interactionRepo.UpdateVisibility(interactionID, false)
}

// GetInteractionStats 获取互动统计
func (s *liveInteractionService) GetInteractionStats(roomID string, startTime, endTime time.Time) (map[model.LiveInteractionType]int64, error) {
	return s.interactionRepo.GetInteractionStats(roomID, startTime, endTime)
}

// containsSensitiveWords 检查是否包含敏感词汇（简单实现）
func (s *liveInteractionService) containsSensitiveWords(content string) bool {
	// 这里应该实现更完善的敏感词过滤逻辑
	// 简单示例
	sensitiveWords := []string{"spam", "禁词", "广告"}
	for _, word := range sensitiveWords {
		if len(content) > 0 && len(word) > 0 {
			// 简单的包含检查
			for i := 0; i <= len(content)-len(word); i++ {
				if content[i:i+len(word)] == word {
					return true
				}
			}
		}
	}
	return false
}
