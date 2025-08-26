/**
 * 直播推流API接口
 * 处理主播推流相关功能
 */

import liveRequest from '@/utils/request'

// 推流信息响应类型
export interface PublishInfo {
  room_id: string
  stream_key: string
  push_url: string
  play_urls: {
    rtmp: string
    hls: string
    flv: string
  }
  status: string
  settings: StreamSettings
  server_config?: StreamServerConfig
}

// 推流设置类型 - 按照文档定义
export interface StreamSettings {
  resolution: string    // 分辨率：1920x1080, 1280x720, 854x480
  bitrate: number       // 码率 (kbps)
  frame_rate: number    // 帧率
  audio_bitrate: number // 音频码率 (kbps)
}

// 流媒体服务器配置类型
export interface StreamServerConfig {
  rtmp_port: number
  hls_path: string
  record_path: string
  max_duration: number
  segment_duration: number
}

// 更新推流质量请求参数
export interface UpdateStreamQualityParams {
  resolution: string
  bitrate: number
  frame_rate: number
  audio_bitrate: number
}

// 设备测试请求参数
export interface DeviceTestParams {
  device_type: 'camera' | 'microphone' | 'screen'
  device_id?: string
  test_duration?: number
}

// 设备状态响应类型
export interface DeviceStatus {
  room_id: string
  devices: {
    camera: {
      available: boolean
      active: boolean
      resolution: string
      fps: number
    }
    microphone: {
      available: boolean
      active: boolean
      volume: number
      sample_rate: number
    }
    screen: {
      available: boolean
      active: boolean
      sharing: boolean
    }
  }
  network: {
    upload_speed: string
    latency: string
    packet_loss: string
    quality: string
  }
}

// 推流API接口 - 根据streaming-development-guide.md文档定义
export const publishAPI = {
  // === 核心API - 严格按照文档定义 ===
  
  /**
   * 获取推流信息
   * @param roomId 直播间ID
   * @description 对应文档API: GET /api/v1/live/publish/{roomId}/info
   */
  getPublishInfo: (roomId: string) => {
    return liveRequest.get<PublishInfo>(`/api/v1/live/publish/${roomId}/info`)
  },

  /**
   * 开始推流
   * @param roomId 直播间ID
   * @param settings 推流设置（可选）
   * @description 对应文档API: POST /api/v1/live/publish/{roomId}/start
   */
  startPublish: (roomId: string, settings?: Partial<StreamSettings>) => {
    return liveRequest.post(`/api/v1/live/publish/${roomId}/start`, { settings })
  },

  /**
   * 停止推流
   * @param roomId 直播间ID
   * @description 对应文档API: POST /api/v1/live/publish/{roomId}/stop
   */
  stopPublish: (roomId: string) => {
    return liveRequest.post(`/api/v1/live/publish/${roomId}/stop`)
  },

  /**
   * 获取推流状态
   * @param roomId 直播间ID
   * @description 对应文档API: GET /api/v1/live/publish/{roomId}/status
   */
  getPublishStatus: (roomId: string) => {
    return liveRequest.get(`/api/v1/live/publish/${roomId}/status`)
  },

  /**
   * 设备测试
   * @param roomId 直播间ID
   * @param params 测试参数
   * @description 对应文档API: POST /api/v1/live/publish/{roomId}/device/test
   */
  testDevice: (roomId: string, params: DeviceTestParams) => {
    return liveRequest.post(`/api/v1/live/publish/${roomId}/device/test`, params)
  },

  // === 以下是额外的扩展API（超出文档范围） ===

  /**
   * 生成推流地址
   * @param roomId 直播间ID
   */
  generatePublishURL: (roomId: string) => {
    return liveRequest.post<{
      room_id: string
      stream_url: string
      timestamp: number
    }>(`/api/v1/live/publish/${roomId}/url`)
  },

  /**
   * 准备推流
   * @param roomId 直播间ID
   */
  preparePublish: (roomId: string) => {
    return liveRequest.post<{
      message: string
      room_id: string
      stream_key: string
      ready: boolean
    }>(`/api/v1/live/publish/${roomId}/prepare`)
  },

  /**
   * 暂停推流
   * @param roomId 直播间ID
   */
  pausePublish: (roomId: string) => {
    return liveRequest.post<{
      message: string
      room_id: string
      status: string
      paused_by: number
    }>(`/api/v1/live/publish/${roomId}/pause`)
  },

  /**
   * 恢复推流
   * @param roomId 直播间ID
   */
  resumePublish: (roomId: string) => {
    return liveRequest.post<{
      message: string
      room_id: string
      status: string
    }>(`/api/v1/live/publish/${roomId}/resume`)
  },

  /**
   * 更新推流质量
   * @param roomId 直播间ID
   * @param params 质量参数
   */
  updateStreamQuality: (roomId: string, params: UpdateStreamQualityParams) => {
    return liveRequest.put<{
      message: string
      room_id: string
      settings: UpdateStreamQualityParams
      updated_by: number
    }>(`/api/v1/live/publish/${roomId}/quality`, params)
  },

  /**
   * 获取设备状态
   * @param roomId 直播间ID
   */
  getDeviceStatus: (roomId: string) => {
    return liveRequest.get<DeviceStatus>(`/api/v1/live/publish/${roomId}/device/status`)
  }
}