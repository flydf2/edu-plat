package request

// UpdateUserRequest 更新用户信息请求
type UpdateUserRequest struct {
	RealName  string `json:"real_name" binding:"omitempty,max=50"`
	AvatarURL string `json:"avatar_url" binding:"omitempty,url"`
	Gender    int    `json:"gender" binding:"omitempty,oneof=1 2"`
	BirthDate string `json:"birth_date" binding:"omitempty,datetime=2006-01-02"`
}
