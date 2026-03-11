package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// GenerateTraceID 生成追踪ID (32位十六进制字符串)
func GenerateTraceID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// GenerateSpanID 生成SpanID (16位十六进制字符串)
func GenerateSpanID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// GenerateUUID 生成UUID
func GenerateUUID() string {
	return uuid.New().String()
}

// GetCurrentTimestamp 获取当前时间戳（微秒）
func GetCurrentTimestamp() int64 {
	return time.Now().UnixMicro()
}

// CalculateDuration 计算持续时间（微秒）
func CalculateDuration(startTime, endTime int64) int64 {
	if endTime <= startTime {
		return 0
	}
	return endTime - startTime
}

// FormatDuration 格式化持续时间
func FormatDuration(duration int64) string {
	if duration < 1000 {
		return fmt.Sprintf("%dμs", duration)
	} else if duration < 1000000 {
		return fmt.Sprintf("%.2fms", float64(duration)/1000)
	} else {
		return fmt.Sprintf("%.2fs", float64(duration)/1000000)
	}
}

// ParseInt64 安全解析字符串为int64
func ParseInt64(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

// ParseFloat64 安全解析字符串为float64
func ParseFloat64(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}

// IsValidTraceID 验证TraceID格式
func IsValidTraceID(traceID string) bool {
	if len(traceID) != 32 {
		return false
	}
	_, err := hex.DecodeString(traceID)
	return err == nil
}

// IsValidSpanID 验证SpanID格式
func IsValidSpanID(spanID string) bool {
	if len(spanID) != 16 {
		return false
	}
	_, err := hex.DecodeString(spanID)
	return err == nil
}

// ContainsString 检查字符串切片是否包含指定字符串
func ContainsString(slice []string, str string) bool {
	for _, s := range slice {
		if s == str {
			return true
		}
	}
	return false
}

// MergeMaps 合并两个map
func MergeMaps(m1, m2 map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range m1 {
		result[k] = v
	}
	for k, v := range m2 {
		result[k] = v
	}
	return result
}
