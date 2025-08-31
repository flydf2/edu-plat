/// <reference types="vite/client" />

// 环境变量类型定义
interface ImportMetaEnv {
  // Vite 内置环境变量
  readonly DEV: boolean
  readonly PROD: boolean
  readonly SSR: boolean
  readonly MODE: string
  readonly BASE_URL: string
  
  // Node.js 环境变量
  readonly NODE_ENV: string
  
  // 应用基础配置
  readonly VITE_APP_TITLE: string
  readonly VITE_APP_NAME: string
  readonly VITE_APP_VERSION: string
  readonly VITE_APP_DESCRIPTION: string
  readonly VITE_APP_BASE_URL: string
  
  // API 配置
  readonly VITE_API_BASE_URL: string
  readonly VITE_LIVE_SERVICE_URL: string
  readonly VITE_AUTH_SERVICE_URL: string
  readonly VITE_USER_SERVICE_URL: string
  
  // 流媒体配置
  readonly VITE_STREAM_SERVER_URL: string
  readonly VITE_HLS_BASE_URL: string
  readonly VITE_FLV_BASE_URL: string
  readonly VITE_WS_URL: string
  
  // 上传配置
  readonly VITE_UPLOAD_MAX_SIZE: string
  readonly VITE_UPLOAD_ALLOWED_TYPES: string
  
  // 功能开关
  readonly VITE_DEV_TOOLS: string
  readonly VITE_MOCK_API: string
  readonly VITE_LOG_LEVEL: string
  readonly VITE_DEFAULT_LANGUAGE: string
  readonly VITE_DEFAULT_THEME: string
  readonly VITE_ENABLE_PWA: string
  readonly VITE_ENABLE_ANALYTICS: string
  readonly VITE_ENABLE_ERROR_TRACKING: string
  
  // 自定义开发模式控制
  readonly VITE_USE_REAL_API: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

// Vue 组件类型声明
declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<{}, {}, any>
  export default component
}

// 媒体文件类型声明
declare module '*.svg'
declare module '*.png'
declare module '*.jpg'
declare module '*.jpeg'
declare module '*.gif'
declare module '*.bmp'
declare module '*.tiff'
declare module '*.mp4'
declare module '*.webm'
declare module '*.ogg'
declare module '*.mp3'
declare module '*.wav'
declare module '*.flac'
declare module '*.aac'

// Video.js 类型扩展
declare module 'video.js' {
  interface VideoJsPlayer {
    ready(fn: () => void): void
    hls?: any
  }
}

// HLS.js 类型声明
declare module 'hls.js' {
  export default class Hls {
    static isSupported(): boolean
    constructor(config?: any)
    loadSource(url: string): void
    attachMedia(video: HTMLVideoElement): void
    on(event: string, callback: Function): void
    destroy(): void
  }
}

