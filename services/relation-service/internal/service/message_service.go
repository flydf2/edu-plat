package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/repository"
)

// relationService 消息服务接口
type relationService interface {
	// 消息相关
	Sendrelation(ctx context.Context, senderID uint, req SendrelationRequest) (*model.relation, error)
	Getrelations(ctx context.Context, chatID, userID uint, before time.Time, limit int) ([]*model.relation, error)
	GetRecentrelations(ctx context.Context, chatID, userID uint, limit int) ([]*model.relation, error)
	Deleterelation(ctx context.Context, relationID, userID uint) error
	MarkrelationAsRead(ctx context.Context, relationID, userID uint) error

	// 聊天室相关
	CreatePrivateChat(ctx context.Context, userID1, userID2 uint) (*model.Chat, error)
	CreateGroupChat(ctx context.Context, creatorID uint, req CreateGroupChatRequest) (*model.Chat, error)
	GetChat(ctx context.Context, chatID, userID uint) (*model.Chat, error)
	GetUserChats(ctx context.Context, userID uint, page, pageSize int) ([]*model.Chat, int64, error)
	AddChatMember(ctx context.Context, chatID, inviterID, userID uint) error
	RemoveChatMember(ctx context.Context, chatID, removerID, userID uint) error
	LeaveChat(ctx context.Context, chatID, userID uint) error
	DeleteChatSession(ctx context.Context, chatID, userID uint) error

	// 统计相关
	GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error)
	// GetTotalUnreadCount 获取用户所有聊天室的总未读消息数量
	GetTotalUnreadCount(ctx context.Context, userID uint) (int64, error)
}

// SendrelationRequest 发送消息请求
type SendrelationRequest struct {
	ChatID  uint   `json:"chat_id" binding:"required"`
	Content string `json:"content" binding:"required"`
	Type    string `json:"type" binding:"required,oneof=text image file"`
	ReplyTo *uint  `json:"reply_to,omitempty"`
}

// CreateGroupChatRequest 创建群聊请求
type CreateGroupChatRequest struct {
	Name    string `json:"name" binding:"required"`
	Members []uint `json:"members" binding:"required,min=2"`
	Avatar  string `json:"avatar,omitempty"`
}

// relationService 消息服务实现
type relationService struct {
	relationRepo    repository.relationRepository
	chatRepo        repository.ChatRepository
	chatMemberRepo  repository.ChatMemberRepository
	readReceiptRepo repository.relationReadReceiptRepository
}

// NewrelationService 创建消息服务实例
func NewrelationService(
	relationRepo repository.relationRepository,
	chatRepo repository.ChatRepository,
	chatMemberRepo repository.ChatMemberRepository,
	readReceiptRepo repository.relationReadReceiptRepository,
) relationService {
	return &relationService{
		relationRepo:    relationRepo,
		chatRepo:        chatRepo,
		chatMemberRepo:  chatMemberRepo,
		readReceiptRepo: readReceiptRepo,
	}
}

// Sendrelation 发送消息
func (s *relationService) Sendrelation(ctx context.Context, senderID uint, req SendrelationRequest) (*model.relation, error) {
	// 检查用户是否是聊天室成员
	member, err := s.chatMemberRepo.GetMember(ctx, req.ChatID, senderID)
	if err != nil {
		return nil, fmt.Errorf("user is not a member of this chat: %w", err)
	}

	if member.IsDeleted {
		return nil, errors.New("user has deleted this chat session")
	}

	// 检查回复的消息是否存在且属于同一聊天室
	if req.ReplyTo != nil {
		replyrelation, err := s.relationRepo.GetByID(ctx, *req.ReplyTo)
		if err != nil {
			return nil, fmt.Errorf("reply relation not found: %w", err)
		}
		if replyrelation.ChatID != req.ChatID {
			return nil, errors.New("reply relation does not belong to this chat")
		}
	}

	// 创建消息
	relation := &model.relation{
		SenderID: senderID,
		ChatID:   req.ChatID,
		Content:  req.Content,
		Type:     req.Type,
		ReplyTo:  req.ReplyTo,
	}

	if err := s.relationRepo.Create(ctx, relation); err != nil {
		return nil, fmt.Errorf("failed to create relation: %w", err)
	}

	// 更新聊天室更新时间
	chat, err := s.chatRepo.GetByID(ctx, req.ChatID)
	if err == nil {
		chat.UpdatedAt = time.Now()
		s.chatRepo.Update(ctx, chat)
	}

	// 获取完整消息信息
	return s.relationRepo.GetByID(ctx, relation.ID)
}

// Getrelations 获取聊天消息
func (s *relationService) Getrelations(ctx context.Context, chatID, userID uint, before time.Time, limit int) ([]*model.relation, error) {
	// 检查用户是否是聊天室成员
	_, err := s.chatMemberRepo.GetMember(ctx, chatID, userID)
	if err != nil {
		return nil, fmt.Errorf("user is not a member of this chat: %w", err)
	}

	return s.relationRepo.GetByChatID(ctx, chatID, userID, before, limit)
}

// GetRecentrelations 获取最近的聊天消息
func (s *relationService) GetRecentrelations(ctx context.Context, chatID, userID uint, limit int) ([]*model.relation, error) {
	return s.Getrelations(ctx, chatID, userID, time.Time{}, limit)
}

// Deleterelation 删除消息（软删除，仅标记为已删除）
func (s *relationService) Deleterelation(ctx context.Context, relationID, userID uint) error {
	relation, err := s.relationRepo.GetByID(ctx, relationID)
	if err != nil {
		return fmt.Errorf("relation not found: %w", err)
	}

	if relation.SenderID != userID {
		return errors.New("only the sender can delete the relation")
	}

	return s.relationRepo.MarkAsDeleted(ctx, relationID)
}

// MarkrelationAsRead 标记消息为已读
func (s *relationService) MarkrelationAsRead(ctx context.Context, relationID, userID uint) error {
	// 检查消息是否存在
	relation, err := s.relationRepo.GetByID(ctx, relationID)
	if err != nil {
		return fmt.Errorf("relation not found: %w", err)
	}

	// 检查用户是否是聊天室成员
	_, err = s.chatMemberRepo.GetMember(ctx, relation.ChatID, userID)
	if err != nil {
		return fmt.Errorf("user is not a member of this chat: %w", err)
	}

	return s.readReceiptRepo.MarkAsRead(ctx, relationID, userID)
}

// CreatePrivateChat 创建私聊
func (s *relationService) CreatePrivateChat(ctx context.Context, userID1, userID2 uint) (*model.Chat, error) {
	// 检查是否已存在私聊
	existingChat, err := s.chatRepo.GetPrivateChat(ctx, userID1, userID2)
	if err == nil {
		return existingChat, nil
	}

	// 创建新的私聊
	chat := &model.Chat{
		Type:      "private",
		CreatorID: userID1,
	}

	if err := s.chatRepo.Create(ctx, chat); err != nil {
		return nil, fmt.Errorf("failed to create private chat: %w", err)
	}

	// 添加成员
	members := []*model.ChatMember{
		{ChatID: chat.ID, UserID: userID1, Role: "member"},
		{ChatID: chat.ID, UserID: userID2, Role: "member"},
	}

	if err := s.chatMemberRepo.CreateBatch(ctx, members); err != nil {
		// 如果添加成员失败，删除聊天室
		s.chatRepo.Delete(ctx, chat.ID)
		return nil, fmt.Errorf("failed to add chat members: %w", err)
	}

	return chat, nil
}

// CreateGroupChat 创建群聊
func (s *relationService) CreateGroupChat(ctx context.Context, creatorID uint, req CreateGroupChatRequest) (*model.Chat, error) {
	// 去重成员列表
	memberMap := make(map[uint]bool)
	uniqueMembers := []uint{creatorID}
	for _, memberID := range req.Members {
		if !memberMap[memberID] && memberID != creatorID {
			memberMap[memberID] = true
			uniqueMembers = append(uniqueMembers, memberID)
		}
	}

	if len(uniqueMembers) < 2 {
		return nil, errors.New("group chat must have at least 2 members")
	}

	// 创建群聊
	chat := &model.Chat{
		Name:      req.Name,
		Type:      "group",
		CreatorID: creatorID,
		Avatar:    req.Avatar,
	}

	if err := s.chatRepo.Create(ctx, chat); err != nil {
		return nil, fmt.Errorf("failed to create group chat: %w", err)
	}

	// 添加成员
	members := make([]*model.ChatMember, len(uniqueMembers))
	for i, userID := range uniqueMembers {
		role := "member"
		if userID == creatorID {
			role = "owner"
		}
		members[i] = &model.ChatMember{
			ChatID: chat.ID,
			UserID: userID,
			Role:   role,
		}
	}

	if err := s.chatMemberRepo.CreateBatch(ctx, members); err != nil {
		// 如果添加成员失败，删除聊天室
		s.chatRepo.Delete(ctx, chat.ID)
		return nil, fmt.Errorf("failed to add chat members: %w", err)
	}

	return chat, nil
}

// GetChat 获取聊天室信息
func (s *relationService) GetChat(ctx context.Context, chatID, userID uint) (*model.Chat, error) {
	// 检查用户是否是聊天室成员
	_, err := s.chatMemberRepo.GetMember(ctx, chatID, userID)
	if err != nil {
		return nil, fmt.Errorf("user is not a member of this chat: %w", err)
	}

	return s.chatRepo.GetByID(ctx, chatID)
}

// GetUserChats 获取用户的聊天列表
func (s *relationService) GetUserChats(ctx context.Context, userID uint, page, pageSize int) ([]*model.Chat, int64, error) {
	return s.chatRepo.GetUserChats(ctx, userID, page, pageSize)
}

// AddChatMember 添加聊天成员
func (s *relationService) AddChatMember(ctx context.Context, chatID, inviterID, userID uint) error {
	chat, err := s.chatRepo.GetByID(ctx, chatID)
	if err != nil {
		return fmt.Errorf("chat not found: %w", err)
	}

	if chat.Type != "group" {
		return errors.New("can only add members to group chats")
	}

	// 检查邀请者是否有权限
	inviter, err := s.chatMemberRepo.GetMember(ctx, chatID, inviterID)
	if err != nil {
		return fmt.Errorf("inviter is not a member of this chat: %w", err)
	}

	if inviter.Role != "owner" && inviter.Role != "admin" {
		return errors.New("only owner or admin can add members")
	}

	// 检查用户是否已经是成员
	_, err = s.chatMemberRepo.GetMember(ctx, chatID, userID)
	if err == nil {
		return errors.New("user is already a member of this chat")
	}

	// 添加新成员
	member := &model.ChatMember{
		ChatID: chatID,
		UserID: userID,
		Role:   "member",
	}

	return s.chatMemberRepo.Create(ctx, member)
}

// RemoveChatMember 移除聊天成员
func (s *relationService) RemoveChatMember(ctx context.Context, chatID, removerID, userID uint) error {
	chat, err := s.chatRepo.GetByID(ctx, chatID)
	if err != nil {
		return fmt.Errorf("chat not found: %w", err)
	}

	if chat.Type != "group" {
		return errors.New("can only remove members from group chats")
	}

	// 检查移除者是否有权限
	remover, err := s.chatMemberRepo.GetMember(ctx, chatID, removerID)
	if err != nil {
		return fmt.Errorf("remover is not a member of this chat: %w", err)
	}

	if remover.Role != "owner" && remover.Role != "admin" {
		return errors.New("only owner or admin can remove members")
	}

	// 不能移除群主
	member, err := s.chatMemberRepo.GetMember(ctx, chatID, userID)
	if err != nil {
		return fmt.Errorf("member not found: %w", err)
	}

	if member.Role == "owner" {
		return errors.New("cannot remove the owner")
	}

	return s.chatMemberRepo.Delete(ctx, chatID, userID)
}

// LeaveChat 离开聊天室
func (s *relationService) LeaveChat(ctx context.Context, chatID, userID uint) error {
	chat, err := s.chatRepo.GetByID(ctx, chatID)
	if err != nil {
		return fmt.Errorf("chat not found: %w", err)
	}

	if chat.Type == "private" {
		return errors.New("cannot leave private chat, use delete instead")
	}

	// 检查是否是群主
	member, err := s.chatMemberRepo.GetMember(ctx, chatID, userID)
	if err != nil {
		return fmt.Errorf("member not found: %w", err)
	}

	if member.Role == "owner" {
		return errors.New("owner cannot leave the group chat")
	}

	return s.chatMemberRepo.Delete(ctx, chatID, userID)
}

// DeleteChatSession 删除聊天会话（仅对用户自己可见）
func (s *relationService) DeleteChatSession(ctx context.Context, chatID, userID uint) error {
	_, err := s.chatMemberRepo.GetMember(ctx, chatID, userID)
	if err != nil {
		return fmt.Errorf("user is not a member of this chat: %w", err)
	}

	return s.chatMemberRepo.SoftDelete(ctx, chatID, userID)
}

// GetUnreadCount 获取指定聊天室的未读消息数量
func (s *relationService) GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error) {
	// 检查用户是否是聊天室成员
	_, err := s.chatMemberRepo.GetMember(ctx, chatID, userID)
	if err != nil {
		return 0, fmt.Errorf("user is not a member of this chat: %w", err)
	}

	return s.relationRepo.GetUnreadCount(ctx, chatID, userID)
}

// GetTotalUnreadCount 获取用户所有聊天室的总未读消息数量
func (s *relationService) GetTotalUnreadCount(ctx context.Context, userID uint) (int64, error) {
	return s.relationRepo.GetTotalUnreadCount(ctx, userID)
}
