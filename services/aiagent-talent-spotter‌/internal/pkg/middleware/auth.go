package middleware

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
)

// LoginRequired 登录验证中间件
func LoginRequired() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// 简化实现，直接通过
		c.Next(ctx)
	}
}

// AdminRequired 管理员权限验证中间件
func AdminRequired() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// 简化实现，直接通过
		c.Next(ctx)
	}
}

// SuperAdminRequired 超级管理员权限验证中间件
func SuperAdminRequired() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// 简化实现，直接通过
		c.Next(ctx)
	}
}
