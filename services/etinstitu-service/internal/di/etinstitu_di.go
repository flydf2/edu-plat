package di

import (
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/service"
	"gorm.io/gorm"
)

// EtinstituDI 教育机构服务依赖注入容器
type EtinstituDI struct {
	InstitutionHandler *handler.InstitutionHandler
	CourseHandler      *handler.CourseHandler
	LessonHandler      *handler.LessonHandler
}

// NewEtinstituDI 创建教育机构服务依赖注入容器
func NewEtinstituDI(db *gorm.DB) *EtinstituDI {
	// 初始化仓库
	institutionRepo := repository.NewInstitutionRepository(db)
	courseRepo := repository.NewCourseRepository(db)
	lessonRepo := repository.NewLessonRepository(db)

	// 初始化服务
	institutionService := service.NewInstitutionService(institutionRepo)
	courseService := service.NewCourseService(courseRepo)
	lessonService := service.NewLessonService(lessonRepo, courseRepo)

	// 初始化处理器
	institutionHandler := handler.NewInstitutionHandler(institutionService)
	courseHandler := handler.NewCourseHandler(courseService)
	lessonHandler := handler.NewLessonHandler(lessonService)

	return &EtinstituDI{
		InstitutionHandler: institutionHandler,
		CourseHandler:      courseHandler,
		LessonHandler:      lessonHandler,
	}
}
