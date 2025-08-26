/**
 * 应用配置文件
 * 统一管理应用级别的配置信息
 */

// 开发模式控制工具函数 - 需要在配置对象之前定义
export const isDevelopmentMode = () => {
  // 如果设置了 VITE_USE_REAL_API=true，则即使在开发环境也使用真实API（相当于DEV=false的行为）
  if (import.meta.env.VITE_USE_REAL_API === 'true') {
    return false
  }
  
  // 否则使用默认的开发环境判断
  return import.meta.env.DEV
}

// 是否使用模拟数据
export const shouldUseMockData = () => {
  return isDevelopmentMode() && import.meta.env.VITE_MOCK_API === 'true'
}

// 应用基础配置
export const APP_CONFIG = {
  // 应用信息
  name: import.meta.env.VITE_APP_NAME || '直播客户端',
  title: import.meta.env.VITE_APP_TITLE || '家教平台直播客户端',
  version: import.meta.env.VITE_APP_VERSION || '1.0.0',
  description: import.meta.env.VITE_APP_DESCRIPTION || '家教平台直播客户端应用',
  
  // 开发配置
  isDev: import.meta.env.DEV,
  isProd: import.meta.env.PROD,
  devTools: import.meta.env.VITE_DEV_TOOLS === 'true',
  mockApi: import.meta.env.VITE_MOCK_API === 'true',
  logLevel: import.meta.env.VITE_LOG_LEVEL || 'info',
  
  // 自定义开发模式控制
  useRealApi: import.meta.env.VITE_USE_REAL_API === 'true',
  
  // 主题配置
  defaultLanguage: import.meta.env.VITE_DEFAULT_LANGUAGE || 'zh-CN',
  defaultTheme: import.meta.env.VITE_DEFAULT_THEME || 'light',
  
  // 功能开关
  enablePWA: import.meta.env.VITE_ENABLE_PWA === 'true',
  enableAnalytics: import.meta.env.VITE_ENABLE_ANALYTICS === 'true',
  enableErrorTracking: import.meta.env.VITE_ENABLE_ERROR_TRACKING === 'true'
} as const

// API 服务配置
export const API_CONFIG = {
  // 基础配置
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 10000,
  
  // 服务端点
  services: {
    live: import.meta.env.VITE_LIVE_SERVICE_URL || 'http://localhost:8098/api/v1',
    auth: import.meta.env.VITE_AUTH_SERVICE_URL || 'http://localhost:8080/api/v1',
    user: import.meta.env.VITE_USER_SERVICE_URL || 'http://localhost:8080/api/v1'
  },
  
  // 重试配置
  retry: {
    maxRetries: 3,
    retryDelay: 1000,
    retryCondition: (error: any) => {
      return error.code === 'ECONNABORTED' || 
             error.message.includes('timeout') || 
             error.message.includes('Network Error')
    }
  }
} as const

// 流媒体配置
export const STREAM_CONFIG = {
  // 服务器配置
  serverURL: import.meta.env.VITE_STREAM_SERVER_URL || 'http://localhost:8080',
  hlsBaseURL: import.meta.env.VITE_HLS_BASE_URL || 'http://localhost:8080/hls',
  flvBaseURL: import.meta.env.VITE_FLV_BASE_URL || 'http://localhost:8080/flv',
  
  // WebSocket配置
  wsURL: import.meta.env.VITE_WS_URL || 'ws://localhost:8098/ws',
  
  // 播放器配置
  player: {
    autoplay: false,
    muted: false,
    controls: true,
    fluid: true,
    responsive: true,
    playbackRates: [0.5, 1, 1.25, 1.5, 2],
    languages: {
      'zh-CN': {
        'Play': '播放',
        'Pause': '暂停',
        'Mute': '静音',
        'Unmute': '取消静音',
        'Fullscreen': '全屏',
        'Exit Fullscreen': '退出全屏',
        'Live': '直播'
      }
    }
  },
  
  // HLS配置
  hls: {
    enableWorker: true,
    lowLatencyMode: true,
    backBufferLength: 90,
    maxBufferLength: 30,
    maxMaxBufferLength: 600,
    maxBufferSize: 60 * 1000 * 1000,
    maxBufferHole: 0.5
  }
} as const

// 上传配置
export const UPLOAD_CONFIG = {
  // 文件限制
  maxSize: parseInt(import.meta.env.VITE_UPLOAD_MAX_SIZE) || 10 * 1024 * 1024, // 10MB
  allowedTypes: (import.meta.env.VITE_UPLOAD_ALLOWED_TYPES || 'jpg,jpeg,png,gif,mp4,mov,avi').split(','),
  
  // 图片配置
  image: {
    maxSize: 5 * 1024 * 1024, // 5MB
    allowedTypes: ['jpg', 'jpeg', 'png', 'gif', 'webp'],
    quality: 0.8,
    maxWidth: 1920,
    maxHeight: 1080
  },
  
  // 视频配置
  video: {
    maxSize: 100 * 1024 * 1024, // 100MB
    allowedTypes: ['mp4', 'mov', 'avi', 'mkv', 'flv'],
    maxDuration: 3600 // 1小时
  }
} as const

// 本地存储键名配置
export const STORAGE_KEYS = {
  // 认证相关
  AUTH_TOKEN: 'live-auth-token',
  REFRESH_TOKEN: 'live-refresh-token',
  USER_INFO: 'live-user-info',
  
  // 应用状态
  APP_SETTINGS: 'live-app-settings',
  THEME: 'live-theme',
  LANGUAGE: 'live-language',
  
  // 功能相关
  PLAYER_SETTINGS: 'live-player-settings',
  CHAT_SETTINGS: 'live-chat-settings',
  NOTIFICATION_SETTINGS: 'live-notification-settings'
} as const

// 路由配置
export const ROUTE_CONFIG = {
  // 默认路由
  defaultRoute: '/live/home',
  loginRoute: '/auth/login',
  
  // 权限路由
  authRequiredRoutes: [
    '/live/create',
    '/live/manage',
    '/live/studio',
    '/user/profile'
  ],
  
  // 角色路由
  roleRoutes: {
    teacher: ['/live/create', '/live/manage', '/live/studio'],
    admin: ['/live/create', '/live/manage', '/live/studio', '/admin'],
    student: []
  }
} as const

// 错误码配置
export const ERROR_CODES = {
  // 通用错误
  UNKNOWN_ERROR: 0,
  NETWORK_ERROR: -1,
  TIMEOUT_ERROR: -2,
  
  // 认证错误
  UNAUTHORIZED: 401,
  FORBIDDEN: 403,
  TOKEN_EXPIRED: 4001,
  
  // 业务错误
  ROOM_NOT_FOUND: 4004,
  ROOM_NOT_AVAILABLE: 4005,
  STREAM_ERROR: 5001,
  UPLOAD_ERROR: 5002
} as const

// 导出类型定义
export type AppConfig = typeof APP_CONFIG
export type ApiConfig = typeof API_CONFIG
export type StreamConfig = typeof STREAM_CONFIG
export type UploadConfig = typeof UPLOAD_CONFIG