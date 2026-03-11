package utils

import "time"

// CalculateStartDate 根据时间范围计算起始日期
func CalculateStartDate(timeRange string) time.Time {
	now := time.Now()

	switch timeRange {
	case "7d":
		return now.AddDate(0, 0, -7)
	case "30d":
		return now.AddDate(0, 0, -30)
	case "term":
		// 假设学期从9月开始，到次年6月结束
		if now.Month() >= 9 {
			return time.Date(now.Year(), 9, 1, 0, 0, 0, 0, now.Location())
		} else {
			return time.Date(now.Year()-1, 9, 1, 0, 0, 0, 0, now.Location())
		}
	default:
		return now.AddDate(0, 0, -7) // 默认7天
	}
}

// CalculateChangeRate 计算变化率
func CalculateChangeRate(current, previous float64) float64 {
	if previous == 0 {
		if current == 0 {
			return 0
		}
		return 100
	}
	return ((current - previous) / previous) * 100
}
