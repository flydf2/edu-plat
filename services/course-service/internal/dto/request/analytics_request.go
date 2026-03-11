package request

import "github.com/gin-gonic/gin"

// TeacherAnalyticsRequest 教师分析数据请求
type TeacherAnalyticsRequest struct {
	TimeRange string `form:"timeRange" binding:"required,oneof=7d 30d term"`
}

// Validate 验证请求参数
func (r *TeacherAnalyticsRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindQuery(r); err != nil {
		return err
	}
	return nil
}
