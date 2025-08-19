package response

import (
	"time"
)

// FileUploadResponse 文件上传响应
// 包含文件信息和可访问的URL
// 用于文件上传API的响应
// @Description 文件上传响应结构
// @Property id 文件ID
// @Property user_id 用户ID
// @Property file_name 文件名
// @Property file_url 可访问的文件URL
// @Property file_size 文件大小
// @Property file_type 文件类型
// @Property created_at 创建时间
// @Property updated_at 更新时间
type FileUploadResponse struct {
	ID        uint      `json:"id"`         // 文件ID
	UserID    uint      `json:"user_id"`    // 用户ID
	FileName  string    `json:"file_name"`  // 文件名
	FileURL   string    `json:"file_url"`   // 可访问的文件URL
	FileSize  int64     `json:"file_size"`  // 文件大小(字节)
	FileType  string    `json:"file_type"`  // 文件类型(MIME)
	CreatedAt time.Time `json:"created_at"` // 创建时间
	UpdatedAt time.Time `json:"updated_at"` // 更新时间
}

// FileListResponse 文件列表响应
type FileListResponse struct {
	Files    []FileUploadResponse `json:"files"`    // 文件列表
	Total    int64                `json:"total"`    // 总数
	Page     int                  `json:"page"`     // 当前页
	PageSize int                  `json:"pageSize"` // 每页数量
}

// BatchUploadResponse 批量上传响应
type BatchUploadResponse struct {
	SuccessCount int                    `json:"success_count"` // 成功数量
	FailedCount  int                    `json:"failed_count"`  // 失败数量
	Files        []FileUploadResponse   `json:"files"`         // 成功上传的文件列表
}