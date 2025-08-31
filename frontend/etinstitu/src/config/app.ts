// 应用配置初始化
import { APP_CONFIG } from './constants'

/**
 * 初始化应用配置
 */
export function initConfig(): void {
  // 加载环境变量
  loadEnvConfig()
  
  // 设置API基础URL
  setApiBaseUrl()
  
  // 初始化其他配置
  initOtherConfigs()
}

/**
 * 加载环境变量配置
 */
function loadEnvConfig(): void {
  // 从环境变量中获取配置
  const apiBaseUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'
  const appTitle = import.meta.env.VITE_APP_TITLE || '教培机构平台'
  
  // 设置全局配置
  Object.assign(APP_CONFIG, {
    apiBaseUrl,
    appTitle
  })
}

/**
 * 设置API基础URL
 */
function setApiBaseUrl(): void {
  // 可以根据环境动态调整API基础URL
  if (import.meta.env.PROD) {
    // 生产环境的配置
  } else if (import.meta.env.DEV) {
    // 开发环境的配置
  }
}

/**
 * 初始化其他配置
 */
function initOtherConfigs(): void {
  // 设置全局错误处理
  setupGlobalErrorHandling()
  
  // 设置调试模式
  setupDebugMode()
}

/**
 * 设置全局错误处理
 */
function setupGlobalErrorHandling(): void {
  // 可以在这里设置全局错误处理逻辑
  if (import.meta.env.PROD) {
    // 生产环境的错误处理
  }
}

/**
 * 设置调试模式
 */
function setupDebugMode(): void {
  // 根据环境变量设置调试模式
  APP_CONFIG.debugMode = import.meta.env.DEV
}

/**
 * 获取当前环境
 */
export function getCurrentEnv(): string {
  if (import.meta.env.PROD) {
    return 'production'
  } else if (import.meta.env.DEV) {
    return 'development'
  } else {
    return 'unknown'
  }
}

/**
 * 检查是否为开发模式
 */
export function isDevelopmentMode(): boolean {
  return import.meta.env.DEV
}

/**
 * 检查是否为生产模式
 */
export function isProductionMode(): boolean {
  return import.meta.env.PROD
}