package service

import (
	"context"
	"time"

	"github.com/flydf2/edu-plat/services/course-service/internal/dto/response"
	"github.com/flydf2/edu-plat/services/course-service/internal/model"
	"github.com/flydf2/edu-plat/services/course-service/internal/repository"
)

// CourseService 课程服务接口
type CourseService interface {
	// 创建课程
	CreateCourse(ctx context.Context, course *model.Course) error
	// 获取课程列表
	GetCourseList(ctx context.Context, page, pageSize int, filters map[string]interface{}) ([]*model.Course, int64, error)
	// 搜索课程
	SearchCourses(ctx context.Context, keyword string, page, pageSize int) ([]*model.Course, int64, error)
	// 按日期范围查询课程
	GetCoursesByDateRange(ctx context.Context, startDate, endDate string, page, pageSize int) ([]*model.Course, int64, error)
	// 按分类查询课程（包括子分类）
	GetCoursesByCategory(ctx context.Context, categoryID int64, page, pageSize int) ([]*model.Course, int64, error)
	// 获取课程详情
	GetCourseByID(ctx context.Context, id int64) (*model.Course, error)
	// 更新课程
	UpdateCourse(ctx context.Context, course *model.Course) error
	// 更新课程状态
	UpdateCourseStatus(ctx context.Context, courseID int64, status string) error
	// 批量更新课程状态
	BatchUpdateCourseStatus(ctx context.Context, courseIDs []int64, status string) error
	// 删除课程
	DeleteCourse(ctx context.Context, id int64) error
	// 获取课程章节
	GetChaptersByCourseID(ctx context.Context, courseID int64) ([]*model.Chapter, error)
	// 创建章节
	CreateChapter(ctx context.Context, chapter *model.Chapter) error
	// 更新章节
	UpdateChapter(ctx context.Context, chapter *model.Chapter) error
	// 删除章节
	DeleteChapter(ctx context.Context, id int64) error
	// 获取章节详情
	GetChapterByID(ctx context.Context, id int64) (*model.Chapter, error)
	// 获取章节下的课时
	GetLessonsByChapterID(ctx context.Context, chapterID int64) ([]*model.Lesson, error)
	// 创建课时
	CreateLesson(ctx context.Context, lesson *model.Lesson) error
	// 更新课时
	UpdateLesson(ctx context.Context, lesson *model.Lesson) error
	// 删除课时
	DeleteLesson(ctx context.Context, id int64) error
	// 获取课时详情
	GetLessonByID(ctx context.Context, id int64) (*model.Lesson, error)
	// 学员报名课程
	EnrollCourse(ctx context.Context, enrollment *model.Enrollment) error
	// 取消报名课程
	UnEnrollCourse(ctx context.Context, userID, courseID int64) error
	// 检查学员是否已报名课程
	CheckEnrollment(ctx context.Context, userID, courseID int64) (bool, error)
	// 获取学员已报名课程
	GetUserEnrollments(ctx context.Context, userID int64, page, pageSize int) ([]*model.Enrollment, int64, error)
	// 获取推荐课程
	GetRecommendedCourses(ctx context.Context, userID int64, page, pageSize int) ([]*model.Course, int64, error)
	// 获取课程报名的学生用户信息
	GetCourseStudents(ctx context.Context, courseID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error)
	// 获取指定老师所有课程的学生信息
	GetTeacherCourseStudents(ctx context.Context, teacherID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error)
	// 获取指定学生的所有报课信息
	GetStudentEnrollments(ctx context.Context, studentID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error)
	// 获取学生学习统计
	GetLearningStats(ctx context.Context, studentID int64) (map[string]interface{}, error)
	// 获取学生平均成绩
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

	// 教师统计相关接口
	GetTeacherStats(ctx context.Context, filters map[string]interface{}) (map[string]interface{}, error)
	GetTeacherDetailStats(ctx context.Context, teacherID int64) (map[string]interface{}, error)
	GetSimilarTeachers(ctx context.Context, teacherID int64, limit int) ([]map[string]interface{}, error)

	// 课程分析相关接口
	GetCourseProgressAnalytics(ctx context.Context, courseID int64) (map[string]interface{}, error)
	GetCourseEarningsAnalytics(ctx context.Context, courseID int64, period string) (map[string]interface{}, error)
	GetCourseBehaviorAnalytics(ctx context.Context, courseID int64) (map[string]interface{}, error)

	// 教师分析相关接口
	GetTeacherAnalytics(ctx context.Context, teacherID int64, timeRange string) (*response.TeacherAnalyticsResponse, error)
	// 获取指定老师的指定学生的所有课程
	GetTeacherStudentCourses(ctx context.Context, teacherID, studentID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error)
}

// courseService 课程服务实现
type courseService struct {
	repo            repository.CourseRepository
	categoryService CategoryService
}

// NewCourseService 创建课程服务实例
func NewCourseService(repo repository.CourseRepository, categoryService CategoryService) CourseService {
	return &courseService{
		repo:            repo,
		categoryService: categoryService,
	}
}

// GetStudentEnrollments 获取指定学生的所有报课信息
func (s *courseService) GetStudentEnrollments(ctx context.Context, studentID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error) {
	return s.repo.GetStudentEnrollments(ctx, studentID, page, pageSize, filters)
}

// GetLearningStats 获取学生学习统计
func (s *courseService) GetLearningStats(ctx context.Context, studentID int64) (map[string]interface{}, error) {
	return s.repo.GetLearningStats(ctx, studentID)
}

// GetStudentAverageScore 获取学生平均成绩
func (s *courseService) GetStudentAverageScore(ctx context.Context, studentID int64) (float64, error) {
	return s.repo.GetStudentAverageScore(ctx, studentID)
}

// GetUpcomingClasses 获取学生近期课程
func (s *courseService) GetUpcomingClasses(ctx context.Context, studentID int64, page, pageSize int) ([]*model.Class, int64, error) {
	return s.repo.GetUpcomingClasses(ctx, studentID, page, pageSize)
}

// GetCourseProgress 获取学生课程进度
func (s *courseService) GetCourseProgress(ctx context.Context, studentID int64, page, pageSize int) ([]*model.CourseProgress, int64, error) {
	return s.repo.GetCourseProgress(ctx, studentID, page, pageSize)
}

// GetTeacherRevenue 获取教师收入
func (s *courseService) GetTeacherRevenue(ctx context.Context, teacherID int64) (map[string]interface{}, error) {
	return s.repo.GetTeacherRevenue(ctx, teacherID)
}

// GetTeacherStudentCourses 获取指定老师的指定学生的所有课程
func (s *courseService) GetTeacherStudentCourses(ctx context.Context, teacherID, studentID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error) {
	// 添加教师ID到过滤参数
	if filters == nil {
		filters = make(map[string]interface{})
	}
	filters["teacher_id"] = teacherID
	// 调用现有的GetStudentEnrollments方法，传入包含教师ID的过滤参数
	return s.GetStudentEnrollments(ctx, studentID, page, pageSize, filters)
}
