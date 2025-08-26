/**
 * 配置模块统一导出
 */

// 导出应用配置
export * from './app'

// 导出常量配置
export * from './constants'

// 配置初始化函数
export function initConfig() {
  // 在应用启动时执行的配置初始化逻辑
  console.log('🚀 应用配置初始化完成')
  
  // 开发环境下打印配置信息
  if (import.meta.env.DEV) {
    console.log('📋 开发环境配置:')
    console.log('- 直播服务:', import.meta.env.VITE_LIVE_SERVICE_URL)
    console.log('- 认证服务:', import.meta.env.VITE_AUTH_SERVICE_URL)
    console.log('- 用户服务:', import.meta.env.VITE_USER_SERVICE_URL)
    console.log('- 流媒体服务:', import.meta.env.VITE_STREAM_SERVER_URL)
    console.log('- 使用真实API:', import.meta.env.VITE_USE_REAL_API === 'true')
  }
}