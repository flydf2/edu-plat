package converter

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/generator"
)

// MarkdownConverter Markdown转换接口
type MarkdownConverter interface {
	ConvertToMarkdown(course *generator.Course) (string, error)
	SaveMarkdown(content string, courseID int64) (string, error)
}

// SimpleMarkdownConverter 简单Markdown转换实现
type SimpleMarkdownConverter struct {
	outputDir string
}

// NewSimpleMarkdownConverter 创建新的Markdown转换器
func NewSimpleMarkdownConverter(outputDir string) *SimpleMarkdownConverter {
	// 确保输出目录存在
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Printf("Error creating output directory: %v\n", err)
	}

	return &SimpleMarkdownConverter{
		outputDir: outputDir,
	}
}

// ConvertToMarkdown 将课程信息转换为Markdown格式
func (c *SimpleMarkdownConverter) ConvertToMarkdown(course *generator.Course) (string, error) {
	var builder strings.Builder

	// 课程标题
	builder.WriteString(fmt.Sprintf("# %s\n\n", course.Title))

	// 课程基本信息
	builder.WriteString("## 课程基本信息\n\n")
	builder.WriteString(fmt.Sprintf("- **课程ID**: %d\n", course.ID))
	builder.WriteString(fmt.Sprintf("- **标题**: %s\n", course.Title))
	builder.WriteString(fmt.Sprintf("- **描述**: %s\n", course.Description))
	builder.WriteString(fmt.Sprintf("- **价格**: %.2f 元\n", course.Price))
	builder.WriteString(fmt.Sprintf("- **原价**: %.2f 元\n", course.OriginalPrice))
	builder.WriteString(fmt.Sprintf("- **分类ID**: %d\n", course.CategoryID))
	builder.WriteString(fmt.Sprintf("- **教师ID**: %d\n", course.TeacherID))
	builder.WriteString(fmt.Sprintf("- **难度**: %s\n", course.Level))
	builder.WriteString(fmt.Sprintf("- **时长**: %d 分钟\n", course.Duration))
	builder.WriteString(fmt.Sprintf("- **状态**: %s\n", course.Status))
	builder.WriteString(fmt.Sprintf("- **开始日期**: %s\n", course.StartDate))
	builder.WriteString(fmt.Sprintf("- **结束日期**: %s\n", course.EndDate))
	builder.WriteString("\n")

	// 课程详情
	if course.Detail != "" {
		builder.WriteString("## 课程详情\n\n")
		builder.WriteString(course.Detail)
		builder.WriteString("\n\n")
	}

	// 目标学员
	if course.TargetStudents != "" {
		builder.WriteString("## 目标学员\n\n")
		builder.WriteString(course.TargetStudents)
		builder.WriteString("\n\n")
	}

	// 课程要求
	if course.Requirements != "" {
		builder.WriteString("## 课程要求\n\n")
		builder.WriteString(course.Requirements)
		builder.WriteString("\n\n")
	}

	// 学习目标
	if course.LearningObjectives != "" {
		builder.WriteString("## 学习目标\n\n")
		builder.WriteString(course.LearningObjectives)
		builder.WriteString("\n\n")
	}

	// 证书信息
	if course.Certificate != "" {
		builder.WriteString("## 证书信息\n\n")
		builder.WriteString(course.Certificate)
		builder.WriteString("\n\n")
	}

	// 课程亮点
	if len(course.CourseHighlights) > 0 {
		builder.WriteString("## 课程亮点\n\n")
		for _, highlight := range course.CourseHighlights {
			builder.WriteString(fmt.Sprintf("- %s\n", highlight))
		}
		builder.WriteString("\n")
	}

	// 教学方法
	if len(course.TeachingMethods) > 0 {
		builder.WriteString("## 教学方法\n\n")
		for _, method := range course.TeachingMethods {
			builder.WriteString(fmt.Sprintf("- %s\n", method))
		}
		builder.WriteString("\n")
	}

	// 支持服务
	if len(course.SupportServices) > 0 {
		builder.WriteString("## 支持服务\n\n")
		for _, service := range course.SupportServices {
			builder.WriteString(fmt.Sprintf("- %s\n", service))
		}
		builder.WriteString("\n")
	}

	// 职业前景
	if len(course.CareerProspects) > 0 {
		builder.WriteString("## 职业前景\n\n")
		for _, prospect := range course.CareerProspects {
			builder.WriteString(fmt.Sprintf("- %s\n", prospect))
		}
		builder.WriteString("\n")
	}

	// 课程章节
	builder.WriteString("## 课程章节\n\n")
	for _, chapter := range course.Chapters {
		builder.WriteString(fmt.Sprintf("### %s\n\n", chapter.Title))
		if chapter.Description != "" {
			builder.WriteString(fmt.Sprintf("**描述**: %s\n\n", chapter.Description))
		}

		// 课时列表
		builder.WriteString("#### 课时列表\n\n")
		if len(chapter.Lessons) == 0 {
			// 生成默认课时
			defaultLessons := []struct {
				title   string
				isFree  bool
				content string
			}{
				{"1.1 课程概述", true, "# 课程概述\n\n本课时介绍了本章节的基本概念和重要性。\n\n## 学习目标\n- 了解本章节的基本概念\n- 掌握本章节的核心原理\n- 理解本章节的应用场景"},
				{"1.2 学习目标", false, "# 学习目标\n\n本课时详细讲解了本章节的学习目标和要求。\n\n## 核心内容\n- 本章节的学习目标\n- 本章节的学习要求\n- 本章节的考核方式"},
			}
			for _, lesson := range defaultLessons {
				builder.WriteString(fmt.Sprintf("- **%s**\n", lesson.title))
				builder.WriteString("  类型: video\n")
				builder.WriteString("  时长: 0 秒\n")
				builder.WriteString(fmt.Sprintf("  是否免费: %v\n", lesson.isFree))
				builder.WriteString("  内容:\n")
				// 缩进内容，保持markdown格式
				contentLines := strings.Split(lesson.content, "\n")
				for _, line := range contentLines {
					if line != "" {
						builder.WriteString(fmt.Sprintf("    %s\n", line))
					} else {
						builder.WriteString("    \n")
					}
				}
				builder.WriteString("\n")
			}
		} else {
			for _, lesson := range chapter.Lessons {
				builder.WriteString(fmt.Sprintf("- **%s**\n", lesson.Title))
				if lesson.Description != "" {
					builder.WriteString(fmt.Sprintf("  描述: %s\n", lesson.Description))
				}
				builder.WriteString(fmt.Sprintf("  类型: %s\n", lesson.Type))
				builder.WriteString(fmt.Sprintf("  时长: %d 秒\n", lesson.Duration))
				builder.WriteString(fmt.Sprintf("  是否免费: %v\n", lesson.IsFree))
				if lesson.VideoURL != "" {
					builder.WriteString(fmt.Sprintf("  视频URL: %s\n", lesson.VideoURL))
				}
				if lesson.DocumentURL != "" {
					builder.WriteString(fmt.Sprintf("  文档URL: %s\n", lesson.DocumentURL))
				}
				if lesson.Content != "" {
					builder.WriteString("  内容:\n")
					// 缩进内容，保持markdown格式
					contentLines := strings.Split(lesson.Content, "\n")
					for _, line := range contentLines {
						if line != "" {
							builder.WriteString(fmt.Sprintf("    %s\n", line))
						} else {
							builder.WriteString("    \n")
						}
					}
				}
				builder.WriteString("\n")
			}
		}
		builder.WriteString("\n")
	}

	// 生成时间
	builder.WriteString("## 生成信息\n\n")
	builder.WriteString("本课程信息由AI生成，仅供参考。\n")

	return builder.String(), nil
}

// SaveMarkdown 保存Markdown文件
func (c *SimpleMarkdownConverter) SaveMarkdown(content string, courseID int64) (string, error) {
	// 生成文件名
	fileName := fmt.Sprintf("course_%d.md", courseID)
	filePath := filepath.Join(c.outputDir, fileName)

	// 写入文件
	err := os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		log.Printf("Error saving markdown file: %v\n", err)
		return "", err
	}

	log.Printf("Markdown file saved to: %s\n", filePath)
	return filePath, nil
}
