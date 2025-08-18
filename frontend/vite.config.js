import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
import history from 'connect-history-api-fallback'
import fs from 'fs'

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
  // 设置基础URL
  base: '/',
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
      // 修复Tooltip组件样式导入路径
      'element-plus/es/components/tooltip/style': 'element-plus/es/components/tooltip/style/index.mjs',
      'element-plus/es/components/tooltip/style/css': 'element-plus/es/components/tooltip/style/css.mjs',
      // 修复Loading组件样式导入路径问题
      'element-plus/es/components/loading-spinner/style/css': 'element-plus/es/components/loading/style/index.mjs',
      'element-plus/es/components/loading/style': 'element-plus/es/components/loading/style/index.mjs',
      'element-plus/es/components/loading/style/css': 'element-plus/es/components/loading/style/css.mjs',
      'element-plus/es/components/loading/style/index': 'element-plus/es/components/loading/style/index.mjs',
      'element-plus/es/components/loading/style/index/css': 'element-plus/es/components/loading/style/index.mjs',
      // Base组件样式
      'element-plus/es/components/base/style/css': 'element-plus/theme-chalk/base.css',
      // FullCalendar CSS aliases
      '@fullcalendar/core/main.css': 'https://cdn.jsdelivr.net/npm/@fullcalendar/core@6.1.19/main.min.css',
      '@fullcalendar/daygrid/main.css': 'https://cdn.jsdelivr.net/npm/@fullcalendar/daygrid@6.1.19/main.min.css'
    }
  },
  css: {
    preprocessorOptions: {
      scss: {
        api: 'modern-compiler' // 使用现代Sass编译器
      }
    }
  },
  server: {
    port: 3000,
    host: '0.0.0.0',
    // 启用热重载
    hmr: {
      overlay: true
    },
    // 优化开发服务器性能
    fs: {
      strict: false
    },
    // 开发环境配置 - 支持SPA路由
    configure: (server) => {
      server.middlewares.use('/', history({
        index: '/index.html',
        disableDotRule: true,
        verbose: false,
        rewrites: [
          // 排除API路由
          { from: /^\/api\/.*$/, to: function(context) {
            return context.parsedUrl.pathname;
          }},
          { from: /^\/auth\/.*$/, to: function(context) {
            return context.parsedUrl.pathname;
          }},
          // 排除静态资源
          { from: /\.(js|css|png|jpg|jpeg|gif|svg|woff|woff2|ttf|eot|ico)$/, to: function(context) {
            return context.parsedUrl.pathname;
          }}
        ]
      }))
    },

    // 减少代理超时时间
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        timeout: 10000,
        proxyTimeout: 10000,
        secure: false,
        rewrite: (path) => path.replace(/^\/api/, ''),
        configure: (proxy, options) => {
          proxy.on('error', (err, req, res) => {
            console.log('proxy error', err);
          });
          proxy.on('proxyReq', (proxyReq, req, res) => {
            console.log('Sending Request to the Target:', req.method, req.url);
          });
          proxy.on('proxyRes', (proxyRes, req, res) => {
            console.log('Received Response from the Target:', proxyRes.statusCode, req.url);
          });
        }
      },
      '/auth': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        timeout: 10000,
        proxyTimeout: 10000,
        secure: false,
        rewrite: (path) => path.replace(/^\/auth/, '/api/v1/auth')
      }
    },
    // 启用CORS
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
          if (/\.(mp4|webm|ogg|mp3|wav|flac|aac)$/.test(assetInfo.name)) {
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
      'echarts'
    ],
    // 强制预构建依赖
    force: false
  },
  // 启用esbuild优化
  esbuild: {
    target: 'es2020',
    drop: ['console', 'debugger']
  }
})