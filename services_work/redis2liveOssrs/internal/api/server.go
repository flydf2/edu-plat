package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"redis2liveOssrs/internal/config"
	"redis2liveOssrs/internal/service"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

// Server HTTP API服务器
type Server struct {
	config        *config.Config
	logger        *zap.Logger
	streamService *service.StreamService
	router        *mux.Router
	server        *http.Server
}

// NewServer 创建新的API服务器
func NewServer(cfg *config.Config, logger *zap.Logger, streamService *service.StreamService) *Server {
	router := mux.NewRouter()

	server := &Server{
		config:        cfg,
		logger:        logger,
		streamService: streamService,
		router:        router,
	}

	// 设置路由
	server.setupRoutes()

	// 创建HTTP服务器
	server.server = &http.Server{
		Addr:         ":" + strconv.Itoa(cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return server
}

// setupRoutes 设置路由
func (s *Server) setupRoutes() {
	// 健康检查
	s.router.HandleFunc("/health", s.healthCheck).Methods("GET")

	// 服务管理
	s.router.HandleFunc("/api/v1/service/status", s.getServiceStatus).Methods("GET")
	s.router.HandleFunc("/api/v1/service/start", s.startService).Methods("POST")
	s.router.HandleFunc("/api/v1/service/stop", s.stopService).Methods("POST")
	s.router.HandleFunc("/api/v1/service/stats", s.getServiceStats).Methods("GET")

	// 房间管理
	s.router.HandleFunc("/api/v1/rooms", s.getAllRooms).Methods("GET")
	s.router.HandleFunc("/api/v1/rooms/{room_id}", s.getRoomStatus).Methods("GET")
	s.router.HandleFunc("/api/v1/rooms/{room_id}/start", s.startRoom).Methods("POST")
	s.router.HandleFunc("/api/v1/rooms/{room_id}/stop", s.stopRoom).Methods("POST")

	// 添加CORS中间件
	s.router.Use(s.corsMiddleware)
	s.router.Use(s.loggingMiddleware)
}

// Start 启动服务器
func (s *Server) Start() error {
	s.logger.Info("Starting HTTP API server",
		zap.String("addr", s.server.Addr),
	)

	return s.server.ListenAndServe()
}

// Stop 停止服务器
func (s *Server) Stop() error {
	s.logger.Info("Stopping HTTP API server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.server.Shutdown(ctx)
}

// corsMiddleware CORS中间件
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware 日志中间件
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 包装ResponseWriter以捕获状态码
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		s.logger.Info("HTTP request",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.String("remote_addr", r.RemoteAddr),
			zap.Int("status_code", wrapped.statusCode),
			zap.Duration("duration", time.Since(start)),
		)
	})
}

// responseWriter 包装ResponseWriter以捕获状态码
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// healthCheck 健康检查
func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
		"service":   s.config.Server.Name,
	}

	s.writeJSONResponse(w, http.StatusOK, response)
}

// getServiceStatus 获取服务状态
func (s *Server) getServiceStatus(w http.ResponseWriter, r *http.Request) {
	status := s.streamService.GetStatus()

	response := map[string]interface{}{
		"status":    status,
		"timestamp": time.Now().Unix(),
		"running":   s.streamService.IsRunning(),
	}

	s.writeJSONResponse(w, http.StatusOK, response)
}

// startService 启动服务
func (s *Server) startService(w http.ResponseWriter, r *http.Request) {
	if err := s.streamService.Start(); err != nil {
		s.writeErrorResponse(w, http.StatusInternalServerError, "Failed to start service", err)
		return
	}

	response := map[string]interface{}{
		"message":   "Service started successfully",
		"status":    s.streamService.GetStatus(),
		"timestamp": time.Now().Unix(),
	}

	s.writeJSONResponse(w, http.StatusOK, response)
}

// stopService 停止服务
func (s *Server) stopService(w http.ResponseWriter, r *http.Request) {
	if err := s.streamService.Stop(); err != nil {
		s.writeErrorResponse(w, http.StatusInternalServerError, "Failed to stop service", err)
		return
	}

	response := map[string]interface{}{
		"message":   "Service stopped successfully",
		"status":    s.streamService.GetStatus(),
		"timestamp": time.Now().Unix(),
	}

	s.writeJSONResponse(w, http.StatusOK, response)
}

// getServiceStats 获取服务统计信息
func (s *Server) getServiceStats(w http.ResponseWriter, r *http.Request) {
	stats := s.streamService.GetServiceStats()
	s.writeJSONResponse(w, http.StatusOK, stats)
}

// getAllRooms 获取所有房间
func (s *Server) getAllRooms(w http.ResponseWriter, r *http.Request) {
	rooms := s.streamService.GetAllRooms()
	s.writeJSONResponse(w, http.StatusOK, rooms)
}

// getRoomStatus 获取房间状态
func (s *Server) getRoomStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomID := vars["room_id"]

	roomInfo, err := s.streamService.GetRoomStatus(roomID)
	if err != nil {
		s.writeErrorResponse(w, http.StatusNotFound, "Room not found", err)
		return
	}

	s.writeJSONResponse(w, http.StatusOK, roomInfo)
}

// startRoom 启动房间推流
func (s *Server) startRoom(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomID := vars["room_id"]

	if err := s.streamService.StartRoom(roomID); err != nil {
		s.writeErrorResponse(w, http.StatusInternalServerError, "Failed to start room", err)
		return
	}

	response := map[string]interface{}{
		"message":   "Room started successfully",
		"room_id":   roomID,
		"timestamp": time.Now().Unix(),
	}

	s.writeJSONResponse(w, http.StatusOK, response)
}

// stopRoom 停止房间推流
func (s *Server) stopRoom(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomID := vars["room_id"]

	if err := s.streamService.StopRoom(roomID); err != nil {
		s.writeErrorResponse(w, http.StatusInternalServerError, "Failed to stop room", err)
		return
	}

	response := map[string]interface{}{
		"message":   "Room stopped successfully",
		"room_id":   roomID,
		"timestamp": time.Now().Unix(),
	}

	s.writeJSONResponse(w, http.StatusOK, response)
}

// writeJSONResponse 写入JSON响应
func (s *Server) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		s.logger.Error("Failed to encode JSON response", zap.Error(err))
	}
}

// writeErrorResponse 写入错误响应
func (s *Server) writeErrorResponse(w http.ResponseWriter, statusCode int, message string, err error) {
	response := map[string]interface{}{
		"error":     message,
		"details":   err.Error(),
		"timestamp": time.Now().Unix(),
	}

	s.logger.Error("API error",
		zap.Int("status_code", statusCode),
		zap.String("message", message),
		zap.Error(err),
	)

	s.writeJSONResponse(w, statusCode, response)
}
