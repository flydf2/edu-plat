package constants

// NotificationType 通知类型常量
const (
	NotificationTypeSystem       = "system"
	NotificationTypeActivity     = "activity"
	NotificationTypeCourse       = "course"
	NotificationTypeComment      = "comment"
	NotificationTypeLike         = "like"
	NotificationTypeCollect      = "collect"
	NotificationTypeFollow       = "follow"
	NotificationTypeBlock        = "block"
	NotificationTypeCommentReply = "comment_reply"
	NotificationTypeLikeReply    = "like_reply"
)

// ValidNotificationTypes 有效的通知类型列表
var ValidNotificationTypes = []string{
	NotificationTypeSystem,
	NotificationTypeActivity,
	NotificationTypeCourse,
	NotificationTypeComment,
	NotificationTypeLike,
	NotificationTypeCollect,
	NotificationTypeFollow,
	NotificationTypeBlock,
	NotificationTypeCommentReply,
	NotificationTypeLikeReply,
}

// IsValidNotificationType 检查通知类型是否有效
func IsValidNotificationType(notificationType string) bool {
	for _, validType := range ValidNotificationTypes {
		if validType == notificationType {
			return true
		}
	}
	return false
}
