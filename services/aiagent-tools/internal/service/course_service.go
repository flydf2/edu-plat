package service

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"github.com/flydf2/edu-plat/services/aiagent-tools/internal/config"
	"github.com/flydf2/edu-plat/services/aiagent-tools/internal/dto"
	"github.com/flydf2/edu-plat/services/aiagent-tools/pkg/logger"
)

type CourseService struct {
	config *config.Config
}

type CourseResponse struct {
	Data     []Course `json:"data"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"pageSize"`
}

type Course struct {
	ID            int     `json:"id"`
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	Detail        string  `json:"detail"`
	CoverImage    string  `json:"cover_image"`
	Price         float64 `json:"price"`
	OriginalPrice float64 `json:"original_price"`
	CategoryID    int     `json:"category_id"`
	TeacherID     int     `json:"teacher_id"`
	Level         string  `json:"level"`
	Duration      int     `json:"duration"`
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
	DeletedAt     *string `json:"deleted_at"`
}

func NewCourseService(cfg *config.Config) *CourseService {
	return &CourseService{config: cfg}
}

func (s *CourseService) SearchCourses(params dto.CourseSearchParams) (*CourseResponse, error) {
	// 构建查询参数
	queryParams := url.Values{}
	queryParams.Add("page", strconv.Itoa(params.Page))
	queryParams.Add("pageSize", strconv.Itoa(params.PageSize))
	
	if params.CategoryID > 0 {
		queryParams.Add("category_id", strconv.Itoa(params.CategoryID))
	}
	
	if params.TeacherID > 0 {
		queryParams.Add("teacher_id", strconv.Itoa(params.TeacherID))
	}
	
	if params.Status != "" {
		queryParams.Add("status", params.Status)
	}
	
	if params.Keyword != "" {
		// 这里可能需要根据course-service的实际API设计来调整
		// 假设course-service支持keyword参数
		queryParams.Add("keyword", params.Keyword)
	}

	// 构建URL
	apiURL := s.config.Services.CourseServiceURL + "/courses?" + queryParams.Encode()

	// 发送请求
	client := &http.Client{}
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		logger.Error("Failed to create HTTP request: %v", err)
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		logger.Error("Failed to send course search request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	// 解析响应
	var courseResp CourseResponse
	if err := json.NewDecoder(resp.Body).Decode(&courseResp); err != nil {
		logger.Error("Failed to decode course response: %v", err)
		return nil, err
	}

	return &courseResp, nil
}
