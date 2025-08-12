package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"gorm.io/gorm"
)

// CourseRepository 课程仓库接口
type CourseRepository interface {
	// 创建课程
	CreateCourse(ctx context.Context, course *model.Course) error
	// 获取课程列表
	GetCourseList(ctx context.Context, page, pageSize int, filters map[string]interface{}) ([]*model.Course, int64, error)
	// 搜索课程
	SearchCourses(ctx context.Context, keyword string, page, pageSize int) ([]*model.Course, int64, error)
	// 按日期范围查询课程
	GetCoursesByDateRange(ctx context.Context, startDate, endDate string, page, pageSize int) ([]*model.Course, int64, error)
	// 获取推荐课程
	GetRecommendedCourses(ctx context.Context, userID int64, page, pageSize int) ([]*model.Course, int64, error)
	// 获取课程详情
	GetCourseByID(ctx context.Context, id int64) (*model.Course, error)
	// 更新课程
	UpdateCourse(ctx context.Context, course *model.Course) error
	// 删除课程
	DeleteCourse(ctx context.Context, id int64) error
	// 获取用户报名的课程
	GetUserEnrollments(ctx context.Context, userID int64, page, pageSize int) ([]*model.Enrollment, int64, error)
	// 获取章节下的课时
	GetLessonsByChapterID(ctx context.Context, chapterID int64) ([]*model.Lesson, error)

	// 学员报名课程
	EnrollCourse(ctx context.Context, enrollment *model.Enrollment) error
	// UnEnrollCourse 取消报名课程
	UnEnrollCourse(ctx context.Context, userID, courseID int64) error
	// 检查学员是否已报名课程
	CheckEnrollment(ctx context.Context, userID, courseID int64) (bool, error)
	// 获取课程下的章节
	GetChapters(ctx context.Context, courseID int64) ([]*model.Chapter, error)
	// GetCourseStudents 获取课程报名的学生用户信息
	GetCourseStudents(ctx context.Context, courseID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error)
}

// courseRepository 课程仓库实现
type courseRepository struct {
	db *gorm.DB
}

// NewCourseRepository 创建课程仓库实例
func NewCourseRepository(db *gorm.DB) CourseRepository {
	return &courseRepository{
		db: db,
	}
}
