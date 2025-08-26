/**
 * 应用常量配置
 */

// 直播间状态
export const LIVE_ROOM_STATUS = {
  CREATED: 'created',
  LIVE: 'live', 
  PAUSED: 'paused',
  ENDED: 'ended'
} as const

// 直播间状态标签
export const LIVE_ROOM_STATUS_LABELS = {
  [LIVE_ROOM_STATUS.CREATED]: '待开播',
  [LIVE_ROOM_STATUS.LIVE]: '正在直播',
  [LIVE_ROOM_STATUS.PAUSED]: '暂停中',
  [LIVE_ROOM_STATUS.ENDED]: '已结束'
} as const

// 直播间状态颜色
export const LIVE_ROOM_STATUS_COLORS = {
  [LIVE_ROOM_STATUS.CREATED]: '#909399',
  [LIVE_ROOM_STATUS.LIVE]: '#67c23a',
  [LIVE_ROOM_STATUS.PAUSED]: '#e6a23c',
  [LIVE_ROOM_STATUS.ENDED]: '#f56c6c'
} as const

// 用户角色
export const USER_ROLES = {
  STUDENT: 'student',
  TEACHER: 'teacher',
  ADMIN: 'admin'
} as const

// 用户角色标签
export const USER_ROLE_LABELS = {
  [USER_ROLES.STUDENT]: '学生',
  [USER_ROLES.TEACHER]: '教师',
  [USER_ROLES.ADMIN]: '管理员'
} as const

// 消息类型
export const MESSAGE_TYPES = {
  TEXT: 'text',
  EMOJI: 'emoji',
  GIFT: 'gift',
  SYSTEM: 'system'
} as const

// 直播分类
export const LIVE_CATEGORIES = [
  { label: '数学', value: '数学', icon: '📐' },
  { label: '英语', value: '英语', icon: '🇬🇧' },
  { label: '物理', value: '物理', icon: '⚡' },
  { label: '化学', value: '化学', icon: '🧪' },
  { label: '语文', value: '语文', icon: '📖' },
  { label: '编程', value: '编程', icon: '💻' },
  { label: '其他', value: '其他', icon: '📚' }
] as const

// 视频质量选项
export const VIDEO_QUALITY_OPTIONS = [
  { label: '自动', value: 'auto' },
  { label: '超清', value: '1080p' },
  { label: '高清', value: '720p' },
  { label: '标清', value: '480p' },
  { label: '流畅', value: '360p' }
] as const

// 播放器事件
export const PLAYER_EVENTS = {
  READY: 'ready',
  PLAY: 'play',
  PAUSE: 'pause',
  ENDED: 'ended',
  ERROR: 'error',
  FULLSCREEN: 'fullscreenchange',
  VOLUME_CHANGE: 'volumechange',
  TIME_UPDATE: 'timeupdate',
  DURATION_CHANGE: 'durationchange'
} as const

// WebSocket 事件
export const WS_EVENTS = {
  CONNECT: 'connect',
  DISCONNECT: 'disconnect',
  ERROR: 'error',
  MESSAGE: 'message',
  JOIN_ROOM: 'join_room',
  LEAVE_ROOM: 'leave_room',
  NEW_MESSAGE: 'new_message',
  USER_JOIN: 'user_join',
  USER_LEAVE: 'user_leave',
  VIEWER_COUNT: 'viewer_count',
  ROOM_STATUS: 'room_status'
} as const

// HTTP 状态码
export const HTTP_STATUS = {
  OK: 200,
  CREATED: 201,
  NO_CONTENT: 204,
  BAD_REQUEST: 400,
  UNAUTHORIZED: 401,
  FORBIDDEN: 403,
  NOT_FOUND: 404,
  INTERNAL_SERVER_ERROR: 500,
  BAD_GATEWAY: 502,
  SERVICE_UNAVAILABLE: 503,
  GATEWAY_TIMEOUT: 504
} as const

// 分页配置
export const PAGINATION = {
  DEFAULT_PAGE: 1,
  DEFAULT_PAGE_SIZE: 20,
  MAX_PAGE_SIZE: 100,
  PAGE_SIZE_OPTIONS: [10, 20, 50, 100]
} as const

// 文件类型
export const FILE_TYPES = {
  IMAGE: ['jpg', 'jpeg', 'png', 'gif', 'webp'],
  VIDEO: ['mp4', 'mov', 'avi', 'mkv', 'flv', 'webm'],
  AUDIO: ['mp3', 'wav', 'aac', 'flac', 'ogg']
} as const

// 主题配置
export const THEMES = {
  LIGHT: 'light',
  DARK: 'dark',
  AUTO: 'auto'
} as const

// 语言配置
export const LANGUAGES = {
  ZH_CN: 'zh-CN',
  EN_US: 'en-US'
} as const

// 本地存储过期时间
export const STORAGE_EXPIRE = {
  TOKEN: 24 * 60 * 60 * 1000, // 24小时
  USER_INFO: 7 * 24 * 60 * 60 * 1000, // 7天
  SETTINGS: 30 * 24 * 60 * 60 * 1000, // 30天
  CACHE: 60 * 60 * 1000 // 1小时
} as const

// 动画时长
export const ANIMATION_DURATION = {
  FAST: 200,
  NORMAL: 300,
  SLOW: 500
} as const

// 防抖延迟时间
export const DEBOUNCE_DELAY = {
  SEARCH: 300,
  RESIZE: 100,
  SCROLL: 50,
  INPUT: 500
} as const

// 正则表达式
export const REGEX = {
  EMAIL: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
  PHONE: /^1[3-9]\d{9}$/,
  USERNAME: /^[a-zA-Z0-9_]{3,20}$/,
  PASSWORD: /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)[a-zA-Z\d@$!%*?&]{8,}$/,
  URL: /^https?:\/\/.+/,
  ROOM_ID: /^[a-zA-Z0-9_-]+$/
} as const

// 错误消息
export const ERROR_MESSAGES = {
  NETWORK_ERROR: '网络连接失败，请检查网络设置',
  TIMEOUT_ERROR: '请求超时，请重试',
  UNAUTHORIZED: '登录已过期，请重新登录',
  FORBIDDEN: '没有权限访问该资源',
  NOT_FOUND: '请求的资源不存在',
  SERVER_ERROR: '服务器内部错误，请稍后重试',
  UNKNOWN_ERROR: '未知错误，请联系客服'
} as const

// 成功消息
export const SUCCESS_MESSAGES = {
  LOGIN_SUCCESS: '登录成功',
  LOGOUT_SUCCESS: '登出成功',
  REGISTER_SUCCESS: '注册成功',
  UPDATE_SUCCESS: '更新成功',
  DELETE_SUCCESS: '删除成功',
  UPLOAD_SUCCESS: '上传成功',
  COPY_SUCCESS: '复制成功'
} as const

// 导出类型
export type LiveRoomStatus = typeof LIVE_ROOM_STATUS[keyof typeof LIVE_ROOM_STATUS]
export type UserRole = typeof USER_ROLES[keyof typeof USER_ROLES]
export type MessageType = typeof MESSAGE_TYPES[keyof typeof MESSAGE_TYPES]
export type Theme = typeof THEMES[keyof typeof THEMES]
export type Language = typeof LANGUAGES[keyof typeof LANGUAGES]