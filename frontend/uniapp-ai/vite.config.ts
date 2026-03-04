import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src')
    }
  },
  server: {
    port: 5175,
    proxy: {
      '/ha/v1': {
        target: 'http://localhost:9680',
        changeOrigin: true,
        secure: false,
        ws: true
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
