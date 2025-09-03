package service

import (
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
)

// CourseService 课程服务接口定义
type CourseService interface {
	// 创建课程
	CreateCourse(course *model.Course) (*model.Course, error)
	// 获取课程详情
	GetCourseByID(id uint) (*model.Course, error)
	// 获取课程列表
	GetCourseList(params *model.CourseQueryParams) ([]model.Course, int64, error)
	// 更新课程
	UpdateCourse(course *model.Course) (*model.Course, error)
	// 删除课程
	DeleteCourse(id uint) error
	// 批量删除课程
	BatchDeleteCourses(ids []uint) error
	// 更新课程状态
	UpdateCourseStatus(ids []uint, status string) error
	// 更新课程排序权重
	UpdateCourseSortWeight(id uint, sortWeight int) error
	// 获取热门课程
	GetHotCourses(count int) ([]model.Course, error)
	// 获取推荐课程
	GetRecommendedCourses(count int) ([]model.Course, error)
	// 获取课程统计数据
	GetCourseStatistics() (map[string]int64, error)
}