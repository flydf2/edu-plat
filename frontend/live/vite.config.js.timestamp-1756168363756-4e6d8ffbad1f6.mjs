// vite.config.js
import { defineConfig } from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend-live/node_modules/vite/dist/node/index.js";
import vue from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend-live/node_modules/@vitejs/plugin-vue/dist/index.mjs";
import { resolve } from "path";
import AutoImport from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend-live/node_modules/unplugin-auto-import/dist/vite.js";
import Components from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend-live/node_modules/unplugin-vue-components/dist/vite.mjs";
import { ElementPlusResolver } from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend-live/node_modules/unplugin-vue-components/dist/resolvers.mjs";
import history from "file:///System/Volumes/Data/webcode/service-edt-plat/frontend-live/node_modules/connect-history-api-fallback/lib/index.js";
var __vite_injected_original_dirname = "/System/Volumes/Data/webcode/service-edt-plat/frontend-live";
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
  base: "/",
  resolve: {
    alias: {
      "@": resolve(__vite_injected_original_dirname, "src"),
      "element-plus/es/components/tooltip/style": "element-plus/es/components/tooltip/style/index.mjs",
      "element-plus/es/components/tooltip/style/css": "element-plus/es/components/tooltip/style/css.mjs",
      "element-plus/es/components/loading/style": "element-plus/es/components/loading/style/index.mjs",
      "element-plus/es/components/loading/style/css": "element-plus/es/components/loading/style/css.mjs",
      "element-plus/es/components/base/style/css": "element-plus/theme-chalk/base.css"
    }
  },
  css: {
    preprocessorOptions: {
      scss: {
        api: "modern-compiler"
      }
    }
  },
  server: {
    port: 3001,
    host: "0.0.0.0",
    hmr: {
      overlay: true
    },
    fs: {
      strict: false
    },
    proxy: {
      // 代理到直播服务 API
      "/api/live": {
        target: "http://localhost:8098",
        changeOrigin: true,
        timeout: 1e4,
        proxyTimeout: 1e4,
        secure: false,
        rewrite: (path) => path.replace(/^\/api\/live/, "/api/v1")
      },
      // 代理到认证服务 API
      "/api/auth": {
        target: "http://localhost:8080",
        changeOrigin: true,
        timeout: 1e4,
        proxyTimeout: 1e4,
        secure: false,
        rewrite: (path) => path.replace(/^\/api\/auth/, "/api/v1/auth")
      },
      // 代理到用户服务 API
      "/api/user": {
        target: "http://localhost:8080",
        changeOrigin: true,
        timeout: 1e4,
        proxyTimeout: 1e4,
        secure: false,
        rewrite: (path) => path.replace(/^\/api\/user/, "/api/v1/users")
      },
      // 代理 HLS 视频流
      "/hls": {
        target: "http://localhost:8080",
        changeOrigin: true,
        timeout: 3e4,
        proxyTimeout: 3e4,
        secure: false
      },
      // 代理 FLV 视频流
      "/flv": {
        target: "http://localhost:8080",
        changeOrigin: true,
        timeout: 3e4,
        proxyTimeout: 3e4,
        secure: false
      }
    },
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
          if (/\.(mp4|webm|ogg|mp3|wav|flac|aac|m3u8|ts)$/.test(assetInfo.name)) {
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
      "hls.js",
      "video.js",
      "socket.io-client"
    ]
  },
  esbuild: {
    target: "es2020",
    drop: ["console", "debugger"]
  }
});
export {
  vite_config_default as default
};
//# sourceMappingURL=data:application/json;base64,ewogICJ2ZXJzaW9uIjogMywKICAic291cmNlcyI6IFsidml0ZS5jb25maWcuanMiXSwKICAic291cmNlc0NvbnRlbnQiOiBbImNvbnN0IF9fdml0ZV9pbmplY3RlZF9vcmlnaW5hbF9kaXJuYW1lID0gXCIvU3lzdGVtL1ZvbHVtZXMvRGF0YS93ZWJjb2RlL3NlcnZpY2UtZWR0LXBsYXQvZnJvbnRlbmQtbGl2ZVwiO2NvbnN0IF9fdml0ZV9pbmplY3RlZF9vcmlnaW5hbF9maWxlbmFtZSA9IFwiL1N5c3RlbS9Wb2x1bWVzL0RhdGEvd2ViY29kZS9zZXJ2aWNlLWVkdC1wbGF0L2Zyb250ZW5kLWxpdmUvdml0ZS5jb25maWcuanNcIjtjb25zdCBfX3ZpdGVfaW5qZWN0ZWRfb3JpZ2luYWxfaW1wb3J0X21ldGFfdXJsID0gXCJmaWxlOi8vL1N5c3RlbS9Wb2x1bWVzL0RhdGEvd2ViY29kZS9zZXJ2aWNlLWVkdC1wbGF0L2Zyb250ZW5kLWxpdmUvdml0ZS5jb25maWcuanNcIjtpbXBvcnQgeyBkZWZpbmVDb25maWcgfSBmcm9tICd2aXRlJ1xuaW1wb3J0IHZ1ZSBmcm9tICdAdml0ZWpzL3BsdWdpbi12dWUnXG5pbXBvcnQgeyByZXNvbHZlIH0gZnJvbSAncGF0aCdcbmltcG9ydCBBdXRvSW1wb3J0IGZyb20gJ3VucGx1Z2luLWF1dG8taW1wb3J0L3ZpdGUnXG5pbXBvcnQgQ29tcG9uZW50cyBmcm9tICd1bnBsdWdpbi12dWUtY29tcG9uZW50cy92aXRlJ1xuaW1wb3J0IHsgRWxlbWVudFBsdXNSZXNvbHZlciB9IGZyb20gJ3VucGx1Z2luLXZ1ZS1jb21wb25lbnRzL3Jlc29sdmVycydcbmltcG9ydCBoaXN0b3J5IGZyb20gJ2Nvbm5lY3QtaGlzdG9yeS1hcGktZmFsbGJhY2snXG5cbmV4cG9ydCBkZWZhdWx0IGRlZmluZUNvbmZpZyh7XG4gIHBsdWdpbnM6IFtcbiAgICB2dWUoKSxcbiAgICBBdXRvSW1wb3J0KHtcbiAgICAgIHJlc29sdmVyczogW0VsZW1lbnRQbHVzUmVzb2x2ZXIoKV0sXG4gICAgICBpbXBvcnRzOiBbXG4gICAgICAgICd2dWUnLFxuICAgICAgICAndnVlLXJvdXRlcicsXG4gICAgICAgICdwaW5pYSdcbiAgICAgIF0sXG4gICAgICBkdHM6IHRydWVcbiAgICB9KSxcbiAgICBDb21wb25lbnRzKHtcbiAgICAgIHJlc29sdmVyczogW0VsZW1lbnRQbHVzUmVzb2x2ZXIoKV0sXG4gICAgICBkdHM6IHRydWVcbiAgICB9KVxuICBdLFxuICBiYXNlOiAnLycsXG4gIHJlc29sdmU6IHtcbiAgICBhbGlhczoge1xuICAgICAgJ0AnOiByZXNvbHZlKF9fZGlybmFtZSwgJ3NyYycpLFxuICAgICAgJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL3Rvb2x0aXAvc3R5bGUnOiAnZWxlbWVudC1wbHVzL2VzL2NvbXBvbmVudHMvdG9vbHRpcC9zdHlsZS9pbmRleC5tanMnLFxuICAgICAgJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL3Rvb2x0aXAvc3R5bGUvY3NzJzogJ2VsZW1lbnQtcGx1cy9lcy9jb21wb25lbnRzL3Rvb2x0aXAvc3R5bGUvY3NzLm1qcycsXG4gICAgICAnZWxlbWVudC1wbHVzL2VzL2NvbXBvbmVudHMvbG9hZGluZy9zdHlsZSc6ICdlbGVtZW50LXBsdXMvZXMvY29tcG9uZW50cy9sb2FkaW5nL3N0eWxlL2luZGV4Lm1qcycsXG4gICAgICAnZWxlbWVudC1wbHVzL2VzL2NvbXBvbmVudHMvbG9hZGluZy9zdHlsZS9jc3MnOiAnZWxlbWVudC1wbHVzL2VzL2NvbXBvbmVudHMvbG9hZGluZy9zdHlsZS9jc3MubWpzJyxcbiAgICAgICdlbGVtZW50LXBsdXMvZXMvY29tcG9uZW50cy9iYXNlL3N0eWxlL2Nzcyc6ICdlbGVtZW50LXBsdXMvdGhlbWUtY2hhbGsvYmFzZS5jc3MnLFxuICAgIH1cbiAgfSxcbiAgY3NzOiB7XG4gICAgcHJlcHJvY2Vzc29yT3B0aW9uczoge1xuICAgICAgc2Nzczoge1xuICAgICAgICBhcGk6ICdtb2Rlcm4tY29tcGlsZXInXG4gICAgICB9XG4gICAgfVxuICB9LFxuICBzZXJ2ZXI6IHtcbiAgICBwb3J0OiAzMDAxLFxuICAgIGhvc3Q6ICcwLjAuMC4wJyxcbiAgICBobXI6IHtcbiAgICAgIG92ZXJsYXk6IHRydWVcbiAgICB9LFxuICAgIGZzOiB7XG4gICAgICBzdHJpY3Q6IGZhbHNlXG4gICAgfSxcbiAgICBwcm94eToge1xuICAgICAgLy8gXHU0RUUzXHU3NDA2XHU1MjMwXHU3NkY0XHU2NEFEXHU2NzBEXHU1MkExIEFQSVxuICAgICAgJy9hcGkvbGl2ZSc6IHtcbiAgICAgICAgdGFyZ2V0OiAnaHR0cDovL2xvY2FsaG9zdDo4MDk4JyxcbiAgICAgICAgY2hhbmdlT3JpZ2luOiB0cnVlLFxuICAgICAgICB0aW1lb3V0OiAxMDAwMCxcbiAgICAgICAgcHJveHlUaW1lb3V0OiAxMDAwMCxcbiAgICAgICAgc2VjdXJlOiBmYWxzZSxcbiAgICAgICAgcmV3cml0ZTogKHBhdGgpID0+IHBhdGgucmVwbGFjZSgvXlxcL2FwaVxcL2xpdmUvLCAnL2FwaS92MScpXG4gICAgICB9LFxuICAgICAgLy8gXHU0RUUzXHU3NDA2XHU1MjMwXHU4QkE0XHU4QkMxXHU2NzBEXHU1MkExIEFQSVxuICAgICAgJy9hcGkvYXV0aCc6IHtcbiAgICAgICAgdGFyZ2V0OiAnaHR0cDovL2xvY2FsaG9zdDo4MDgwJyxcbiAgICAgICAgY2hhbmdlT3JpZ2luOiB0cnVlLFxuICAgICAgICB0aW1lb3V0OiAxMDAwMCxcbiAgICAgICAgcHJveHlUaW1lb3V0OiAxMDAwMCxcbiAgICAgICAgc2VjdXJlOiBmYWxzZSxcbiAgICAgICAgcmV3cml0ZTogKHBhdGgpID0+IHBhdGgucmVwbGFjZSgvXlxcL2FwaVxcL2F1dGgvLCAnL2FwaS92MS9hdXRoJylcbiAgICAgIH0sXG4gICAgICAvLyBcdTRFRTNcdTc0MDZcdTUyMzBcdTc1MjhcdTYyMzdcdTY3MERcdTUyQTEgQVBJXG4gICAgICAnL2FwaS91c2VyJzoge1xuICAgICAgICB0YXJnZXQ6ICdodHRwOi8vbG9jYWxob3N0OjgwODAnLFxuICAgICAgICBjaGFuZ2VPcmlnaW46IHRydWUsXG4gICAgICAgIHRpbWVvdXQ6IDEwMDAwLFxuICAgICAgICBwcm94eVRpbWVvdXQ6IDEwMDAwLFxuICAgICAgICBzZWN1cmU6IGZhbHNlLFxuICAgICAgICByZXdyaXRlOiAocGF0aCkgPT4gcGF0aC5yZXBsYWNlKC9eXFwvYXBpXFwvdXNlci8sICcvYXBpL3YxL3VzZXJzJylcbiAgICAgIH0sXG4gICAgICAvLyBcdTRFRTNcdTc0MDYgSExTIFx1ODlDNlx1OTg5MVx1NkQ0MVxuICAgICAgJy9obHMnOiB7XG4gICAgICAgIHRhcmdldDogJ2h0dHA6Ly9sb2NhbGhvc3Q6ODA4MCcsXG4gICAgICAgIGNoYW5nZU9yaWdpbjogdHJ1ZSxcbiAgICAgICAgdGltZW91dDogMzAwMDAsXG4gICAgICAgIHByb3h5VGltZW91dDogMzAwMDAsXG4gICAgICAgIHNlY3VyZTogZmFsc2VcbiAgICAgIH0sXG4gICAgICAvLyBcdTRFRTNcdTc0MDYgRkxWIFx1ODlDNlx1OTg5MVx1NkQ0MVxuICAgICAgJy9mbHYnOiB7XG4gICAgICAgIHRhcmdldDogJ2h0dHA6Ly9sb2NhbGhvc3Q6ODA4MCcsXG4gICAgICAgIGNoYW5nZU9yaWdpbjogdHJ1ZSxcbiAgICAgICAgdGltZW91dDogMzAwMDAsXG4gICAgICAgIHByb3h5VGltZW91dDogMzAwMDAsXG4gICAgICAgIHNlY3VyZTogZmFsc2VcbiAgICAgIH1cbiAgICB9LFxuICAgIGNvcnM6IHRydWVcbiAgfSxcbiAgYnVpbGQ6IHtcbiAgICBvdXREaXI6ICdkaXN0JyxcbiAgICBhc3NldHNEaXI6ICdhc3NldHMnLFxuICAgIHNvdXJjZW1hcDogZmFsc2UsXG4gICAgbWluaWZ5OiAndGVyc2VyJyxcbiAgICBjaHVua1NpemVXYXJuaW5nTGltaXQ6IDEwMDAsXG4gICAgcm9sbHVwT3B0aW9uczoge1xuICAgICAgb3V0cHV0OiB7XG4gICAgICAgIGNodW5rRmlsZU5hbWVzOiAnanMvW25hbWVdLVtoYXNoXS5qcycsXG4gICAgICAgIGVudHJ5RmlsZU5hbWVzOiAnanMvW25hbWVdLVtoYXNoXS5qcycsXG4gICAgICAgIGFzc2V0RmlsZU5hbWVzOiAoYXNzZXRJbmZvKSA9PiB7XG4gICAgICAgICAgY29uc3QgaW5mbyA9IGFzc2V0SW5mby5uYW1lLnNwbGl0KCcuJylcbiAgICAgICAgICBjb25zdCBleHRUeXBlID0gaW5mb1tpbmZvLmxlbmd0aCAtIDFdXG4gICAgICAgICAgaWYgKC9cXC4obXA0fHdlYm18b2dnfG1wM3x3YXZ8ZmxhY3xhYWN8bTN1OHx0cykkLy50ZXN0KGFzc2V0SW5mby5uYW1lKSkge1xuICAgICAgICAgICAgcmV0dXJuIGBtZWRpYS9bbmFtZV0tW2hhc2hdLltleHRdYFxuICAgICAgICAgIH1cbiAgICAgICAgICBpZiAoL1xcLihwbmd8anBlP2d8Z2lmfHN2ZykkLy50ZXN0KGFzc2V0SW5mby5uYW1lKSkge1xuICAgICAgICAgICAgcmV0dXJuIGBpbWFnZXMvW25hbWVdLVtoYXNoXS5bZXh0XWBcbiAgICAgICAgICB9XG4gICAgICAgICAgaWYgKC9cXC4od29mZjI/fGVvdHx0dGZ8b3RmKSQvLnRlc3QoYXNzZXRJbmZvLm5hbWUpKSB7XG4gICAgICAgICAgICByZXR1cm4gYGZvbnRzL1tuYW1lXS1baGFzaF0uW2V4dF1gXG4gICAgICAgICAgfVxuICAgICAgICAgIHJldHVybiBgW2V4dF0vW25hbWVdLVtoYXNoXS5bZXh0XWBcbiAgICAgICAgfVxuICAgICAgfVxuICAgIH0sXG4gICAgdGVyc2VyT3B0aW9uczoge1xuICAgICAgY29tcHJlc3M6IHtcbiAgICAgICAgZHJvcF9jb25zb2xlOiB0cnVlLFxuICAgICAgICBkcm9wX2RlYnVnZ2VyOiB0cnVlXG4gICAgICB9XG4gICAgfVxuICB9LFxuICBvcHRpbWl6ZURlcHM6IHtcbiAgICBpbmNsdWRlOiBbXG4gICAgICAndnVlJyxcbiAgICAgICd2dWUtcm91dGVyJyxcbiAgICAgICdwaW5pYScsXG4gICAgICAnYXhpb3MnLFxuICAgICAgJ2VsZW1lbnQtcGx1cycsXG4gICAgICAnZGF5anMnLFxuICAgICAgJ2hscy5qcycsXG4gICAgICAndmlkZW8uanMnLFxuICAgICAgJ3NvY2tldC5pby1jbGllbnQnXG4gICAgXVxuICB9LFxuICBlc2J1aWxkOiB7XG4gICAgdGFyZ2V0OiAnZXMyMDIwJyxcbiAgICBkcm9wOiBbJ2NvbnNvbGUnLCAnZGVidWdnZXInXVxuICB9XG59KSJdLAogICJtYXBwaW5ncyI6ICI7QUFBbVcsU0FBUyxvQkFBb0I7QUFDaFksT0FBTyxTQUFTO0FBQ2hCLFNBQVMsZUFBZTtBQUN4QixPQUFPLGdCQUFnQjtBQUN2QixPQUFPLGdCQUFnQjtBQUN2QixTQUFTLDJCQUEyQjtBQUNwQyxPQUFPLGFBQWE7QUFOcEIsSUFBTSxtQ0FBbUM7QUFRekMsSUFBTyxzQkFBUSxhQUFhO0FBQUEsRUFDMUIsU0FBUztBQUFBLElBQ1AsSUFBSTtBQUFBLElBQ0osV0FBVztBQUFBLE1BQ1QsV0FBVyxDQUFDLG9CQUFvQixDQUFDO0FBQUEsTUFDakMsU0FBUztBQUFBLFFBQ1A7QUFBQSxRQUNBO0FBQUEsUUFDQTtBQUFBLE1BQ0Y7QUFBQSxNQUNBLEtBQUs7QUFBQSxJQUNQLENBQUM7QUFBQSxJQUNELFdBQVc7QUFBQSxNQUNULFdBQVcsQ0FBQyxvQkFBb0IsQ0FBQztBQUFBLE1BQ2pDLEtBQUs7QUFBQSxJQUNQLENBQUM7QUFBQSxFQUNIO0FBQUEsRUFDQSxNQUFNO0FBQUEsRUFDTixTQUFTO0FBQUEsSUFDUCxPQUFPO0FBQUEsTUFDTCxLQUFLLFFBQVEsa0NBQVcsS0FBSztBQUFBLE1BQzdCLDRDQUE0QztBQUFBLE1BQzVDLGdEQUFnRDtBQUFBLE1BQ2hELDRDQUE0QztBQUFBLE1BQzVDLGdEQUFnRDtBQUFBLE1BQ2hELDZDQUE2QztBQUFBLElBQy9DO0FBQUEsRUFDRjtBQUFBLEVBQ0EsS0FBSztBQUFBLElBQ0gscUJBQXFCO0FBQUEsTUFDbkIsTUFBTTtBQUFBLFFBQ0osS0FBSztBQUFBLE1BQ1A7QUFBQSxJQUNGO0FBQUEsRUFDRjtBQUFBLEVBQ0EsUUFBUTtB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
