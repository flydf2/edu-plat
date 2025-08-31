import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
import history from 'connect-history-api-fallback'

export default defineConfig({
  plugins: [
    vue(),
    AutoImport({
      resolvers: [ElementPlusResolver()],
      imports: [
        'vue',
        'vue-router',
        'pinia'
      ],
      dts: true
    }),
    Components({
      resolvers: [ElementPlusResolver()],
      dts: true
    })
  ],
  base: '/',
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
      'element-plus/es/components/tooltip/style': 'element-plus/es/components/tooltip/style/index.mjs',
      'element-plus/es/components/tooltip/style/css': 'element-plus/es/components/tooltip/style/css.mjs',
      'element-plus/es/components/loading/style': 'element-plus/es/components/loading/style/index.mjs',
      'element-plus/es/components/loading/style/css': 'element-plus/es/components/loading/style/css.mjs',
      'element-plus/es/components/base/style/css': 'element-plus/theme-chalk/base.css',
    }
  },
  css: {
    preprocessorOptions: {
      scss: {
        api: 'modern-compiler'
      }
    }
  },
  server: {
    port: 3001,
    host: '0.0.0.0',
    hmr: {
      overlay: true
    },
    fs: {
      strict: false
    },
    proxy: {
      // 代理到直播服务 API
      '/api/live': {
        target: 'http://localhost:8098',
        changeOrigin: true,
        timeout: 10000,
        proxyTimeout: 10000,
        secure: false,
        rewrite: (path) => path.replace(/^\/api\/live/, '/api/v1')
      },
      // 代理到直播推流服务 API
      '/api/v1/live/publish': {
        target: 'http://localhost:8098',
        changeOrigin: true,
        timeout: 10000,
        proxyTimeout: 10000,
        secure: false
      },
      // 代理到认证服务 API
      '/api/auth': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        timeout: 10000,
        proxyTimeout: 10000,
        secure: false,
        rewrite: (path) => path.replace(/^\/api\/auth/, '/api/v1/auth')
      },
      // 代理到用户服务 API
      '/api/user': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        timeout: 10000,
        proxyTimeout: 10000,
        secure: false,
        rewrite: (path) => path.replace(/^\/api\/user/, '/api/v1/users')
      },
      // 代理 HLS 视频流
      '/hls': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        timeout: 30000,
        proxyTimeout: 30000,
        secure: false
      },
      // 代理 FLV 视频流
      '/flv': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        timeout: 30000,
        proxyTimeout: 30000,
        secure: false
      }
    },
    cors: true
  },
  build: {
    outDir: 'dist',
    assetsDir: 'assets',
    sourcemap: false,
    minify: 'terser',
    chunkSizeWarningLimit: 1000,
    rollupOptions: {
      output: {
        chunkFileNames: 'js/[name]-[hash].js',
        entryFileNames: 'js/[name]-[hash].js',
        assetFileNames: (assetInfo) => {
          const info = assetInfo.name.split('.')
          const extType = info[info.length - 1]
          if (/\.(mp4|webm|ogg|mp3|wav|flac|aac|m3u8|ts)$/.test(assetInfo.name)) {
            return `media/[name]-[hash].[ext]`
          }
          if (/\.(png|jpe?g|gif|svg)$/.test(assetInfo.name)) {
            return `images/[name]-[hash].[ext]`
          }
          if (/\.(woff2?|eot|ttf|otf)$/.test(assetInfo.name)) {
            return `fonts/[name]-[hash].[ext]`
          }
          return `[ext]/[name]-[hash].[ext]`
        }
      }
    },
    terserOptions: {
      compress: {
        drop_console: true,
        drop_debugger: true
      }
    }
  },
  optimizeDeps: {
    include: [
      'vue',
      'vue-router',
      'pinia',
      'axios',
      'element-plus',
      'dayjs',
      'hls.js',
      'video.js',
      'socket.io-client'
    ]
  },
  esbuild: {
    target: 'es2020',
    drop: ['console', 'debugger']
  }
})