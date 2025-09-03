package handler

import (
	"strconv"
)

// ConvertToMillisecond 将时间戳转换为毫秒格式
// 判断逻辑：如果时间戳小于1e12（大致相当于2286年的秒级时间戳），则认为是秒级，需要转换为毫秒
func ConvertToMillisecond(timestampStr string) (int64, error) {
	timestamp, err := strconv.ParseInt(timestampStr, 10, 64)
	if err != nil {
		return 0, err
	}

	// 判断时间戳是秒还是毫秒
	// 小于1e12的时间戳认为是秒级（因为1e12毫秒大约是31,688年，而1e12秒大约是31,688,738年）
	// 这里使用1e12作为阈值来区分秒和毫秒
	if timestamp < 1000000000000 {
		// 秒级时间戳，转换为毫秒
		timestamp *= 1000
	}

	return timestamp, nil
}