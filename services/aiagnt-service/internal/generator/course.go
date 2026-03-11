package generator

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

// CourseGenerator 课程生成器接口
type CourseGenerator interface {
	GenerateCourse(aiResponse string) (*Course, error)
}

// SimpleCourseGenerator 简单课程生成器实现
type SimpleCourseGenerator struct {
	categoryID int64
}

// NewSimpleCourseGenerator 创建新的课程生成器
func NewSimpleCourseGenerator(categoryID int64) *SimpleCourseGenerator {
	return &SimpleCourseGenerator{
		categoryID: categoryID,
	}
}

// GenerateCourse 生成课程对象
func (g *SimpleCourseGenerator) GenerateCourse(aiResponse string) (*Course, error) {
	// 初始化随机数生成器
	rand.Seed(time.Now().UnixNano())

	// 解析AI响应，提取课程信息
	// 这里使用简单的解析逻辑，实际应用中可能需要更复杂的NLP处理
	lines := strings.Split(aiResponse, "\n")

	// 初始化课程对象
	course := &Course{
		ID:                 int64(rand.Intn(1000000)),
		Title:              extractValue(lines, "标题:"),
		Description:        extractValue(lines, "描述:"),
		Detail:             extractValue(lines, "详情:"),
		CoverImage:         "", // 默认为空
		Price:              extractPrice(lines),
		OriginalPrice:      extractPrice(lines) * 1.2, // 原价为现价的1.2倍
		CategoryID:         g.categoryID,
		TeacherID:          1, // 默认教师ID为1
		Level:              extractValue(lines, "难度:"),
		Duration:           extractDuration(lines),
		Status:             "published", // 默认状态为已发布
		StartDate:          time.Now().Format("2006-01-02T15:04:05Z"),
		EndDate:            time.Now().AddDate(1, 0, 0).Format("2006-01-02T15:04:05Z"),
		TargetStudents:     extractValue(lines, "目标学员:"),
		Requirements:       extractValue(lines, "课程要求:"),
		LearningObjectives: extractValue(lines, "学习目标:"),
		Certificate:        extractValue(lines, "证书:"),
		CourseHighlights:   extractArray(lines, "课程亮点:"),
		TeachingMethods:    extractArray(lines, "教学方法:"),
		SupportServices:    extractArray(lines, "支持服务:"),
		CareerProspects:    extractArray(lines, "职业前景:"),
		Chapters:           extractChapters(lines),
	}

	// 设置默认标题
	if course.Title == "" {
		course.Title = "未命名课程"
	}

	// 为章节设置课程ID
	for _, chapter := range course.Chapters {
		chapter.CourseID = course.ID
		// 为课时设置章节ID、类型和内容
		for i, lesson := range chapter.Lessons {
			lesson.ChapterID = chapter.ID
			// 支持多种课程类型
			lessonTypes := []string{"video", "document", "quiz"}
			lesson.Type = lessonTypes[rand.Intn(len(lessonTypes))]
			// 添加默认的markdown格式内容
			if lesson.Content == "" {
				switch i {
				case 0:
					lesson.Content = fmt.Sprintf("# %s\n\n本课时介绍了%s的基本概念和重要性。\n\n## 学习目标\n- 了解%s的基本概念\n- 掌握%s的核心原理\n- 理解%s的应用场景", lesson.Title, lesson.Title, lesson.Title, lesson.Title, lesson.Title)
				case 1:
					lesson.Content = fmt.Sprintf("# %s\n\n本课时详细讲解了%s的实现方法和技巧。\n\n## 核心内容\n- %s的实现原理\n- %s的最佳实践\n- %s的常见问题及解决方案", lesson.Title, lesson.Title, lesson.Title, lesson.Title, lesson.Title)
				default:
					lesson.Content = fmt.Sprintf("# %s\n\n本课时深入探讨了%s的高级应用。\n\n## 学习内容\n- %s的高级特性\n- %s的实际案例分析\n- %s的未来发展趋势", lesson.Title, lesson.Title, lesson.Title, lesson.Title, lesson.Title)
				}
			}
		}
	}

	return course, nil
}

// extractValue 从文本中提取指定字段的值
func extractValue(lines []string, prefix string) string {
	for _, line := range lines {
		// 处理带有**标记的字段名，例如 "**1. 课程标题:**"
		if strings.Contains(line, prefix) {
			// 提取冒号后面的内容
			parts := strings.Split(line, ":")
			if len(parts) > 1 {
				value := strings.TrimSpace(parts[1])
				// 移除可能的**标记
				value = strings.Trim(value, "* ")
				return value
			}
		}
		// 处理带有数字标记的字段名，例如 "**1. 课程标题:**"
		if strings.Contains(line, "课程"+prefix) {
			// 提取冒号后面的内容
			parts := strings.Split(line, ":")
			if len(parts) > 1 {
				value := strings.TrimSpace(parts[1])
				// 移除可能的**标记
				value = strings.Trim(value, "* ")
				return value
			}
		}
	}
	return "" // 如果没有找到，返回空字符串
}

// extractPrice 从文本中提取价格
func extractPrice(lines []string) float64 {
	for _, line := range lines {
		if strings.Contains(line, "价格:") {
			// 提取数字部分
			parts := strings.Fields(line)
			for _, part := range parts {
				if price, err := strconv.ParseFloat(part, 64); err == nil {
					return price
				}
			}
		}
	}
	return float64(rand.Intn(500) + 100) // 默认价格
}

// extractDuration 从文本中提取课程时长（分钟）
func extractDuration(lines []string) int {
	for _, line := range lines {
		if strings.Contains(line, "时长:") {
			// 提取数字部分
			parts := strings.Fields(line)
			for _, part := range parts {
				if duration, err := strconv.Atoi(part); err == nil {
					return duration
				}
			}
		}
	}
	return rand.Intn(1000) + 300 // 默认时长（分钟）
}

// extractArray 从文本中提取数组
func extractArray(lines []string, prefix string) []string {
	var result []string
	inArray := false

	for _, line := range lines {
		if strings.HasPrefix(line, prefix) {
			inArray = true
			continue
		}

		if inArray {
			if strings.TrimSpace(line) == "" {
				break
			}
			// 移除列表标记（如"- "、"* "等）
			line = strings.TrimSpace(line)
			line = strings.TrimPrefix(line, "- ")
			line = strings.TrimPrefix(line, "* ")
			line = strings.TrimPrefix(line, "1. ")
			line = strings.TrimPrefix(line, "2. ")
			line = strings.TrimPrefix(line, "3. ")
			line = strings.TrimPrefix(line, "4. ")
			line = strings.TrimPrefix(line, "5. ")
			if line != "" {
				result = append(result, line)
			}
		}
	}

	// 如果没有提取到内容，返回默认值
	if len(result) == 0 {
		result = []string{}
	}

	return result
}

// isLessonTitle 检查是否是课时标题格式（如"1.1 课程概述"）
func isLessonTitle(line string) bool {
	// 检查是否符合"数字.数字 标题"的格式
	for i := 0; i < len(line); i++ {
		if line[i] == '.' {
			// 检查前面是否是数字
			for j := 0; j < i; j++ {
				if line[j] < '0' || line[j] > '9' {
					return false
				}
			}
			// 检查后面是否有数字和空格
			if i+1 < len(line) && line[i+1] >= '0' && line[i+1] <= '9' {
				if i+2 < len(line) && line[i+2] == ' ' {
					return true
				}
			}
			break
		}
	}
	return false
}

// extractChapters 从文本中提取章节和课时
func extractChapters(lines []string) []*Chapter {
	var chapters []*Chapter
	var currentChapter *Chapter
	var currentLesson *Lesson
	var lessonContent string

	inChapters := false
	inLessons := false
	inLessonContent := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.Contains(line, "课程章节结构:") {
			inChapters = true
			continue
		}

		if inChapters {
			// 处理章节（格式：**第一章：数据可视化的基础** (约 4 小时)）
			if strings.HasPrefix(line, "*   **第") && strings.Contains(line, "章") {
				// 新章节
				if currentChapter != nil {
					// 添加最后一个课时（如果有）
					if currentLesson != nil {
						currentLesson.Content = lessonContent
						currentChapter.Lessons = append(currentChapter.Lessons, currentLesson)
					}
					chapters = append(chapters, currentChapter)
				}
				// 提取章节标题（移除**标记和时间信息）
				title := line
				title = strings.TrimPrefix(title, "*   **")
				title = strings.TrimSuffix(title, "**")
				// 移除时间信息
				if idx := strings.Index(title, " ("); idx != -1 {
					title = title[:idx]
				}
				currentChapter = &Chapter{
					ID:        int64(len(chapters) + 1),
					Title:     title,
					SortOrder: len(chapters) + 1,
					Lessons:   []*Lesson{},
				}
				inLessons = true
				inLessonContent = false
				lessonContent = ""
			} else if inLessons && strings.HasPrefix(line, "    *   第") && strings.Contains(line, "课时") {
				// 新课时（格式：    *   第 1 课时：数据可视化的概念、重要性及应用场景 (20 分钟)
				if currentLesson != nil && currentChapter != nil {
					currentLesson.Content = lessonContent
					currentChapter.Lessons = append(currentChapter.Lessons, currentLesson)
					lessonContent = ""
				}
				// 提取课时标题（移除标记和时间信息）
				title := line
				title = strings.TrimPrefix(title, "    *   ")
				// 移除时间信息
				if idx := strings.Index(title, " ("); idx != -1 {
					title = title[:idx]
				}
				// 支持多种课程类型
				lessonTypes := []string{"video", "document", "quiz"}
				currentLesson = &Lesson{
					ID:        int64(len(currentChapter.Lessons) + 1),
					Title:     title,
					SortOrder: len(currentChapter.Lessons) + 1,
					Type:      lessonTypes[rand.Intn(len(lessonTypes))], // 随机选择课程类型
					IsFree:    len(currentChapter.Lessons) == 0,         // 第一章第一课时免费
				}
				inLessonContent = true
			} else if inLessonContent && line != "" {
				// 课时内容
				lessonContent += line + "\n"
			} else if line == "" {
				// 空行，可能是课时内容结束
				if inLessonContent {
					inLessonContent = false
				}
			} else if !strings.HasPrefix(line, "*   **第") && !strings.HasPrefix(line, "    *   第") {
				// 非章节和课时行，可能是章节结束
				if currentChapter != nil {
					if currentLesson != nil {
						currentLesson.Content = lessonContent
						currentChapter.Lessons = append(currentChapter.Lessons, currentLesson)
					}
					chapters = append(chapters, currentChapter)
					currentChapter = nil
					currentLesson = nil
					inLessons = false
					inLessonContent = false
					lessonContent = ""
					inChapters = false
				}
			}
		}
	}

	// 添加最后一个章节
	if currentChapter != nil {
		if currentLesson != nil {
			currentLesson.Content = lessonContent
			currentChapter.Lessons = append(currentChapter.Lessons, currentLesson)
		}
		chapters = append(chapters, currentChapter)
	}

	// 如果没有提取到章节，生成默认章节
	if len(chapters) == 0 {
		// 支持多种课程类型
		lessonTypes := []string{"video", "document", "quiz"}
		chapters = []*Chapter{
			{
				ID:        1,
				Title:     "第一章 课程介绍",
				SortOrder: 1,
				Lessons: []*Lesson{
					{
						ID:        1,
						Title:     "1.1 课程概述",
						SortOrder: 1,
						Type:      lessonTypes[rand.Intn(len(lessonTypes))],
						IsFree:    true,
						Content:   "# 课程概述\n\n本课程旨在介绍课程的基本概念和学习目标，帮助学员快速了解课程内容和价值。\n\n## 课程目标\n- 了解课程的整体结构\n- 掌握学习方法和技巧\n- 明确课程的学习目标和预期成果",
					},
					{
						ID:        2,
						Title:     "1.2 学习目标",
						SortOrder: 2,
						Type:      lessonTypes[rand.Intn(len(lessonTypes))],
						Content:   "# 学习目标\n\n通过本课程的学习，学员将能够：\n\n1. 掌握课程的核心概念和理论基础\n2. 具备实际应用的能力\n3. 理解相关技术的发展趋势\n4. 能够独立解决相关问题",
					},
				},
			},
			{
				ID:        2,
				Title:     "第二章 核心内容",
				SortOrder: 2,
				Lessons: []*Lesson{
					{
						ID:        3,
						Title:     "2.1 基础知识",
						SortOrder: 1,
						Type:      lessonTypes[rand.Intn(len(lessonTypes))],
						Content:   "# 基础知识\n\n## 基本概念\n\n### 概念一\n这是概念一的详细解释，包括相关理论和应用场景。\n\n### 概念二\n这是概念二的详细解释，包括相关理论和应用场景。\n\n## 基础原理\n- 原理一：详细说明\n- 原理二：详细说明\n- 原理三：详细说明",
					},
					{
						ID:        4,
						Title:     "2.2 实践应用",
						SortOrder: 2,
						Type:      lessonTypes[rand.Intn(len(lessonTypes))],
						Content:   "# 实践应用\n\n## 应用场景\n\n### 场景一\n详细说明场景一的应用方法和技巧。\n\n### 场景二\n详细说明场景二的应用方法和技巧。\n\n## 案例分析\n- 案例一：详细分析\n- 案例二：详细分析\n- 案例三：详细分析",
					},
				},
			},
			{
				ID:        3,
				Title:     "第三章 总结与展望",
				SortOrder: 3,
				Lessons: []*Lesson{
					{
						ID:        5,
						Title:     "3.1 课程总结",
						SortOrder: 1,
						Type:      lessonTypes[rand.Intn(len(lessonTypes))],
						Content:   "# 课程总结\n\n## 主要内容回顾\n\n1. **基础知识**：介绍了课程的基本概念和理论基础\n2. **核心技术**：详细讲解了核心技术和应用方法\n3. **实践应用**：通过案例分析展示了实际应用场景\n4. **最佳实践**：分享了相关的最佳实践和技巧\n\n## 学习成果\n- 掌握了课程的核心概念和技术\n- 具备了实际应用的能力\n- 了解了相关领域的发展趋势",
					},
					{
						ID:        6,
						Title:     "3.2 未来展望",
						SortOrder: 2,
						Type:      lessonTypes[rand.Intn(len(lessonTypes))],
						Content:   "# 未来展望\n\n## 技术发展趋势\n\n1. **趋势一**：详细说明技术发展趋势一\n2. **趋势二**：详细说明技术发展趋势二\n3. **趋势三**：详细说明技术发展趋势三\n\n## 学习建议\n- 持续关注相关技术的发展\n- 参与实践项目，积累经验\n- 加入相关社区，与同行交流\n- 定期复习和巩固所学知识",
					},
				},
			},
		}
	}

	return chapters
}
