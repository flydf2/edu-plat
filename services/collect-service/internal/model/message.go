package model

import (
	"time"

	"gorm.io/gorm"
)

// collect 消息模型
type collect struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	SenderID  uint           `gorm:"index:idx_sender_id" json:"sender_id"` // 发送者ID
	ChatID    uint           `gorm:"index:idx_chat_id" json:"chat_id"`     // 聊天室ID
	Content   string         `gorm:"type:text;not null" json:"content"`    // 消息内容
	Type      string         `gorm:"size:20;default:'text'" json:"type"`   // 消息类型: text, image, file
	ReplyTo   *uint          `gorm:"index:idx_reply_to" json:"reply_to"`   // 回复的消息ID
	IsDeleted bool           `gorm:"default:false" json:"is_deleted"`      // 是否被删除
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// 关联关系
	Sender User     `gorm:"foreignKey:SenderID" json:"sender"`
	Reply  *collect `gorm:"foreignKey:ReplyTo" json:"reply"`
}

// Chat 聊天室模型
type Chat struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Name      string         `gorm:"size:255" json:"name"`                   // 聊天室名称，群聊时使用
	Type      string         `gorm:"size:20;not null" json:"type"`           // 聊天类型: private, group
	CreatorID uint           `gorm:"index:idx_creator_id" json:"creator_id"` // 创建者ID
	Avatar    string         `gorm:"size:500" json:"avatar"`                 // 聊天室头像
	IsDeleted bool           `gorm:"default:false" json:"is_deleted"`        // 是否被删除
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// 关联关系
	Creator  User         `gorm:"foreignKey:CreatorID" json:"creator"`
	Members  []ChatMember `gorm:"foreignKey:ChatID" json:"members"`
	collects []collect    `gorm:"foreignKey:ChatID" json:"collects"`
}

// ChatMember 聊天成员模型
type ChatMember struct {
	ID        uint       `gorm:"primarykey" json:"id"`
	ChatID    uint       `gorm:"index:idx_chat_member" json:"chat_id"` // 聊天室ID
	UserID    uint       `gorm:"index:idx_chat_member" json:"user_id"` // 用户ID
	Role      string     `gorm:"size:20;default:'member'" json:"role"` // 角色: owner, admin, member
	IsDeleted bool       `gorm:"default:false" json:"is_deleted"`      // 是否删除会话
	DeletedAt *time.Time `gorm:"index" json:"deleted_at"`              // 删除时间
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	// 关联关系
	Chat Chat `gorm:"foreignKey:ChatID" json:"chat"`
	User User `gorm:"foreignKey:UserID" json:"user"`
}

// User 用户模型（简化版，实际可能来自用户服务）
type User struct {
	ID       uint   `gorm:"primarykey" json:"id"`
	Username string `gorm:"size:50;unique" json:"username"`
	Nickname string `gorm:"size:100" json:"nickname"`
	Avatar   string `gorm:"size:500" json:"avatar"`
}

// collectReadReceipt 消息已读回执模型
type collectReadReceipt struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	collectID uint      `gorm:"index:idx_collect_read" json:"collect_id"` // 消息ID
	UserID    uint      `gorm:"index:idx_collect_read" json:"user_id"`    // 用户ID
	ReadAt    time.Time `json:"read_at"`                                  // 阅读时间
	CreatedAt time.Time `json:"created_at"`

	// 关联关系
	collect collect `gorm:"foreignKey:collectID" json:"collect"`
	User    User    `gorm:"foreignKey:UserID" json:"user"`
}

// TableName 设置表名
func (m *collect) TableName() string {
	return "collects"
}

func (c *Chat) TableName() string {
	return "chats"
}

func (cm *ChatMember) TableName() string {
	return "chat_members"
}

func (u *User) TableName() string {
	return "users"
}

func (mrr *collectReadReceipt) TableName() string {
	return "collect_read_receipts"
}
