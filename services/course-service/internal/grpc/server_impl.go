package grpc

import (
	"context"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/grpc/server"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// CourseServer 实现CourseService服务
type CourseServer struct {
	service service.CourseService
	server.UnimplementedCourseServiceServer
}

// NewCourseServer 创建课程gRPC服务实例
func NewCourseServer(service service.CourseService) *CourseServer {
	return &CourseServer{
		service: service,
	}
}

// CreateCourse 创建课程
func (s *CourseServer) CreateCourse(ctx context.Context, req *server.CreateCourseRequest) (*server.Course, error) {
	course := &model.Course{
		Title:         req.Title,
		Description:   req.Description,
		CoverImage:    req.CoverImage,
		Price:         req.Price,
		OriginalPrice: req.OriginalPrice,
		CategoryID:    req.CategoryId,
		TeacherID:     req.TeacherId,
		Level:         req.Level,
		Duration:      int(req.Duration),
		Status:        req.Status,
		StartDate:     req.StartDate.AsTime(),
		EndDate:       req.EndDate.AsTime(),
	}

	if err := s.service.CreateCourse(ctx, course); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to create course: %v", err)
	}

	return &server.Course{
		Id:            course.ID,
		Title:         course.Title,
		Description:   course.Description,
		CoverImage:    course.CoverImage,
		Price:         course.Price,
		OriginalPrice: course.OriginalPrice,
		CategoryId:    course.CategoryID,
		TeacherId:     course.TeacherID,
		Level:         course.Level,
		Duration:      int32(course.Duration),
		Status:        course.Status,
		StartDate:     timestamppb.New(course.StartDate),
		EndDate:       timestamppb.New(course.EndDate),
		CreatedAt:     timestamppb.New(course.CreatedAt),
		UpdatedAt:     timestamppb.New(course.UpdatedAt),
	}, nil
}

// GetCourseList 获取课程列表
func (s *CourseServer) GetCourseList(ctx context.Context, req *server.GetCourseListRequest) (*server.GetCourseListResponse, error) {
	filters := make(map[string]interface{})
	for k, v := range req.Filters {
		filters[k] = v
	}

	courses, total, err := s.service.GetCourseList(ctx, int(req.Page), int(req.PageSize), filters)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get course list: %v", err)
	}

	resp := &server.GetCourseListResponse{
		Total: total,
	}

	for _, course := range courses {
		resp.Courses = append(resp.Courses, &server.Course{
			Id:            course.ID,
			Title:         course.Title,
			Description:   course.Description,
			CoverImage:    course.CoverImage,
			Price:         course.Price,
			OriginalPrice: course.OriginalPrice,
			CategoryId:    course.CategoryID,
			TeacherId:     course.TeacherID,
			Level:         course.Level,
			Duration:      int32(course.Duration),
			Status:        course.Status,
			StartDate:     timestamppb.New(course.StartDate),
			EndDate:       timestamppb.New(course.EndDate),
			CreatedAt:     timestamppb.New(course.CreatedAt),
			UpdatedAt:     timestamppb.New(course.UpdatedAt),
		})
	}

	return resp, nil
}

// GetCourseByID 获取课程详情
func (s *CourseServer) GetCourseByID(ctx context.Context, req *server.GetCourseByIDRequest) (*server.Course, error) {
	course, err := s.service.GetCourseByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "Course not found: %v", err)
	}

	return &server.Course{
		Id:            course.ID,
		Title:         course.Title,
		Description:   course.Description,
		CoverImage:    course.CoverImage,
		Price:         course.Price,
		OriginalPrice: course.OriginalPrice,
		CategoryId:    course.CategoryID,
		TeacherId:     course.TeacherID,
		Level:         course.Level,
		Duration:      int32(course.Duration),
		Status:        course.Status,
		StartDate:     timestamppb.New(course.StartDate),
		EndDate:       timestamppb.New(course.EndDate),
		CreatedAt:     timestamppb.New(course.CreatedAt),
		UpdatedAt:     timestamppb.New(course.UpdatedAt),
	}, nil
}

// UpdateCourseStatus 更新课程状态
func (s *CourseServer) UpdateCourseStatus(ctx context.Context, req *server.UpdateCourseStatusRequest) (*server.Course, error) {
	if err := s.service.UpdateCourseStatus(ctx, req.Id, req.Status); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update course status: %v", err)
	}

	course, err := s.service.GetCourseByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "Course not found after status update: %v", err)
	}

	return &server.Course{
		Id:            course.ID,
		Title:         course.Title,
		Description:   course.Description,
		CoverImage:    course.CoverImage,
		Price:         course.Price,
		OriginalPrice: course.OriginalPrice,
		CategoryId:    course.CategoryID,
		TeacherId:     course.TeacherID,
		Level:         course.Level,
		Duration:      int32(course.Duration),
		Status:        course.Status,
		StartDate:     timestamppb.New(course.StartDate),
		EndDate:       timestamppb.New(course.EndDate),
		CreatedAt:     timestamppb.New(course.CreatedAt),
		UpdatedAt:     timestamppb.New(course.UpdatedAt),
	}, nil
}

// UpdateCourse 更新课程
func (s *CourseServer) UpdateCourse(ctx context.Context, req *server.UpdateCourseRequest) (*server.Course, error) {
	course := &model.Course{
		ID:            req.Id,
		Title:         req.Title,
		Description:   req.Description,
		CoverImage:    req.CoverImage,
		Price:         req.Price,
		OriginalPrice: req.OriginalPrice,
		CategoryID:    req.CategoryId,
		TeacherID:     req.TeacherId,
		Level:         req.Level,
		Duration:      int(req.Duration),
		Status:        req.Status,
		StartDate:     req.StartDate.AsTime(),
		EndDate:       req.EndDate.AsTime(),
	}

	if err := s.service.UpdateCourse(ctx, course); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update course: %v", err)
	}

	updatedCourse, err := s.service.GetCourseByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "Course not found after update: %v", err)
	}

	return &server.Course{
		Id:            updatedCourse.ID,
		Title:         updatedCourse.Title,
		Description:   updatedCourse.Description,
		CoverImage:    updatedCourse.CoverImage,
		Price:         updatedCourse.Price,
		OriginalPrice: updatedCourse.OriginalPrice,
		CategoryId:    updatedCourse.CategoryID,
		TeacherId:     updatedCourse.TeacherID,
		Level:         updatedCourse.Level,
		Duration:      int32(updatedCourse.Duration),
		Status:        updatedCourse.Status,
		StartDate:     timestamppb.New(updatedCourse.StartDate),
		EndDate:       timestamppb.New(updatedCourse.EndDate),
		CreatedAt:     timestamppb.New(updatedCourse.CreatedAt),
		UpdatedAt:     timestamppb.New(updatedCourse.UpdatedAt),
	}, nil
}

// DeleteCourse 删除课程
func (s *CourseServer) DeleteCourse(ctx context.Context, req *server.GetCourseByIDRequest) (*emptypb.Empty, error) {
	if err := s.service.DeleteCourse(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to delete course: %v", err)
	}

	return &emptypb.Empty{}, nil
}

// SearchCourses 搜索课程
func (s *CourseServer) SearchCourses(ctx context.Context, req *server.SearchCoursesRequest) (*server.GetCourseListResponse, error) {
	courses, total, err := s.service.SearchCourses(ctx, req.Keyword, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to search courses: %v", err)
	}

	resp := &server.GetCourseListResponse{
		Total: total,
	}

	for _, course := range courses {
		resp.Courses = append(resp.Courses, &server.Course{
			Id:            course.ID,
			Title:         course.Title,
			Description:   course.Description,
			CoverImage:    course.CoverImage,
			Price:         course.Price,
			OriginalPrice: course.OriginalPrice,
			CategoryId:    course.CategoryID,
			TeacherId:     course.TeacherID,
			Level:         course.Level,
			Duration:      int32(course.Duration),
			Status:        course.Status,
			StartDate:     timestamppb.New(course.StartDate),
			EndDate:       timestamppb.New(course.EndDate),
			CreatedAt:     timestamppb.New(course.CreatedAt),
			UpdatedAt:     timestamppb.New(course.UpdatedAt),
		})
	}

	return resp, nil
}

// GetCoursesByDateRange 按日期范围查询课程
func (s *CourseServer) GetCoursesByDateRange(ctx context.Context, req *server.GetCoursesByDateRangeRequest) (*server.GetCourseListResponse, error) {
	courses, total, err := s.service.GetCoursesByDateRange(ctx, req.StartDate, req.EndDate, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get courses by date range: %v", err)
	}

	resp := &server.GetCourseListResponse{
		Total: total,
	}

	for _, course := range courses {
		resp.Courses = append(resp.Courses, &server.Course{
			Id:            course.ID,
			Title:         course.Title,
			Description:   course.Description,
			CoverImage:    course.CoverImage,
			Price:         course.Price,
			OriginalPrice: course.OriginalPrice,
			CategoryId:    course.CategoryID,
			TeacherId:     course.TeacherID,
			Level:         course.Level,
			Duration:      int32(course.Duration),
			Status:        course.Status,
			StartDate:     timestamppb.New(course.StartDate),
			EndDate:       timestamppb.New(course.EndDate),
			CreatedAt:     timestamppb.New(course.CreatedAt),
			UpdatedAt:     timestamppb.New(course.UpdatedAt),
		})
	}

	return resp, nil
}

// GetChaptersByCourseID 获取课程章节
func (s *CourseServer) GetChaptersByCourseID(ctx context.Context, req *server.GetCourseByIDRequest) (*server.GetChaptersResponse, error) {
	chapters, err := s.service.GetChaptersByCourseID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get chapters by course ID: %v", err)
	}

	resp := &server.GetChaptersResponse{}

	for _, chapter := range chapters {
		resp.Chapters = append(resp.Chapters, &server.Chapter{
			Id:          chapter.ID,
			CourseId:    chapter.CourseID,
			Title:       chapter.Title,
			Description: chapter.Description,
			SortOrder:   int32(chapter.SortOrder),
			CreatedAt:   timestamppb.New(chapter.CreatedAt),
			UpdatedAt:   timestamppb.New(chapter.UpdatedAt),
		})
	}

	return resp, nil
}

// GetLessonsByChapterID 获取章节下的课时
func (s *CourseServer) GetLessonsByChapterID(ctx context.Context, req *server.GetChapterByIDRequest) (*server.GetLessonsResponse, error) {
	lessons, err := s.service.GetLessonsByChapterID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get lessons by chapter ID: %v", err)
	}

	resp := &server.GetLessonsResponse{}

	for _, lesson := range lessons {
		resp.Lessons = append(resp.Lessons, &server.Lesson{
			Id:          lesson.ID,
			ChapterId:   lesson.ChapterID,
			Title:       lesson.Title,
			Description: lesson.Description,
			VideoUrl:    lesson.VideoURL,
			Duration:    int32(lesson.Duration),
			SortOrder:   int32(lesson.SortOrder),
			IsFree:      lesson.IsFree,
			CreatedAt:   timestamppb.New(lesson.CreatedAt),
			UpdatedAt:   timestamppb.New(lesson.UpdatedAt),
		})
	}

	return resp, nil
}

// EnrollCourse 学员报名课程
func (s *CourseServer) EnrollCourse(ctx context.Context, req *server.EnrollCourseRequest) (*server.Enrollment, error) {
	enrollment := &model.Enrollment{
		UserID:    req.UserId,
		CourseID:  req.CourseId,
		OrderID:   req.OrderId,
		Status:    req.Status,
		ExpiresAt: req.ExpiresAt.AsTime(),
	}

	if err := s.service.EnrollCourse(ctx, enrollment); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to enroll course: %v", err)
	}

	return &server.Enrollment{
		Id:        enrollment.ID,
		UserId:    enrollment.UserID,
		CourseId:  enrollment.CourseID,
		OrderId:   enrollment.OrderID,
		Status:    enrollment.Status,
		ExpiresAt: timestamppb.New(enrollment.ExpiresAt),
		CreatedAt: timestamppb.New(enrollment.CreatedAt),
		UpdatedAt: timestamppb.New(enrollment.UpdatedAt),
	}, nil
}

// UnEnrollCourse 取消报名课程
func (s *CourseServer) UnEnrollCourse(ctx context.Context, req *server.UnEnrollCourseRequest) (*emptypb.Empty, error) {
	if err := s.service.UnEnrollCourse(ctx, req.UserId, req.CourseId); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to unenroll course: %v", err)
	}

	return &emptypb.Empty{}, nil
}

// CheckEnrollment 检查学员是否已报名课程
func (s *CourseServer) CheckEnrollment(ctx context.Context, req *server.CheckEnrollmentRequest) (*server.CheckEnrollmentResponse, error) {
	enrolled, err := s.service.CheckEnrollment(ctx, req.UserId, req.CourseId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to check enrollment: %v", err)
	}

	return &server.CheckEnrollmentResponse{
		Enrolled: enrolled,
	}, nil
}

// GetUserEnrollments 获取学员已报名课程
func (s *CourseServer) GetUserEnrollments(ctx context.Context, req *server.GetUserEnrollmentsRequest) (*server.GetEnrollmentsResponse, error) {
	enrollments, total, err := s.service.GetUserEnrollments(ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user enrollments: %v", err)
	}

	resp := &server.GetEnrollmentsResponse{
		Total: total,
	}

	for _, enrollment := range enrollments {
		resp.Enrollments = append(resp.Enrollments, &server.Enrollment{
			Id:        enrollment.ID,
			UserId:    enrollment.UserID,
			CourseId:  enrollment.CourseID,
			OrderId:   enrollment.OrderID,
			Status:    enrollment.Status,
			ExpiresAt: timestamppb.New(enrollment.ExpiresAt),
			CreatedAt: timestamppb.New(enrollment.CreatedAt),
			UpdatedAt: timestamppb.New(enrollment.UpdatedAt),
		})
	}

	return resp, nil
}

// GetRecommendedCourses 获取推荐课程
func (s *CourseServer) GetRecommendedCourses(ctx context.Context, req *server.GetRecommendedCoursesRequest) (*server.GetCourseListResponse, error) {
	courses, total, err := s.service.GetRecommendedCourses(ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get recommended courses: %v", err)
	}

	resp := &server.GetCourseListResponse{
		Total: total,
	}

	for _, course := range courses {
		resp.Courses = append(resp.Courses, &server.Course{
			Id:            course.ID,
			Title:         course.Title,
			Description:   course.Description,
			CoverImage:    course.CoverImage,
			Price:         course.Price,
			OriginalPrice: course.OriginalPrice,
			CategoryId:    course.CategoryID,
			TeacherId:     course.TeacherID,
			Level:         course.Level,
			Duration:      int32(course.Duration),
			Status:        course.Status,
			StartDate:     timestamppb.New(course.StartDate),
			EndDate:       timestamppb.New(course.EndDate),
			CreatedAt:     timestamppb.New(course.CreatedAt),
			UpdatedAt:     timestamppb.New(course.UpdatedAt),
		})
	}

	return resp, nil
}

// GetCourseStudents 获取课程报名的学生用户信息
func (s *CourseServer) GetCourseStudents(ctx context.Context, req *server.GetCourseStudentsRequest) (*server.GetEnrollmentsResponse, error) {
	filters := make(map[string]interface{})
	for k, v := range req.Filters {
		filters[k] = v
	}

	enrollments, total, err := s.service.GetCourseStudents(ctx, req.CourseId, int(req.Page), int(req.PageSize), filters)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get course students: %v", err)
	}

	resp := &server.GetEnrollmentsResponse{
		Total: total,
	}

	for _, enrollment := range enrollments {
		resp.Enrollments = append(resp.Enrollments, &server.Enrollment{
			Id:        enrollment.ID,
			UserId:    enrollment.UserID,
			CourseId:  enrollment.CourseID,
			OrderId:   enrollment.OrderID,
			Status:    enrollment.Status,
			ExpiresAt: timestamppb.New(enrollment.ExpiresAt),
			CreatedAt: timestamppb.New(enrollment.CreatedAt),
			UpdatedAt: timestamppb.New(enrollment.UpdatedAt),
		})
	}

	return resp, nil
}

// GetTeacherCourseStudents 获取指定老师所有课程的学生信息
func (s *CourseServer) GetTeacherCourseStudents(ctx context.Context, req *server.GetTeacherCourseStudentsRequest) (*server.GetEnrollmentsResponse, error) {
	filters := make(map[string]interface{})
	for k, v := range req.Filters {
		filters[k] = v
	}

	enrollments, total, err := s.service.GetTeacherCourseStudents(ctx, req.TeacherId, int(req.Page), int(req.PageSize), filters)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get teacher course students: %v", err)
	}

	resp := &server.GetEnrollmentsResponse{
		Total: total,
	}

	for _, enrollment := range enrollments {
		resp.Enrollments = append(resp.Enrollments, &server.Enrollment{
			Id:        enrollment.ID,
			UserId:    enrollment.UserID,
			CourseId:  enrollment.CourseID,
			OrderId:   enrollment.OrderID,
			Status:    enrollment.Status,
			ExpiresAt: timestamppb.New(enrollment.ExpiresAt),
			CreatedAt: timestamppb.New(enrollment.CreatedAt),
			UpdatedAt: timestamppb.New(enrollment.UpdatedAt),
		})
	}

	return resp, nil
}

// GetStudentEnrollments 获取指定学生的所有报课信息
func (s *CourseServer) GetStudentEnrollments(ctx context.Context, req *server.GetStudentEnrollmentsRequest) (*server.GetEnrollmentsResponse, error) {
	filters := make(map[string]interface{})
	for k, v := range req.Filters {
		filters[k] = v
	}

	enrollments, total, err := s.service.GetStudentEnrollments(ctx, req.StudentId, int(req.Page), int(req.PageSize), filters)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get student enrollments: %v", err)
	}

	resp := &server.GetEnrollmentsResponse{
		Total: total,
	}

	for _, enrollment := range enrollments {
		resp.Enrollments = append(resp.Enrollments, &server.Enrollment{
			Id:        enrollment.ID,
			UserId:    enrollment.UserID,
			CourseId:  enrollment.CourseID,
			OrderId:   enrollment.OrderID,
			Status:    enrollment.Status,
			ExpiresAt: timestamppb.New(enrollment.ExpiresAt),
			CreatedAt: timestamppb.New(enrollment.CreatedAt),
			UpdatedAt: timestamppb.New(enrollment.UpdatedAt),
		})
	}

	return resp, nil
}

// GetLearningStats 获取学生学习统计
func (s *CourseServer) GetLearningStats(ctx context.Context, req *server.GetLearningStatsRequest) (*server.GetLearningStatsResponse, error) {
	stats, err := s.service.GetLearningStats(ctx, req.StudentId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get learning stats: %v", err)
	}

	resp := &server.GetLearningStatsResponse{
		Stats: make(map[string]string),
	}

	for k, v := range stats {
		resp.Stats[k] = strconv.FormatFloat(v.(float64), 'f', -1, 64)
	}

	return resp, nil
}

// GetStudentAverageScore 获取学生平均成绩
func (s *CourseServer) GetStudentAverageScore(ctx context.Context, req *server.GetStudentAverageScoreRequest) (*server.GetStudentAverageScoreResponse, error) {
	score, err := s.service.GetStudentAverageScore(ctx, req.StudentId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get student average score: %v", err)
	}

	return &server.GetStudentAverageScoreResponse{
		Score: score,
	}, nil
}

// GetUpcomingClasses 获取学生近期课程
func (s *CourseServer) GetUpcomingClasses(ctx context.Context, req *server.GetUpcomingClassesRequest) (*server.GetUpcomingClassesResponse, error) {
	classes, total, err := s.service.GetUpcomingClasses(ctx, req.StudentId, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get upcoming classes: %v", err)
	}

	resp := &server.GetUpcomingClassesResponse{
		Total: total,
	}

	for _, class := range classes {
		resp.Classes = append(resp.Classes, &server.Class{
			Id:        class.ID,
			CourseId:  class.CourseID,
			Title:     class.Title,
			StartTime: timestamppb.New(class.StartTime),
			EndTime:   timestamppb.New(class.EndTime),
		})
	}

	return resp, nil
}

// GetCourseProgress 获取学生课程进度
func (s *CourseServer) GetCourseProgress(ctx context.Context, req *server.GetCourseProgressRequest) (*server.GetCourseProgressResponse, error) {
	progresses, total, err := s.service.GetCourseProgress(ctx, req.StudentId, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get course progress: %v", err)
	}

	resp := &server.GetCourseProgressResponse{
		Total: total,
	}

	for _, progress := range progresses {
		resp.Progresses = append(resp.Progresses, &server.CourseProgress{
			Id:            progress.ID,
			StudentId:     progress.StudentID,
			CourseId:      progress.CourseID,
			LessonId:      progress.LessonID,
			Progress:      progress.Progress,
			LastLearnedAt: timestamppb.New(progress.LastLearnedAt),
		})
	}

	return resp, nil
}
