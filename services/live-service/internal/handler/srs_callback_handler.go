package handler

import (
	"context"
	"net/http"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// SRSCallbackHandler SRS推流回调处理器
type SRSCallbackHandler struct {
	liveRoomService service.LiveRoomService
	streamService   service.StreamService
	streamRepo      *repository.LiveRoomStreamRepository
	logger          *zap.Logger
}

// NewSRSCallbackHandler 创建SRS回调处理器
func NewSRSCallbackHandler(
	liveRoomService service.LiveRoomService,
	streamService service.StreamService,
	streamRepo *repository.LiveRoomStreamRepository,
	logger *zap.Logger,
) *SRSCallbackHandler {
	return &SRSCallbackHandler{
		liveRoomService: liveRoomService,
		streamService:   streamService,
		streamRepo:      streamRepo,
		logger:          logger,
	}
}

// SRSCallbackRequest SRS回调请求结构
type SRSCallbackRequest struct {
	Action   string `json:"action" form:"action"`       // 回调动作
	ClientID string `json:"client_id" form:"client_id"` // 客户端ID
	IP       string `json:"ip" form:"ip"`               // 客户端IP
	VHost    string `json:"vhost" form:"vhost"`         // 虚拟主机
	App      string `json:"app" form:"app"`             // 应用名称
	Stream   string `json:"stream" form:"stream"`       // 流名称
	Param    string `json:"param" form:"param"`         // 参数
	Duration int64  `json:"duration" form:"duration"`   // 持续时间
	Size     int64  `json:"size" form:"size"`           // 文件大小
	URL      string `json:"url" form:"url"`             // 文件URL
	File     string `json:"file" form:"file"`           // 文件路径
}

// SRSCallbackResponse SRS回调响应结构
type SRSCallbackResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// OnPublish 推流开始回调
func (h *SRSCallbackHandler) OnPublish(c *gin.Context) {
	var req SRSCallbackRequest
	if err := c.ShouldBind(&req); err != nil {
		h.logger.Error("Failed to bind on_publish request", zap.Error(err))
		c.JSON(http.StatusBadRequest, SRSCallbackResponse{
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	h.logger.Info("SRS on_publish callback",
		zap.String("action", req.Action),
		zap.String("client_id", req.ClientID),
		zap.String("ip", req.IP),
		zap.String("vhost", req.VHost),
		zap.String("app", req.App),
		zap.String("stream", req.Stream),
		zap.String("param", req.Param),
	)

	// 更新房间状态为直播中
	roomID := req.Stream // 假设stream就是roomID
	err := h.updateRoomStatus(roomID, "live")
	if err != nil {
		h.logger.Error("Failed to update room status on publish",
			zap.String("roomID", roomID),
			zap.Error(err))
	}

	// 更新推流状态
	err = h.updateStreamStatus(roomID, req.Stream, "active")
	if err != nil {
		h.logger.Error("Failed to update stream status on publish",
			zap.String("roomID", roomID),
			zap.String("stream", req.Stream),
			zap.Error(err))
	}

	// 返回成功响应
	c.JSON(http.StatusOK, SRSCallbackResponse{
		Code:    0,
		Message: "OK",
	})
}

// OnUnpublish 推流结束回调
func (h *SRSCallbackHandler) OnUnpublish(c *gin.Context) {
	var req SRSCallbackRequest
	if err := c.ShouldBind(&req); err != nil {
		h.logger.Error("Failed to bind on_unpublish request", zap.Error(err))
		c.JSON(http.StatusBadRequest, SRSCallbackResponse{
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	h.logger.Info("SRS on_unpublish callback",
		zap.String("action", req.Action),
		zap.String("client_id", req.ClientID),
		zap.String("ip", req.IP),
		zap.String("vhost", req.VHost),
		zap.String("app", req.App),
		zap.String("stream", req.Stream),
		zap.String("param", req.Param),
	)

	// 更新房间状态为已结束
	roomID := req.Stream
	err := h.updateRoomStatus(roomID, "ended")
	if err != nil {
		h.logger.Error("Failed to update room status on unpublish",
			zap.String("roomID", roomID),
			zap.Error(err))
	}

	// 更新推流状态
	err = h.updateStreamStatus(roomID, req.Stream, "inactive")
	if err != nil {
		h.logger.Error("Failed to update stream status on unpublish",
			zap.String("roomID", roomID),
			zap.String("stream", req.Stream),
			zap.Error(err))
	}

	// 返回成功响应
	c.JSON(http.StatusOK, SRSCallbackResponse{
		Code:    0,
		Message: "OK",
	})
}

// OnPlay 播放开始回调
func (h *SRSCallbackHandler) OnPlay(c *gin.Context) {
	var req SRSCallbackRequest
	if err := c.ShouldBind(&req); err != nil {
		h.logger.Error("Failed to bind on_play request", zap.Error(err))
		c.JSON(http.StatusBadRequest, SRSCallbackResponse{
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	h.logger.Info("SRS on_play callback",
		zap.String("action", req.Action),
		zap.String("client_id", req.ClientID),
		zap.String("ip", req.IP),
		zap.String("vhost", req.VHost),
		zap.String("app", req.App),
		zap.String("stream", req.Stream),
		zap.String("param", req.Param),
	)

	// 增加观看者数量
	roomID := req.Stream
	err := h.incrementViewerCount(roomID)
	if err != nil {
		h.logger.Error("Failed to increment viewer count on play",
			zap.String("roomID", roomID),
			zap.Error(err))
	}

	// 返回成功响应
	c.JSON(http.StatusOK, SRSCallbackResponse{
		Code:    0,
		Message: "OK",
	})
}

// OnStop 播放结束回调
func (h *SRSCallbackHandler) OnStop(c *gin.Context) {
	var req SRSCallbackRequest
	if err := c.ShouldBind(&req); err != nil {
		h.logger.Error("Failed to bind on_stop request", zap.Error(err))
		c.JSON(http.StatusBadRequest, SRSCallbackResponse{
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	h.logger.Info("SRS on_stop callback",
		zap.String("action", req.Action),
		zap.String("client_id", req.ClientID),
		zap.String("ip", req.IP),
		zap.String("vhost", req.VHost),
		zap.String("app", req.App),
		zap.String("stream", req.Stream),
		zap.String("param", req.Param),
	)

	// 减少观看者数量
	roomID := req.Stream
	err := h.decrementViewerCount(roomID)
	if err != nil {
		h.logger.Error("Failed to decrement viewer count on stop",
			zap.String("roomID", roomID),
			zap.Error(err))
	}

	// 返回成功响应
	c.JSON(http.StatusOK, SRSCallbackResponse{
		Code:    0,
		Message: "OK",
	})
}

// OnDVR DVR录制回调
func (h *SRSCallbackHandler) OnDVR(c *gin.Context) {
	var req SRSCallbackRequest
	if err := c.ShouldBind(&req); err != nil {
		h.logger.Error("Failed to bind on_dvr request", zap.Error(err))
		c.JSON(http.StatusBadRequest, SRSCallbackResponse{
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	h.logger.Info("SRS on_dvr callback",
		zap.String("action", req.Action),
		zap.String("client_id", req.ClientID),
		zap.String("ip", req.IP),
		zap.String("vhost", req.VHost),
		zap.String("app", req.App),
		zap.String("stream", req.Stream),
		zap.String("param", req.Param),
		zap.Int64("duration", req.Duration),
		zap.Int64("size", req.Size),
		zap.String("url", req.URL),
		zap.String("file", req.File),
	)

	// 更新房间录制信息
	roomID := req.Stream
	err := h.updateRoomRecording(roomID, req.URL, req.File, req.Duration, req.Size)
	if err != nil {
		h.logger.Error("Failed to update room recording on dvr",
			zap.String("roomID", roomID),
			zap.Error(err))
	}

	// 返回成功响应
	c.JSON(http.StatusOK, SRSCallbackResponse{
		Code:    0,
		Message: "OK",
	})
}

// updateRoomStatus 更新房间状态
func (h *SRSCallbackHandler) updateRoomStatus(roomID, status string) error {
	// 这里需要根据实际业务逻辑更新房间状态
	// 可能需要通过liveRoomService来更新
	h.logger.Info("Updating room status",
		zap.String("roomID", roomID),
		zap.String("status", status))

	// TODO: 实现房间状态更新逻辑
	return nil
}

// updateStreamStatus 更新推流状态
func (h *SRSCallbackHandler) updateStreamStatus(roomID, streamKey, status string) error {
	if h.streamRepo == nil {
		return nil
	}

	ctx := context.Background()
	err := h.streamRepo.UpdateStreamStatus(ctx, roomID, streamKey, status)
	if err != nil {
		return err
	}

	h.logger.Info("Updated stream status",
		zap.String("roomID", roomID),
		zap.String("streamKey", streamKey),
		zap.String("status", status))

	return nil
}

// incrementViewerCount 增加观看者数量
func (h *SRSCallbackHandler) incrementViewerCount(roomID string) error {
	// TODO: 实现观看者数量增加逻辑
	h.logger.Info("Incrementing viewer count", zap.String("roomID", roomID))
	return nil
}

// decrementViewerCount 减少观看者数量
func (h *SRSCallbackHandler) decrementViewerCount(roomID string) error {
	// TODO: 实现观看者数量减少逻辑
	h.logger.Info("Decrementing viewer count", zap.String("roomID", roomID))
	return nil
}

// updateRoomRecording 更新房间录制信息
func (h *SRSCallbackHandler) updateRoomRecording(roomID, url, file string, duration, size int64) error {
	// TODO: 实现录制信息更新逻辑
	h.logger.Info("Updating room recording",
		zap.String("roomID", roomID),
		zap.String("url", url),
		zap.String("file", file),
		zap.Int64("duration", duration),
		zap.Int64("size", size))
	return nil
}

// RegisterRoutes 注册SRS回调路由
func (h *SRSCallbackHandler) RegisterRoutes(router *gin.RouterGroup) {
	// SRS推流回调路由组
	callback := router.Group("/publish/callback")
	{
		callback.POST("/on_publish", h.OnPublish)     // 推流开始回调
		callback.POST("/on_unpublish", h.OnUnpublish) // 推流结束回调
		callback.POST("/on_play", h.OnPlay)           // 播放开始回调
		callback.POST("/on_stop", h.OnStop)           // 播放结束回调
		callback.POST("/on_dvr", h.OnDVR)             // DVR录制回调
	}
}
