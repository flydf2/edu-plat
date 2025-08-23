package service

import (
	"context"
	"fmt"
	"time"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/course-service/pkg/logger"
	"go.uber.org/zap"
)

// CreateCourse 创建课程
func (s *courseService) CreateCourse(ctx context.Context, course *model.Course) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.CreateCourse(ctx, course); err != nil {
		log.Error("Failed to create course", zap.Error(err), zap.Any("course", course))
		return err
	}

	log.Info("Course created successfully", zap.Int64("courseID", course.ID))
	return nil
}

// GetCourseList 获取课程列表
func (s *courseService) GetCourseList(ctx context.Context, page, pageSize int, filters map[string]interface{}) ([]*model.Course, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	courses, total, err := s.repo.GetCourseList(ctx, page, pageSize, filters)
	if err != nil {
		log.Error("Failed to get course list", zap.Error(err), zap.Int("page", page), zap.Int("pageSize", pageSize))
		return nil, 0, err
	}

	log.Info("Get course list successfully", zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return courses, total, nil
}

// GetCourseByID 获取课程详情
func (s *courseService) GetCourseByID(ctx context.Context, id int64) (*model.Course, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	course, err := s.repo.GetCourseByID(ctx, id)
	if err != nil {
		log.Error("Failed to get course by ID", zap.Error(err), zap.Int64("courseID", id))
		return nil, err
	}

	log.Info("Get course by ID successfully", zap.Int64("courseID", course.ID))
	return course, nil
}

// UpdateCourseStatus 更新课程状态
func (s *courseService) UpdateCourseStatus(ctx context.Context, courseID int64, status string) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 验证状态值
	validStatus := map[string]bool{
		"draft":       true,
		"published":   true,
		"unpublished": true,
		"archived":    true,
	}

	if !validStatus[status] {
		log.Error("Invalid course status", zap.String("status", status))
		return fmt.Errorf("invalid course status: %s", status)
	}

	// 获取课程
	course, err := s.repo.GetCourseByID(ctx, courseID)
	if err != nil {
		log.Error("Failed to get course by ID", zap.Error(err), zap.Int64("course_id", courseID))
		return err
	}

	// 更新状态
	course.Status = status
	if err := s.repo.UpdateCourse(ctx, course); err != nil {
		log.Error("Failed to update course status", zap.Error(err),
			zap.Int64("course_id", courseID), zap.String("status", status))
		return err
	}

	log.Info("Course status updated successfully",
		zap.Int64("course_id", courseID), zap.String("status", status))
	return nil
}

// UpdateCourse 更新课程
func (s *courseService) UpdateCourse(ctx context.Context, course *model.Course) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.UpdateCourse(ctx, course); err != nil {
		log.Error("Failed to update course", zap.Error(err), zap.Int64("courseID", course.ID))
		return err
	}

	log.Info("Course updated successfully", zap.Int64("courseID", course.ID))
	return nil
}

// DeleteCourse 删除课程
func (s *courseService) DeleteCourse(ctx context.Context, id int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.DeleteCourse(ctx, id); err != nil {
		log.Error("Failed to delete course", zap.Error(err), zap.Int64("courseID", id))
		return err
	}

	log.Info("Course deleted successfully", zap.Int64("courseID", id))
	return nil
}

// GetChaptersByCourseID 获取课程章节
func (s *courseService) GetChaptersByCourseID(ctx context.Context, courseID int64) ([]*model.Chapter, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	chapters, err := s.repo.GetChapters(ctx, courseID)
	if err != nil {
		log.Error("Failed to get chapters by course ID", zap.Error(err), zap.Int64("courseID", courseID))
		return nil, err
	}

	log.Info("Get chapters by course ID successfully", zap.Int64("courseID", courseID), zap.Int("chapterCount", len(chapters)))
	return chapters, nil
}

// GetLessonsByChapterID 获取章节下的课时
func (s *courseService) GetLessonsByChapterID(ctx context.Context, chapterID int64) ([]*model.Lesson, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	lessons, err := s.repo.GetLessonsByChapterID(ctx, chapterID)
	if err != nil {
		log.Error("Failed to get lessons by chapter ID", zap.Error(err), zap.Int64("chapterID", chapterID))
		return nil, err
	}

	log.Info("Get lessons by chapter ID successfully", zap.Int64("chapterID", chapterID), zap.Int("lessonCount", len(lessons)))
	return lessons, nil
}

// UnEnrollCourse 取消报名课程
func (s *courseService) UnEnrollCourse(ctx context.Context, userID, courseID int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.UnEnrollCourse(ctx, userID, courseID); err != nil {
		log.Error("Failed to unenroll course", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID))
		return err
	}

	log.Info("User unenrolled from course successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID))
	return nil
}

// EnrollCourse 学员报名课程
func (s *courseService) EnrollCourse(ctx context.Context, enrollment *model.Enrollment) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.EnrollCourse(ctx, enrollment); err != nil {
		log.Error("Failed to enroll course", zap.Error(err), zap.Any("enrollment", enrollment))
		return err
	}

	log.Info("User enrolled in course successfully", zap.Int64("userID", enrollment.UserID), zap.Int64("courseID", enrollment.CourseID))
	return nil
}

// CheckEnrollment 检查学员是否已报名课程
func (s *courseService) CheckEnrollment(ctx context.Context, userID, courseID int64) (bool, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	exists, err := s.repo.CheckEnrollment(ctx, userID, courseID)
	if err != nil {
		log.Error("Failed to check enrollment", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID))
		return false, err
	}

	log.Info("Check enrollment successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Bool("exists", exists))
	return exists, nil
}

// GetCoursesByDateRange 按日期范围查询课程
func (s *courseService) GetCoursesByDateRange(ctx context.Context, startDate, endDate string, page, pageSize int) ([]*model.Course, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	courses, total, err := s.repo.GetCoursesByDateRange(ctx, startDate, endDate, page, pageSize)
	if err != nil {
		log.Error("Failed to get courses by date range", zap.Error(err),
			zap.String("start_date", startDate), zap.String("end_date", endDate))
		return nil, 0, err
	}

	log.Info("Get courses by date range successfully",
		zap.String("start_date", startDate), zap.String("end_date", endDate),
		zap.Int("page", page), zap.Int("pageSize", pageSize),
		zap.Int64("total", total))
	return courses, total, nil
}

// SearchCourses 搜索课程
func (s *courseService) SearchCourses(ctx context.Context, keyword string, page, pageSize int) ([]*model.Course, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	courses, total, err := s.repo.SearchCourses(ctx, keyword, page, pageSize)
	if err != nil {
		log.Error("Failed to search courses", zap.Error(err), zap.String("keyword", keyword))
		return nil, 0, err
	}

	log.Info("Search courses successfully", zap.String("keyword", keyword), zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return courses, total, nil
}

// GetRecommendedCourses 获取推荐课程
func (s *courseService) GetRecommendedCourses(ctx context.Context, userID int64, page, pageSize int) ([]*model.Course, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	courses, total, err := s.repo.GetRecommendedCourses(ctx, userID, page, pageSize)
	if err != nil {
		log.Error("Failed to get recommended courses", zap.Error(err), zap.Int64("user_id", userID))
		return nil, 0, err
	}

	log.Info("Get recommended courses successfully", zap.Int64("user_id", userID),
		zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return courses, total, nil
}

// GetUserEnrollments 获取学员已报名课程
func (s *courseService) GetUserEnrollments(ctx context.Context, userID int64, page, pageSize int) ([]*model.Enrollment, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	enrollments, total, err := s.repo.GetUserEnrollments(ctx, userID, page, pageSize)
	if err != nil {
		log.Error("Failed to get user enrollments", zap.Error(err), zap.Int64("userID", userID))
		return nil, 0, err
	}

	log.Info("Get user enrollments successfully", zap.Int64("userID", userID), zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return enrollments, total, nil
}

// CreateChapter 创建章节
func (s *courseService) CreateChapter(ctx context.Context, chapter *model.Chapter) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.CreateChapter(ctx, chapter); err != nil {
		log.Error("Failed to create chapter", zap.Error(err), zap.Any("chapter", chapter))
		return err
	}

	log.Info("Chapter created successfully", zap.Int64("chapterID", chapter.ID), zap.Int64("courseID", chapter.CourseID))
	return nil
}

// UpdateChapter 更新章节
func (s *courseService) UpdateChapter(ctx context.Context, chapter *model.Chapter) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.UpdateChapter(ctx, chapter); err != nil {
		log.Error("Failed to update chapter", zap.Error(err), zap.Any("chapter", chapter))
		return err
	}

	log.Info("Chapter updated successfully", zap.Int64("chapterID", chapter.ID), zap.Int64("courseID", chapter.CourseID))
	return nil
}

// DeleteChapter 删除章节
func (s *courseService) DeleteChapter(ctx context.Context, id int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 检查章节是否存在
	chapter, err := s.repo.GetChapterByID(ctx, id)
	if err != nil {
		log.Error("Failed to get chapter by ID", zap.Error(err), zap.Int64("chapterID", id))
		return err
	}

	// 删除章节下的所有课时
	lessons, err := s.repo.GetLessonsByChapterID(ctx, id)
	if err != nil {
		log.Error("Failed to get lessons by chapter ID", zap.Error(err), zap.Int64("chapterID", id))
		return err
	}

	for _, lesson := range lessons {
		if err := s.repo.DeleteLesson(ctx, lesson.ID); err != nil {
			log.Error("Failed to delete lesson when deleting chapter", zap.Error(err), zap.Int64("lessonID", lesson.ID))
			return err
		}
	}

	if err := s.repo.DeleteChapter(ctx, id); err != nil {
		log.Error("Failed to delete chapter", zap.Error(err), zap.Int64("chapterID", id))
		return err
	}

	log.Info("Chapter deleted successfully", zap.Int64("chapterID", id), zap.Int64("courseID", chapter.CourseID))
	return nil
}

// GetChapterByID 获取章节详情
func (s *courseService) GetChapterByID(ctx context.Context, id int64) (*model.Chapter, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	chapter, err := s.repo.GetChapterByID(ctx, id)
	if err != nil {
		log.Error("Failed to get chapter by ID", zap.Error(err), zap.Int64("chapterID", id))
		return nil, err
	}

	log.Info("Get chapter by ID successfully", zap.Int64("chapterID", id))
	return chapter, nil
}

// CreateLesson 创建课时
func (s *courseService) CreateLesson(ctx context.Context, lesson *model.Lesson) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.CreateLesson(ctx, lesson); err != nil {
		log.Error("Failed to create lesson", zap.Error(err), zap.Any("lesson", lesson))
		return err
	}

	log.Info("Lesson created successfully", zap.Int64("lessonID", lesson.ID), zap.Int64("chapterID", lesson.ChapterID))
	return nil
}

// UpdateLesson 更新课时
func (s *courseService) UpdateLesson(ctx context.Context, lesson *model.Lesson) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.UpdateLesson(ctx, lesson); err != nil {
		log.Error("Failed to update lesson", zap.Error(err), zap.Any("lesson", lesson))
		return err
	}

	log.Info("Lesson updated successfully", zap.Int64("lessonID", lesson.ID), zap.Int64("chapterID", lesson.ChapterID))
	return nil
}

// DeleteLesson 删除课时
func (s *courseService) DeleteLesson(ctx context.Context, id int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	lesson, err := s.repo.GetLessonByID(ctx, id)
	if err != nil {
		log.Error("Failed to get lesson by ID", zap.Error(err), zap.Int64("lessonID", id))
		return err
	}

	if err := s.repo.DeleteLesson(ctx, id); err != nil {
		log.Error("Failed to delete lesson", zap.Error(err), zap.Int64("lessonID", id))
		return err
	}

	log.Info("Lesson deleted successfully", zap.Int64("lessonID", id), zap.Int64("chapterID", lesson.ChapterID))
	return nil
}

// GetLessonByID 获取课时详情
func (s *courseService) GetLessonByID(ctx context.Context, id int64) (*model.Lesson, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	lesson, err := s.repo.GetLessonByID(ctx, id)
	if err != nil {
		log.Error("Failed to get lesson by ID", zap.Error(err), zap.Int64("lessonID", id))
		return nil, err
	}

	log.Info("Get lesson by ID successfully", zap.Int64("lessonID", id))
	return lesson, nil
}

// GetCourseStudents 获取课程报名的学生用户信息
func (s *courseService) GetCourseStudents(ctx context.Context, courseID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	enrollments, total, err := s.repo.GetCourseStudents(ctx, courseID, page, pageSize, filters)
	if err != nil {
		log.Error("Failed to get course students", zap.Error(err), zap.Int64("courseID", courseID))
		return nil, 0, err
	}

	log.Info("Get course students successfully", zap.Int64("courseID", courseID), zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return enrollments, total, nil
}

// GetTeacherCourseStudents 获取指定老师所有课程的学生信息
func (s *courseService) GetTeacherCourseStudents(ctx context.Context, teacherID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	enrollments, total, err := s.repo.GetTeacherCourseStudents(ctx, teacherID, page, pageSize, filters)
	if err != nil {
		log.Error("Failed to get teacher course students", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, 0, err
	}

	log.Info("Get teacher course students successfully", zap.Int64("teacherID", teacherID), zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return enrollments, total, nil
}

// UpdateEnrollmentStatus 更新报名状态
func (s *courseService) UpdateEnrollmentStatus(ctx context.Context, enrollmentID int64, status string) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 验证状态值
	validStatus := map[string]bool{
		"active":    true,
		"completed": true,
		"cancelled": true,
		"expired":   true,
	}

	if !validStatus[status] {
		log.Error("Invalid enrollment status", zap.String("status", status))
		return fmt.Errorf("invalid enrollment status: %s", status)
	}

	if err := s.repo.UpdateEnrollmentStatus(ctx, enrollmentID, status); err != nil {
		log.Error("Failed to update enrollment status", zap.Error(err), zap.Int64("enrollmentID", enrollmentID))
		return err
	}

	log.Info("Enrollment status updated successfully", zap.Int64("enrollmentID", enrollmentID), zap.String("status", status))
	return nil
}

// UpdateLearningProgress 更新学习进度
func (s *courseService) UpdateLearningProgress(ctx context.Context, userID, courseID int64, progress int, currentLessonID *int64, lastStudyTime *time.Time) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.UpdateLearningProgress(ctx, userID, courseID, progress, currentLessonID, lastStudyTime); err != nil {
		log.Error("Failed to update learning progress", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID))
		return err
	}

	log.Info("Learning progress updated successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int("progress", progress))
	return nil
}

// GetLearningProgress 获取学习进度详情
func (s *courseService) GetLearningProgress(ctx context.Context, userID, courseID int64) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	progress, err := s.repo.GetLearningProgress(ctx, userID, courseID)
	if err != nil {
		log.Error("Failed to get learning progress", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID))
		return nil, err
	}

	log.Info("Get learning progress successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID))
	return progress, nil
}

// MarkLessonCompleted 标记课时完成
func (s *courseService) MarkLessonCompleted(ctx context.Context, userID, courseID, lessonID int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.MarkLessonCompleted(ctx, userID, courseID, lessonID); err != nil {
		log.Error("Failed to mark lesson completed", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
		return err
	}

	log.Info("Lesson marked as completed successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
	return nil
}

// SaveLearningNotes 保存学习笔记
func (s *courseService) SaveLearningNotes(ctx context.Context, userID, courseID, lessonID int64, notes string) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.SaveLearningNotes(ctx, userID, courseID, lessonID, notes); err != nil {
		log.Error("Failed to save learning notes", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
		return err
	}

	log.Info("Learning notes saved successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
	return nil
}

// GetLearningNotes 获取学习笔记
func (s *courseService) GetLearningNotes(ctx context.Context, userID, courseID, lessonID int64) (string, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	notes, err := s.repo.GetLearningNotes(ctx, userID, courseID, lessonID)
	if err != nil {
		log.Error("Failed to get learning notes", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
		return "", err
	}

	log.Info("Get learning notes successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
	return notes, nil
}

// SubmitQuizAnswers 提交测验答案
func (s *courseService) SubmitQuizAnswers(ctx context.Context, userID, courseID, lessonID int64, answers []int) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	result, err := s.repo.SubmitQuizAnswers(ctx, userID, courseID, lessonID, answers)
	if err != nil {
		log.Error("Failed to submit quiz answers", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
		return nil, err
	}

	log.Info("Quiz answers submitted successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
	return result, nil
}

// RecordStudyTime 记录学习时长
func (s *courseService) RecordStudyTime(ctx context.Context, userID, courseID, lessonID int64, duration int) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.RecordStudyTime(ctx, userID, courseID, lessonID, duration); err != nil {
		log.Error("Failed to record study time", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
		return err
	}

	log.Info("Study time recorded successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID), zap.Int("duration", duration))
	return nil
}

// GetTeacherStats 获取教师统计信息
func (s *courseService) GetTeacherStats(ctx context.Context, filters map[string]interface{}) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	stats, err := s.repo.GetTeacherStats(ctx, filters)
	if err != nil {
		log.Error("Failed to get teacher stats", zap.Error(err))
		return nil, err
	}

	log.Info("Get teacher stats successfully")
	return stats, nil
}

// GetTeacherDetailStats 获取教师详细统计
func (s *courseService) GetTeacherDetailStats(ctx context.Context, teacherID int64) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	stats, err := s.repo.GetTeacherDetailStats(ctx, teacherID)
	if err != nil {
		log.Error("Failed to get teacher detail stats", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, err
	}

	log.Info("Get teacher detail stats successfully", zap.Int64("teacherID", teacherID))
	return stats, nil
}

// GetSimilarTeachers 获取相似教师推荐
func (s *courseService) GetSimilarTeachers(ctx context.Context, teacherID int64, limit int) ([]map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	teachers, err := s.repo.GetSimilarTeachers(ctx, teacherID, limit)
	if err != nil {
		log.Error("Failed to get similar teachers", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, err
	}

	log.Info("Get similar teachers successfully", zap.Int64("teacherID", teacherID), zap.Int("limit", limit))
	return teachers, nil
}
