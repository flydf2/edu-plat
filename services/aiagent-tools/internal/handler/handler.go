package handler

import (
	"encoding/json"
	"net/http"

	"github.com/flydf2/edu-plat/services/aiagent-tools/internal/config"
	"github.com/flydf2/edu-plat/services/aiagent-tools/internal/dto"
	"github.com/flydf2/edu-plat/services/aiagent-tools/internal/service"
	"github.com/flydf2/edu-plat/services/aiagent-tools/pkg/logger"
)

var (
	aiService     *service.AIService
	courseService *service.CourseService
	taskService   *service.TaskService
)

func init() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		logger.Error("Failed to load config: %v", err)
	}
	// 初始化AI服务
	aiService = service.NewAIService(cfg)
	// 初始化课程服务
	courseService = service.NewCourseService(cfg)
	// 初始化任务服务
	taskService = service.NewTaskService(cfg)
}

func RegisterRoutes(r *http.ServeMux) {
	// 健康检查
	r.HandleFunc("/health", healthHandler)

	// AI工具路由
	r.HandleFunc("/api/v1/tools/natural-language-to-json", naturalLanguageToJSONHandler)
	r.HandleFunc("/api/v1/tools/student-course-search", studentCourseSearchHandler)
	r.HandleFunc("/api/v1/tools/student-task-search", studentTaskSearchHandler)
	r.HandleFunc("/api/v1/tools/teacher-task-search", teacherTaskSearchHandler)
	r.HandleFunc("/api/v1/tools/task-to-json", taskToJSONHandler)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func naturalLanguageToJSONHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req dto.NaturalLanguageToJSONRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode request: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(dto.NaturalLanguageToJSONResponse{
			Code:    http.StatusBadRequest,
			Message: "Invalid request",
			Data:    nil,
		})
		return
	}

	result, err := aiService.NaturalLanguageToJSON(req.NaturalLanguage, req.ExpectedSchema, req.Model)
	if err != nil {
		logger.Error("Failed to convert natural language to JSON: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.NaturalLanguageToJSONResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to convert natural language to JSON",
			Data:    nil,
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto.NaturalLanguageToJSONResponse{
		Code:    http.StatusOK,
		Message: "Success",
		Data:    result,
	})
}

func studentCourseSearchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req dto.StudentCourseSearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode request: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(dto.StudentCourseSearchResponse{
			Code:    http.StatusBadRequest,
			Message: "Invalid request",
			Data:    nil,
		})
		return
	}

	// 构建AI提示词，将自然语言转换为课程搜索参数
	expectedSchema := `{
		"page": 1,
		"pageSize": 10,
		"category_id": 0,
		"teacher_id": 0,
		"status": "published",
		"keyword": ""
	}`

	prompt := "Convert the following natural language course search request to JSON format:\n\n"
	prompt += req.NaturalLanguage
	prompt += "\n\nExpected schema:\n"
	prompt += expectedSchema

	// 使用AI服务解析自然语言
	result, err := aiService.NaturalLanguageToJSON(prompt, expectedSchema, req.Model)
	if err != nil {
		logger.Error("Failed to parse natural language: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.StudentCourseSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to parse natural language",
			Data:    nil,
		})
		return
	}

	// 将AI结果转换为CourseSearchParams
	resultJSON, err := json.Marshal(result)
	if err != nil {
		logger.Error("Failed to marshal AI result: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.StudentCourseSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to process AI result",
			Data:    nil,
		})
		return
	}

	var searchParams dto.CourseSearchParams
	if err := json.Unmarshal(resultJSON, &searchParams); err != nil {
		logger.Error("Failed to unmarshal search params: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.StudentCourseSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to process search parameters",
			Data:    nil,
		})
		return
	}

	// 设置默认值
	if searchParams.Page <= 0 {
		searchParams.Page = 1
	}
	if searchParams.PageSize <= 0 {
		searchParams.PageSize = 10
	}
	if searchParams.Status == "" {
		searchParams.Status = "published"
	}

	// 调用课程服务搜索课程
	courses, err := courseService.SearchCourses(searchParams)
	if err != nil {
		logger.Error("Failed to search courses: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.StudentCourseSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to search courses",
			Data:    nil,
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto.StudentCourseSearchResponse{
		Code:    http.StatusOK,
		Message: "Success",
		Data:    courses,
	})
}

func studentTaskSearchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req dto.StudentTaskSearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode request: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(dto.StudentTaskSearchResponse{
			Code:    http.StatusBadRequest,
			Message: "Invalid request",
			Data:    nil,
		})
		return
	}

	// 构建AI提示词，将自然语言转换为任务搜索参数
	expectedSchema := `{
		"page": 1,
		"pageSize": 10,
		"task_type": "tutoring_request",
		"subject": "",
		"grade": "",
		"price_min": 0,
		"price_max": 0,
		"lat": 0,
		"lng": 0,
		"radius": 0,
		"status": "active",
		"keyword": ""
	}`

	prompt := "Convert the following natural language task search request to JSON format:\n\n"
	prompt += req.NaturalLanguage
	prompt += "\n\nExpected schema:\n"
	prompt += expectedSchema

	// 使用AI服务解析自然语言
	result, err := aiService.NaturalLanguageToJSON(prompt, expectedSchema, req.Model)
	if err != nil {
		logger.Error("Failed to parse natural language: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.StudentTaskSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to parse natural language",
			Data:    nil,
		})
		return
	}

	// 将AI结果转换为TaskSearchParams
	resultJSON, err := json.Marshal(result)
	if err != nil {
		logger.Error("Failed to marshal AI result: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.StudentTaskSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to process AI result",
			Data:    nil,
		})
		return
	}

	var searchParams dto.TaskSearchParams
	if err := json.Unmarshal(resultJSON, &searchParams); err != nil {
		logger.Error("Failed to unmarshal search params: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.StudentTaskSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to process search parameters",
			Data:    nil,
		})
		return
	}

	// 设置默认值
	if searchParams.Page <= 0 {
		searchParams.Page = 1
	}
	if searchParams.PageSize <= 0 {
		searchParams.PageSize = 10
	}
	if searchParams.TaskType == "" {
		searchParams.TaskType = "tutoring_request"
	}
	if searchParams.Status == "" {
		searchParams.Status = "active"
	}

	// 调用任务服务搜索任务
	tasks, err := taskService.SearchTasks(searchParams)
	if err != nil {
		logger.Error("Failed to search tasks: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.StudentTaskSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to search tasks",
			Data:    nil,
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto.StudentTaskSearchResponse{
		Code:    http.StatusOK,
		Message: "Success",
		Data:    tasks,
	})
}

func teacherTaskSearchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req dto.TeacherTaskSearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode request: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(dto.TeacherTaskSearchResponse{
			Code:    http.StatusBadRequest,
			Message: "Invalid request",
			Data:    nil,
		})
		return
	}

	// 构建AI提示词，将自然语言转换为任务搜索参数
	expectedSchema := `{
		"page": 1,
		"pageSize": 10,
		"task_type": "tutoring_request",
		"subject": "",
		"grade": "",
		"price_min": 0,
		"price_max": 0,
		"lat": 0,
		"lng": 0,
		"radius": 0,
		"status": "active",
		"keyword": ""
	}`

	prompt := "Convert the following natural language task search request to JSON format:\n\n"
	prompt += req.NaturalLanguage
	prompt += "\n\nExpected schema:\n"
	prompt += expectedSchema

	// 使用AI服务解析自然语言
	result, err := aiService.NaturalLanguageToJSON(prompt, expectedSchema, req.Model)
	if err != nil {
		logger.Error("Failed to parse natural language: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.TeacherTaskSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to parse natural language",
			Data:    nil,
		})
		return
	}

	// 将AI结果转换为TaskSearchParams
	resultJSON, err := json.Marshal(result)
	if err != nil {
		logger.Error("Failed to marshal AI result: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.TeacherTaskSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to process AI result",
			Data:    nil,
		})
		return
	}

	var searchParams dto.TaskSearchParams
	if err := json.Unmarshal(resultJSON, &searchParams); err != nil {
		logger.Error("Failed to unmarshal search params: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.TeacherTaskSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to process search parameters",
			Data:    nil,
		})
		return
	}

	// 设置默认值
	if searchParams.Page <= 0 {
		searchParams.Page = 1
	}
	if searchParams.PageSize <= 0 {
		searchParams.PageSize = 10
	}
	if searchParams.TaskType == "" {
		searchParams.TaskType = "tutoring_request"
	}
	if searchParams.Status == "" {
		searchParams.Status = "active"
	}

	// 调用任务服务搜索任务
	tasks, err := taskService.SearchTasks(searchParams)
	if err != nil {
		logger.Error("Failed to search tasks: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.TeacherTaskSearchResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to search tasks",
			Data:    nil,
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto.TeacherTaskSearchResponse{
		Code:    http.StatusOK,
		Message: "Success",
		Data:    tasks,
	})
}

func taskToJSONHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req dto.TaskMappingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode request: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(dto.TaskMappingResponse{
			Code:    http.StatusBadRequest,
			Message: "Invalid request",
			Data:    dto.TaskMapping{},
		})
		return
	}

	// 构建AI提示词，将自然语言转换为任务映射JSON
	expectedSchema := `{
  "taskName": "高中数学家教",
  "taskType": "家教",
  "teachingMethod": "一对一",
  "courseType": "学科辅导",
  "subject": "数学",
  "grade": "高中",
  "difficulty": "中等",
  "studentCount": 1,
  "rewardAmount": 200,
  "priceUnit": "每小时",
  "startDate": "2026-03-10",
  "endDate": "2026-06-30",
  "classDuration": 120,
  "classFrequency": "每周",
  "classTime": "周六 14:00-16:00",
  "classAddress": "北京市海淀区",
  "taskDescription": "招聘高中数学家教，辅导高三学生高考复习",
  "taskRequirements": "有3年以上教学经验，熟悉高考数学考点",
  "paymentMethod": "微信支付,支付宝",
  "teachingGoal": "提高学生数学成绩，帮助学生在高考中取得好成绩",
  "teachingApproach": "针对性辅导，重点难点讲解，模拟试题练习",
  "teachingPromise": "保证教学质量，定期反馈学习情况"
}`

	prompt := "Convert the following natural language task description to JSON format with the specified fields:\n\n"
	prompt += req.NaturalLanguage
	prompt += "\n\nExpected schema:\n"
	prompt += expectedSchema
	prompt += "\n\nImportant: Please return only the JSON data without any additional text or explanations. The response must be valid JSON that matches the specified schema."

	// 使用AI服务解析自然语言
	result, err := aiService.NaturalLanguageToJSON(prompt, expectedSchema, req.Model)
	if err != nil {
		logger.Error("Failed to parse natural language: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.TaskMappingResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to parse natural language",
			Data:    dto.TaskMapping{},
		})
		return
	}

	// 将AI结果转换为TaskMapping
	resultJSON, err := json.Marshal(result)
	if err != nil {
		logger.Error("Failed to marshal AI result: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.TaskMappingResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to process AI result",
			Data:    dto.TaskMapping{},
		})
		return
	}

	var taskMapping dto.TaskMapping
	if err := json.Unmarshal(resultJSON, &taskMapping); err != nil {
		logger.Error("Failed to unmarshal task mapping: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.TaskMappingResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to process task mapping",
			Data:    dto.TaskMapping{},
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto.TaskMappingResponse{
		Code:    http.StatusOK,
		Message: "Success",
		Data:    taskMapping,
	})
}
