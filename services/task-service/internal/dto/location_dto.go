package dto

import (
	"time"
)

// 位置类型枚举
type LocationType string

const (
	LocationTypeHome   LocationType = "home"   // 家庭地址
	LocationTypeSchool LocationType = "school" // 学校地址
	LocationTypeOffice LocationType = "office" // 办公地址
	LocationTypeOther  LocationType = "other"  // 其他地址
)

// CreateLocationRequest 创建位置请求
// @Description 创建位置的请求参数
type CreateLocationRequest struct {
	Name      string       `json:"name" binding:"required,min=2,max=50"`
	Type      LocationType `json:"type" binding:"required,oneof=home school office other"`
	Address   string       `json:"address" binding:"required,min=5,max=200"`
	Latitude  float64      `json:"latitude" binding:"required,min=-90,max=90"`
	Longitude float64      `json:"longitude" binding:"required,min=-180,max=180"`
	Radius    float64      `json:"radius" binding:"required,min=10,max=5000"`
	IsDefault bool         `json:"is_default"`
}

// UpdateLocationRequest 更新位置请求
type UpdateLocationRequest struct {
	Name      *string       `json:"name" binding:"omitempty,min=2,max=50"`
	Type      *LocationType `json:"type" binding:"omitempty,oneof=home school office other"`
	Address   *string       `json:"address" binding:"omitempty,min=5,max=200"`
	Latitude  *float64      `json:"latitude" binding:"omitempty,min=-90,max=90"`
	Longitude *float64      `json:"longitude" binding:"omitempty,min=-180,max=180"`
	Radius    *float64      `json:"radius" binding:"omitempty,min=10,max=5000"`
	IsDefault *bool         `json:"is_default"`
}

// LocationQueryParams 位置查询参数
type LocationQueryParams struct {
	Type      string `form:"type"`
	IsDefault *bool  `form:"is_default"`
	Page      int    `form:"page" default:"1"`
	PageSize  int    `form:"page_size" default:"10"`
}

// LocationResponse 位置响应
type LocationResponse struct {
	ID        uint         `json:"id"`
	Name      string       `json:"name"`
	Type      LocationType `json:"type"`
	Address   string       `json:"address"`
	Latitude  float64      `json:"latitude"`
	Longitude float64      `json:"longitude"`
	Radius    float64      `json:"radius"`
	IsDefault bool         `json:"is_default"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// LocationListResponse 位置列表响应
type LocationListResponse struct {
	List     []LocationResponse `json:"list"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

// AddressValidationRequest 地址验证请求
type AddressValidationRequest struct {
	Address string `json:"address" binding:"required"`
}

// AddressValidationResponse 地址验证响应
type AddressValidationResponse struct {
	Valid      bool    `json:"valid"`
	Latitude   float64 `json:"latitude,omitempty"`
	Longitude  float64 `json:"longitude,omitempty"`
	Formatted  string  `json:"formatted,omitempty"`
	Error      string  `json:"error,omitempty"`
}

// NearbyLocationRequest 附近位置请求
type NearbyLocationRequest struct {
	Latitude  float64 `json:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
	Distance  float64 `json:"distance" binding:"required,min=0.1,max=10"` // 单位：公里
	Page      int     `json:"page" default:"1"`
	PageSize  int     `json:"page_size" default:"10"`
}

// SetDefaultLocationRequest 设置默认位置请求
type SetDefaultLocationRequest struct {
	LocationID uint `json:"location_id" binding:"required"`
}