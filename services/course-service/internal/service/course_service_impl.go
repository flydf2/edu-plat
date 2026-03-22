package service

import (
	"context"
	"fmt"
	"time"

	"github.com/flydf2/edu-plat/services/course-service/internal/dto/response"
	"github.com/flydf2/edu-plat/services/course-service/internal/model"
	"github.com/flydf2/edu-plat/services/course-service/pkg/logger"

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

// BatchUpdateCourseStatus 批量更新课程状态
func (s *courseService) BatchUpdateCourseStatus(ctx context.Context, courseIDs []int64, status string) error {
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

	// 验证课程ID列表
	if len(courseIDs) == 0 {
		log.Error("Course ID list is empty")
		return fmt.Errorf("course ID list cannot be empty")
	}

	// 批量更新课程状态
	successCount := 0
	failedCount := 0
	failedIDs := []int64{}

	for _, courseID := range courseIDs {
		// 获取课程
		course, err := s.repo.GetCourseByID(ctx, courseID)
		if err != nil {
			log.Error("Failed to get course by ID", zap.Error(err), zap.Int64("course_id", courseID))
			failedCount++
			failedIDs = append(failedIDs, courseID)
			continue
		}

		// 更新状态
		course.Status = status
		if err := s.repo.UpdateCourse(ctx, course); err != nil {
			log.Error("Failed to update course status", zap.Error(err),
				zap.Int64("course_id", courseID), zap.String("status", status))
			failedCount++
			failedIDs = append(failedIDs, courseID)
			continue
		}

		successCount++
	}

	log.Info("Batch update course status completed",
		zap.Int("total", len(courseIDs)),
		zap.Int("success", successCount),
		zap.Int("failed", failedCount),
		zap.Int64s("failed_ids", failedIDs))

	// 如果有失败的课程，返回错误
	if failedCount > 0 {
		return fmt.Errorf("failed to update %d courses: %v", failedCount, failedIDs)
	}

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

// GetCoursesByCategory 按分类查询课程（包括子分类）
func (s *courseService) GetCoursesByCategory(ctx context.Context, categoryID int64, page, pageSize int) ([]*model.Course, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 获取所有分类
	allCategories, err := s.categoryService.GetAllCategories(ctx)
	if err != nil {
		log.Error("Failed to get all categories", zap.Error(err))
		return nil, 0, err
	}

	// 构建分类映射
	categoryMap := make(map[int64]*model.Category)
	for _, category := range allCategories {
		categoryMap[category.ID] = category
	}

	// 收集指定分类及其所有子分类的ID
	categoryIDs := []int64{categoryID}

	// 递归收集子分类
	var collectChildCategories func(categoryID int64)
	collectChildCategories = func(catID int64) {
		for _, category := range allCategories {
			if category.ParentID == catID {
				categoryIDs = append(categoryIDs, category.ID)
				collectChildCategories(category.ID)
			}
		}
	}

	// 调用递归函数收集子分类
	collectChildCategories(categoryID)

	// 构建过滤参数
	filters := make(map[string]interface{})
	filters["category_id"] = categoryIDs
	filters["status"] = "published"

	// 查询课程
	courses, total, err := s.repo.GetCourseList(ctx, page, pageSize, filters)
	if err != nil {
		log.Error("Failed to get courses by category", zap.Error(err), zap.Int64("categoryID", categoryID))
		return nil, 0, err
	}

	log.Info("Get courses by category successfully", zap.Int64("categoryID", categoryID),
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

// GetCourseProgressAnalytics 获取课程学习进度分析数据
func (s *courseService) GetCourseProgressAnalytics(ctx context.Context, courseID int64) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 模拟数据，实际应该从数据库查询
	analytics := map[string]interface{}{
		"total_students":       150,
		"completed_students":   45,
		"in_progress_students": 80,
		"not_started_students": 25,
		"average_progress":     67.5,
		"progress_distribution": []map[string]interface{}{
			{"range": "0-20%", "count": 25, "percentage": 16.7},
			{"range": "21-40%", "count": 30, "percentage": 20.0},
			{"range": "41-60%", "count": 35, "percentage": 23.3},
			{"range": "61-80%", "count": 40, "percentage": 26.7},
			{"range": "81-100%", "count": 20, "percentage": 13.3},
		},
	}

	log.Info("Get course progress analytics successfully", zap.Int64("courseID", courseID))
	return analytics, nil
}

// GetCourseEarningsAnalytics 获取课程收入分析数据
func (s *courseService) GetCourseEarningsAnalytics(ctx context.Context, courseID int64, period string) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 模拟数据，实际应该从数据库查询
	analytics := map[string]interface{}{
		"total_earnings":      12500.00,
		"total_orders":        125,
		"average_order_value": 100.00,
		"earnings_trend": []map[string]interface{}{
			{"period": "2024-01", "earnings": 1200.00, "orders": 12, "date": "2024-01-31"},
			{"period": "2024-02", "earnings": 1350.00, "orders": 13, "date": "2024-02-29"},
			{"period": "2024-03", "earnings": 1100.00, "orders": 11, "date": "2024-03-31"},
			{"period": "2024-04", "earnings": 1400.00, "orders": 14, "date": "2024-04-30"},
			{"period": "2024-05", "earnings": 1300.00, "orders": 13, "date": "2024-05-31"},
		},
	}

	log.Info("Get course earnings analytics successfully", zap.Int64("courseID", courseID), zap.String("period", period))
	return analytics, nil
}

// GetCourseBehaviorAnalytics 获取课程学习行为分析数据
func (s *courseService) GetCourseBehaviorAnalytics(ctx context.Context, courseID int64) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 模拟数据，实际应该从数据库查询
	analytics := map[string]interface{}{
		"total_views":              1250,
		"unique_visitors":          180,
		"average_session_duration": 45.5,
		"completion_rate":          78.5,
		"popular_chapters": []map[string]interface{}{
			{"chapter_id": 1, "title": "课程介绍", "view_count": 180, "completion_rate": 95.0},
			{"chapter_id": 2, "title": "基础知识", "view_count": 165, "completion_rate": 88.0},
			{"chapter_id": 3, "title": "进阶内容", "view_count": 142, "completion_rate": 75.0},
			{"chapter_id": 4, "title": "实战练习", "view_count": 128, "completion_rate": 68.0},
		},
		"learning_patterns": []map[string]interface{}{
			{"time_slot": "09:00-12:00", "active_students": 45, "average_progress": 72.0},
			{"time_slot": "14:00-17:00", "active_students": 38, "average_progress": 68.0},
			{"time_slot": "19:00-22:00", "active_students": 52, "average_progress": 75.0},
			{"time_slot": "22:00-01:00", "active_students": 25, "average_progress": 65.0},
		},
	}

	log.Info("Get course behavior analytics successfully", zap.Int64("courseID", courseID))
	return analytics, nil
}

// GetTeacherAnalytics 获取教师分析数据
func (s *courseService) GetTeacherAnalytics(ctx context.Context, teacherID int64, timeRange string) (*response.TeacherAnalyticsResponse, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 1. 获取统计数据
	stats, err := s.repo.GetTeacherAnalyticsStats(ctx, teacherID, timeRange)
	if err != nil {
		log.Error("Failed to get teacher stats", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, fmt.Errorf("failed to get teacher stats: %w", err)
	}

	// 2. 获取进度趋势数据
	progressData, err := s.repo.GetTeacherProgressTrend(ctx, teacherID, timeRange)
	if err != nil {
		log.Error("Failed to get progress trend", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, fmt.Errorf("failed to get progress trend: %w", err)
	}

	// 3. 获取评分分布数据
	ratingData, err := s.repo.GetTeacherRatingDistribution(ctx, teacherID)
	if err != nil {
		log.Error("Failed to get rating distribution", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, fmt.Errorf("failed to get rating distribution: %w", err)
	}

	// 4. 获取学生活跃度排行
	studentActivity, err := s.repo.GetTeacherStudentActivityRank(ctx, teacherID)
	if err != nil {
		log.Error("Failed to get student activity rank", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, fmt.Errorf("failed to get student activity rank: %w", err)
	}

	response := &response.TeacherAnalyticsResponse{
		Stats:           *stats,
		ProgressData:    progressData,
		RatingData:      ratingData,
		StudentActivity: studentActivity,
	}

	log.Info("Get teacher analytics successfully", zap.Int64("teacherID", teacherID), zap.String("timeRange", timeRange))
	return response, nil
}
