import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import App from './App.vue'
import router from './router'
import pinia from './store'
import './assets/styles/global.scss'
import baiduMapPlugin from './plugins/baidu-map'

// 创建Vue应用实例
const app = createApp(App)

// 使用Pinia
app.use(pinia)

// 注册Element Plus组件库
app.use(ElementPlus)

// 注册Element Plus图标
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}

// 使用百度地图插件
app.use(baiduMapPlugin)

// 使用路由
app.use(router)

// 挂载到DOM
app.mount('#app')