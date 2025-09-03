package service

import (
	"errors"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/repository"
)

// lessonService 课时服务实现
type lessonService struct {
	lessonRepo  repository.LessonRepository
	courseRepo repository.CourseRepository
}

// NewLessonService 创建课时服务实例
func NewLessonService(lessonRepo repository.LessonRepository, courseRepo repository.CourseRepository) LessonService {
	return &lessonService{
		lessonRepo:  lessonRepo,
		courseRepo: courseRepo,
	}
}

// CreateLesson 创建课时
func (s *lessonService) CreateLesson(lesson *model.Lesson) (*model.Lesson, error) {
	// 校验课时数据
	if lesson.Name == "" {
		return nil, errors.New("课时名称不能为空")
	}
	if lesson.CourseID == 0 {
		return nil, errors.New("课程ID不能为空")
	}

	// 检查课程是否存在
	_, err := s.courseRepo.GetByID(lesson.CourseID)
	if err != nil {
		return nil, errors.New("关联的课程不存在")
	}

	// 设置默认值
	if lesson.Status == "" {
		lesson.Status = "draft"
	}

	// 保存课时
	err = s.lessonRepo.Create(lesson)
	if err != nil {
		return nil, err
	}

	// 获取创建的课时详情
	createdLesson, err := s.lessonRepo.GetByID(lesson.ID)
	if err != nil {
		return nil, err
	}

	return createdLesson, nil
}

// GetLessonByID 获取课时详情
func (s *lessonService) GetLessonByID(id uint) (*model.Lesson, error) {
	if id == 0 {
		return nil, errors.New("课时ID不能为空")
	}

	lesson, err := s.lessonRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	return lesson, nil
}

// GetLessonList 获取课时列表
func (s *lessonService) GetLessonList(params *model.LessonQueryParams) ([]model.Lesson, int64, error) {
	// 校验分页参数
	if params.PageNum < 1 {
		params.PageNum = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	// 获取课时列表
	lessons, total, err := s.lessonRepo.GetList(params)
	if err != nil {
		return nil, 0, err
	}

	return lessons, total, nil
}

// GetLessonListByCourseID 获取指定课程的课时列表
func (s *lessonService) GetLessonListByCourseID(courseID uint, params *model.LessonQueryParams) ([]model.Lesson, int64, error) {
	if courseID == 0 {
		return nil, 0, errors.New("课程ID不能为空")
	}

	// 校验课程是否存在
	_, err := s.courseRepo.GetByID(courseID)
	if err != nil {
		return nil, 0, errors.New("课程不存在")
	}

	// 校验分页参数
	if params.PageNum < 1 {
		params.PageNum = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	// 获取课时列表
	lessons, total, err := s.lessonRepo.GetListByCourseID(courseID, params)
	if err != nil {
		return nil, 0, err
	}

	return lessons, total, nil
}

// UpdateLesson 更新课时
func (s *lessonService) UpdateLesson(lesson *model.Lesson) (*model.Lesson, error) {
	if lesson.ID == 0 {
		return nil, errors.New("课时ID不能为空")
	}

	// 校验课时数据
	if lesson.Name == "" {
		return nil, errors.New("课时名称不能为空")
	}
	if lesson.CourseID == 0 {
		return nil, errors.New("课程ID不能为空")
	}

	// 检查课程是否存在
	_, err := s.courseRepo.GetByID(lesson.CourseID)
	if err != nil {
		return nil, errors.New("关联的课程不存在")
	}

	// 检查课时是否存在
	_, err = s.lessonRepo.GetByID(lesson.ID)
	if err != nil {
		return nil, err
	}

	// 保存更新
	err = s.lessonRepo.Update(lesson)
	if err != nil {
		return nil, err
	}

	// 获取更新后的课时详情
	updatedLesson, err := s.lessonRepo.GetByID(lesson.ID)
	if err != nil {
		return nil, err
	}

	return updatedLesson, nil
}

// DeleteLesson 删除课时
func (s *lessonService) DeleteLesson(id uint) error {
	if id == 0 {
		return errors.New("课时ID不能为空")
	}

	// 检查课时是否存在
	_, err := s.lessonRepo.GetByID(id)
	if err != nil {
		return err
	}

	// 删除课时
	err = s.lessonRepo.Delete(id)
	if err != nil {
		return err
	}

	return nil
}

// BatchDeleteLessons 批量删除课时
func (s *lessonService) BatchDeleteLessons(ids []uint) error {
	if len(ids) == 0 {
		return errors.New("课时ID列表不能为空")
	}

	// 批量删除课时
	err := s.lessonRepo.BatchDelete(ids)
	if err != nil {
		return err
	}

	return nil
}

// UpdateLessonStatus 更新课时状态
func (s *lessonService) UpdateLessonStatus(ids []uint, status string) error {
	if len(ids) == 0 {
		return errors.New("课时ID列表不能为空")
	}

	// 校验状态值
	validStatuses := map[string]bool{
		"draft":    true,
		"published": true,
		"offline":  true,
		"active":   true,
		"completed": true,
	}
	if !validStatuses[status] {
		return errors.New("无效的课时状态")
	}

	// 更新课时状态
	err := s.lessonRepo.UpdateStatus(ids, status)
	if err != nil {
		return err
	}

	return nil
}

// UpdateLessonSortWeight 更新课时排序权重
func (s *lessonService) UpdateLessonSortWeight(id uint, sortWeight int) error {
	if id == 0 {
		return errors.New("课时ID不能为空")
	}

	// 检查课时是否存在
	_, err := s.lessonRepo.GetByID(id)
	if err != nil {
		return err
	}

	// 更新排序权重
	err = s.lessonRepo.UpdateSortWeight(id, sortWeight)
	if err != nil {
		return err
	}

	return nil
}

// UpdateLessonOrders 更新课时顺序
func (s *lessonService) UpdateLessonOrders(courseID uint, lessonOrders []model.LessonOrderItem) error {
	if courseID == 0 {
		return errors.New("课程ID不能为空")
	}
	if len(lessonOrders) == 0 {
		return errors.New("课时顺序列表不能为空")
	}

	// 检查课程是否存在
	_, err := s.courseRepo.GetByID(courseID)
	if err != nil {
		return errors.New("课程不存在")
	}

	// 更新课时顺序
	err = s.lessonRepo.UpdateLessonOrders(lessonOrders)
	if err != nil {
		return err
	}

	return nil
}

// GetLessonStatistics 获取课时统计数据
func (s *lessonService) GetLessonStatistics() (map[string]int64, error) {
	// 获取课时统计数据
	statistics, err := s.lessonRepo.GetStatistics()
	if err != nil {
		return nil, err
	}

	return statistics, nil
}