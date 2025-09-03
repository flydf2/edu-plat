/// <reference types="vite/client" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<{}, {}, any>
  export default component
}

interface ImportMetaEnv {
  readonly VITE_APP_TITLE: string
  readonly VITE_APP_DESCRIPTION: string
  readonly VITE_APP_BASE_API: string
  readonly VITE_APP_AUTH_API: string
  readonly VITE_APP_UPLOAD_URL: string
  readonly VITE_APP_UPLOAD_MAX_SIZE: string
  readonly VITE_APP_WS_URL: string
  readonly VITE_APP_VERSION: string
  readonly VITE_APP_BUILD_TIME: string
  readonly VITE_APP_ENABLE_MOCK: string
  readonly VITE_APP_ENABLE_DEVTOOLS: string
  readonly VITE_APP_SHOW_DEBUG_INFO: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

// 全局类型声明
declare global {
  interface Window {
    __VUE_APP__: any
  }
} 