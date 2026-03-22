package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/config"
	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/generator"
	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/service"
)

// 全局服务实例
var aiService service.AIService

// 响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// 生成课程请求
type GenerateCourseRequest struct {
	Topic      string `json:"topic"`
	CategoryID int64  `json:"category_id"`
}

// 发布课程请求
type PublishCourseRequest struct {
	CourseID int64 `json:"course_id"`
}

// 生成课程响应
type GenerateCourseResponse struct {
	CourseID     int64  `json:"course_id"`
	MarkdownPath string `json:"markdown_path"`
}

// 发布课程响应
type PublishCourseResponse struct {
	PublishedID int64 `json:"published_id"`
}

// 错误响应
type ErrorResponse struct {
	Error string `json:"error"`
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

// 初始化服务
func init() {
	// 加载配置
	cfg := config.LoadConfig()

	// 初始化AI服务
	aiService = service.NewAIService(cfg)

	log.Println("AI Agent service initialized successfully")
}

// 生成课程处理函数
func generateCourseHandler(w http.ResponseWriter, r *http.Request) {
	// 检查请求方法
	if r.Method != http.MethodPost {
		sendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// 解析请求体
	var req GenerateCourseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// 验证请求参数
	if req.Topic == "" {
		sendErrorResponse(w, http.StatusBadRequest, "Topic is required")
		return
	}

	if req.CategoryID <= 0 {
		sendErrorResponse(w, http.StatusBadRequest, "Category ID must be positive")
		return
	}

	// 调用服务生成课程
	courseID, markdownPath, err := aiService.GenerateCourse(req.Topic, req.CategoryID)
	if err != nil {
		sendErrorResponse(w, http.StatusInternalServerError, "Failed to generate course: "+err.Error())
		return
	}

	// 返回成功响应
	response := GenerateCourseResponse{
		CourseID:     courseID,
		MarkdownPath: markdownPath,
	}
	sendSuccessResponse(w, response)
}

// 发布课程处理函数
func publishCourseHandler(w http.ResponseWriter, r *http.Request) {
	// 检查请求方法
	if r.Method != http.MethodPost {
		sendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// 解析请求体
	var req PublishCourseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// 验证请求参数
	if req.CourseID <= 0 {
		sendErrorResponse(w, http.StatusBadRequest, "Course ID must be positive")
		return
	}

	log.Printf("Received publish course request for course ID: %d\n", req.CourseID)

	// 从Markdown文件加载课程对象
	markdownPath := fmt.Sprintf("docs/generated/course_%d.md", req.CourseID)
	log.Printf("Loading course from markdown file: %s\n", markdownPath)

	course, err := loadCourseFromMarkdown(markdownPath)
	if err != nil {
		log.Printf("Error loading course: %v\n", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Failed to load course: "+err.Error())
		return
	}

	log.Printf("Successfully loaded course: %s (ID: %d)\n", course.Title, course.ID)

	// 调用服务发布课程
	log.Printf("Publishing course: %s (ID: %d)\n", course.Title, course.ID)
	publishedID, err := aiService.PublishCourse(course)
	if err != nil {
		log.Printf("Error publishing course: %v\n", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Failed to publish course: "+err.Error())
		return
	}

	log.Printf("Course published successfully with ID: %d\n", publishedID)

	// 返回成功响应
	response := PublishCourseResponse{
		PublishedID: publishedID,
	}
	sendSuccessResponse(w, response)
}

// 获取课程列表处理函数
func listCoursesHandler(w http.ResponseWriter, r *http.Request) {
	// 检查请求方法
	if r.Method != http.MethodGet {
		sendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// TODO: 实现获取课程列表的逻辑
	// 暂时返回空列表
	courses := []interface{}{}
	sendSuccessResponse(w, courses)
}

// 发送成功响应
func sendSuccessResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := Response{
		Code:    200,
		Message: "success",
		Data:    data,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v\n", err)
	}
}

// 发送错误响应
func sendErrorResponse(w http.ResponseWriter, statusCode int, errorMessage string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := Response{
		Code:    statusCode,
		Message: "error",
		Data: ErrorResponse{
			Error: errorMessage,
		},
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding error response: %v\n", err)
	}
}

func main() {
	// 注册路由
	http.HandleFunc("/api/v1/ai/courses/generate", generateCourseHandler)
	http.HandleFunc("/api/v1/ai/courses/publish", publishCourseHandler)
	http.HandleFunc("/api/v1/ai/courses/list", listCoursesHandler)

	// 启动服务器
	port := config.LoadConfig().ServerPort
	addr := ":" + strconv.Itoa(port)

	log.Printf("AI Agent service starting on %s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Error starting server: %v\n", err)
	}
}
