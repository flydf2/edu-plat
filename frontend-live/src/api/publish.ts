/**
 * 直播推流API接口
 * 处理主播推流相关功能
 */

import { liveRequest } from '@/utils/request'

// 推流信息响应类型
export interface PublishInfo {
  room_id: string
  stream_key: string
  push_url: string
  backup_push_url?: string
  play_urls: Record<string, string>
  status: string
  settings: StreamSettings
  limits: StreamLimits
}

// 推流设置类型
export interface StreamSettings {
  resolution: string    // 分辨率：1920x1080, 1280x720, 854x480
  bitrate: number       // 码率 (kbps)
  frame_rate: number    // 帧率
  audio_bitrate: number // 音频码率 (kbps)
  audio_sample: number  // 音频采样率
}

// 推流限制类型
export interface StreamLimits {
  max_duration: number   // 最大直播时长（秒）
  max_bitrate: number    // 最大码率 (kbps)
  max_viewers: number    // 最大观众数
  max_reconnects: number // 最大重连次数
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
  test_type: 'detection' | 'quality'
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

// 推流API接口
export const publishAPI = {
  /**
   * 获取推流信息
   * @param roomId 直播间ID
   */
  getPublishInfo: (roomId: string) => {
    return liveRequest.get<PublishInfo>(`/publish/${roomId}/info`)
  },

  /**
   * 生成推流地址
   * @param roomId 直播间ID
   */
  generatePublishURL: (roomId: string) => {
    return liveRequest.post<{
      room_id: string
      stream_url: string
      timestamp: number
    }>(`/publish/${roomId}/url`)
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
    }>(`/publish/${roomId}/prepare`)
  },

  /**
   * 开始推流
   * @param roomId 直播间ID
   */
  startPublish: (roomId: string) => {
    return liveRequest.post<{
      message: string
      room_id: string
      status: string
    }>(`/publish/${roomId}/start`)
  },

  /**
   * 停止推流
   * @param roomId 直播间ID
   */
  stopPublish: (roomId: string) => {
    return liveRequest.post<{
      message: string
      room_id: string
      status: string
    }>(`/publish/${roomId}/stop`)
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
    }>(`/publish/${roomId}/pause`)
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
    }>(`/publish/${roomId}/resume`)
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
    }>(`/publish/${roomId}/quality`, params)
  },

  /**
   * 测试设备
   * @param roomId 直播间ID
   * @param params 测试参数
   */
  testDevice: (roomId: string, params: DeviceTestParams) => {
    return liveRequest.post<{
      device_type: string
      test_type: string
      available: boolean
      quality: string
      message: string
      [key: string]: any
    }>(`/publish/${roomId}/device/test`, params)
  },

  /**
   * 获取设备状态
   * @param roomId 直播间ID
   */
  getDeviceStatus: (roomId: string) => {
    return liveRequest.get<DeviceStatus>(`/publish/${roomId}/device/status`)
  }
}

// 导出类型
export type {
  PublishInfo,
  StreamSettings,
  StreamLimits,
  UpdateStreamQualityParams,
  DeviceTestParams,
  DeviceStatus
}