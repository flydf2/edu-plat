package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// GenerateID 生成随机ID
func GenerateID(length int) string {
	bytes := make([]byte, length)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// GenerateStreamKey 生成直播推流密钥
func GenerateStreamKey(userID uint64) string {
	return fmt.Sprintf("%d_%s", userID, GenerateID(16))
}

// GenerateRoomID 生成直播间ID
func GenerateRoomID() string {
	timestamp := time.Now().Unix()
	randomPart := GenerateID(4)
	return fmt.Sprintf("%d_%s", timestamp, randomPart)
}

// ValidateRoomName 验证直播间名称
func ValidateRoomName(name string, maxLength int) error {
	if name == "" {
		return fmt.Errorf("直播间名称不能为空")
	}

	if utf8.RuneCountInString(name) > maxLength {
		return fmt.Errorf("直播间名称长度不能超过%d个字符", maxLength)
	}

	// 检查是否包含特殊字符
	if matched, _ := regexp.MatchString(`[<>\"'&]`, name); matched {
		return fmt.Errorf("直播间名称不能包含特殊字符")
	}

	return nil
}

// IsValidRoomName 验证直播间名称（与ValidateRoomName相同功能，为了兼容现有代码）
func IsValidRoomName(name string) bool {
	if name == "" {
		return false
	}
	if utf8.RuneCountInString(name) > 20 {
		return false
	}
	if matched, _ := regexp.MatchString(`[<>\"'&]`, name); matched {
		return false
	}
	return true
}

// GenerateLiveRoomID 生成直播间ID（与GenerateRoomID相同功能，为了兼容现有代码）
func GenerateLiveRoomID() string {
	return GenerateRoomID()
}

// ValidateRoomDesc 验证直播间描述
func ValidateRoomDesc(desc string, maxLength int) error {
	if utf8.RuneCountInString(desc) > maxLength {
		return fmt.Errorf("直播间描述长度不能超过%d个字符", maxLength)
	}

	return nil
}

// ParseUserID 解析用户ID
func ParseUserID(userIDStr interface{}) (uint, error) {
	switch v := userIDStr.(type) {
	case string:
		id, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			return 0, fmt.Errorf("无效的用户ID格式")
		}
		return uint(id), nil
	case float64:
		return uint(v), nil
	case uint:
		return v, nil
	case int:
		if v < 0 {
			return 0, fmt.Errorf("用户ID不能为负数")
		}
		return uint(v), nil
	default:
		return 0, fmt.Errorf("无效的用户ID类型")
	}
}

// FormatDuration 格式化时长
func FormatDuration(seconds int) string {
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60
	secs := seconds % 60

	if hours > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, secs)
	}
	return fmt.Sprintf("%02d:%02d", minutes, secs)
}

// SanitizeString 清理字符串
func SanitizeString(input string) string {
	// 移除HTML标签
	re := regexp.MustCompile(`<[^>]*>`)
	cleaned := re.ReplaceAllString(input, "")

	// 移除多余的空白字符
	cleaned = strings.TrimSpace(cleaned)
	cleaned = regexp.MustCompile(`\s+`).ReplaceAllString(cleaned, " ")

	return cleaned
}

// IsValidStreamFormat 验证直播流格式
func IsValidStreamFormat(format string, allowedFormats []string) bool {
	for _, allowed := range allowedFormats {
		if strings.ToLower(format) == strings.ToLower(allowed) {
			return true
		}
	}
	return false
}

// FormatBytes 格式化字节大小
func FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// GetTimeRange 获取时间范围
func GetTimeRange(rangeType string) (time.Time, time.Time) {
	now := time.Now()
	var start, end time.Time

	switch rangeType {
	case "today":
		start = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		end = start.AddDate(0, 0, 1)
	case "yesterday":
		yesterday := now.AddDate(0, 0, -1)
		start = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, yesterday.Location())
		end = start.AddDate(0, 0, 1)
	case "week":
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		start = now.AddDate(0, 0, -weekday+1)
		start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
		end = start.AddDate(0, 0, 7)
	case "month":
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		end = start.AddDate(0, 1, 0)
	default:
		start = now
		end = now
	}

	return start, end
}
