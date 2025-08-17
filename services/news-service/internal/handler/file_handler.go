package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/file-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/file-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/file-service/internal/service"
	"github.com/gin-gonic/gin"
)

// FileHandler 文件处理器
type FileHandler struct {
	fileService service.FileService
}

// NewFileHandler 创建文件处理器实例
func NewFileHandler(fileService service.FileService) *FileHandler {
	return &FileHandler{
		fileService: fileService,
	}
}

// RegisterRoutes 注册文件相关路由
func (h *FileHandler) RegisterRoutes(router *gin.RouterGroup) {
	// 文件相关路由
	fileRoutes := router.Group("/files")
	{
		// 公开路由
		// 受保护路由
		fileRoutes.Use(authMiddleware())
		fileRoutes.POST("upload", h.UploadFile)
		fileRoutes.POST("", h.UploadFile)
		fileRoutes.POST("/batch", h.BatchUploadFiles)
		fileRoutes.GET("/:id", h.GetFileByID)
		fileRoutes.GET("", h.GetUserFiles)
		fileRoutes.PUT("/:id", h.UpdateFile)
		fileRoutes.DELETE("/:id", h.DeleteFile)
	}
}

// UploadFile 处理文件上传请求
func (h *FileHandler) UploadFile(c *gin.Context) {
	// 获取用户ID (从JWT令牌中)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	// 获取配置的最大文件大小
	maxFileSize, exists := c.Get("maxFileSize")
	if !exists {
		maxFileSize = int64(52428800) // 默认50MB
	}

	// 解析表单文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"文件获取失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}
	defer file.Close()

	// 检查文件大小
	if header.Size > maxFileSize.(int64) {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"文件大小超限",
			map[string]interface{}{
				"error":      "文件大小超过限制",
				"maxSize":    maxFileSize.(int64),
				"actualSize": header.Size,
			},
		))
		return
	}

	// 调用服务层上传文件
	fileModel, err := h.fileService.UploadFile(
		c.Request.Context(),
		userID.(uint),
		header.Filename,
		header.Size,
		header.Header.Get("Content-Type"),
		file,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"文件上传失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 生成可访问的文件URL
	fileURL := h.fileService.GenerateFileURL(fileModel.FilePath)

	// 创建上传响应
	uploadResponse := response.FileUploadResponse{
		ID:        fileModel.ID,
		UserID:    fileModel.UserID,
		FileName:  fileModel.FileName,
		FileURL:   fileURL,
		FileSize:  fileModel.FileSize,
		FileType:  fileModel.FileType,
		CreatedAt: fileModel.CreatedAt,
		UpdatedAt: fileModel.UpdatedAt,
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(uploadResponse))
}

// BatchUploadFiles 处理批量文件上传请求
func (h *FileHandler) BatchUploadFiles(c *gin.Context) {
	// 获取用户ID (从JWT令牌中)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	// 获取配置的最大文件大小
	maxFileSize, exists := c.Get("maxFileSize")
	if !exists {
		maxFileSize = int64(52428800) // 默认50MB
	}

	// 解析多部分表单，设置最大内存为配置的最大文件大小
	if err := c.Request.ParseMultipartForm(maxFileSize.(int64)); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"表单解析失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取所有文件
	files := c.Request.MultipartForm.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"未上传文件",
			map[string]interface{}{"error": "请至少上传一个文件"},
		))
		return
	}

	// 准备上传请求
	var uploadRequests []service.FileUploadRequest
	for _, fileHeader := range files {
		// 检查单个文件大小
		if fileHeader.Size > maxFileSize.(int64) {
			c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
				http.StatusBadRequest,
				"文件大小超限",
				map[string]interface{}{
					"error":      "文件大小超过限制",
					"fileName":   fileHeader.Filename,
					"maxSize":    maxFileSize.(int64),
					"actualSize": fileHeader.Size,
				},
			))
			return
		}

		file, err := fileHeader.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
				http.StatusBadRequest,
				"文件打开失败",
				map[string]interface{}{
					"error":    err.Error(),
					"fileName": fileHeader.Filename,
				},
			))
			return
		}
		defer file.Close()

		uploadRequests = append(uploadRequests, service.FileUploadRequest{
			FileName:    fileHeader.Filename,
			FileSize:    fileHeader.Size,
			FileType:    fileHeader.Header.Get("Content-Type"),
			FileContent: file,
		})
	}

	// 调用服务层批量上传文件
	result, err := h.fileService.BatchUploadFiles(c.Request.Context(), userID.(uint), uploadRequests)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"批量上传失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 生成包含URL的响应
	var uploadResponses []response.FileUploadResponse
	for _, file := range result {
		fileURL := h.fileService.GenerateFileURL(file.FilePath)
		uploadResponses = append(uploadResponses, response.FileUploadResponse{
			ID:        file.ID,
			UserID:    file.UserID,
			FileName:  file.FileName,
			FileURL:   fileURL,
			FileSize:  file.FileSize,
			FileType:  file.FileType,
			CreatedAt: file.CreatedAt,
			UpdatedAt: file.UpdatedAt,
		})
	}

	batchResponse := response.BatchUploadResponse{
		SuccessCount: len(uploadResponses),
		FailedCount:  0,
		Files:        uploadResponses,
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(batchResponse))
}

// GetFileByID 获取文件信息
func (h *FileHandler) GetFileByID(c *gin.Context) {
	// 获取用户ID (从JWT令牌中)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	// 获取文件ID
	fileID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的文件ID",
			map[string]interface{}{"error": "文件ID格式不正确"},
		))
		return
	}

	// 调用服务层获取文件
	file, err := h.fileService.GetFileByID(c.Request.Context(), userID.(uint), uint(fileID))
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(
			http.StatusNotFound,
			"文件不存在",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 生成可访问的文件URL
	fileURL := h.fileService.GenerateFileURL(file.FilePath)

	// 创建响应
	fileResponse := response.FileUploadResponse{
		ID:        file.ID,
		UserID:    file.UserID,
		FileName:  file.FileName,
		FileURL:   fileURL,
		FileSize:  file.FileSize,
		FileType:  file.FileType,
		CreatedAt: file.CreatedAt,
		UpdatedAt: file.UpdatedAt,
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(fileResponse))
}

// GetUserFiles 获取用户文件列表
func (h *FileHandler) GetUserFiles(c *gin.Context) {
	// 获取用户ID (从JWT令牌中)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 调用服务层获取文件列表
	files, total, err := h.fileService.GetUserFiles(c.Request.Context(), userID.(uint), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取文件列表失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 生成包含URL的响应
	var fileResponses []response.FileUploadResponse
	for _, file := range files {
		fileURL := h.fileService.GenerateFileURL(file.FilePath)
		fileResponses = append(fileResponses, response.FileUploadResponse{
			ID:        file.ID,
			UserID:    file.UserID,
			FileName:  file.FileName,
			FileURL:   fileURL,
			FileSize:  file.FileSize,
			FileType:  file.FileType,
			CreatedAt: file.CreatedAt,
			UpdatedAt: file.UpdatedAt,
		})
	}

	listResponse := response.FileListResponse{
		Files:    fileResponses,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(listResponse))
}

// UpdateFile 更新文件信息
func (h *FileHandler) UpdateFile(c *gin.Context) {
	// 获取用户ID (从JWT令牌中)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	// 获取文件ID
	fileID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的文件ID",
			map[string]interface{}{"error": "文件ID格式不正确"},
		))
		return
	}

	// 绑定请求体
	var file model.File
	if err := c.ShouldBindJSON(&file); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 设置文件ID
	file.ID = uint(fileID)

	// 调用服务层更新文件
	if err := h.fileService.UpdateFile(c.Request.Context(), userID.(uint), &file); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"文件更新失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"file": "文件更新成功",
	}))
}

// DeleteFile 删除文件
func (h *FileHandler) DeleteFile(c *gin.Context) {
	// 获取用户ID (从JWT令牌中)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	// 获取文件ID
	fileID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的文件ID",
			map[string]interface{}{"error": "文件ID格式不正确"},
		))
		return
	}

	// 调用服务层删除文件
	if err := h.fileService.DeleteFile(c.Request.Context(), userID.(uint), uint(fileID)); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"文件删除失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"file": "文件删除成功",
	}))
}

// authMiddleware 身份验证中间件
func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 实际应用中，这里应该验证JWT令牌并提取用户ID
		// 为了简化示例，这里假设用户ID已经通过其他方式设置
		// 实际实现时需要替换为真实的JWT验证逻辑

		// 模拟获取用户ID (实际应用中应从JWT令牌中提取)
		// userID := extractUserIDFromToken(c)
		// 为了演示，我们硬编码一个用户ID
		c.Set("userID", uint(1))

		c.Next()
	}
}
