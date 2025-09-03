package service

import (
	"fmt"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/utils"
)

// LiveChatService 直播聊天服务接口
type LiveChatService interface {
	SendMessage(roomID string, userID uint, username, avatar, message string) (*model.LiveChat, error)
	SendGift(roomID string, userID uint, username, avatar string, giftID uint, giftCount int) (*model.LiveChat, error)
	SendSystemMessage(roomID string, message string) (*model.LiveChat, error)
	GetRoomChats(roomID string, page, pageSize int) ([]*model.LiveChat, int64, error)
	GetRecentChats(roomID string, limit int) ([]*model.LiveChat, error)
	DeleteMessage(messageID uint, userID uint) error
	GetChatCount(roomID string) (int64, error)
}

// liveChatService 直播聊天服务实现
type liveChatService struct {
	chatRepo   repository.LiveChatRepository
	roomRepo   repository.LiveRoomRepository
	viewerRepo repository.LiveViewerRepository
}

// NewLiveChatService 创建直播聊天服务实例
func NewLiveChatService(chatRepo repository.LiveChatRepository, roomRepo repository.LiveRoomRepository, viewerRepo repository.LiveViewerRepository) LiveChatService {
	return &liveChatService{
		chatRepo:   chatRepo,
		roomRepo:   roomRepo,
		viewerRepo: viewerRepo,
	}
}

// SendMessage 发送聊天消息
func (s *liveChatService) SendMessage(roomID string, userID uint, username, avatar, message string) (*model.LiveChat, error) {
	// 验证直播间存在且正在直播
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return nil, fmt.Errorf("直播间不存在")
	}

	if !room.IsLive() {
		return nil, fmt.Errorf("直播间未开播，无法发送消息")
	}

	// 验证用户是否在直播间中
	isInRoom, err := s.isUserInRoom(roomID, userID)
	if err != nil {
		return nil, err
	}
	if !isInRoom {
		return nil, fmt.Errorf("用户不在直播间中")
	}

	// 验证消息内容
	if message == "" {
		return nil, fmt.Errorf("消息内容不能为空")
	}

	if len(message) > 500 {
		return nil, fmt.Errorf("消息内容不能超过500个字符")
	}

	// 清理消息内容
	cleanMessage := utils.SanitizeString(message)

	// 创建聊天消息
	chat := &model.LiveChat{
		RoomID:      roomID,
		UserID:      userID,
		Username:    username,
		Avatar:      avatar,
		Message:     cleanMessage,
		MessageType: "text",
	}

	if err := s.chatRepo.Create(chat); err != nil {
		return nil, fmt.Errorf("发送消息失败: %v", err)
	}

	return chat, nil
}

// SendGift 发送礼物
func (s *liveChatService) SendGift(roomID string, userID uint, username, avatar string, giftID uint, giftCount int) (*model.LiveChat, error) {
	// 验证直播间存在且正在直播
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return nil, fmt.Errorf("直播间不存在")
	}

	if !room.IsLive() {
		return nil, fmt.Errorf("直播间未开播，无法发送礼物")
	}

	// 验证用户是否在直播间中
	isInRoom, err := s.isUserInRoom(roomID, userID)
	if err != nil {
		return nil, err
	}
	if !isInRoom {
		return nil, fmt.Errorf("用户不在直播间中")
	}

	// 验证礼物参数
	if giftID == 0 {
		return nil, fmt.Errorf("无效的礼物ID")
	}

	if giftCount <= 0 || giftCount > 999 {
		return nil, fmt.Errorf("礼物数量必须在1-999之间")
	}

	// 创建礼物消息
	message := fmt.Sprintf("送出了 %d 个礼物", giftCount)
	chat := &model.LiveChat{
		RoomID:      roomID,
		UserID:      userID,
		Username:    username,
		Avatar:      avatar,
		Message:     message,
		MessageType: "gift",
		GiftID:      giftID,
		GiftCount:   giftCount,
	}

	if err := s.chatRepo.Create(chat); err != nil {
		return nil, fmt.Errorf("发送礼物失败: %v", err)
	}

	return chat, nil
}

// SendSystemMessage 发送系统消息
func (s *liveChatService) SendSystemMessage(roomID string, message string) (*model.LiveChat, error) {
	// 验证直播间存在
	_, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return nil, fmt.Errorf("直播间不存在")
	}

	// 验证消息内容
	if message == "" {
		return nil, fmt.Errorf("消息内容不能为空")
	}

	// 创建系统消息
	chat := &model.LiveChat{
		RoomID:      roomID,
		UserID:      0, // 系统消息没有用户ID
		Username:    "系统",
		Avatar:      "",
		Message:     utils.SanitizeString(message),
		MessageType: "system",
	}

	if err := s.chatRepo.Create(chat); err != nil {
		return nil, fmt.Errorf("发送系统消息失败: %v", err)
	}

	return chat, nil
}

// GetRoomChats 获取直播间聊天记录
func (s *liveChatService) GetRoomChats(roomID string, page, pageSize int) ([]*model.LiveChat, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 50
	}

	return s.chatRepo.GetRoomChats(roomID, page, pageSize)
}

// GetRecentChats 获取最近的聊天消息
func (s *liveChatService) GetRecentChats(roomID string, limit int) ([]*model.LiveChat, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	return s.chatRepo.GetRecentChats(roomID, limit)
}

// DeleteMessage 删除聊天消息
func (s *liveChatService) DeleteMessage(messageID uint, userID uint) error {
	// 获取消息
	chat, err := s.chatRepo.GetByID(messageID)
	if err != nil {
		return fmt.Errorf("消息不存在")
	}

	// 验证权限（只有消息发送者或房主可以删除）
	room, err := s.roomRepo.GetByRoomID(chat.RoomID)
	if err != nil {
		return fmt.Errorf("直播间不存在")
	}

	if chat.UserID != userID && room.UserID != userID {
		return fmt.Errorf("无权限删除此消息")
	}

	return s.chatRepo.Delete(messageID)
}

// GetChatCount 获取聊天消息数量
func (s *liveChatService) GetChatCount(roomID string) (int64, error) {
	return s.chatRepo.GetChatCount(roomID)
}

// isUserInRoom 检查用户是否在直播间中
func (s *liveChatService) isUserInRoom(roomID string, userID uint) (bool, error) {
	viewer, err := s.viewerRepo.GetByRoomAndUser(roomID, userID)
	if err != nil {
		return false, nil
	}
	return viewer.IsActive, nil
}
