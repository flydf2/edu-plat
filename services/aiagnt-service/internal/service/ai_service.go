package service

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/ai"
	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/config"
	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/converter"
	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/generator"
	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/sync"
)

// AIService AI服务接口
type AIService interface {
	GenerateCourse(topic string, categoryID int64) (int64, string, error)
	PublishCourse(course *generator.Course) (int64, error)
}

// AIServiceImpl AI服务实现
type AIServiceImpl struct {
	aiClient          ai.AIClient
	courseGenerator   generator.CourseGenerator
	markdownConverter converter.MarkdownConverter
	syncClient        sync.SyncClient
	config            *config.Config
}

// NewAIService 创建新的AI服务
func NewAIService(cfg *config.Config) *AIServiceImpl {
	// 初始化各个模块
	aiClient := ai.NewAIClient(cfg)
	courseGenerator := generator.NewSimpleCourseGenerator(1) // 默认分类ID为1
	outputDir := filepath.Join("docs", "generated")
	markdownConverter := converter.NewSimpleMarkdownConverter(outputDir)
	syncClient := sync.NewCourseSyncClient(cfg)

	return &AIServiceImpl{
		aiClient:          aiClient,
		courseGenerator:   courseGenerator,
		markdownConverter: markdownConverter,
		syncClient:        syncClient,
		config:            cfg,
	}
}

// GenerateCourse 生成课程
func (s *AIServiceImpl) GenerateCourse(topic string, categoryID int64) (int64, string, error) {
	log.Printf("Generating course for topic: %s, categoryID: %d\n", topic, categoryID)

	// 构建AI提示词
	prompt := fmt.Sprintf(`请为以下主题生成一门完整的在线课程信息：

主题：%s

请包含以下内容：
1. 课程标题
2. 课程描述
3. 课程详情
4. 课程价格评估
5. 课程难度级别
6. 课程总时长（分钟）
7. 目标学员
8. 课程要求
9. 学习目标
10. 证书信息
11. 课程亮点（至少3点）
12. 教学方法（至少3种）
13. 支持服务（至少3项）
14. 职业前景（至少3点）
15. 课程章节结构（至少3章，每章至少2个课时）

请以清晰的格式输出，便于解析。`, topic)

	// 调用AI生成课程信息
	aiResponse, err := s.aiClient.GenerateCourseInfo(prompt)
	if err != nil {
		log.Printf("Error generating course info: %v\n", err)
		return 0, "", err
	}

	// 生成课程对象
	course, err := s.courseGenerator.GenerateCourse(aiResponse)
	if err != nil {
		log.Printf("Error generating course object: %v\n", err)
		return 0, "", err
	}

	// 设置分类ID
	course.CategoryID = categoryID

	// 转换为Markdown格式
	markdownContent, err := s.markdownConverter.ConvertToMarkdown(course)
	if err != nil {
		log.Printf("Error converting to markdown: %v\n", err)
		return 0, "", err
	}

	// 保存Markdown文件
	markdownPath, err := s.markdownConverter.SaveMarkdown(markdownContent, course.ID)
	if err != nil {
		log.Printf("Error saving markdown: %v\n", err)
		return 0, "", err
	}

	log.Printf("Course generated successfully with ID: %d, markdown path: %s\n", course.ID, markdownPath)
	return course.ID, markdownPath, nil
}

// PublishCourse 发布课程
func (s *AIServiceImpl) PublishCourse(course *generator.Course) (int64, error) {
	log.Printf("Publishing course: %s\n", course.Title)

	// 发布课程
	courseID, err := s.syncClient.PublishCourse(course)
	if err != nil {
		log.Printf("Error publishing course: %v\n", err)
		return 0, err
	}

	// 发布章节和课时
	for _, chapter := range course.Chapters {
		chapterID, err := s.syncClient.PublishChapter(courseID, chapter)
		if err != nil {
			log.Printf("Error publishing chapter: %v\n", err)
			return 0, err
		}

		for _, lesson := range chapter.Lessons {
			_, err := s.syncClient.PublishLesson(chapterID, lesson)
			if err != nil {
				log.Printf("Error publishing lesson: %v\n", err)
				return 0, err
			}
		}
	}

	log.Printf("Course published successfully with ID: %d\n", courseID)
	return courseID, nil
}
