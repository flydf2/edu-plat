// vite.config.js
import { defineConfig } from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend/node_modules/vite/dist/node/index.js";
import vue from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend/node_modules/@vitejs/plugin-vue/dist/index.mjs";
import { resolve } from "path";
import AutoImport from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend/node_modules/unplugin-auto-import/dist/vite.js";
import Components from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend/node_modules/unplugin-vue-components/dist/vite.mjs";
import { ElementPlusResolver } from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend/node_modules/unplugin-vue-components/dist/resolvers.mjs";
import history from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend/node_modules/connect-history-api-fallback/lib/index.js";
var __vite_injected_original_dirname = "/System/Volumes/Data/webcode/service-edt-plat/frontend";
var vite_config_default = defineConfig({
  plugins: [
    vue(),
    AutoImport({
      resolvers: [ElementPlusResolver()],
      imports: [
        "vue",
        "vue-router",
        "pinia"
      ],
      dts: true
    }),
    Components({
      resolvers: [ElementPlusResolver()],
      dts: true
    })
  ],
  // 设置基础URL
  base: "/",
  resolve: {
    alias: {
      "@": resolve(__vite_injected_original_dirname, "src"),
      "element-plus/es/components/chart/style/css": "element-plus/es/components/chart/style",
      "element-plus/es/components/line/style/css": "element-plus/es/components/line/style",
      "element-plus/es/components/bar/style/css": "element-plus/es/components/bar/style",
      "element-plus/es/components/x-axis/style/css": "element-plus/es/components/x-axis/style",
      "element-plus/es/components/y-axis/style/css": "element-plus/es/components/y-axis/style",
      "element-plus/es/components/tooltip/style/css": "element-plus/es/components/tooltip/style",
      "element-plus/es/components/legend/style/css": "element-plus/es/components/legend/style",
      "element-plus/es/components/loading-spinner/style/css": "element-plus/es/components/loading/style",
      "element-plus/es/components/base/style/css": "element-plus/theme-chalk/base.css",
      // FullCalendar CSS aliases
      "@fullcalendar/core/main.css": "https://cdn.jsdelivr.net/npm/@fullcalendar/core@6.1.19/main.min.css",
      "@fullcalendar/daygrid/main.css": "https://cdn.jsdelivr.net/npm/@fullcalendar/daygrid@6.1.19/main.min.css"
    }
  },
  css: {
    preprocessorOptions: {
      scss: {
        api: "modern-compiler"
        // 使用现代Sass编译器
      }
    }
  },
  server: {
    port: 3e3,
    host: "0.0.0.0",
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
      server.middlewares.use("/", history({
        index: "/index.html",
        disableDotRule: true,
        verbose: false,
        rewrites: [
          // 排除API路由
          { from: /^\/api\/.*$/, to: function(context) {
            return context.parsedUrl.pathname;
          } },
          { from: /^\/auth\/.*$/, to: function(context) {
            return context.parsedUrl.pathname;
          } },
          // 排除静态资源
          { from: /\.(js|css|png|jpg|jpeg|gif|svg|woff|woff2|ttf|eot|ico)$/, to: function(context) {
            return context.parsedUrl.pathname;
          } }
        ]
      }));
    },
    // 减少代理超时时间
    proxy: {
      "/api": {
        target: "http://localhost:8080",
        changeOrigin: true,
        timeout: 1e4,
        proxyTimeout: 1e4,
        secure: false,
        rewrite: (path) => path.replace(/^\/api/, ""),
        configure: (proxy, options) => {
          proxy.on("error", (err, req, res) => {
            console.log("proxy error", err);
          });
          proxy.on("proxyReq", (proxyReq, req, res) => {
            console.log("Sending Request to the Target:", req.method, req.url);
          });
          proxy.on("proxyRes", (proxyRes, req, res) => {
            console.log("Received Response from the Target:", proxyRes.statusCode, req.url);
          });
        }
      },
      "/auth": {
        target: "http://localhost:8080",
        changeOrigin: true,
        timeout: 1e4,
        proxyTimeout: 1e4,
        secure: false,
        rewrite: (path) => path.replace(/^\/auth/, "/api/v1/auth")
      }
    },
    // 启用CORS
    cors: true
  },
  build: {
    outDir: "dist",
    assetsDir: "assets",
    sourcemap: false,
    minify: "terser",
    chunkSizeWarningLimit: 1e3,
    rollupOptions: {
      output: {
        chunkFileNames: "js/[name]-[hash].js",
        entryFileNames: "js/[name]-[hash].js",
        assetFileNames: (assetInfo) => {
          const info = assetInfo.name.split(".");
          const extType = info[info.length - 1];
          if (/\.(mp4|webm|ogg|mp3|wav|flac|aac)$/.test(assetInfo.name)) {
            return `media/[name]-[hash].[ext]`;
          }
          if (/\.(png|jpe?g|gif|svg)$/.test(assetInfo.name)) {
            return `images/[name]-[hash].[ext]`;
          }
          if (/\.(woff2?|eot|ttf|otf)$/.test(assetInfo.name)) {
            return `fonts/[name]-[hash].[ext]`;
          }
          return `[ext]/[name]-[hash].[ext]`;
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
      "vue",
      "vue-router",
      "pinia",
      "axios",
      "element-plus",
      "dayjs",
      "echarts"
    ],
    // 强制预构建依赖
    force: false
  },
  // 启用esbuild优化
  esbuild: {
    target: "es2020",
    drop: ["console", "debugger"]
  }
});
export {
  vite_config_default as default
};
//# sourceMappingURL=data:application/json;base64,ewogICJ2ZXJzaW9uIjogMywKICAic291cmNlcyI6IFsidml0ZS5jb25maWcuanMiXSwKICAic291cmNlc0NvbnRlbnQiOiBbImNvbnN0IF9fdml0ZV9pbmplY3RlZF9vcmlnaW5hbF9kaXJuYW1lID0gXCIvU3lzdGVtL1ZvbHVtZXMvRGF0YS93ZWJjb2RlL3NlcnZpY2UtZWR0LXBsYXQvZnJvbnRlbmRcIjtjb25zdCBfX3ZpdGVfaW5qZWN0ZWRfb3JpZ2luYWxfZmlsZW5hbWUgPSBcIi9TeXN0ZW0vVm9sdW1lcy9EYXRhL3dlYmNvZGUvc2VydmljZS1lZHQtcGxhdC9mcm9udGVuZC92aXRlLmNvbmZpZy5qc1wiO2NvbnN0IF9fdml0ZV9pbmplY3RlZF9vcmlnaW5hbF9pbXBvcnRfbWV0YV91cmwgPSBcImZpbGU6Ly8vU3lzdGVtL1ZvbHVtZXMvRGF0YS93ZWJjb2RlL3NlcnZpY2UtZWR0LXBsYXQvZnJvbnRlbmQvdml0ZS5jb25maWcuanNcIjtpbXBvcnQgeyBkZWZpbmVDb25maWcgfSBmcm9tICd2aXRlJ1xuaW1wb3J0IHZ1ZSBmcm9tICdAdml0ZWpzL3BsdWdpbi12dWUnXG5pbXBvcnQgeyByZXNvbHZlIH0gZnJvbSAncGF0aCdcbmltcG9ydCBBdXRvSW1wb3J0IGZyb20gJ3VucGx1Z2luLWF1dG8taW1wb3J0L3ZpdGUnXG5pbXBvcnQgQ29tcG9uZW50cyBmcm9tICd1bnBsdWdpbi12dWUtY29tcG9uZW50cy92aXRlJ1xuaW1wb3J0IHsgRWxlbWVudFBsdXNSZXNvbHZlciB9IGZyb20gJ3VucGx1Z2luLXZ1ZS1jb21wb25lbnRzL3Jlc29sdmVycydcbmltcG9ydCBoaXN0b3J5IGZyb20gJ2Nvbm5lY3QtaGlzdG9yeS1hcGktZmFsbGJhY2snXG5pbXBvcnQgZnMgZnJvbSAnZnMnXG5cbmV4cG9ydCBkZWZhdWx0IGRlZmluZUNvbmZpZyh7XG4gIHBsdWdpbnM6IFtcbiAgICB2dWUoKSxcbiAgICBBdXRvSW1wb3J0KHtcbiAgICAgIHJlc29sdmVyczogW0VsZW1lbnRQbHVzUmVzb2x2ZXIoKV0sXG4gICAgICBpbXBvcnRzOiBbXG4gICAgICAgICd2dWUnLFxuICAgICAgICAndnVlLXJvdXRlcicsXG4gICAgICAgICdwaW5pYSdcbiAgICAgIF0sXG4gICAgICBkdHM6IHRydWVcbiAgICB9KSxcbiAgICBDb21wb25lbnRzKHtcbiAgICAgIHJlc29sdmVyczogW0VsZW1lbnRQbHVzUmVzb2x2ZXIoKV0sXG4gICAgICBkdHM6IHRydWVcbiAgICB9KVxuICBdLFxuICAvLyBcdThCQkVcdTdGNkVcdTU3RkFcdTc4NDBVUkxcbiAgYmFzZTogJy8nLFxuICByZXNvbHZlOiB7XG4gICAgYWxpYXM6IHtcbiAgICAgICdAJzogcmVzb2x2ZShfX2Rpcm5hbWUsICdzcmMnKSxcbiAgICAgICdlbGVtZW50LXBsdXMvZXMvY29tcG9uZW50cy9jaGFydC9zdHlsZS9jc3MnOiAnZWxlbWVudC1wbHVzL2VzL2NvbXBvbmVudHMvY2hhcnQvc3R5bGUnLFxuICAgICAgJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL2xpbmUvc3R5bGUvY3NzJzogJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL2xpbmUvc3R5bGUnLFxuICAgICAgJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL2Jhci9zdHlsZS9jc3MnOiAnZWxlbWVudC1wbHVzL2VzL2NvbXBvbmVudHMvYmFyL3N0eWxlJyxcbiAgICAgICdlbGVtZW50LXBsdXMvZXMvY29tcG9uZW50cy94LWF4aXMvc3R5bGUvY3NzJzogJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL3gtYXhpcy9zdHlsZScsXG4gICAgICAnZWxlbWVudC1wbHVzL2VzL2NvbXBvbmVudHMveS1heGlzL3N0eWxlL2Nzcyc6ICdlbGVtZW50LXBsdXMvZXMvY29tcG9uZW50cy95LWF4aXMvc3R5bGUnLFxuICAgICAgJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL3Rvb2x0aXAvc3R5bGUvY3NzJzogJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL3Rvb2x0aXAvc3R5bGUnLFxuICAgICAgJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL2xlZ2VuZC9zdHlsZS9jc3MnOiAnZWxlbWVudC1wbHVzL2VzL2NvbXBvbmVudHMvbGVnZW5kL3N0eWxlJyxcbiAgICAgICdlbGVtZW50LXBsdXMvZXMvY29tcG9uZW50cy9sb2FkaW5nLXNwaW5uZXIvc3R5bGUvY3NzJzogJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL2xvYWRpbmcvc3R5bGUnLFxuICAgICAgJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL2Jhc2Uvc3R5bGUvY3NzJzogJ2VsZW1lbnQtcGx1cy90aGVtZS1jaGFsay9iYXNlLmNzcycsXG4gICAgICAvLyBGdWxsQ2FsZW5kYXIgQ1NTIGFsaWFzZXNcbiAgICAgICdAZnVsbGNhbGVuZGFyL2NvcmUvbWFpbi5jc3MnOiAnaHR0cHM6Ly9jZG4uanNkZWxpdnIubmV0L25wbS9AZnVsbGNhbGVuZGFyL2NvcmVANi4xLjE5L21haW4ubWluLmNzcycsXG4gICAgICAnQGZ1bGxjYWxlbmRhci9kYXlncmlkL21haW4uY3NzJzogJ2h0dHBzOi8vY2RuLmpzZGVsaXZyLm5ldC9ucG0vQGZ1bGxjYWxlbmRhci9kYXlncmlkQDYuMS4xOS9tYWluLm1pbi5jc3MnXG4gICAgfVxuICB9LFxuICBjc3M6IHtcbiAgICBwcmVwcm9jZXNzb3JPcHRpb25zOiB7XG4gICAgICBzY3NzOiB7XG4gICAgICAgIGFwaTogJ21vZGVybi1jb21waWxlcicgLy8gXHU0RjdGXHU3NTI4XHU3M0IwXHU0RUUzU2Fzc1x1N0YxNlx1OEJEMVx1NTY2OFxuICAgICAgfVxuICAgIH1cbiAgfSxcbiAgc2VydmVyOiB7XG4gICAgcG9ydDogMzAwMCxcbiAgICBob3N0OiAnMC4wLjAuMCcsXG4gICAgLy8gXHU1NDJGXHU3NTI4XHU3MEVEXHU5MUNEXHU4RjdEXG4gICAgaG1yOiB7XG4gICAgICBvdmVybGF5OiB0cnVlXG4gICAgfSxcbiAgICAvLyBcdTRGMThcdTUzMTZcdTVGMDBcdTUzRDFcdTY3MERcdTUyQTFcdTU2NjhcdTYwMjdcdTgwRkRcbiAgICBmczoge1xuICAgICAgc3RyaWN0OiBmYWxzZVxuICAgIH0sXG4gICAgLy8gXHU1RjAwXHU1M0QxXHU3M0FGXHU1ODgzXHU5MTREXHU3RjZFIC0gXHU2NTJGXHU2MzAxU1BBXHU4REVGXHU3NTMxXG4gICAgY29uZmlndXJlOiAoc2VydmVyKSA9PiB7XG4gICAgICBzZXJ2ZXIubWlkZGxld2FyZXMudXNlKCcvJywgaGlzdG9yeSh7XG4gICAgICAgIGluZGV4OiAnL2luZGV4Lmh0bWwnLFxuICAgICAgICBkaXNhYmxlRG90UnVsZTogdHJ1ZSxcbiAgICAgICAgdmVyYm9zZTogZmFsc2UsXG4gICAgICAgIHJld3JpdGVzOiBbXG4gICAgICAgICAgLy8gXHU2MzkyXHU5NjY0QVBJXHU4REVGXHU3NTMxXG4gICAgICAgICAgeyBmcm9tOiAvXlxcL2FwaVxcLy4qJC8sIHRvOiBmdW5jdGlvbihjb250ZXh0KSB7XG4gICAgICAgICAgICByZXR1cm4gY29udGV4dC5wYXJzZWRVcmwucGF0aG5hbWU7XG4gICAgICAgICAgfX0sXG4gICAgICAgICAgeyBmcm9tOiAvXlxcL2F1dGhcXC8uKiQvLCB0bzogZnVuY3Rpb24oY29udGV4dCkge1xuICAgICAgICAgICAgcmV0dXJuIGNvbnRleHQucGFyc2VkVXJsLnBhdGhuYW1lO1xuICAgICAgICAgIH19LFxuICAgICAgICAgIC8vIFx1NjM5Mlx1OTY2NFx1OTc1OVx1NjAwMVx1OEQ0NFx1NkU5MFxuICAgICAgICAgIHsgZnJvbTogL1xcLihqc3xjc3N8cG5nfGpwZ3xqcGVnfGdpZnxzdmd8d29mZnx3b2ZmMnx0dGZ8ZW90fGljbykkLywgdG86IGZ1bmN0aW9uKGNvbnRleHQpIHtcbiAgICAgICAgICAgIHJldHVybiBjb250ZXh0LnBhcnNlZFVybC5wYXRobmFtZTtcbiAgICAgICAgICB9fVxuICAgICAgICBdXG4gICAgICB9KSlcbiAgICB9LFxuXG4gICAgLy8gXHU1MUNGXHU1QzExXHU0RUUzXHU3NDA2XHU4RDg1XHU2NUY2XHU2NUY2XHU5NUY0XG4gICAgcHJveHk6IHtcbiAgICAgICcvYXBpJzoge1xuICAgICAgICB0YXJnZXQ6ICdodHRwOi8vbG9jYWxob3N0OjgwODAnLFxuICAgICAgICBjaGFuZ2VPcmlnaW46IHRydWUsXG4gICAgICAgIHRpbWVvdXQ6IDEwMDAwLFxuICAgICAgICBwcm94eVRpbWVvdXQ6IDEwMDAwLFxuICAgICAgICBzZWN1cmU6IGZhbHNlLFxuICAgICAgICByZXdyaXRlOiAocGF0aCkgPT4gcGF0aC5yZXBsYWNlKC9eXFwvYXBpLywgJycpLFxuICAgICAgICBjb25maWd1cmU6IChwcm94eSwgb3B0aW9ucykgPT4ge1xuICAgICAgICAgIHByb3h5Lm9uKCdlcnJvcicsIChlcnIsIHJlcSwgcmVzKSA9PiB7XG4gICAgICAgICAgICBjb25zb2xlLmxvZygncHJveHkgZXJyb3InLCBlcnIpO1xuICAgICAgICAgIH0pO1xuICAgICAgICAgIHByb3h5Lm9uKCdwcm94eVJlcScsIChwcm94eVJlcSwgcmVxLCByZXMpID0+IHtcbiAgICAgICAgICAgIGNvbnNvbGUubG9nKCdTZW5kaW5nIFJlcXVlc3QgdG8gdGhlIFRhcmdldDonLCByZXEubWV0aG9kLCByZXEudXJsKTtcbiAgICAgICAgICB9KTtcbiAgICAgICAgICBwcm94eS5vbigncHJveHlSZXMnLCAocHJveHlSZXMsIHJlcSwgcmVzKSA9PiB7XG4gICAgICAgICAgICBjb25zb2xlLmxvZygnUmVjZWl2ZWQgUmVzcG9uc2UgZnJvbSB0aGUgVGFyZ2V0OicsIHByb3h5UmVzLnN0YXR1c0NvZGUsIHJlcS51cmwpO1xuICAgICAgICAgIH0pO1xuICAgICAgICB9XG4gICAgICB9LFxuICAgICAgJy9hdXRoJzoge1xuICAgICAgICB0YXJnZXQ6ICdodHRwOi8vbG9jYWxob3N0OjgwODAnLFxuICAgICAgICBjaGFuZ2VPcmlnaW46IHRydWUsXG4gICAgICAgIHRpbWVvdXQ6IDEwMDAwLFxuICAgICAgICBwcm94eVRpbWVvdXQ6IDEwMDAwLFxuICAgICAgICBzZWN1cmU6IGZhbHNlLFxuICAgICAgICByZXdyaXRlOiAocGF0aCkgPT4gcGF0aC5yZXBsYWNlKC9eXFwvYXV0aC8sICcvYXBpL3YxL2F1dGgnKVxuICAgICAgfVxuICAgIH0sXG4gICAgLy8gXHU1NDJGXHU3NTI4Q09SU1xuICAgIGNvcnM6IHRydWVcbiAgfSxcbiAgYnVpbGQ6IHtcbiAgICBvdXREaXI6ICdkaXN0JyxcbiAgICBhc3NldHNEaXI6ICdhc3NldHMnLFxuICAgIHNvdXJjZW1hcDogZmFsc2UsXG4gICAgbWluaWZ5OiAndGVyc2VyJyxcbiAgICBjaHVua1NpemVXYXJuaW5nTGltaXQ6IDEwMDAsXG4gICAgcm9sbHVwT3B0aW9uczoge1xuICAgICAgb3V0cHV0OiB7XG4gICAgICAgIGNodW5rRmlsZU5hbWVzOiAnanMvW25hbWVdLVtoYXNoXS5qcycsXG4gICAgICAgIGVudHJ5RmlsZU5hbWVzOiAnanMvW25hbWVdLVtoYXNoXS5qcycsXG4gICAgICAgIGFzc2V0RmlsZU5hbWVzOiAoYXNzZXRJbmZvKSA9PiB7XG4gICAgICAgICAgY29uc3QgaW5mbyA9IGFzc2V0SW5mby5uYW1lLnNwbGl0KCcuJylcbiAgICAgICAgICBjb25zdCBleHRUeXBlID0gaW5mb1tpbmZvLmxlbmd0aCAtIDFdXG4gICAgICAgICAgaWYgKC9cXC4obXA0fHdlYm18b2dnfG1wM3x3YXZ8ZmxhY3xhYWMpJC8udGVzdChhc3NldEluZm8ubmFtZSkpIHtcbiAgICAgICAgICAgIHJldHVybiBgbWVkaWEvW25hbWVdLVtoYXNoXS5bZXh0XWBcbiAgICAgICAgICB9XG4gICAgICAgICAgaWYgKC9cXC4ocG5nfGpwZT9nfGdpZnxzdmcpJC8udGVzdChhc3NldEluZm8ubmFtZSkpIHtcbiAgICAgICAgICAgIHJldHVybiBgaW1hZ2VzL1tuYW1lXS1baGFzaF0uW2V4dF1gXG4gICAgICAgICAgfVxuICAgICAgICAgIGlmICgvXFwuKHdvZmYyP3xlb3R8dHRmfG90ZikkLy50ZXN0KGFzc2V0SW5mby5uYW1lKSkge1xuICAgICAgICAgICAgcmV0dXJuIGBmb250cy9bbmFtZV0tW2hhc2hdLltleHRdYFxuICAgICAgICAgIH1cbiAgICAgICAgICByZXR1cm4gYFtleHRdL1tuYW1lXS1baGFzaF0uW2V4dF1gXG4gICAgICAgIH1cbiAgICAgIH1cbiAgICB9LFxuICAgIHRlcnNlck9wdGlvbnM6IHtcbiAgICAgIGNvbXByZXNzOiB7XG4gICAgICAgIGRyb3BfY29uc29sZTogdHJ1ZSxcbiAgICAgICAgZHJvcF9kZWJ1Z2dlcjogdHJ1ZVxuICAgICAgfVxuICAgIH1cbiAgfSxcbiAgb3B0aW1pemVEZXBzOiB7XG4gICAgaW5jbHVkZTogW1xuICAgICAgJ3Z1ZScsXG4gICAgICAndnVlLXJvdXRlcicsXG4gICAgICAncGluaWEnLFxuICAgICAgJ2F4aW9zJyxcbiAgICAgICdlbGVtZW50LXBsdXMnLFxuICAgICAgJ2RheWpzJyxcbiAgICAgICdlY2hhcnRzJ1xuICAgIF0sXG4gICAgLy8gXHU1RjNBXHU1MjM2XHU5ODg0XHU2Nzg0XHU1RUZBXHU0RjlEXHU4RDU2XG4gICAgZm9yY2U6IGZhbHNlXG4gIH0sXG4gIC8vIFx1NTQyRlx1NzUyOGVzYnVpbGRcdTRGMThcdTUzMTZcbiAgZXNidWlsZDoge1xuICAgIHRhcmdldDogJ2VzMjAyMCcsXG4gICAgZHJvcDogWydjb25zb2xlJywgJ2RlYnVnZ2VyJ11cbiAgfVxufSkiXSwKICAibWFwcGluZ3MiOiAiO0FBQW9WLFNBQVMsb0JBQW9CO0FBQ2pYLE9BQU8sU0FBUztBQUNoQixTQUFTLGVBQWU7QUFDeEIsT0FBTyxnQkFBZ0I7QUFDdkIsT0FBTyxnQkFBZ0I7QUFDdkIsU0FBUywyQkFBMkI7QUFDcEMsT0FBTyxhQUFhO0FBTnBCLElBQU0sbUNBQW1DO0FBU3pDLElBQU8sc0JBQVEsYUFBYTtBQUFBLEVBQzFCLFNBQVM7QUFBQSxJQUNQLElBQUk7QUFBQSxJQUNKLFdBQVc7QUFBQSxNQUNULFdBQVcsQ0FBQyxvQkFBb0IsQ0FBQztBQUFBLE1BQ2pDLFNBQVM7QUFBQSxRQUNQO0FBQUEsUUFDQTtBQUFBLFFBQ0E7QUFBQSxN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
