package sync

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/config"
	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/generator"
)

// SyncClient 同步客户端接口
type SyncClient interface {
	PublishCourse(course *generator.Course) (int64, error)
	PublishChapter(courseID int64, chapter *generator.Chapter) (int64, error)
	PublishLesson(chapterID int64, lesson *generator.Lesson) (int64, error)
}

// CourseSyncClient 课程同步客户端实现
type CourseSyncClient struct {
	baseURL string
	client  *http.Client
}

// NewCourseSyncClient 创建新的课程同步客户端
func NewCourseSyncClient(cfg *config.Config) *CourseSyncClient {
	return &CourseSyncClient{
		baseURL: cfg.CourseServiceURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// CourseRequest 课程创建请求结构
type CourseRequest struct {
	Title              string   `json:"title"`
	Description        string   `json:"description"`
	Detail             string   `json:"detail"`
	CoverImage         string   `json:"cover_image"`
	Price              float64  `json:"price"`
	OriginalPrice      float64  `json:"original_price"`
	CategoryID         int64    `json:"category_id"`
	Level              string   `json:"level"`
	Duration           int      `json:"duration"`
	Status             string   `json:"status"`
	StartDate          string   `json:"start_date"`
	EndDate            string   `json:"end_date"`
	TargetStudents     string   `json:"target_students"`
	Requirements       string   `json:"requirements"`
	LearningObjectives string   `json:"learning_objectives"`
	Certificate        string   `json:"certificate"`
	CourseHighlights   []string `json:"course_highlights"`
	TeachingMethods    []string `json:"teaching_methods"`
	SupportServices    []string `json:"support_services"`
	CareerProspects    []string `json:"career_prospects"`
}

// ChapterRequest 章节创建请求结构
type ChapterRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

// LessonRequest 课时创建请求结构
type LessonRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	VideoURL    string `json:"video_url"`
	Duration    int    `json:"duration"`
	SortOrder   int    `json:"sort_order"`
	IsFree      bool   `json:"is_free"`
	Type        string `json:"type"`
	DocumentURL string `json:"document_url"`
	Content     string `json:"content"`
}

// APIResponse API响应结构
type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// CourseData 课程数据结构
type CourseData struct {
	ID int64 `json:"id"`
}

// ChapterData 章节数据结构
type ChapterData struct {
	ID int64 `json:"id"`
}

// LessonData 课时数据结构
type LessonData struct {
	ID int64 `json:"id"`
}

// PublishCourse 发布课程
func (c *CourseSyncClient) PublishCourse(course *generator.Course) (int64, error) {
	log.Printf("Publishing course to external API: %s\n", course.Title)
	log.Printf("Course service URL: %s\n", c.baseURL)

	// 构建请求体
	request := CourseRequest{
		Title:              course.Title,
		Description:        course.Description,
		Detail:             course.Detail,
		CoverImage:         course.CoverImage,
		Price:              course.Price,
		OriginalPrice:      course.OriginalPrice,
		CategoryID:         course.CategoryID,
		Level:              course.Level,
		Duration:           course.Duration,
		Status:             course.Status,
		StartDate:          course.StartDate,
		EndDate:            course.EndDate,
		TargetStudents:     course.TargetStudents,
		Requirements:       course.Requirements,
		LearningObjectives: course.LearningObjectives,
		Certificate:        course.Certificate,
		CourseHighlights:   course.CourseHighlights,
		TeachingMethods:    course.TeachingMethods,
		SupportServices:    course.SupportServices,
		CareerProspects:    course.CareerProspects,
	}

	// 序列化请求体
	requestBody, err := json.Marshal(request)
	if err != nil {
		log.Printf("Error marshaling course request: %v\n", err)
		return 0, err
	}

	log.Printf("Course request body: %s\n", string(requestBody))

	// 创建HTTP请求
	req, err := http.NewRequest("POST", c.baseURL+"/api/v1/external/courses", bytes.NewBuffer(requestBody))
	if err != nil {
		log.Printf("Error creating course request: %v\n", err)
		return 0, err
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	log.Printf("Sending course request to: %s\n", c.baseURL+"/api/v1/external/courses")
	resp, err := c.client.Do(req)
	if err != nil {
		log.Printf("Error sending course request: %v\n", err)
		return 0, err
	}
	defer resp.Body.Close()

	// 读取响应体
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v\n", err)
		return 0, err
	}

	log.Printf("Course service response status: %d\n", resp.StatusCode)
	log.Printf("Course service response body: %s\n", string(respBody))

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		log.Printf("Error response from course service: status code %d, body: %s\n", resp.StatusCode, string(respBody))
		return 0, fmt.Errorf("course service returned status code %d", resp.StatusCode)
	}

	// 解析响应
	var response APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		log.Printf("Error decoding course response: %v\n", err)
		return 0, err
	}

	// 提取课程ID
	dataBytes, err := json.Marshal(response.Data)
	if err != nil {
		log.Printf("Error marshaling course data: %v\n", err)
		return 0, err
	}

	var courseData CourseData
	if err := json.Unmarshal(dataBytes, &courseData); err != nil {
		log.Printf("Error unmarshaling course data: %v\n", err)
		return 0, err
	}

	log.Printf("Course published successfully with ID: %d\n", courseData.ID)
	return courseData.ID, nil
}

// PublishChapter 发布章节
func (c *CourseSyncClient) PublishChapter(courseID int64, chapter *generator.Chapter) (int64, error) {
	// 构建请求体
	request := ChapterRequest{
		Title:       chapter.Title,
		Description: chapter.Description,
		SortOrder:   chapter.SortOrder,
	}

	// 序列化请求体
	requestBody, err := json.Marshal(request)
	if err != nil {
		log.Printf("Error marshaling chapter request: %v\n", err)
		return 0, err
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/external/courses/%d/chapters", c.baseURL, courseID), bytes.NewBuffer(requestBody))
	if err != nil {
		log.Printf("Error creating chapter request: %v\n", err)
		return 0, err
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := c.client.Do(req)
	if err != nil {
		log.Printf("Error sending chapter request: %v\n", err)
		return 0, err
	}
	defer resp.Body.Close()

	// 读取响应体
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v\n", err)
		return 0, err
	}

	log.Printf("Chapter service response status: %d\n", resp.StatusCode)
	log.Printf("Chapter service response body: %s\n", string(respBody))

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		log.Printf("Error response from course service: status code %d, body: %s\n", resp.StatusCode, string(respBody))
		return 0, fmt.Errorf("course service returned status code %d", resp.StatusCode)
	}

	// 解析响应
	var response APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		log.Printf("Error decoding chapter response: %v\n", err)
		return 0, err
	}

	// 提取章节ID
	dataBytes, err := json.Marshal(response.Data)
	if err != nil {
		log.Printf("Error marshaling chapter data: %v\n", err)
		return 0, err
	}

	var chapterData ChapterData
	if err := json.Unmarshal(dataBytes, &chapterData); err != nil {
		log.Printf("Error unmarshaling chapter data: %v\n", err)
		return 0, err
	}

	log.Printf("Chapter published successfully with ID: %d\n", chapterData.ID)
	return chapterData.ID, nil
}

// PublishLesson 发布课时
func (c *CourseSyncClient) PublishLesson(chapterID int64, lesson *generator.Lesson) (int64, error) {
	// 构建请求体
	request := LessonRequest{
		Title:       lesson.Title,
		Description: lesson.Description,
		VideoURL:    lesson.VideoURL,
		Duration:    lesson.Duration,
		SortOrder:   lesson.SortOrder,
		IsFree:      lesson.IsFree,
		Type:        lesson.Type,
		DocumentURL: lesson.DocumentURL,
		Content:     lesson.Content,
	}

	// 序列化请求体
	requestBody, err := json.Marshal(request)
	if err != nil {
		log.Printf("Error marshaling lesson request: %v\n", err)
		return 0, err
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/external/courses/chapters/%d/lessons", c.baseURL, chapterID), bytes.NewBuffer(requestBody))
	if err != nil {
		log.Printf("Error creating lesson request: %v\n", err)
		return 0, err
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := c.client.Do(req)
	if err != nil {
		log.Printf("Error sending lesson request: %v\n", err)
		return 0, err
	}
	defer resp.Body.Close()

	// 读取响应体
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v\n", err)
		return 0, err
	}

	log.Printf("Lesson service response status: %d\n", resp.StatusCode)
	log.Printf("Lesson service response body: %s\n", string(respBody))

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		log.Printf("Error response from course service: status code %d, body: %s\n", resp.StatusCode, string(respBody))
		return 0, fmt.Errorf("course service returned status code %d", resp.StatusCode)
	}

	// 解析响应
	var response APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		log.Printf("Error decoding lesson response: %v\n", err)
		return 0, err
	}

	// 提取课时ID
	dataBytes, err := json.Marshal(response.Data)
	if err != nil {
		log.Printf("Error marshaling lesson data: %v\n", err)
		return 0, err
	}

	var lessonData LessonData
	if err := json.Unmarshal(dataBytes, &lessonData); err != nil {
		log.Printf("Error unmarshaling lesson data: %v\n", err)
		return 0, err
	}

	log.Printf("Lesson published successfully with ID: %d\n", lessonData.ID)
	return lessonData.ID, nil
}
