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

type TaskService struct {
	config *config.Config
}

type TaskResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Tasks      []Task `json:"tasks"`
		Total      int    `json:"total"`
		Page       int    `json:"page"`
		PageSize   int    `json:"pageSize"`
		TotalPages int    `json:"totalPages"`
	} `json:"data"`
}

type Task struct {
	ID              int    `json:"id"`
	Title           string `json:"title"`
	TaskType        string `json:"task_type"`
	Subject         string `json:"subject"`
	Grade           string `json:"grade"`
	Price           float64 `json:"price"`
	PriceUnit       string `json:"price_unit"`
	Location        struct {
		Address string `json:"address"`
	} `json:"location"`
	Status          string `json:"status"`
	ViewCount       int    `json:"view_count"`
	ApplicationCount int   `json:"application_count"`
	CreatedAt       string `json:"created_at"`
}

func NewTaskService(cfg *config.Config) *TaskService {
	return &TaskService{config: cfg}
}

func (s *TaskService) SearchTasks(params dto.TaskSearchParams) (*TaskResponse, error) {
	// 构建查询参数
	queryParams := url.Values{}
	queryParams.Add("page", strconv.Itoa(params.Page))
	queryParams.Add("pageSize", strconv.Itoa(params.PageSize))
	
	if params.TaskType != "" {
		queryParams.Add("task_type", params.TaskType)
	}
	
	if params.Subject != "" {
		queryParams.Add("subject", params.Subject)
	}
	
	if params.Grade != "" {
		queryParams.Add("grade", params.Grade)
	}
	
	if params.PriceMin > 0 {
		queryParams.Add("price_min", strconv.FormatFloat(params.PriceMin, 'f', 2, 64))
	}
	
	if params.PriceMax > 0 {
		queryParams.Add("price_max", strconv.FormatFloat(params.PriceMax, 'f', 2, 64))
	}
	
	if params.Lat != 0 && params.Lng != 0 {
		queryParams.Add("lat", strconv.FormatFloat(params.Lat, 'f', 6, 64))
		queryParams.Add("lng", strconv.FormatFloat(params.Lng, 'f', 6, 64))
		if params.Radius > 0 {
			queryParams.Add("radius", strconv.Itoa(params.Radius))
		}
	}
	
	if params.Status != "" {
		queryParams.Add("status", params.Status)
	}
	
	if params.Keyword != "" {
		queryParams.Add("keyword", params.Keyword)
	}

	// 构建URL
	apiURL := s.config.Services.TaskServiceURL + "/tasks?" + queryParams.Encode()

	// 发送请求
	client := &http.Client{}
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		logger.Error("Failed to create HTTP request: %v", err)
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		logger.Error("Failed to send task search request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	// 解析响应
	var taskResp TaskResponse
	if err := json.NewDecoder(resp.Body).Decode(&taskResp); err != nil {
		logger.Error("Failed to decode task response: %v", err)
		return nil, err
	}

	return &taskResp, nil
}
