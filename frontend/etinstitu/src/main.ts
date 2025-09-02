import { createApp } from 'vue'
import { createPinia } from 'pinia'
import piniaPluginPersistedstate from 'pinia-plugin-persistedstate'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'

// 导入全局样式
import './styles/index.scss'

import App from './App.vue'
import router from './router'
import { initConfig } from './config'

// 初始化配置
initConfig()

// 创建应用实例
const app = createApp(App)

// 创建Pinia状态管理
const pinia = createPinia()
pinia.use(piniaPluginPersistedstate)

// 注册Element Plus图标
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}

// 使用插件
app.use(pinia)
app.use(router)
app.use(ElementPlus)

// 全局错误处理
app.config.errorHandler = (err, vm, info) => {
  console.error('全局错误:', err)
  console.error('组件信息:', info)
  
  // 在开发环境下抛出错误，生产环境下记录错误
  if (import.meta.env.DEV) {
    throw err
  }
}

// 全局警告处理
app.config.warnHandler = (msg, vm, trace) => {
  if (import.meta.env.DEV) {
    console.warn('警告:', msg)
    console.warn('组件追踪:', trace)
  }
}

// 挂载应用
app.mount('#app')

// 开发环境下，暴露app实例以便调试
if (import.meta.env.DEV) {
  // @ts-ignore
  window.app = app
}