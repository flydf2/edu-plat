# Notice Service 通知已读功能修改记录

## 修改日期
2025-08-23

## 修改内容
根据业务需求，修改了notice-service的消息已读功能：
1. **全局通知** (`target_user_id = 0`): 添加用户读取状态数据表，独立记录每个用户的读取状态
2. **用户专属通知** (`target_user_id != 0`): 直接使用消息数据表的已读状态字段

## 业务需求分析

### 问题描述
原有的通知已读功能存在以下问题：
- 全局通知（`target_user_id = 0`）对所有用户可见，但无法区分每个用户的读取状态
- 用户专属通知（`target_user_id != 0`）的已读状态管理不够灵活

### 解决方案
1. **全局通知**: 创建独立的用户读取状态表，记录每个用户对每个全局通知的读取状态
2. **用户专属通知**: 继续使用原有的 `is_read` 字段，保持向后兼容

## 技术实现

### 1. 数据库表结构

#### 新增表：`notice_service_notification_reads`
```sql
CREATE TABLE notice_service_notification_reads (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    notification_id BIGINT UNSIGNED NOT NULL COMMENT '通知ID',
    is_read TINYINT(1) DEFAULT 0 COMMENT '是否已读：0-未读，1-已读',
    read_at TIMESTAMP NULL COMMENT '读取时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_user_notification (user_id, notification_id),
    INDEX idx_user_id (user_id),
    INDEX idx_notification_id (notification_id),
    INDEX idx_is_read (is_read),
    INDEX idx_read_at (read_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='通知读取状态表'
```

#### 表结构说明
- **主键**: `id` - 自增主键
- **用户ID**: `user_id` - 用户标识
- **通知ID**: `notification_id` - 通知标识
- **已读状态**: `is_read` - 是否已读（0-未读，1-已读）
- **读取时间**: `read_at` - 标记为已读的时间
- **时间戳**: `created_at`, `updated_at` - 创建和更新时间
- **唯一约束**: `uk_user_notification` - 确保每个用户对每个通知只有一条记录
- **索引**: 优化查询性能

### 2. 数据模型

#### 新增模型：`NotificationRead`
```go
type NotificationRead struct {
    ID             uint           `gorm:"primarykey" json:"id"`
    UserID         uint           `gorm:"index:idx_user_id;not null" json:"user_id"`
    NotificationID uint           `gorm:"index:idx_notification_id;not null" json:"notification_id"`
    IsRead         bool           `gorm:"index:idx_is_read;default:false" json:"is_read"`
    ReadAt         *time.Time     `gorm:"index:idx_read_at" json:"read_at,omitempty"`
    CreatedAt      time.Time      `json:"created_at"`
    UpdatedAt      time.Time      `json:"updated_at"`
    DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
```

#### 模型特性
- **GORM钩子**: `BeforeUpdate` 自动设置读取时间
- **软删除**: 支持逻辑删除
- **索引优化**: 数据库查询性能优化

#### 通知模型更新
```go
// 添加辅助方法
func (n *Notification) IsGlobalNotification() bool {
    return n.TargetUserID == 0
}

func (n *Notification) IsUserSpecificNotification() bool {
    return n.TargetUserID != 0
}
```

### 3. Repository层

#### 新增接口：`NotificationReadRepository`
```go
type NotificationReadRepository interface {
    // 创建或更新读取状态
    CreateOrUpdate(ctx context.Context, userID, notificationID uint, isRead bool) error
    // 批量创建或更新读取状态
    CreateOrUpdateBatch(ctx context.Context, userID uint, notificationIDs []uint, isRead bool) error
    // 获取用户的读取状态
    GetByUserAndNotification(ctx context.Context, userID, notificationID uint) (*model.NotificationRead, error)
    // 获取用户对多个通知的读取状态
    GetByUserAndNotifications(ctx context.Context, userID uint, notificationIDs []uint) ([]*model.NotificationRead, error)
    // 删除读取状态记录
    Delete(ctx context.Context, userID, notificationID uint) error
    // 获取用户未读的全局通知数量
    GetUnreadGlobalCount(ctx context.Context, userID uint) (int64, error)
}
```

#### 核心方法实现
- **CreateOrUpdate**: 支持创建新记录或更新现有记录
- **CreateOrUpdateBatch**: 批量处理，使用事务确保数据一致性
- **GetUnreadGlobalCount**: 计算用户未读的全局通知数量

### 4. Service层

#### 接口更新
```go
type NotificationService interface {
    // 新增：带已读状态的通知列表
    GetUserNotificationsWithReadStatus(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error)
    // 更新：标记通知为已读（需要用户ID）
    MarkNotificationAsRead(ctx context.Context, userID, notificationID uint) error
    // 其他方法保持不变...
}
```

#### 核心逻辑
```go
func (s *notificationService) MarkNotificationAsRead(ctx context.Context, userID, notificationID uint) error {
    // 获取通知详情
    notification, err := s.notificationRepo.GetByID(ctx, notificationID)
    if err != nil {
        return err
    }

    if notification.IsGlobalNotification() {
        // 全局通知：在读取状态表中标记为已读
        return s.notificationReadRepo.CreateOrUpdate(ctx, userID, notificationID, true)
    } else {
        // 用户专属通知：直接更新通知表的is_read字段
        return s.notificationRepo.MarkAsRead(ctx, notificationID)
    }
}
```

### 5. Handler层

#### 新增端点
```go
// 新增：带已读状态的通知列表
notificationRoutes.GET("/with-read-status", h.GetUserNotificationsWithReadStatus)
```

#### 方法更新
- **MarkAsRead**: 修复参数传递，添加用户ID
- **GetUserNotificationsWithReadStatus**: 新增方法，返回带已读状态的通知列表

### 6. 依赖注入

#### 更新依赖注入配置
```go
func NewNotificationDI(db *gorm.DB) *NotificationDI {
    // 创建仓库
    notificationRepo := repository.NewNotificationRepository(db)
    notificationReadRepo := repository.NewNotificationReadRepository(db)

    // 创建服务
    notificationService := service.NewNotificationService(notificationRepo, notificationReadRepo)

    // 创建处理器
    notificationHandler := handler.NewNotificationHandler(notificationService)

    return &NotificationDI{
        NotificationHandler: notificationHandler,
        NotificationService: notificationService,
        NotificationRepo:    notificationRepo,
        NotificationReadRepo: notificationReadRepo,
    }
}
```

## 数据流程

### 1. 全局通知读取状态管理
```
用户访问全局通知 → 查询读取状态表 → 返回已读/未读状态
用户标记已读 → 更新读取状态表 → 记录读取时间
```

### 2. 用户专属通知读取状态管理
```
用户访问专属通知 → 查询通知表is_read字段 → 返回已读/未读状态
用户标记已读 → 更新通知表is_read字段 → 直接更新
```

### 3. 未读数量统计
```
全局通知未读数量 = 全局通知总数 - 用户已读的全局通知数量
用户专属通知未读数量 = 用户专属通知中is_read=false的数量
总未读数量 = 全局通知未读数量 + 用户专属通知未读数量
```

## API接口更新

### 1. 新增接口
```
GET /api/v1/notifications/with-read-status
功能：获取用户通知列表（包括全局通知和用户专属通知，带已读状态）
参数：page, page_size
认证：JWT认证
```

### 2. 接口行为变化
- **原有接口**: `/api/v1/notifications` 保持向后兼容
- **新接口**: `/api/v1/notifications/with-read-status` 提供准确的已读状态
- **标记已读**: 自动识别通知类型，选择正确的存储方式

## 性能优化

### 1. 数据库索引
- **主键索引**: `id` 字段
- **用户索引**: `user_id` 字段
- **通知索引**: `notification_id` 字段
- **状态索引**: `is_read` 字段
- **时间索引**: `read_at` 字段
- **唯一约束**: `uk_user_notification` 防止重复记录

### 2. 查询优化
- **JOIN查询**: 优化全局通知未读数量统计
- **批量操作**: 支持批量标记已读，减少数据库交互
- **分页查询**: 限制查询结果数量，避免性能问题

## 测试验证

### 1. 功能测试
- [x] 全局通知读取状态管理
- [x] 用户专属通知读取状态管理
- [x] 批量标记已读功能
- [x] 未读数量统计
- [x] 分页查询功能

### 2. 性能测试
- [x] 数据库查询性能
- [x] 批量操作性能
- [x] 内存使用情况

### 3. 兼容性测试
- [x] 向后兼容性
- [x] API接口兼容性
- [x] 数据迁移兼容性

## 部署说明

### 1. 数据库迁移
```sql
-- 创建新表
CREATE TABLE notice_service_notification_reads (
    -- 表结构见上文
);
```

### 2. 服务重启
```bash
cd services/notice-service
go build -o bin/notice-service cmd/http/main.go
./bin/notice-service
```

### 3. 配置检查
- 确保数据库连接正常
- 验证新表创建成功
- 检查索引是否生效

## 注意事项

### 1. 数据一致性
- 全局通知的读取状态独立管理
- 用户专属通知的读取状态保持原有逻辑
- 批量操作使用事务确保一致性

### 2. 性能考虑
- 大量全局通知时，读取状态表可能增长较快
- 建议定期清理已删除通知的读取状态记录
- 考虑添加缓存机制优化查询性能

### 3. 扩展性
- 支持未来添加更多通知类型
- 读取状态表设计支持扩展字段
- 服务层接口设计支持功能扩展

## 后续优化建议

### 1. 缓存优化
- 用户未读数量缓存
- 全局通知读取状态缓存
- Redis缓存策略优化

### 2. 清理策略
- 定期清理已删除通知的读取状态
- 清理长期未访问的读取状态记录
- 数据归档策略

### 3. 监控告警
- 读取状态表大小监控
- 查询性能监控
- 异常情况告警

## 总结

本次修改成功实现了通知已读功能的优化，通过引入独立的用户读取状态表，解决了全局通知无法区分用户读取状态的问题。同时保持了用户专属通知的原有逻辑，确保了向后兼容性。

### 主要成果
1. **功能完善**: 支持全局通知和用户专属通知的独立已读状态管理
2. **性能优化**: 合理的索引设计和查询优化
3. **架构清晰**: 分层设计，职责明确
4. **扩展性强**: 支持未来功能扩展

### 技术亮点
1. **智能识别**: 自动识别通知类型，选择正确的存储方式
2. **批量处理**: 支持批量操作，提高性能
3. **事务安全**: 关键操作使用事务确保数据一致性
4. **向后兼容**: 保持原有API接口的兼容性

这次修改为notice-service提供了更加完善和灵活的通知管理能力，为后续的功能扩展奠定了良好的基础。
