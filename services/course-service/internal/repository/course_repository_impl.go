package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"encoding/json"

	"github.com/flydf2/edu-plat/services/course-service/internal/config"
	"github.com/flydf2/edu-plat/services/course-service/internal/dto/response"
	"github.com/flydf2/edu-plat/services/course-service/internal/model"
	"github.com/flydf2/edu-plat/services/course-service/pkg/logger"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CreateCourse 创建课程
func (r *courseRepository) CreateCourse(ctx context.Context, course *model.Course) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := r.db.WithContext(ctx).Create(course).Error; err != nil {
		log.Error("Failed to create course", zap.Error(err), zap.Any("course", course))
		return err
	}

	log.Info("Course created successfully", zap.Int64("courseID", course.ID))
	return nil
}

// GetCourseList 获取课程列表
func (r *courseRepository) GetCourseList(ctx context.Context, page, pageSize int, filters map[string]interface{}) ([]*model.Course, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var courses []*model.Course
	var total int64

	// 构建查询
	query := r.db.WithContext(ctx).Model(&model.Course{})

	// 应用过滤条件
	for key, value := range filters {
		// 处理category_id为切片的情况，使用IN查询
		if key == "category_id" {
			if categoryIDs, ok := value.([]int64); ok {
				query = query.Where("category_id IN ?", categoryIDs)
			} else {
				query = query.Where("category_id = ?", value)
			}
		} else {
			query = query.Where(fmt.Sprintf("%s = ?", key), value)
		}
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("Failed to count courses", zap.Error(err))
		return nil, 0, err
	}

	// 统一分页处理
	page = int(math.Max(1, float64(page)))
	pageSize = int(math.Max(1, float64(pageSize)))
	// 分页查询
	offset := max(0, (page-1)*pageSize)
	if err := query.Offset(offset).Limit(pageSize).Find(&courses).Error; err != nil {
		log.Error("Failed to get course list", zap.Error(err))
		return nil, 0, err
	}

	log.Info("Get course list successfully", zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return courses, total, nil
}

// GetCourseByID 获取课程详情
func (r *courseRepository) GetCourseByID(ctx context.Context, id int64) (*model.Course, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var course model.Course
	result := r.db.WithContext(ctx).First(&course, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Warn("Course not found", zap.Int64("courseID", id))
			return nil, errors.New("course not found")
		}
		log.Error("Failed to get course by ID", zap.Error(result.Error), zap.Int64("courseID", id))
		return nil, result.Error
	}

	log.Info("Get course by ID successfully", zap.Int64("courseID", course.ID))
	return &course, nil
}

// UpdateCourse 更新课程
func (r *courseRepository) UpdateCourse(ctx context.Context, course *model.Course) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)
	if err := r.db.WithContext(ctx).Clauses(clause.Returning{}).Save(course).Error; err != nil {
		log.Error("Failed to update course", zap.Error(err), zap.Int64("courseID", course.ID))
		return err
	}

	log.Info("Course updated successfully", zap.Int64("courseID", course.ID))
	return nil
}

// DeleteCourse 删除课程
func (r *courseRepository) DeleteCourse(ctx context.Context, id int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := r.db.WithContext(ctx).Delete(&model.Course{}, id).Error; err != nil {
		log.Error("Failed to delete course", zap.Error(err), zap.Int64("courseID", id))
		return err
	}

	log.Info("Course deleted successfully", zap.Int64("courseID", id))
	return nil
}

// GetChapters 获取课程章节
func (r *courseRepository) GetChapters(ctx context.Context, courseID int64) ([]*model.Chapter, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var chapters []*model.Chapter
	if err := r.db.WithContext(ctx).Preload("Lessons").Where("course_id = ?", courseID).Order("sort_order").Find(&chapters).Error; err != nil {
		log.Error("Failed to get chapters by course ID", zap.Error(err), zap.Int64("courseID", courseID))
		return nil, err
	}

	log.Info("Get chapters by course ID successfully", zap.Int64("courseID", courseID), zap.Int("chapterCount", len(chapters)))
	return chapters, nil
}

// GetLessonsByChapterID 获取章节下的课时
func (r *courseRepository) GetLessonsByChapterID(ctx context.Context, chapterID int64) ([]*model.Lesson, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var lessons []*model.Lesson
	if err := r.db.WithContext(ctx).Where("chapter_id = ?", chapterID).Order("sort_order").Find(&lessons).Error; err != nil {
		log.Error("Failed to get lessons by chapter ID", zap.Error(err), zap.Int64("chapterID", chapterID))
		return nil, err
	}

	log.Info("Get lessons by chapter ID successfully", zap.Int64("chapterID", chapterID), zap.Int("lessonCount", len(lessons)))
	return lessons, nil
}

// UnEnrollCourse 取消报名课程
func (r *courseRepository) UnEnrollCourse(ctx context.Context, userID, courseID int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := r.db.WithContext(ctx).Where("user_id = ? AND course_id = ?", userID, courseID).Delete(&model.Enrollment{}).Error; err != nil {
		log.Error("Failed to unenroll course", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID))
		return err
	}

	log.Info("User unenrolled from course successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID))
	return nil
}

// EnrollCourse 学员报名课程
func (r *courseRepository) EnrollCourse(ctx context.Context, enrollment *model.Enrollment) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 检查是否已报名
	exists, err := r.CheckEnrollment(ctx, enrollment.UserID, enrollment.CourseID)
	if err != nil {
		return err
	}
	if exists {
		log.Warn("User already enrolled in course", zap.Int64("userID", enrollment.UserID), zap.Int64("courseID", enrollment.CourseID))
		return errors.New("user already enrolled in course")
	}

	if err := r.db.WithContext(ctx).Create(enrollment).Error; err != nil {
		log.Error("Failed to enroll course", zap.Error(err), zap.Any("enrollment", enrollment))
		return err
	}

	log.Info("User enrolled in course successfully", zap.Int64("userID", enrollment.UserID), zap.Int64("courseID", enrollment.CourseID))
	return nil
}

// CheckEnrollment 检查学员是否已报名课程
func (r *courseRepository) CheckEnrollment(ctx context.Context, userID, courseID int64) (bool, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("user_id = ? AND course_id = ?", userID, courseID).Count(&count).Error; err != nil {
		log.Error("Failed to check enrollment", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID))
		return false, err
	}

	return count > 0, nil
}

// GetRecommendedCourses 获取推荐课程
func (r *courseRepository) GetRecommendedCourses(ctx context.Context, userID int64, page, pageSize int) ([]*model.Course, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var courses []*model.Course
	var total int64

	// 构建查询
	query := r.db.WithContext(ctx).Model(&model.Course{}).
		Where("status = ?", "published")

	// 如果提供了用户ID，可以基于用户的兴趣进行推荐
	if userID > 0 {
		// 简化实现：查询用户已报名课程的分类，然后推荐相同分类的热门课程
		var userEnrollments []*model.Enrollment
		if err := r.db.WithContext(ctx).Model(&model.Enrollment{}).
			Where("user_id = ?", userID).
			Find(&userEnrollments).Error; err != nil {
			log.Warn("Failed to get user enrollments for recommendation", zap.Error(err), zap.Int64("user_id", userID))
		} else if len(userEnrollments) > 0 {
			// 提取用户已报名课程的ID
			var courseIDs []int64
			for _, enrollment := range userEnrollments {
				courseIDs = append(courseIDs, enrollment.CourseID)
			}

			// 查找这些课程的分类
			var categoryIDs []int64
			if err := r.db.WithContext(ctx).Model(&model.Course{}).
				Where("id IN ?", courseIDs).
				Pluck("category_id", &categoryIDs).Error; err != nil {
				log.Warn("Failed to get course categories for recommendation", zap.Error(err))
			} else if len(categoryIDs) > 0 {
				// 推荐相同分类的热门课程（按报名人数排序）
				query = query.
					Where("category_id IN ?", categoryIDs).
					Not("id IN ?", courseIDs). // 排除已报名的课程
					Order("(SELECT COUNT(*) FROM enrollments WHERE course_id = courses.id) DESC")
				log.Info("Recommend courses based on user interests", zap.Int64("user_id", userID))
			} else {
				// 没有找到分类，使用默认热门推荐
				query = query.Order("(SELECT COUNT(*) FROM enrollments WHERE course_id = courses.id) DESC")
			}
		} else {
			// 用户没有报名记录，使用默认热门推荐
			query = query.Order("(SELECT COUNT(*) FROM enrollments WHERE course_id = courses.id) DESC")
		}
	} else {
		// 没有提供用户ID，使用默认热门推荐
		query = query.Order("(SELECT COUNT(*) FROM enrollments WHERE course_id = courses.id) DESC")
	}

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("Failed to count recommended courses", zap.Error(err), zap.Int64("user_id", userID))
		return nil, 0, err
	}

	// 统一分页处理
	page = int(math.Max(1, float64(page)))
	pageSize = int(math.Max(1, float64(pageSize)))
	// 分页查询
	if err := query.
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&courses).Error; err != nil {
		log.Error("Failed to get recommended courses", zap.Error(err), zap.Int64("user_id", userID))
		return nil, 0, err
	}

	log.Info("Get recommended courses successfully", zap.Int64("user_id", userID),
		zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return courses, total, nil
}

// GetCoursesByDateRange 按日期范围查询课程
func (r *courseRepository) GetCoursesByDateRange(ctx context.Context, startDate, endDate string, page, pageSize int) ([]*model.Course, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var courses []*model.Course
	var total int64

	// 构建查询
	query := r.db.WithContext(ctx).Model(&model.Course{}).
		Where("start_date >= ? AND end_date <= ?", startDate, endDate)

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("Failed to count courses by date range", zap.Error(err),
			zap.String("start_date", startDate), zap.String("end_date", endDate))
		return nil, 0, err
	}

	// 统一分页处理
	page = int(math.Max(1, float64(page)))
	pageSize = int(math.Max(1, float64(pageSize)))
	// 分页查询
	if err := query.
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&courses).Error; err != nil {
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
func (r *courseRepository) SearchCourses(ctx context.Context, keyword string, page, pageSize int) ([]*model.Course, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var courses []*model.Course
	var total int64

	// 构建查询
	query := r.db.WithContext(ctx).Model(&model.Course{})

	// 应用搜索条件
	if keyword != "" {
		query = query.Where("title LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("Failed to count search results", zap.Error(err), zap.String("keyword", keyword))
		return nil, 0, err
	}

	// 统一分页处理
	page = int(math.Max(1, float64(page)))
	pageSize = int(math.Max(1, float64(pageSize)))
	// 分页查询
	offset := max(0, (page-1)*pageSize)

	if err := query.Offset(offset).Limit(pageSize).Find(&courses).Error; err != nil {
		log.Error("Failed to search courses", zap.Error(err), zap.String("keyword", keyword))
		return nil, 0, err
	}

	log.Info("Search courses successfully", zap.String("keyword", keyword), zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return courses, total, nil
}

// GetTeacherCourseStudents 获取指定老师所有课程的学生
func (r *courseRepository) GetTeacherCourseStudents(ctx context.Context, teacherID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var enrollments []*model.Enrollment
	var total int64

	// 首先获取老师的所有课程ID
	var courseIDs []int64
	if err := r.db.WithContext(ctx).Model(&model.Course{}).
		Where("teacher_id = ?", teacherID).
		Pluck("id", &courseIDs).Error; err != nil {
		log.Error("Failed to get course IDs by teacher ID", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, 0, err
	}

	if len(courseIDs) == 0 {
		log.Info("No courses found for teacher", zap.Int64("teacherID", teacherID))
		return []*model.Enrollment{}, 0, nil
	}

	// 构建查询
	query := r.db.WithContext(ctx).Model(&model.Enrollment{}).
		Where("course_id IN ?", courseIDs).
		Preload("Course")

	// 应用过滤条件
	for key, value := range filters {
		query = query.Where(fmt.Sprintf("%s = ?", key), value)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("Failed to count enrollments", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, 0, err
	}

	// 统一分页处理
	page = int(math.Max(1, float64(page)))
	pageSize = int(math.Max(1, float64(pageSize)))
	// 分页查询
	offset := max(0, (page-1)*pageSize)
	if err := query.Offset(offset).Limit(pageSize).Find(&enrollments).Error; err != nil {
		log.Error("Failed to get enrollments", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, 0, err
	}

	log.Info("Get teacher course students successfully", zap.Int64("teacherID", teacherID), zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return enrollments, total, nil
}

// CreateChapter 创建章节
func (r *courseRepository) CreateChapter(ctx context.Context, chapter *model.Chapter) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := r.db.WithContext(ctx).Create(chapter).Error; err != nil {
		log.Error("Failed to create chapter", zap.Error(err), zap.Any("chapter", chapter))
		return err
	}

	log.Info("Chapter created successfully", zap.Int64("chapterID", chapter.ID))
	return nil
}

// UpdateChapter 更新章节
func (r *courseRepository) UpdateChapter(ctx context.Context, chapter *model.Chapter) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := r.db.WithContext(ctx).Clauses(clause.Returning{}).Save(chapter).Error; err != nil {
		log.Error("Failed to update chapter", zap.Error(err), zap.Int64("chapterID", chapter.ID))
		return err
	}

	log.Info("Chapter updated successfully", zap.Int64("chapterID", chapter.ID))
	return nil
}

// DeleteChapter 删除章节
func (r *courseRepository) DeleteChapter(ctx context.Context, id int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 删除章节下的所有课时
	if err := r.db.WithContext(ctx).Where("chapter_id = ?", id).Delete(&model.Lesson{}).Error; err != nil {
		log.Error("Failed to delete lessons when deleting chapter", zap.Error(err), zap.Int64("chapterID", id))
		return err
	}

	// 删除章节
	if err := r.db.WithContext(ctx).Delete(&model.Chapter{}, id).Error; err != nil {
		log.Error("Failed to delete chapter", zap.Error(err), zap.Int64("chapterID", id))
		return err
	}

	log.Info("Chapter deleted successfully", zap.Int64("chapterID", id))
	return nil
}

// GetChapterByID 获取章节详情
func (r *courseRepository) GetChapterByID(ctx context.Context, id int64) (*model.Chapter, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var chapter model.Chapter
	result := r.db.WithContext(ctx).First(&chapter, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Warn("Chapter not found", zap.Int64("chapterID", id))
			return nil, errors.New("chapter not found")
		}
		log.Error("Failed to get chapter by ID", zap.Error(result.Error), zap.Int64("chapterID", id))
		return nil, result.Error
	}

	log.Info("Get chapter by ID successfully", zap.Int64("chapterID", chapter.ID))
	return &chapter, nil
}

// CreateLesson 创建课时
func (r *courseRepository) CreateLesson(ctx context.Context, lesson *model.Lesson) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := r.db.WithContext(ctx).Create(lesson).Error; err != nil {
		log.Error("Failed to create lesson", zap.Error(err), zap.Any("lesson", lesson))
		return err
	}

	log.Info("Lesson created successfully", zap.Int64("lessonID", lesson.ID))
	return nil
}

// UpdateLesson 更新课时
func (r *courseRepository) UpdateLesson(ctx context.Context, lesson *model.Lesson) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := r.db.WithContext(ctx).Clauses(clause.Returning{}).Save(lesson).Error; err != nil {
		log.Error("Failed to update lesson", zap.Error(err), zap.Int64("lessonID", lesson.ID))
		return err
	}

	log.Info("Lesson updated successfully", zap.Int64("lessonID", lesson.ID))
	return nil
}

// DeleteLesson 删除课时
func (r *courseRepository) DeleteLesson(ctx context.Context, id int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := r.db.WithContext(ctx).Delete(&model.Lesson{}, id).Error; err != nil {
		log.Error("Failed to delete lesson", zap.Error(err), zap.Int64("lessonID", id))
		return err
	}

	log.Info("Lesson deleted successfully", zap.Int64("lessonID", id))
	return nil
}

// GetLessonByID 获取课时详情
func (r *courseRepository) GetLessonByID(ctx context.Context, id int64) (*model.Lesson, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var lesson model.Lesson
	result := r.db.WithContext(ctx).First(&lesson, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Warn("Lesson not found", zap.Int64("lessonID", id))
			return nil, errors.New("lesson not found")
		}
		log.Error("Failed to get lesson by ID", zap.Error(result.Error), zap.Int64("lessonID", id))
		return nil, result.Error
	}

	log.Info("Get lesson by ID successfully", zap.Int64("lessonID", lesson.ID))
	return &lesson, nil
}

// GetUserEnrollments 获取学员已报名课程
func (r *courseRepository) GetUserEnrollments(ctx context.Context, userID int64, page, pageSize int) ([]*model.Enrollment, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var enrollments []*model.Enrollment
	var total int64

	// 构建查询
	query := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("user_id = ?", userID)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("Failed to count user enrollments", zap.Error(err), zap.Int64("userID", userID))
		return nil, 0, err
	}

	// 分页查询
	offset := max(0, (page-1)*pageSize)
	if err := query.Offset(offset).Limit(pageSize).Preload("Course").Find(&enrollments).Error; err != nil {
		log.Error("Failed to get user enrollments", zap.Error(err), zap.Int64("userID", userID))
		return nil, 0, err
	}

	log.Info("Get user enrollments successfully", zap.Int64("userID", userID), zap.Int("page", page), zap.Int("pageSize", pageSize))
	return enrollments, total, nil
}

// GetCourseStudents 获取课程报名的学生用户信息
func (r *courseRepository) GetCourseStudents(ctx context.Context, courseID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var enrollments []*model.Enrollment
	var total int64

	// 构建查询
	query := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("course_id = ?", courseID)
	// 应用筛选条件
	for key, value := range filters {
		query = query.Where(key, value)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("Failed to count course students", zap.Error(err), zap.Int64("courseID", courseID))
		return nil, 0, err
	}
	page = int(math.Max(1, float64(page)))
	pageSize = int(math.Max(1, float64(pageSize)))
	// 分页查询
	offset := max(0, (page-1)*pageSize)
	if err := query.Offset(offset).Limit(pageSize).Find(&enrollments).Error; err != nil {
		log.Error("Failed to get course students", zap.Error(err), zap.Int64("courseID", courseID))
		return nil, 0, err
	}

	log.Info("Get course students successfully", zap.Int64("courseID", courseID), zap.Int("page", page), zap.Int("pageSize", pageSize))
	return enrollments, total, nil
}

// UpdateEnrollmentStatus 更新报名状态
func (r *courseRepository) UpdateEnrollmentStatus(ctx context.Context, enrollmentID int64, status string) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	result := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("id = ?", enrollmentID).Update("status", status)
	if result.Error != nil {
		log.Error("Failed to update enrollment status", zap.Error(result.Error), zap.Int64("enrollmentID", enrollmentID))
		return result.Error
	}

	if result.RowsAffected == 0 {
		log.Warn("Enrollment not found", zap.Int64("enrollmentID", enrollmentID))
		return errors.New("enrollment not found")
	}

	log.Info("Enrollment status updated successfully", zap.Int64("enrollmentID", enrollmentID), zap.String("status", status))
	return nil
}

// UpdateLearningProgress 更新学习进度
func (r *courseRepository) UpdateLearningProgress(ctx context.Context, userID, courseID int64, progress int, currentLessonID *int64, lastStudyTime *time.Time) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	updates := map[string]interface{}{
		"progress": progress,
	}

	if currentLessonID != nil {
		updates["current_lesson_id"] = *currentLessonID
	}

	if lastStudyTime != nil {
		updates["last_study_time"] = *lastStudyTime
	}

	result := r.db.WithContext(ctx).Model(&model.Enrollment{}).
		Where("user_id = ? AND course_id = ?", userID, courseID).
		Updates(updates)

	if result.Error != nil {
		log.Error("Failed to update learning progress", zap.Error(result.Error), zap.Int64("userID", userID), zap.Int64("courseID", courseID))
		return result.Error
	}

	if result.RowsAffected == 0 {
		log.Warn("Enrollment not found", zap.Int64("userID", userID), zap.Int64("courseID", courseID))
		return errors.New("enrollment not found")
	}

	log.Info("Learning progress updated successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int("progress", progress))
	return nil
}

// GetLearningProgress 获取学习进度详情
func (r *courseRepository) GetLearningProgress(ctx context.Context, userID, courseID int64) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var enrollment model.Enrollment
	result := r.db.WithContext(ctx).Where("user_id = ? AND course_id = ?", userID, courseID).First(&enrollment)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Warn("Enrollment not found", zap.Int64("userID", userID), zap.Int64("courseID", courseID))
			return nil, errors.New("enrollment not found")
		}
		log.Error("Failed to get learning progress", zap.Error(result.Error), zap.Int64("userID", userID), zap.Int64("courseID", courseID))
		return nil, result.Error
	}

	// 获取已完成的课时
	var completedLessons []int64
	if err := r.db.WithContext(ctx).Model(&model.LessonProgress{}).
		Where("user_id = ? AND course_id = ? AND completed = ?", userID, courseID, true).
		Pluck("lesson_id", &completedLessons).Error; err != nil {
		log.Error("Failed to get completed lessons", zap.Error(err))
		completedLessons = []int64{}
	}

	// 获取总学习时长
	var totalStudyTime int64
	if err := r.db.WithContext(ctx).Model(&model.StudyRecord{}).
		Where("user_id = ? AND course_id = ?", userID, courseID).
		Select("COALESCE(SUM(duration), 0)").Scan(&totalStudyTime).Error; err != nil {
		log.Error("Failed to get total study time", zap.Error(err))
		totalStudyTime = 0
	}

	progress := map[string]interface{}{
		"course_id":         courseID,
		"progress":          enrollment.Progress,
		"current_lesson_id": enrollment.CurrentLessonID,
		"completed_lessons": completedLessons,
		"last_study_time":   enrollment.LastStudyTime,
		"total_study_time":  totalStudyTime,
	}

	log.Info("Get learning progress successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID))
	return progress, nil
}

// MarkLessonCompleted 标记课时完成
func (r *courseRepository) MarkLessonCompleted(ctx context.Context, userID, courseID, lessonID int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 检查课时进度记录是否存在
	var lessonProgress model.LessonProgress
	result := r.db.WithContext(ctx).Where("user_id = ? AND course_id = ? AND lesson_id = ?", userID, courseID, lessonID).First(&lessonProgress)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 创建新的进度记录
			lessonProgress = model.LessonProgress{
				UserID:      userID,
				CourseID:    courseID,
				LessonID:    lessonID,
				Completed:   true,
				CompletedAt: time.Now(),
			}
			if err := r.db.WithContext(ctx).Create(&lessonProgress).Error; err != nil {
				log.Error("Failed to create lesson progress", zap.Error(err))
				return err
			}
		} else {
			log.Error("Failed to get lesson progress", zap.Error(result.Error))
			return result.Error
		}
	} else {
		// 更新现有记录
		lessonProgress.Completed = true
		lessonProgress.CompletedAt = time.Now()
		if err := r.db.WithContext(ctx).Save(&lessonProgress).Error; err != nil {
			log.Error("Failed to update lesson progress", zap.Error(err))
			return err
		}
	}

	// 计算课程完成进度
	// 1. 获取课程的总课时数
	var totalLessons int64
	err := r.db.WithContext(ctx).Model(&model.Lesson{}).
		Joins("JOIN course_service_chapters ON course_service_chapters.id = course_service_lessons.chapter_id").
		Where("course_service_chapters.course_id = ?", courseID).
		Count(&totalLessons).Error
	if err != nil {
		log.Error("Failed to count total lessons", zap.Error(err))
		totalLessons = 0
	}

	// 2. 获取用户已完成的课时数
	var completedLessons int64
	err = r.db.WithContext(ctx).Model(&model.LessonProgress{}).
		Where("user_id = ? AND course_id = ? AND completed = ?", userID, courseID, true).
		Count(&completedLessons).Error
	if err != nil {
		log.Error("Failed to count completed lessons", zap.Error(err))
		completedLessons = 0
	}

	// 3. 计算进度百分比
	progress := 0
	if totalLessons > 0 {
		progress = int((float64(completedLessons) / float64(totalLessons)) * 100)
		// 确保进度在0-100之间
		if progress > 100 {
			progress = 100
		} else if progress < 0 {
			progress = 0
		}
	}

	// 更新课程总进度
	now := time.Now()
	if err := r.UpdateLearningProgress(ctx, userID, courseID, progress, &lessonID, &now); err != nil {
		log.Error("Failed to update course progress", zap.Error(err))
		return err
	}

	log.Info("Lesson marked as completed successfully",
		zap.Int64("userID", userID),
		zap.Int64("courseID", courseID),
		zap.Int64("lessonID", lessonID),
		zap.Int("totalLessons", int(totalLessons)),
		zap.Int("completedLessons", int(completedLessons)),
		zap.Int("progress", progress))
	return nil
}

// SaveLearningNotes 保存学习笔记
func (r *courseRepository) SaveLearningNotes(ctx context.Context, userID, courseID, lessonID int64, notes string) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var learningNotes model.LearningNotes
	result := r.db.WithContext(ctx).Where("user_id = ? AND course_id = ? AND lesson_id = ?", userID, courseID, lessonID).First(&learningNotes)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 创建新的笔记记录
			learningNotes = model.LearningNotes{
				UserID:    userID,
				CourseID:  courseID,
				LessonID:  lessonID,
				Notes:     notes,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			if err := r.db.WithContext(ctx).Create(&learningNotes).Error; err != nil {
				log.Error("Failed to create learning notes", zap.Error(err))
				return err
			}
		} else {
			log.Error("Failed to get learning notes", zap.Error(result.Error))
			return result.Error
		}
	} else {
		// 更新现有记录
		learningNotes.Notes = notes
		learningNotes.UpdatedAt = time.Now()
		if err := r.db.WithContext(ctx).Save(&learningNotes).Error; err != nil {
			log.Error("Failed to update learning notes", zap.Error(err))
			return err
		}
	}

	log.Info("Learning notes saved successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
	return nil
}

// GetLearningNotes 获取学习笔记
func (r *courseRepository) GetLearningNotes(ctx context.Context, userID, courseID, lessonID int64) (string, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var learningNotes model.LearningNotes
	result := r.db.WithContext(ctx).Where("user_id = ? AND course_id = ? AND lesson_id = ?", userID, courseID, lessonID).First(&learningNotes)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Warn("Learning notes not found", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
			return "", nil
		}
		log.Error("Failed to get learning notes", zap.Error(result.Error), zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
		return "", result.Error
	}

	log.Info("Get learning notes successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
	return learningNotes.Notes, nil
}

// SubmitQuizAnswers 提交测验答案
func (r *courseRepository) SubmitQuizAnswers(ctx context.Context, userID, courseID, lessonID int64, answers []int) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 获取课时的测验题目
	var lesson model.Lesson
	if err := r.db.WithContext(ctx).First(&lesson, lessonID).Error; err != nil {
		log.Error("Failed to get lesson", zap.Error(err), zap.Int64("lessonID", lessonID))
		return nil, err
	}

	// 这里应该从lesson中获取测验题目和正确答案
	// 由于模型中没有具体的测验结构，这里提供一个基础实现
	// 实际项目中需要根据具体的测验模型来实现

	// 模拟测验结果
	score := 80           // 假设分数
	correctCount := 4     // 假设正确数量
	totalCount := 5       // 假设总题目数
	passed := score >= 60 // 假设60分及格

	result := map[string]interface{}{
		"score":         score,
		"correct_count": correctCount,
		"total_count":   totalCount,
		"passed":        passed,
	}

	// 保存测验结果
	quizResult := model.QuizResult{
		UserID:      userID,
		CourseID:    courseID,
		LessonID:    lessonID,
		Score:       score,
		Answers:     answers,
		SubmittedAt: time.Now(),
	}

	if err := r.db.WithContext(ctx).Create(&quizResult).Error; err != nil {
		log.Error("Failed to save quiz result", zap.Error(err))
		// 不返回错误，因为主要功能已完成
	}

	log.Info("Quiz answers submitted successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
	return result, nil
}

// RecordStudyTime 记录学习时长
func (r *courseRepository) RecordStudyTime(ctx context.Context, userID, courseID, lessonID int64, duration int) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	studyRecord := model.StudyRecord{
		UserID:     userID,
		CourseID:   courseID,
		LessonID:   lessonID,
		Duration:   duration,
		RecordedAt: time.Now(),
	}

	if err := r.db.WithContext(ctx).Create(&studyRecord).Error; err != nil {
		log.Error("Failed to record study time", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID))
		return err
	}

	log.Info("Study time recorded successfully", zap.Int64("userID", userID), zap.Int64("courseID", courseID), zap.Int64("lessonID", lessonID), zap.Int("duration", duration))
	return nil
}

// GetStudentAverageScore 获取学生平均成绩
func (r *courseRepository) GetStudentAverageScore(ctx context.Context, studentID int64) (float64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var averageScore float64
	if err := r.db.WithContext(ctx).Model(&model.QuizResult{}).
		Where("user_id = ?", studentID).
		Select("COALESCE(AVG(score), 0)").Scan(&averageScore).Error; err != nil {
		log.Error("Failed to get student average score", zap.Error(err), zap.Int64("studentID", studentID))
		return 0, err
	}

	log.Info("Get student average score successfully", zap.Int64("studentID", studentID), zap.Float64("averageScore", averageScore))
	return math.Round(averageScore*100) / 100, nil
}

// GetUpcomingClasses 获取学生近期课程
func (r *courseRepository) GetUpcomingClasses(ctx context.Context, studentID int64, page, pageSize int) ([]*model.Class, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var classes []*model.Class
	var total int64

	// 获取学生已报名的课程
	var enrollments []*model.Enrollment
	if err := r.db.WithContext(ctx).Model(&model.Enrollment{}).
		Where("user_id = ? AND status = ?", studentID, "active").
		Preload("Course").
		Find(&enrollments).Error; err != nil {
		log.Error("Failed to get student enrollments", zap.Error(err), zap.Int64("studentID", studentID))
		return nil, 0, err
	}

	// 提取课程ID
	var courseIDs []int64
	for _, enrollment := range enrollments {
		courseIDs = append(courseIDs, enrollment.CourseID)
	}

	if len(courseIDs) == 0 {
		log.Info("No enrollments found for student", zap.Int64("studentID", studentID))
		return []*model.Class{}, 0, nil
	}

	// 获取这些课程的近期课时
	// query := r.db.WithContext(ctx).Model(&model.Lesson{}).
	// 	Joins("JOIN course_service_chapters as chapters  ON lessons.chapter_id = chapters.id").
	// 	Where("chapters.course_id IN ?", courseIDs).
	// 	Order("lessons.start_time ASC")

	// // 获取总数
	// if err := query.Count(&total).Error; err != nil {
	// 	log.Error("Failed to count upcoming classes", zap.Error(err), zap.Int64("studentID", studentID))
	// 	return nil, 0, err
	// }

	// // 分页查询
	// offset := max(0, (page-1)*pageSize)
	// if err := query.Offset(offset).Limit(pageSize).Find(&classes).Error; err != nil {
	// 	log.Error("Failed to get upcoming classes", zap.Error(err), zap.Int64("studentID", studentID))
	// 	return nil, 0, err
	// }x

	log.Info("Get upcoming classes successfully", zap.Int64("studentID", studentID), zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return classes, total, nil
}

// GetCourseProgress 获取学生课程进度
func (r *courseRepository) GetCourseProgress(ctx context.Context, studentID int64, page, pageSize int) ([]*model.CourseProgress, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var enrollments []*model.Enrollment
	var total int64

	// 获取学生的课程进度
	query := r.db.WithContext(ctx).Model(&model.Enrollment{}).
		Where("user_id = ? AND status = ?", studentID, "active").
		Preload("Course")

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("Failed to count course progress", zap.Error(err), zap.Int64("studentID", studentID))
		return nil, 0, err
	}

	// 分页查询
	offset := max(0, (page-1)*pageSize)
	if err := query.Offset(offset).Limit(pageSize).Find(&enrollments).Error; err != nil {
		log.Error("Failed to get course progress", zap.Error(err), zap.Int64("studentID", studentID))
		return nil, 0, err
	}

	// 构建 CourseProgress 列表
	var progressList []*model.CourseProgress
	for _, enrollment := range enrollments {
		progress := &model.CourseProgress{
			CourseID:    enrollment.CourseID,
			CourseName:  enrollment.Course.Title,
			TeacherName: "", // 教师名称需要从用户服务获取
			Progress:    0,  // 初始进度为0
		}

		// 获取该课程的课时总数
		var totalLessons int64
		if err := r.db.WithContext(ctx).Model(&model.Lesson{}).
			Joins("JOIN course_service_chapters ON lessons.chapter_id = course_service_chapters.id").
			Where("course_service_chapters.course_id = ?", enrollment.CourseID).
			Count(&totalLessons).Error; err != nil {
			log.Warn("Failed to count total lessons for course", zap.Error(err), zap.Int64("courseID", enrollment.CourseID))
			totalLessons = 0
		}

		// 获取已完成的课时数
		var completedLessons int64
		if err := r.db.WithContext(ctx).Model(&model.LessonProgress{}).
			Where("user_id = ? AND course_id = ? AND completed = ?", studentID, enrollment.CourseID, true).
			Count(&completedLessons).Error; err != nil {
			log.Warn("Failed to count completed lessons for course", zap.Error(err), zap.Int64("courseID", enrollment.CourseID))
			completedLessons = 0
		}

		// 计算实际进度
		if totalLessons > 0 {
			actualProgress := float64(completedLessons) / float64(totalLessons) * 100
			progress.Progress = actualProgress
		}

		progressList = append(progressList, progress)
	}

	log.Info("Get course progress successfully", zap.Int64("studentID", studentID), zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return progressList, total, nil
}

// GetLearningStats 获取学生学习统计
func (r *courseRepository) GetLearningStats(ctx context.Context, studentID int64) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	stats := make(map[string]interface{})

	// 查询报名课程数量
	var enrolledCourses int64
	enrolledQuery := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("user_id = ?", studentID)
	if err := enrolledQuery.Count(&enrolledCourses).Error; err != nil {
		log.Error("Failed to count enrolled courses", zap.Error(err), zap.Int64("studentID", studentID))
		return nil, err
	}
	stats["enrolled_courses"] = enrolledCourses

	// 查询已完成课程数量
	var completedCourses int64
	completedQuery := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("user_id = ? AND status = ?", studentID, "completed")
	if err := completedQuery.Count(&completedCourses).Error; err != nil {
		log.Error("Failed to count completed courses", zap.Error(err), zap.Int64("studentID", studentID))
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

	log.Info("Get learning stats successfully", zap.Int64("studentID", studentID))
	return stats, nil
}

// GetStudentEnrollments 获取指定学生的所有报课信息
func (r *courseRepository) GetStudentEnrollments(ctx context.Context, studentID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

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
	if teacherID, ok := filters["teacher_id"]; ok {
		// 通过 JOIN 课程表来过滤教师 ID
		query = query.Joins("JOIN course_service_courses ON course_service_enrollments.course_id = course_service_courses.id").Where("course_service_courses.teacher_id = ?", teacherID)
	}

	// 预加载相关信息
	query = query.Preload("Course")

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("Failed to count student enrollments", zap.Error(err), zap.Int64("studentID", studentID))
		return nil, 0, err
	}

	// 分页查询
	offset := max(0, (page-1)*pageSize)
	if err := query.Offset(offset).Limit(pageSize).Find(&enrollments).Error; err != nil {
		log.Error("Failed to get student enrollments", zap.Error(err), zap.Int64("studentID", studentID))
		return nil, 0, err
	}

	log.Info("Get student enrollments successfully", zap.Int64("studentID", studentID), zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return enrollments, total, nil
}

// GetTeacherRevenue 获取教师收入
func (r *courseRepository) GetTeacherRevenue(ctx context.Context, teacherID int64) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var result struct {
		TotalRevenue float64 `gorm:"column:total_revenue"`
	}

	var monthlyRevenue []struct {
		Month   string  `gorm:"column:month"`
		Revenue float64 `gorm:"column:revenue"`
	}

	// 计算总收入：查询order_service数据库中该教师所有课程的订单收入
	err := r.db.WithContext(ctx).
		Table(r.orderRepo.GetFullTableName(r.orderRepo.GetOrderItemsTableName())+" oi").
		Select("SUM(oi.price * oi.quantity) as total_revenue").
		Joins("JOIN "+r.orderRepo.GetFullTableName(r.orderRepo.GetOrdersTableName())+" o ON oi.order_id = o.id").
		Where("oi.teacher_id = ? AND o.status = 'completed' AND o.payment_status = 'paid'", teacherID).
		Scan(&result).Error

	if err != nil {
		log.Error("Failed to get total revenue", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, err
	}

	// 计算月度收入
	err = r.db.WithContext(ctx).
		Table(r.orderRepo.GetFullTableName(r.orderRepo.GetOrderItemsTableName())+" oi").
		Select("DATE_FORMAT(o.created_at, '%Y-%m') as month, SUM(oi.price * oi.quantity) as revenue").
		Joins("JOIN "+r.orderRepo.GetFullTableName(r.orderRepo.GetOrdersTableName())+" o ON oi.order_id = o.id").
		Where("oi.teacher_id = ? AND o.status = 'completed' AND o.payment_status = 'paid'", teacherID).
		Group("DATE_FORMAT(o.created_at, '%Y-%m')").
		Order("month DESC").
		Scan(&monthlyRevenue).Error

	if err != nil {
		log.Error("Failed to get monthly revenue", zap.Error(err), zap.Int64("teacherID", teacherID))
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

	log.Info("Get teacher revenue successfully", zap.Int64("teacherID", teacherID))
	return response, nil
}

// GetTeacherStats 获取教师统计信息
func (r *courseRepository) GetTeacherStats(ctx context.Context, filters map[string]interface{}) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 构建基础查询
	query := r.db.WithContext(ctx).Table(r.userRepo.GetFullTableName(r.userRepo.GetTeacherProfilesTableName()))

	// 应用过滤条件
	if subjects, ok := filters["subjects"]; ok {
		if subjectList, ok := subjects.([]string); ok && len(subjectList) > 0 {
			query = query.Where("JSON_CONTAINS(subjects, ?)", fmt.Sprintf(`"%s"`, subjectList[0]))
		}
	}
	if grades, ok := filters["grades"]; ok {
		if gradeList, ok := grades.([]string); ok && len(gradeList) > 0 {
			query = query.Where("JSON_CONTAINS(grades, ?)", fmt.Sprintf(`"%s"`, gradeList[0]))
		}
	}
	if priceMin, ok := filters["price_min"]; ok {
		query = query.Where("hourly_rate >= ?", priceMin)
	}
	if priceMax, ok := filters["price_max"]; ok {
		query = query.Where("hourly_rate <= ?", priceMax)
	}
	if ratingMin, ok := filters["rating_min"]; ok {
		query = query.Where("rating >= ?", ratingMin)
	}
	if experienceMin, ok := filters["experience_min"]; ok {
		query = query.Where("experience_years >= ?", experienceMin)
	}

	// 获取基础统计数据
	var stats struct {
		TotalTeachers     int64   `gorm:"column:total_teachers"`
		AverageRating     float64 `gorm:"column:average_rating"`
		AveragePrice      float64 `gorm:"column:average_price"`
		AverageExperience float64 `gorm:"column:average_experience"`
		TotalCourses      int64   `gorm:"column:total_courses"`
		TotalStudents     int64   `gorm:"column:total_students"`
		TotalHours        int64   `gorm:"column:total_hours"`
	}

	err := query.Select(`
		COUNT(*) as total_teachers,
		AVG(rating) as average_rating,
		AVG(hourly_rate) as average_price,
		AVG(experience_years) as average_experience,
		SUM(total_courses) as total_courses,
		SUM(total_students) as total_students,
		SUM(total_hours) as total_hours
	`).Scan(&stats).Error

	if err != nil {
		log.Error("Failed to get teacher stats", zap.Error(err))
		return nil, err
	}

	// 获取学科分布
	var subjectDistribution []struct {
		Subject    string  `gorm:"column:subject"`
		Count      int64   `gorm:"column:count"`
		Percentage float64 `gorm:"column:percentage"`
	}

	err = r.db.WithContext(ctx).Raw(`
		SELECT 
			JSON_UNQUOTE(JSON_EXTRACT(subjects, '$[0]')) as subject,
			COUNT(*) as count,
			ROUND(COUNT(*) * 100.0 / (SELECT COUNT(*) FROM ` + r.userRepo.GetFullTableName(r.userRepo.GetTeacherProfilesTableName()) + `), 2) as percentage
		FROM ` + r.userRepo.GetFullTableName(r.userRepo.GetTeacherProfilesTableName()) + ` 
		WHERE subjects IS NOT NULL AND JSON_LENGTH(subjects) > 0
		GROUP BY JSON_UNQUOTE(JSON_EXTRACT(subjects, '$[0]'))
		ORDER BY count DESC
		LIMIT 10
	`).Scan(&subjectDistribution).Error

	if err != nil {
		log.Error("Failed to get subject distribution", zap.Error(err))
	}

	// 获取经验分布
	var experienceDistribution []struct {
		Range      string  `gorm:"column:range"`
		Count      int64   `gorm:"column:count"`
		Percentage float64 `gorm:"column:percentage"`
	}

	err = r.db.WithContext(ctx).Raw(`
		SELECT 
			CASE 
				WHEN experience_years < 1 THEN '1年以下'
				WHEN experience_years < 3 THEN '1-3年'
				WHEN experience_years < 5 THEN '3-5年'
				WHEN experience_years < 10 THEN '5-10年'
				ELSE '10年以上'
			END as range,
			COUNT(*) as count,
			ROUND(COUNT(*) * 100.0 / (SELECT COUNT(*) FROM ` + r.userRepo.GetFullTableName(r.userRepo.GetTeacherProfilesTableName()) + `), 2) as percentage
		FROM ` + r.userRepo.GetFullTableName(r.userRepo.GetTeacherProfilesTableName()) + ` 
		GROUP BY range
		ORDER BY count DESC
	`).Scan(&experienceDistribution).Error

	if err != nil {
		log.Error("Failed to get experience distribution", zap.Error(err))
	}

	// 获取评分分布
	var ratingDistribution []struct {
		Range      string  `gorm:"column:range"`
		Count      int64   `gorm:"column:count"`
		Percentage float64 `gorm:"column:percentage"`
	}

	err = r.db.WithContext(ctx).Raw(`
		SELECT 
			CASE 
				WHEN rating < 3.0 THEN '3分以下'
				WHEN rating < 4.0 THEN '3-4分'
				WHEN rating < 4.5 THEN '4-4.5分'
				WHEN rating < 4.8 THEN '4.5-4.8分'
				ELSE '4.8分以上'
			END as range,
			COUNT(*) as count,
			ROUND(COUNT(*) * 100.0 / (SELECT COUNT(*) FROM ` + r.userRepo.GetFullTableName(r.userRepo.GetTeacherProfilesTableName()) + `), 2) as percentage
		FROM ` + r.userRepo.GetFullTableName(r.userRepo.GetTeacherProfilesTableName()) + ` 
		GROUP BY range
		ORDER BY count DESC
	`).Scan(&ratingDistribution).Error

	if err != nil {
		log.Error("Failed to get rating distribution", zap.Error(err))
	}

	response := map[string]interface{}{
		"total_teachers":          stats.TotalTeachers,
		"average_rating":          stats.AverageRating,
		"average_price":           stats.AveragePrice,
		"average_experience":      stats.AverageExperience,
		"total_courses":           stats.TotalCourses,
		"total_students":          stats.TotalStudents,
		"total_hours":             stats.TotalHours,
		"subject_distribution":    subjectDistribution,
		"experience_distribution": experienceDistribution,
		"rating_distribution":     ratingDistribution,
	}

	log.Info("Get teacher stats successfully")
	return response, nil
}

// GetTeacherDetailStats 获取教师详细统计
func (r *courseRepository) GetTeacherDetailStats(ctx context.Context, teacherID int64) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 获取教师基本信息
	var teacherInfo struct {
		TotalCourses  int64   `gorm:"column:total_courses"`
		TotalStudents int64   `gorm:"column:total_students"`
		TotalHours    int64   `gorm:"column:total_hours"`
		AverageRating float64 `gorm:"column:average_rating"`
		RatingCount   int64   `gorm:"column:rating_count"`
	}

	err := r.db.WithContext(ctx).Table(r.userRepo.GetFullTableName(r.userRepo.GetTeacherProfilesTableName())).
		Select("total_courses, total_students, total_hours, rating as average_rating, 0 as rating_count").
		Where("id = ?", teacherID).
		Scan(&teacherInfo).Error

	if err != nil {
		log.Error("Failed to get teacher basic stats", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, err
	}

	// 获取教师收入统计
	revenue, err := r.GetTeacherRevenue(ctx, teacherID)
	if err != nil {
		log.Error("Failed to get teacher revenue", zap.Error(err), zap.Int64("teacherID", teacherID))
		revenue = map[string]interface{}{"total_revenue": 0.0}
	}

	// 获取最近课程
	var recentCourses []struct {
		ID           int64  `gorm:"column:id"`
		Title        string `gorm:"column:title"`
		Status       string `gorm:"column:status"`
		StudentCount int64  `gorm:"column:student_count"`
		CreatedAt    string `gorm:"column:created_at"`
	}

	err = r.db.WithContext(ctx).Table(model.TableCourses).
		Select("id, title, status, 0 as student_count, created_at").
		Where("teacher_id = ?", teacherID).
		Order("created_at DESC").
		Limit(5).
		Scan(&recentCourses).Error

	if err != nil {
		log.Error("Failed to get recent courses", zap.Error(err), zap.Int64("teacherID", teacherID))
	}

	// 获取最近评价（这里需要从评价服务获取，暂时使用模拟数据）
	recentReviews := []map[string]interface{}{
		{
			"id":            1,
			"reviewer_name": "学生家长王先生",
			"rating":        5,
			"comment":       "老师教学非常认真负责，对孩子的学习帮助很大。",
			"created_at":    "2023-11-20T14:30:00Z",
		},
		{
			"id":            2,
			"reviewer_name": "李同学",
			"rating":        5,
			"comment":       "老师的课非常生动有趣，原本觉得很难的知识点，经过老师的讲解变得简单易懂。",
			"created_at":    "2023-11-15T10:20:00Z",
		},
	}

	// 计算完成率（基于课程状态）
	completionRate := 0.0
	if teacherInfo.TotalCourses > 0 {
		// 这里需要根据实际业务逻辑计算完成率
		completionRate = 85.5 // 模拟数据
	}

	// 计算响应时间（模拟数据）
	responseTime := 2.5 // 小时

	response := map[string]interface{}{
		"total_courses":   teacherInfo.TotalCourses,
		"total_students":  teacherInfo.TotalStudents,
		"total_hours":     teacherInfo.TotalHours,
		"total_revenue":   revenue["total_revenue"],
		"completion_rate": completionRate,
		"average_rating":  teacherInfo.AverageRating,
		"rating_count":    teacherInfo.RatingCount,
		"response_time":   responseTime,
		"recent_courses":  recentCourses,
		"recent_reviews":  recentReviews,
	}

	log.Info("Get teacher detail stats successfully", zap.Int64("teacherID", teacherID))
	return response, nil
}

// GetSimilarTeachers 获取相似教师推荐
func (r *courseRepository) GetSimilarTeachers(ctx context.Context, teacherID int64, limit int) ([]map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 获取当前教师信息
	var currentTeacher struct {
		Subjects        string `gorm:"column:subjects"`
		ExperienceYears int    `gorm:"column:experience_years"`
		HourlyRate      int    `gorm:"column:hourly_rate"`
	}

	err := r.db.WithContext(ctx).Table(r.userRepo.GetFullTableName(r.userRepo.GetTeacherProfilesTableName())).
		Select("subjects, experience_years, hourly_rate").
		Where("id = ?", teacherID).
		Scan(&currentTeacher).Error

	if err != nil {
		log.Error("Failed to get current teacher info", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, err
	}

	// 查找相似教师（基于学科、经验和价格范围）
	var similarTeachers []struct {
		ID              int64   `gorm:"column:id"`
		UserID          int64   `gorm:"column:user_id"`
		RealName        string  `gorm:"column:real_name"`
		AvatarURL       string  `gorm:"column:avatar_url"`
		Subjects        string  `gorm:"column:subjects"`
		Grades          string  `gorm:"column:grades"`
		ExperienceYears int     `gorm:"column:experience_years"`
		University      string  `gorm:"column:university"`
		Major           string  `gorm:"column:major"`
		HourlyRate      int     `gorm:"column:hourly_rate"`
		Rating          float64 `gorm:"column:rating"`
	}

	// 构建相似性查询
	query := r.db.WithContext(ctx).Table(r.userRepo.GetFullTableName(r.userRepo.GetTeacherProfilesTableName())).
		Where("id != ? AND verification_status = 'verified'", teacherID)

	// 基于学科相似性
	if currentTeacher.Subjects != "" {
		// 提取第一个学科进行匹配
		firstSubject := fmt.Sprintf(`"%s"`, strings.Split(currentTeacher.Subjects, ",")[0])
		query = query.Where("JSON_CONTAINS(subjects, ?)", firstSubject)
	}

	// 基于经验范围（±2年）
	expMin := max(0, currentTeacher.ExperienceYears-2)
	expMax := currentTeacher.ExperienceYears + 2
	query = query.Where("experience_years BETWEEN ? AND ?", expMin, expMax)

	// 基于价格范围（±30%）
	priceMin := int(float64(currentTeacher.HourlyRate) * 0.7)
	priceMax := int(float64(currentTeacher.HourlyRate) * 1.3)
	query = query.Where("hourly_rate BETWEEN ? AND ?", priceMin, priceMax)

	// 按评分排序并限制数量
	err = query.Select(`
		id, user_id, real_name, avatar_url, subjects, grades, 
		experience_years, university, major, hourly_rate, rating
	`).
		Order("rating DESC").
		Limit(limit).
		Scan(&similarTeachers).Error

	if err != nil {
		log.Error("Failed to get similar teachers", zap.Error(err), zap.Int64("teacherID", teacherID))
		return nil, err
	}

	// 转换为map格式
	result := make([]map[string]interface{}, len(similarTeachers))
	for i, teacher := range similarTeachers {
		// 解析JSON字段
		var subjects []string
		var grades []string
		json.Unmarshal([]byte(teacher.Subjects), &subjects)
		json.Unmarshal([]byte(teacher.Grades), &grades)

		result[i] = map[string]interface{}{
			"id":               teacher.ID,
			"user_id":          teacher.UserID,
			"real_name":        teacher.RealName,
			"avatar_url":       teacher.AvatarURL,
			"subjects":         subjects,
			"grades":           grades,
			"experience_years": teacher.ExperienceYears,
			"university":       teacher.University,
			"major":            teacher.Major,
			"hourly_rate":      teacher.HourlyRate,
			"rating":           teacher.Rating,
		}
	}

	log.Info("Get similar teachers successfully", zap.Int64("teacherID", teacherID), zap.Int("limit", limit))
	return result, nil
}

// GetTeacherAnalyticsStats 获取教师分析统计数据
func (r *courseRepository) GetTeacherAnalyticsStats(ctx context.Context, teacherID int64, timeRange string) (*response.TeacherAnalyticsStats, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 1. 获取当前统计数据
	currentStats, err := r.getCurrentTeacherStats(ctx, teacherID)
	if err != nil {
		return nil, err
	}

	// 2. 获取对比统计数据（上周或上月）
	comparisonStats, err := r.getComparisonTeacherStats(ctx, teacherID, timeRange)
	if err != nil {
		return nil, err
	}

	// 3. 计算变化率
	stats := &response.TeacherAnalyticsStats{
		TotalStudents:         currentStats.TotalStudents,
		StudentChange:         r.calculateChangeRate(float64(currentStats.TotalStudents), float64(comparisonStats.TotalStudents)),
		AverageCompletionRate: currentStats.AverageCompletionRate,
		CompletionChange:      r.calculateChangeRate(currentStats.AverageCompletionRate, comparisonStats.AverageCompletionRate),
		AverageRating:         currentStats.AverageRating,
		RatingChange:          r.calculateChangeRate(currentStats.AverageRating, comparisonStats.AverageRating),
		ActivityRate:          currentStats.ActivityRate,
		ActivityChange:        r.calculateChangeRate(currentStats.ActivityRate, comparisonStats.ActivityRate),
	}

	log.Info("Get teacher analytics stats successfully", zap.Int64("teacherID", teacherID))
	return stats, nil
}

// GetTeacherProgressTrend 获取教师进度趋势
func (r *courseRepository) GetTeacherProgressTrend(ctx context.Context, teacherID int64, timeRange string) ([]response.ProgressData, error) {
	// log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// query := `
	// 	SELECT
	// 		DATE(ce.updated_at) as date,
	// 		AVG(ce.progress) as completion
	// 	FROM course_enrollments ce
	// 	JOIN courses c ON ce.course_id = c.id
	// 	WHERE c.teacher_id = ?
	// 	  AND ce.status = 'enrolled'
	// 	  AND ce.updated_at >= ?
	// 	GROUP BY DATE(ce.updated_at)
	// 	ORDER BY date
	// `

	// // 根据时间范围计算起始日期
	// startDate := utils.CalculateStartDate(timeRange)

	// rows, err := r.db.Raw(query, teacherID, startDate).Rows()
	// if err != nil {
	// 	log.Error("Failed to query progress trend", zap.Error(err))
	// 	return nil, fmt.Errorf("failed to query progress trend: %w", err)
	// }
	// defer rows.Close()

	// var progressData []response.ProgressData
	// for rows.Next() {
	// 	var data response.ProgressData
	// 	if err := rows.Scan(&data.Date, &data.Completion); err != nil {
	// 		log.Error("Failed to scan progress data", zap.Error(err))
	// 		return nil, fmt.Errorf("failed to scan progress data: %w", err)
	// 	}
	// 	progressData = append(progressData, data)
	// }

	// log.Info("Get teacher progress trend successfully", zap.Int64("teacherID", teacherID))
	// todo 暂时使用模拟数据
	progressData := []response.ProgressData{
		{
			Date:       "2023-01-01",
			Completion: 80,
		},
		{
			Date:       "2023-01-02",
			Completion: 85,
		},
		{
			Date:       "2023-01-03",
			Completion: 90,
		},
		{
			Date:       "2023-01-04",
			Completion: 95,
		},
	}
	return progressData, nil
}

// GetTeacherRatingDistribution 获取教师评分分布
func (r *courseRepository) GetTeacherRatingDistribution(ctx context.Context, teacherID int64) ([]response.RatingData, error) {
	// log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// query := `
	// 	SELECT
	// 		CASE
	// 			WHEN r.rating = 5 THEN '5星'
	// 			WHEN r.rating = 4 THEN '4星'
	// 			WHEN r.rating = 3 THEN '3星'
	// 			WHEN r.rating = 2 THEN '2星'
	// 			WHEN r.rating = 1 THEN '1星'
	// 		END as name,
	// 		COUNT(*) as value
	// 	FROM course_reviews r
	// 	JOIN courses c ON r.course_id = c.id
	// 	WHERE c.teacher_id = ?
	// 	GROUP BY r.rating
	// 	ORDER BY r.rating DESC
	// `

	// rows, err := r.db.Raw(query, teacherID).Rows()
	// if err != nil {
	// 	log.Error("Failed to query rating distribution", zap.Error(err))
	// 	return nil, fmt.Errorf("failed to query rating distribution: %w", err)
	// }
	// defer rows.Close()

	// var ratingData []response.RatingData
	// for rows.Next() {
	// 	var data response.RatingData
	// 	if err := rows.Scan(&data.Name, &data.Value); err != nil {
	// 		log.Error("Failed to scan rating data", zap.Error(err))
	// 		return nil, fmt.Errorf("failed to scan rating data: %w", err)
	// 	}
	// 	ratingData = append(ratingData, data)
	// }

	// log.Info("Get teacher rating distribution successfully", zap.Int64("teacherID", teacherID))
	// todo 暂时使用模拟数据
	ratingData := []response.RatingData{
		{
			Name:  "5星",
			Value: 100,
		},
		{
			Name:  "4星",
			Value: 80,
		},
		{
			Name:  "3星",
			Value: 50,
		},
		{
			Name:  "2星",
			Value: 20,
		},
		{
			Name:  "1星",
			Value: 10,
		},
	}
	return ratingData, nil
}

// GetTeacherStudentActivityRank 获取教师学生活跃度排行
func (r *courseRepository) GetTeacherStudentActivityRank(ctx context.Context, teacherID int64) ([]response.StudentActivity, error) {
	// log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// query := `
	// 	SELECT
	// 		ROW_NUMBER() OVER (ORDER BY ce.activity_score DESC, ce.progress DESC) as rank,
	// 		s.name,
	// 		s.student_id,
	// 		ce.progress,
	// 		ce.activity_score,
	// 		ce.last_active_at
	// 	FROM course_enrollments ce
	// 	JOIN courses c ON ce.course_id = c.id
	// 	JOIN students s ON ce.student_id = s.id
	// 	WHERE c.teacher_id = ? AND ce.status = 'enrolled'
	// 	ORDER BY ce.activity_score DESC, ce.progress DESC
	// 	LIMIT 20
	// `

	// rows, err := r.db.Raw(query, teacherID).Rows()
	// if err != nil {
	// 	log.Error("Failed to query student activity rank", zap.Error(err))
	// 	return nil, fmt.Errorf("failed to query student activity rank: %w", err)
	// }
	// defer rows.Close()

	// var studentActivity []response.StudentActivity
	// for rows.Next() {
	// 	var data response.StudentActivity
	// 	var lastActive sql.NullTime
	// 	if err := rows.Scan(&data.Rank, &data.Name, &data.ID, &data.Progress, &data.Activity, &lastActive); err != nil {
	// 		log.Error("Failed to scan student activity data", zap.Error(err))
	// 		return nil, fmt.Errorf("failed to scan student activity data: %w", err)
	// 	}

	// 	if lastActive.Valid {
	// 		data.LastActive = lastActive.Time.Format(time.RFC3339)
	// 	} else {
	// 		data.LastActive = ""
	// 	}

	// 	studentActivity = append(studentActivity, data)
	// }

	// log.Info("Get teacher student activity rank successfully", zap.Int64("teacherID", teacherID))
	// todo 暂时使用模拟数据
	studentActivity := []response.StudentActivity{
		{
			Rank:       1,
			Name:       "张三",
			ID:         "123456",
			Progress:   80,
			Activity:   90,
			LastActive: "2023-01-01T12:00:00Z",
		},
		{
			Rank:       2,
			Name:       "李四",
			ID:         "654321",
			Progress:   70,
			Activity:   80,
			LastActive: "2023-01-02T12:00:00Z",
		},
		{
			Rank:       3,
			Name:       "王五",
			ID:         "135790",
			Progress:   60,
			Activity:   70,
			LastActive: "2023-01-03T12:00:00Z",
		},
		{
			Rank:       4,
			Name:       "赵六",
			ID:         "987654",
			Progress:   50,
			Activity:   60,
			LastActive: "2023-01-04T12:00:00Z",
		},
	}
	return studentActivity, nil
}

// 辅助方法：获取当前教师统计数据
func (r *courseRepository) getCurrentTeacherStats(ctx context.Context, teacherID int64) (*teacherStats, error) {
	// TODO 暂时使用模拟数据
	stats := &teacherStats{
		TotalStudents:         100,
		AverageCompletionRate: 80,
		AverageRating:         4.5,
		ActivityRate:          70,
	}

	// var stats teacherStats
	// err := r.db.Raw(query, teacherID).Scan(&stats).Error
	// if err != nil {
	// 	return nil, err
	// }

	return stats, nil
}

// 辅助方法：获取对比教师统计数据
func (r *courseRepository) getComparisonTeacherStats(ctx context.Context, teacherID int64, timeRange string) (*teacherStats, error) {
	// startDate := utils.CalculateStartDate(timeRange)

	// query := `
	// 	SELECT
	// 		COUNT(DISTINCT ce.student_id) as total_students,
	// 		AVG(ce.progress) as avg_completion_rate,
	// 		AVG(cr.rating) as avg_rating,
	// 		AVG(ce.activity_score) as avg_activity_rate
	// 	FROM courses c
	// 	LEFT JOIN course_enrollments ce ON c.id = ce.course_id
	// 	LEFT JOIN course_reviews cr ON c.id = cr.course_id
	// 	WHERE c.teacher_id = ?
	// 	  AND c.status = 'published'
	// 	  AND ce.updated_at < ?
	// `

	// var stats teacherStats
	// err := r.db.Raw(query, teacherID, startDate).Scan(&stats).Error
	// if err != nil {
	// 	return nil, err
	// }
	// todo 暂时使用模拟数据
	stats := &teacherStats{
		TotalStudents:         100,
		AverageCompletionRate: 80,
		AverageRating:         4.5,
		ActivityRate:          70,
	}

	return stats, nil
}

// 辅助方法：计算变化率
func (r *courseRepository) calculateChangeRate(current, previous float64) float64 {
	if previous == 0 {
		if current == 0 {
			return 0
		}
		return 100
	}
	return ((current - previous) / previous) * 100
}

// 教师统计数据结构
type teacherStats struct {
	TotalStudents         int     `gorm:"column:total_students"`
	AverageCompletionRate float64 `gorm:"column:avg_completion_rate"`
	AverageRating         float64 `gorm:"column:avg_rating"`
	ActivityRate          float64 `gorm:"column:avg_activity_rate"`
}

// courseRepository 课程仓库实现
type courseRepository struct {
	db        *gorm.DB
	orderRepo model.OrderRepository
	userRepo  model.UserRepository
}

// NewCourseRepository 创建课程仓库实例
func NewCourseRepository(db *gorm.DB, cfg config.Config) CourseRepository {
	factory := NewRepositoryFactory(cfg)
	return &courseRepository{
		db:        db,
		orderRepo: factory.GetOrderRepository(),
		userRepo:  factory.GetUserRepository(),
	}
}
