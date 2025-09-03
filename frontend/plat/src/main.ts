import { createApp } from 'vue'
import type { App as AppType } from 'vue'

// 扩展Window接口，添加__VUE_APP__属性
declare global {
  interface Window {
    __VUE_APP__?: AppType
  }
}
import App from './App.vue'
import router from './router'
import store from './store'

// Element Plus
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import zhCn from 'element-plus/es/locale/lang/zh-cn'

// 全局样式
import '@/assets/styles/global.scss'

// 创建应用实例
const app = createApp(App)

// 注册Element Plus图标
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}

// 注册插件
app.use(store)
app.use(router)
app.use(ElementPlus, {
  locale: zhCn,
  size: 'default',
  // 在Element Plus中，ElMessage的配置应该通过全局样式实现
  // 我们已经在global.scss中添加了.message-top-right类的样式
})

// 全局错误处理
app.config.errorHandler = (err, _vm, info) => {
  console.error('全局错误捕获:', err, info)
  // 这里可以添加错误上报逻辑
}

// 全局警告处理
app.config.warnHandler = (msg, _vm, trace) => {
  console.warn('全局警告:', msg, trace)
}

// 挂载应用
app.mount('#app')

// 开发环境下的调试工具
if (import.meta.env.DEV) {
  // 暴露应用实例到全局，便于调试
  (window as Window & { __VUE_APP__?: AppType }).__VUE_APP__ = app
}