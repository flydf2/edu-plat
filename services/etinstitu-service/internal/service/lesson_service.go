package service

import (
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
)

// LessonService 课时服务接口定义
type LessonService interface {
	// 创建课时
	CreateLesson(lesson *model.Lesson) (*model.Lesson, error)
	// 获取课时详情
	GetLessonByID(id uint) (*model.Lesson, error)
	// 获取课时列表
	GetLessonList(params *model.LessonQueryParams) ([]model.Lesson, int64, error)
	// 获取指定课程的课时列表
	GetLessonListByCourseID(courseID uint, params *model.LessonQueryParams) ([]model.Lesson, int64, error)
	// 更新课时
	UpdateLesson(lesson *model.Lesson) (*model.Lesson, error)
	// 删除课时
	DeleteLesson(id uint) error
	// 批量删除课时
	BatchDeleteLessons(ids []uint) error
	// 更新课时状态
	UpdateLessonStatus(ids []uint, status string) error
	// 更新课时排序权重
	UpdateLessonSortWeight(id uint, sortWeight int) error
	// 更新课时顺序
	UpdateLessonOrders(courseID uint, lessonOrders []model.LessonOrderItem) error
	// 获取课时统计数据
	GetLessonStatistics() (map[string]int64, error)
}