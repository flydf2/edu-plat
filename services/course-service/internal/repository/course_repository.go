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
	// 获取指定老师所有课程的学生
	GetTeacherCourseStudents(ctx context.Context, teacherID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error)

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
	// GetStudentEnrollments 获取指定学生的所有报课信息
	GetStudentEnrollments(ctx context.Context, studentID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error)
	// GetLearningStats 获取学生学习统计
	GetLearningStats(ctx context.Context, studentID int64) (map[string]interface{}, error)
	// GetStudentAverageScore 获取学生平均成绩
	GetStudentAverageScore(ctx context.Context, studentID int64) (float64, error)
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

// GetStudentEnrollments 获取指定学生的所有报课信息
func (r *courseRepository) GetStudentEnrollments(ctx context.Context, studentID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error) {
	var enrollments []*model.Enrollment
	var total int64

	// 构建查询
	query := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("user_id = ?", studentID)

	// 应用过滤条件
	if status, ok := filters["status"]; ok {
		query = query.Where("status = ?", status)
	}
	if courseID, ok := filters["course_id"]; ok {
		query = query.Where("course_id = ?", courseID)
	}

	// 预加载相关信息
	query = query.Preload("Course")

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&enrollments).Error; err != nil {
		return nil, 0, err
	}

	return enrollments, total, nil
}

// GetLearningStats 获取学生学习统计
func (r *courseRepository) GetLearningStats(ctx context.Context, studentID int64) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 查询报名课程数量
	var enrolledCourses int64
	enrolledQuery := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("user_id = ?", studentID)
	if err := enrolledQuery.Count(&enrolledCourses).Error; err != nil {
		return nil, err
	}
	stats["enrolled_courses"] = enrolledCourses

	// 查询已完成课程数量
	var completedCourses int64
	completedQuery := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("user_id = ? AND status = ?", studentID, "completed")
	if err := completedQuery.Count(&completedCourses).Error; err != nil {
		return nil, err
	}
	stats["completed_courses"] = completedCourses

	// 查询学习时长（假设存在learning_records表）
	var learningHours float64
	learningQuery := r.db.WithContext(ctx).Table("learning_records").Select("SUM(duration) as total_duration").Where("user_id = ?", studentID)
	if err := learningQuery.Scan(&learningHours).Error; err != nil {
		// 如果表不存在或查询失败，设置为0
		learningHours = 0
	}
	stats["learning_hours"] = learningHours

	// 查询待完成作业数量（假设存在assignments表）
	var pendingAssignments int64
	assignmentQuery := r.db.WithContext(ctx).Table("assignments").Where("student_id = ? AND status = ?", studentID, "pending")
	if err := assignmentQuery.Count(&pendingAssignments).Error; err != nil {
		// 如果表不存在或查询失败，设置为0
		pendingAssignments = 0
	}
	stats["pending_assignments"] = pendingAssignments

	return stats, nil
}

// GetStudentAverageScore 获取学生平均成绩
func (r *courseRepository) GetStudentAverageScore(ctx context.Context, studentID int64) (float64, error) {
	var averageScore float64

	// 假设存在score_records表，存储学生的成绩记录
	// 查询学生的平均成绩
	query := r.db.WithContext(ctx).Table("score_records").
		Select("COALESCE(AVG(score), 0) as average_score").
		Where("student_id = ?", studentID)

	// 执行查询并扫描结果
	if err := query.Scan(&averageScore).Error; err != nil {
		// 如果表不存在或查询失败，返回0和错误
		return 0, err
	}

	return averageScore, nil
}
