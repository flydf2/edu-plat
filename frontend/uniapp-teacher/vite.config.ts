import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5174,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        secure: false
      }
    },
    // 确保热更新正常工作
    hmr: {
      overlay: true
    },
    // 监听文件变化
    watch: {
      usePolling: true,
      interval: 100
    }
  }
})
