package service

import (
	"errors"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/repository"
)

// courseService 课程服务实现
type courseService struct {
	courseRepo repository.CourseRepository
}

// NewCourseService 创建课程服务实例
func NewCourseService(courseRepo repository.CourseRepository) CourseService {
	return &courseService{
		courseRepo: courseRepo,
	}
}

// CreateCourse 创建课程
func (s *courseService) CreateCourse(course *model.Course) (*model.Course, error) {
	// 校验课程数据
	if course.Name == "" {
		return nil, errors.New("课程名称不能为空")
	}

	// 设置默认值
	if course.Status == "" {
		course.Status = "draft"
	}

	// 保存课程
	err := s.courseRepo.Create(course)
	if err != nil {
		return nil, err
	}

	// 获取创建的课程详情
	createdCourse, err := s.courseRepo.GetByID(course.ID)
	if err != nil {
		return nil, err
	}

	return createdCourse, nil
}

// GetCourseByID 获取课程详情
func (s *courseService) GetCourseByID(id uint) (*model.Course, error) {
	if id == 0 {
		return nil, errors.New("课程ID不能为空")
	}

	course, err := s.courseRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	return course, nil
}

// GetCourseList 获取课程列表
func (s *courseService) GetCourseList(params *model.CourseQueryParams) ([]model.Course, int64, error) {
	// 校验分页参数
	if params.PageNum < 1 {
		params.PageNum = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	// 获取课程列表
	courses, total, err := s.courseRepo.GetList(params)
	if err != nil {
		return nil, 0, err
	}

	return courses, total, nil
}

// UpdateCourse 更新课程
func (s *courseService) UpdateCourse(course *model.Course) (*model.Course, error) {
	if course.ID == 0 {
		return nil, errors.New("课程ID不能为空")
	}

	// 校验课程数据
	if course.Name == "" {
		return nil, errors.New("课程名称不能为空")
	}

	// 保存更新
	err := s.courseRepo.Update(course)
	if err != nil {
		return nil, err
	}

	// 获取更新后的课程详情
	updatedCourse, err := s.courseRepo.GetByID(course.ID)
	if err != nil {
		return nil, err
	}

	return updatedCourse, nil
}

// DeleteCourse 删除课程
func (s *courseService) DeleteCourse(id uint) error {
	if id == 0 {
		return errors.New("课程ID不能为空")
	}

	// 检查课程是否存在
	_, err := s.courseRepo.GetByID(id)
	if err != nil {
		return err
	}

	// 删除课程
	err = s.courseRepo.Delete(id)
	if err != nil {
		return err
	}

	return nil
}

// BatchDeleteCourses 批量删除课程
func (s *courseService) BatchDeleteCourses(ids []uint) error {
	if len(ids) == 0 {
		return errors.New("课程ID列表不能为空")
	}

	// 批量删除课程
	err := s.courseRepo.BatchDelete(ids)
	if err != nil {
		return err
	}

	return nil
}

// UpdateCourseStatus 更新课程状态
func (s *courseService) UpdateCourseStatus(ids []uint, status string) error {
	if len(ids) == 0 {
		return errors.New("课程ID列表不能为空")
	}

	// 校验状态值
	validStatuses := map[string]bool{
		"draft":    true,
		"published": true,
		"offline":  true,
		"completed": true,
	}
	if !validStatuses[status] {
		return errors.New("无效的课程状态")
	}

	// 更新课程状态
	err := s.courseRepo.UpdateStatus(ids, status)
	if err != nil {
		return err
	}

	return nil
}

// UpdateCourseSortWeight 更新课程排序权重
func (s *courseService) UpdateCourseSortWeight(id uint, sortWeight int) error {
	if id == 0 {
		return errors.New("课程ID不能为空")
	}

	// 检查课程是否存在
	_, err := s.courseRepo.GetByID(id)
	if err != nil {
		return err
	}

	// 更新排序权重
	err = s.courseRepo.UpdateSortWeight(id, sortWeight)
	if err != nil {
		return err
	}

	return nil
}

// GetHotCourses 获取热门课程
func (s *courseService) GetHotCourses(count int) ([]model.Course, error) {
	if count <= 0 {
		count = 10
	}

	// 获取热门课程
	hotCourses, err := s.courseRepo.GetHotCourses(count)
	if err != nil {
		return nil, err
	}

	return hotCourses, nil
}

// GetRecommendedCourses 获取推荐课程
func (s *courseService) GetRecommendedCourses(count int) ([]model.Course, error) {
	if count <= 0 {
		count = 10
	}

	// 获取推荐课程
	recommendedCourses, err := s.courseRepo.GetRecommendedCourses(count)
	if err != nil {
		return nil, err
	}

	return recommendedCourses, nil
}

// GetCourseStatistics 获取课程统计数据
func (s *courseService) GetCourseStatistics() (map[string]int64, error) {
	// 获取课程统计数据
	statistics, err := s.courseRepo.GetStatistics()
	if err != nil {
		return nil, err
	}

	return statistics, nil
}