package repository

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/course-service/pkg/logger"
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
		query = query.Where(fmt.Sprintf("%s = ?", key), value)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("Failed to count courses", zap.Error(err))
		return nil, 0, err
	}

	// 统一分页处理
	page = int(math.Max(0, float64(page-1)))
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
	if err := r.db.WithContext(ctx).Model(&model.Enrollment{}).Where("user_id = ? AND course_id = ? AND status = ?", userID, courseID, "active").Count(&count).Error; err != nil {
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
	page = int(math.Max(0, float64(page-1)))
	pageSize = int(math.Max(1, float64(pageSize)))
	// 分页查询
	if err := query.
		Offset(page * pageSize).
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
	page = int(math.Max(0, float64(page-1)))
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
	page = int(math.Max(0, float64(page-1)))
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
	page = int(math.Max(0, float64(page-1)))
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
