package request

import "errors"

// 请求验证错误
var (
	ErrUserIDRequired       = errors.New("user_id is required")
	ErrTargetUserIDRequired = errors.New("target_user_id is required")
	ErrTitleRequired        = errors.New("title is required")
	ErrContentRequired      = errors.New("content is required")
	ErrTypeRequired         = errors.New("type is required")
	ErrInvalidType          = errors.New("invalid notification type")
	ErrTargetIDRequired     = errors.New("target_id is required")
	ErrTargetTypeRequired   = errors.New("target_type is required")
)
