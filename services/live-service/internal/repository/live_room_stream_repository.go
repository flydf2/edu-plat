package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"gorm.io/gorm"
)

// LiveRoomStreamRepository 房间推流信息数据访问层
type LiveRoomStreamRepository struct {
	db *gorm.DB
}

// NewLiveRoomStreamRepository 创建房间推流信息Repository
func NewLiveRoomStreamRepository(db *gorm.DB) *LiveRoomStreamRepository {
	return &LiveRoomStreamRepository{
		db: db,
	}
}

// CreateOrUpdateStreamInfo 创建或更新推流信息
func (r *LiveRoomStreamRepository) CreateOrUpdateStreamInfo(ctx context.Context, streamInfo *model.LiveRoomStreamInfo) error {
	if streamInfo == nil {
		return fmt.Errorf("stream info cannot be nil")
	}

	// 使用 ON DUPLICATE KEY UPDATE 或 GORM 的 Upsert
	return r.db.WithContext(ctx).Where("room_id = ? AND stream_key = ?", streamInfo.RoomID, streamInfo.StreamKey).
		Assign(map[string]interface{}{
			"codec":       streamInfo.Codec,
			"width":       streamInfo.Width,
			"height":      streamInfo.Height,
			"fps":         streamInfo.FPS,
			"bitrate":     streamInfo.Bitrate,
			"last_update": time.Now(),
			"status":      streamInfo.Status,
		}).
		FirstOrCreate(streamInfo).Error
}

// CreateOrUpdateStreamFormat 创建或更新推流格式信息
func (r *LiveRoomStreamRepository) CreateOrUpdateStreamFormat(ctx context.Context, streamFormat *model.LiveRoomStreamFormat) error {
	if streamFormat == nil {
		return fmt.Errorf("stream format cannot be nil")
	}

	// 使用 ON DUPLICATE KEY UPDATE 或 GORM 的 Upsert
	return r.db.WithContext(ctx).Where("room_id = ? AND stream_key = ?", streamFormat.RoomID, streamFormat.StreamKey).
		Assign(map[string]interface{}{
			"video_codec":   streamFormat.VideoCodec,
			"audio_codec":   streamFormat.AudioCodec,
			"video_bitrate": streamFormat.VideoBitrate,
			"audio_bitrate": streamFormat.AudioBitrate,
			"video_width":   streamFormat.VideoWidth,
			"video_height":  streamFormat.VideoHeight,
			"frame_rate":    streamFormat.FrameRate,
			"sample_rate":   streamFormat.SampleRate,
			"channels":      streamFormat.Channels,
			"container":     streamFormat.Container,
			"reported_at":   streamFormat.ReportedAt,
		}).
		FirstOrCreate(streamFormat).Error
}

// GetStreamInfo 获取推流信息
func (r *LiveRoomStreamRepository) GetStreamInfo(ctx context.Context, roomID, streamKey string) (*model.LiveRoomStreamInfo, error) {
	var streamInfo model.LiveRoomStreamInfo
	err := r.db.WithContext(ctx).Where("room_id = ? AND stream_key = ?", roomID, streamKey).First(&streamInfo).Error
	if err != nil {
		return nil, err
	}
	return &streamInfo, nil
}

// GetStreamFormat 获取推流格式信息
func (r *LiveRoomStreamRepository) GetStreamFormat(ctx context.Context, roomID, streamKey string) (*model.LiveRoomStreamFormat, error) {
	var streamFormat model.LiveRoomStreamFormat
	err := r.db.WithContext(ctx).Where("room_id = ? AND stream_key = ?", roomID, streamKey).First(&streamFormat).Error
	if err != nil {
		return nil, err
	}
	return &streamFormat, nil
}

// UpdateFrameCount 更新帧数统计
func (r *LiveRoomStreamRepository) UpdateFrameCount(ctx context.Context, roomID, streamKey string, frameCount int64) error {
	return r.db.WithContext(ctx).Model(&model.LiveRoomStreamInfo{}).
		Where("room_id = ? AND stream_key = ?", roomID, streamKey).
		Updates(map[string]interface{}{
			"frame_count": frameCount,
			"last_update": time.Now(),
		}).Error
}

// UpdateStreamStatus 更新推流状态
func (r *LiveRoomStreamRepository) UpdateStreamStatus(ctx context.Context, roomID, streamKey, status string) error {
	return r.db.WithContext(ctx).Model(&model.LiveRoomStreamInfo{}).
		Where("room_id = ? AND stream_key = ?", roomID, streamKey).
		Updates(map[string]interface{}{
			"status":      status,
			"last_update": time.Now(),
		}).Error
}

// GetStreamInfoByRoomID 根据房间ID获取推流信息
func (r *LiveRoomStreamRepository) GetStreamInfoByRoomID(ctx context.Context, roomID string) ([]*model.LiveRoomStreamInfo, error) {
	var streamInfos []*model.LiveRoomStreamInfo
	err := r.db.WithContext(ctx).Where("room_id = ?", roomID).Find(&streamInfos).Error
	if err != nil {
		return nil, err
	}
	return streamInfos, nil
}

// GetStreamFormatByRoomID 根据房间ID获取推流格式信息
func (r *LiveRoomStreamRepository) GetStreamFormatByRoomID(ctx context.Context, roomID string) ([]*model.LiveRoomStreamFormat, error) {
	var streamFormats []*model.LiveRoomStreamFormat
	err := r.db.WithContext(ctx).Where("room_id = ?", roomID).Find(&streamFormats).Error
	if err != nil {
		return nil, err
	}
	return streamFormats, nil
}

// DeleteStreamInfo 删除推流信息（软删除）
func (r *LiveRoomStreamRepository) DeleteStreamInfo(ctx context.Context, roomID, streamKey string) error {
	return r.db.WithContext(ctx).Where("room_id = ? AND stream_key = ?", roomID, streamKey).
		Delete(&model.LiveRoomStreamInfo{}).Error
}

// DeleteStreamFormat 删除推流格式信息（软删除）
func (r *LiveRoomStreamRepository) DeleteStreamFormat(ctx context.Context, roomID, streamKey string) error {
	return r.db.WithContext(ctx).Where("room_id = ? AND stream_key = ?", roomID, streamKey).
		Delete(&model.LiveRoomStreamFormat{}).Error
}

// GetActiveStreams 获取活跃的推流列表
func (r *LiveRoomStreamRepository) GetActiveStreams(ctx context.Context, limit, offset int) ([]*model.LiveRoomStreamInfo, error) {
	var streamInfos []*model.LiveRoomStreamInfo
	query := r.db.WithContext(ctx).Where("status = ?", "active").Order("last_update DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	err := query.Find(&streamInfos).Error
	if err != nil {
		return nil, err
	}
	return streamInfos, nil
}

// GetStreamStats 获取推流统计信息
func (r *LiveRoomStreamRepository) GetStreamStats(ctx context.Context, roomID string) (map[string]interface{}, error) {
	var stats struct {
		TotalStreams  int64   `json:"total_streams"`
		ActiveStreams int64   `json:"active_streams"`
		TotalFrames   int64   `json:"total_frames"`
		AvgBitrate    float64 `json:"avg_bitrate"`
	}

	// 统计总推流数
	err := r.db.WithContext(ctx).Model(&model.LiveRoomStreamInfo{}).
		Where("room_id = ?", roomID).Count(&stats.TotalStreams).Error
	if err != nil {
		return nil, err
	}

	// 统计活跃推流数
	err = r.db.WithContext(ctx).Model(&model.LiveRoomStreamInfo{}).
		Where("room_id = ? AND status = ?", roomID, "active").Count(&stats.ActiveStreams).Error
	if err != nil {
		return nil, err
	}

	// 统计总帧数
	err = r.db.WithContext(ctx).Model(&model.LiveRoomStreamInfo{}).
		Where("room_id = ?", roomID).Select("SUM(frame_count)").Scan(&stats.TotalFrames).Error
	if err != nil {
		return nil, err
	}

	// 统计平均码率
	err = r.db.WithContext(ctx).Model(&model.LiveRoomStreamInfo{}).
		Where("room_id = ? AND bitrate > 0", roomID).Select("AVG(bitrate)").Scan(&stats.AvgBitrate).Error
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_streams":  stats.TotalStreams,
		"active_streams": stats.ActiveStreams,
		"total_frames":   stats.TotalFrames,
		"avg_bitrate":    stats.AvgBitrate,
	}, nil
}
