package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"aiagnt-service/internal/config"
	"aiagnt-service/internal/generator"
	"aiagnt-service/internal/service"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()

	// 初始化AI服务
	aiService := service.NewAIService(cfg)

	// 测试从Markdown文件加载课程
	markdownPath := "docs/generated/course_363244.md"
	course, err := loadCourseFromMarkdown(markdownPath)
	if err != nil {
		log.Fatalf("Error loading course: %v", err)
	}

	log.Printf("Successfully loaded course: %s (ID: %d)\n", course.Title, course.ID)

	// 测试发布课程
	publishedID, err := aiService.PublishCourse(course)
	if err != nil {
		log.Fatalf("Error publishing course: %v", err)
	}

	log.Printf("Course published successfully with ID: %d\n", publishedID)
	fmt.Printf("Published course ID: %d\n", publishedID)
}

// 从Markdown文件加载课程对象
func loadCourseFromMarkdown(filePath string) (*generator.Course, error) {
	// 读取文件内容
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	// 解析课程信息
	lines := strings.Split(string(content), "\n")
	course := &generator.Course{
		Chapters: []*generator.Chapter{},
	}

	var currentChapter *generator.Chapter
	var currentLesson *generator.Lesson

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// 解析课程基本信息
		if strings.HasPrefix(line, "- **课程ID**:") {
			idStr := strings.TrimSpace(strings.TrimPrefix(line, "- **课程ID**:"))
			id, err := strconv.ParseInt(idStr, 10, 64)
			if err == nil {
				course.ID = id
			}
		} else if strings.HasPrefix(line, "- **标题**:") {
			course.Title = strings.TrimSpace(strings.TrimPrefix(line, "- **标题**:"))
		} else if strings.HasPrefix(line, "- **描述**:") {
			course.Description = strings.TrimSpace(strings.TrimPrefix(line, "- **描述**:"))
		} else if strings.HasPrefix(line, "- **价格**:") {
			priceStr := strings.TrimSpace(strings.TrimPrefix(line, "- **价格**:"))
			priceStr = strings.ReplaceAll(priceStr, " 元", "")
			price, err := strconv.ParseFloat(priceStr, 64)
			if err == nil {
				course.Price = price
			}
		} else if strings.HasPrefix(line, "- **原价**:") {
			originalPriceStr := strings.TrimSpace(strings.TrimPrefix(line, "- **原价**:"))
			originalPriceStr = strings.ReplaceAll(originalPriceStr, " 元", "")
			originalPrice, err := strconv.ParseFloat(originalPriceStr, 64)
			if err == nil {
				course.OriginalPrice = originalPrice
			}
		} else if strings.HasPrefix(line, "- **分类ID**:") {
			categoryIDStr := strings.TrimSpace(strings.TrimPrefix(line, "- **分类ID**:"))
			categoryID, err := strconv.ParseInt(categoryIDStr, 10, 64)
			if err == nil {
				course.CategoryID = categoryID
			}
		} else if strings.HasPrefix(line, "- **教师ID**:") {
			teacherIDStr := strings.TrimSpace(strings.TrimPrefix(line, "- **教师ID**:"))
			teacherID, err := strconv.ParseInt(teacherIDStr, 10, 64)
			if err == nil {
				course.TeacherID = teacherID
			}
		} else if strings.HasPrefix(line, "- **难度**:") {
			course.Level = strings.TrimSpace(strings.TrimPrefix(line, "- **难度**:"))
		} else if strings.HasPrefix(line, "- **时长**:") {
			durationStr := strings.TrimSpace(strings.TrimPrefix(line, "- **时长**:"))
			durationStr = strings.ReplaceAll(durationStr, " 分钟", "")
			duration, err := strconv.Atoi(durationStr)
			if err == nil {
				course.Duration = duration
			}
		} else if strings.HasPrefix(line, "- **状态**:") {
			course.Status = strings.TrimSpace(strings.TrimPrefix(line, "- **状态**:"))
		} else if strings.HasPrefix(line, "- **开始日期**:") {
			course.StartDate = strings.TrimSpace(strings.TrimPrefix(line, "- **开始日期**:"))
		} else if strings.HasPrefix(line, "- **结束日期**:") {
			course.EndDate = strings.TrimSpace(strings.TrimPrefix(line, "- **结束日期**:"))
		}

		// 解析章节
		if strings.HasPrefix(line, "### ") {
			// 新章节
			chapterTitle := strings.TrimSpace(strings.TrimPrefix(line, "### "))
			currentChapter = &generator.Chapter{
				Title:     chapterTitle,
				Lessons:   []*generator.Lesson{},
				SortOrder: len(course.Chapters) + 1,
			}
			course.Chapters = append(course.Chapters, currentChapter)
			currentLesson = nil
		}

		// 解析课时
		if strings.HasPrefix(line, "- **") && strings.Contains(line, "**") {
			// 新课时
			lessonTitle := strings.TrimSpace(strings.TrimPrefix(strings.TrimSuffix(line, "**"), "- **"))
			if currentChapter != nil {
				currentLesson = &generator.Lesson{
					Title:     lessonTitle,
					SortOrder: len(currentChapter.Lessons) + 1,
				}
				currentChapter.Lessons = append(currentChapter.Lessons, currentLesson)
			}
		} else if currentLesson != nil {
			// 课时属性
			if strings.HasPrefix(line, "  类型:") {
				currentLesson.Type = strings.TrimSpace(strings.TrimPrefix(line, "  类型:"))
			} else if strings.HasPrefix(line, "  时长:") {
				durationStr := strings.TrimSpace(strings.TrimPrefix(line, "  时长:"))
				durationStr = strings.ReplaceAll(durationStr, " 秒", "")
				duration, err := strconv.Atoi(durationStr)
				if err == nil {
					currentLesson.Duration = duration
				}
			} else if strings.HasPrefix(line, "  是否免费:") {
				isFreeStr := strings.TrimSpace(strings.TrimPrefix(line, "  是否免费:"))
				isFree := isFreeStr == "true"
				currentLesson.IsFree = isFree
			}
		}
	}

	// 设置默认值
	if course.TeacherID == 0 {
		course.TeacherID = 1
	}
	if course.Status == "" {
		course.Status = "published"
	}

	return course, nil
}
