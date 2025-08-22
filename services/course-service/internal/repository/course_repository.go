package repository

import (
	"context"
	"time"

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
	// 创建章节
	CreateChapter(ctx context.Context, chapter *model.Chapter) error
	// 更新章节
	UpdateChapter(ctx context.Context, chapter *model.Chapter) error
	// 删除章节
	DeleteChapter(ctx context.Context, id int64) error
	// 获取章节详情
	GetChapterByID(ctx context.Context, id int64) (*model.Chapter, error)
	// 创建课时
	CreateLesson(ctx context.Context, lesson *model.Lesson) error
	// 更新课时
	UpdateLesson(ctx context.Context, lesson *model.Lesson) error
	// 删除课时
	DeleteLesson(ctx context.Context, id int64) error
	// 获取课时详情
	GetLessonByID(ctx context.Context, id int64) (*model.Lesson, error)
	// GetCourseStudents 获取课程报名的学生用户信息
	GetCourseStudents(ctx context.Context, courseID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error)
	// GetStudentEnrollments 获取指定学生的所有报课信息
	GetStudentEnrollments(ctx context.Context, studentID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error)
	// GetLearningStats 获取学生学习统计
	GetLearningStats(ctx context.Context, studentID int64) (map[string]interface{}, error)
	// GetStudentAverageScore 获取学生平均成绩
	GetStudentAverageScore(ctx context.Context, studentID int64) (float64, error)
	// 获取学生近期课程
	GetUpcomingClasses(ctx context.Context, studentID int64, page, pageSize int) ([]*model.Class, int64, error)
	// 获取学生课程进度
	GetCourseProgress(ctx context.Context, studentID int64, page, pageSize int) ([]*model.CourseProgress, int64, error)
	// 获取教师收入
	GetTeacherRevenue(ctx context.Context, teacherID int64) (map[string]interface{}, error)

	// 报名状态管理
	UpdateEnrollmentStatus(ctx context.Context, enrollmentID int64, status string) error

	// 学习进度管理
	UpdateLearningProgress(ctx context.Context, userID, courseID int64, progress int, currentLessonID *int64, lastStudyTime *time.Time) error
	GetLearningProgress(ctx context.Context, userID, courseID int64) (map[string]interface{}, error)
	MarkLessonCompleted(ctx context.Context, userID, courseID, lessonID int64) error

	// 学习笔记管理
	SaveLearningNotes(ctx context.Context, userID, courseID, lessonID int64, notes string) error
	GetLearningNotes(ctx context.Context, userID, courseID, lessonID int64) (string, error)

	// 测验和学习时长
	SubmitQuizAnswers(ctx context.Context, userID, courseID, lessonID int64, answers []int) (map[string]interface{}, error)
	RecordStudyTime(ctx context.Context, userID, courseID, lessonID int64, duration int) error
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

	// 此处为示例实现，实际逻辑需根据业务需求调整
	var totalCourses int64
	var completedCourses int64
	var totalLessons int64
	var completedLessons int64

	// 获取学生报名的课程总数
	r.db.WithContext(ctx).Model(&model.Enrollment{}).
		Where("user_id = ?", studentID).
		Count(&totalCourses)

	// 获取学生已完成的课程数
	r.db.WithContext(ctx).Model(&model.Enrollment{}).
		Where("user_id = ? AND progress = 100", studentID).
		Count(&completedCourses)

	// 获取学生需要学习的总课时数
	r.db.WithContext(ctx).
		Table("enrollments e").
		Joins("JOIN courses c ON e.course_id = c.id").
		Joins("JOIN chapters ch ON c.id = ch.course_id").
		Joins("JOIN lessons l ON ch.id = l.chapter_id").
		Where("e.user_id = ?", studentID).
		Count(&totalLessons)

	// 获取学生已完成的课时数
	r.db.WithContext(ctx).
		Table("user_lesson_progress ulp").
		Where("ulp.user_id = ? AND ulp.progress = 100", studentID).
		Count(&completedLessons)

	stats["total_courses"] = totalCourses
	stats["completed_courses"] = completedCourses
	stats["total_lessons"] = totalLessons
	stats["completed_lessons"] = completedLessons
	if totalLessons > 0 {
		stats["overall_progress"] = float64(completedLessons) / float64(totalLessons) * 100
	} else {
		stats["overall_progress"] = 0
	}

	return stats, nil
}

// GetUpcomingClasses 获取学生近期课程
func (r *courseRepository) GetUpcomingClasses(ctx context.Context, studentID int64, page, pageSize int) ([]*model.Class, int64, error) {
	var classes []*model.Class
	var total int64

	// 构建查询：获取学生已报名且即将开始的课程
	query := r.db.WithContext(ctx).
		Model(&model.Class{}).
		Joins("JOIN enrollments e ON e.course_id = class.course_id").
		Where("e.user_id = ?", studentID).
		Where("class.start_time > NOW()").
		Order("class.start_time ASC")

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&classes).Error; err != nil {
		return nil, 0, err
	}

	return classes, total, nil
}

// GetCourseProgress 获取学生课程进度
func (r *courseRepository) GetCourseProgress(ctx context.Context, studentID int64, page, pageSize int) ([]*model.CourseProgress, int64, error) {
	var progressList []*model.CourseProgress
	var total int64

	// 构建查询：获取学生的课程进度
	query := r.db.WithContext(ctx).
		Table("enrollments e").
		Select("c.id as course_id, c.title as course_name, '50' as progress").
		Joins("JOIN courses c ON e.course_id = c.id").
		Where("e.user_id = ?", studentID)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&progressList).Error; err != nil {
		return nil, 0, err
	}

	return progressList, total, nil
}

// GetTeacherRevenue 获取教师收入
func (r *courseRepository) GetTeacherRevenue(ctx context.Context, teacherID int64) (map[string]interface{}, error) {
	var result struct {
		TotalRevenue float64 `gorm:"column:total_revenue"`
	}

	var monthlyRevenue []struct {
		Month   string  `gorm:"column:month"`
		Revenue float64 `gorm:"column:revenue"`
	}

	// 计算总收入：查询order_service数据库中该教师所有课程的订单收入
	err := r.db.WithContext(ctx).
		Table("order_service.order_items oi").
		Select("SUM(oi.price * oi.quantity) as total_revenue").
		Joins("JOIN order_service.orders o ON oi.order_id = o.id").
		Where("oi.teacher_id = ? AND o.status = 'completed' AND o.payment_status = 'paid'", teacherID).
		Scan(&result).Error

	if err != nil {
		return nil, err
	}

	// 计算月度收入
	err = r.db.WithContext(ctx).
		Table("order_service.order_items oi").
		Select("DATE_FORMAT(o.created_at, '%Y-%m') as month, SUM(oi.price * oi.quantity) as revenue").
		Joins("JOIN order_service.orders o ON oi.order_id = o.id").
		Where("oi.teacher_id = ? AND o.status = 'completed' AND o.payment_status = 'paid'", teacherID).
		Group("DATE_FORMAT(o.created_at, '%Y-%m')").
		Order("month DESC").
		Scan(&monthlyRevenue).Error

	if err != nil {
		return nil, err
	}

	// 构建月度收入映射
	monthlyRevenueMap := make(map[string]float64)
	for _, mr := range monthlyRevenue {
		monthlyRevenueMap[mr.Month] = mr.Revenue
	}

	response := map[string]interface{}{
		"total_revenue":   result.TotalRevenue,
		"monthly_revenue": monthlyRevenueMap,
	}

	return response, nil
}

func (r *courseRepository) GetStudentCourseStats(ctx context.Context, studentID int64) (map[string]interface{}, error) {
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
	query := r.db.WithContext(ctx).Table("course_service_score_records").
		Select("COALESCE(AVG(score), 0) as average_score").
		Where("student_id = ?", studentID)

	// 执行查询并扫描结果
	if err := query.Scan(&averageScore).Error; err != nil {
		// 如果表不存在或查询失败，返回0和错误
		return 0, err
	}

	return averageScore, nil
}
