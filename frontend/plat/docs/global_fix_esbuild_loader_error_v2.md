# esbuild Loader 错误修复文档 (v2)

## 问题概述
在 Vite 构建过程中出现了 esbuild 转换错误：
`[plugin:vite:esbuild] Transform failed with 1 error: /System/Volumes/Data/webcode/service-edt-plat/frontend/node_modules/esbuild/lib/main.js:253:12: ERROR: Invalid option in transform() call: "loaders"`

## 原因分析
之前尝试将 `loader` 改为 `loaders` 仍然报错，因为 Vite 中正确配置 JSX 的方式不是直接在 esbuild 中设置 loaders，而是应该使用 `@vitejs/plugin-vue-jsx` 插件。

## 解决方案
1. 安装 `@vitejs/plugin-vue-jsx` 插件：
```bash
npm install @vitejs/plugin-vue-jsx --save-dev
```

2. 修改 `vite.config.js` 文件：
   - 导入插件
   - 在 plugins 数组中添加插件
   - 移除 esbuild 配置中的 loaders 选项

```javascript
// 修改前
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [
    vue(),
  ],
  esbuild: {
    loaders: { 
      '.js': 'jsx',
      '.vue': 'jsx'
    },
    target: 'es2020',
    drop: ['console', 'debugger']
  },
  // 其他配置...
})

// 修改后
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueJsx from '@vitejs/plugin-vue-jsx'

export default defineConfig({
  plugins: [
    vue(),
    vueJsx(),
  ],
  esbuild: {
    target: 'es2020',
    drop: ['console', 'debugger']
  },
  // 其他配置...
})
```

## 注意事项
安装过程中出现了 Node.js 版本警告：
```
npm warn EBADENGINE Unsupported engine {
npm warn EBADENGINE   package: '@vitejs/plugin-vue-jsx@5.0.1',
npm warn EBADENGINE   required: { node: '^20.19.0 || >=22.12.0' },
npm warn EBADENGINE   current: { node: 'v20.15.0', npm: '10.7.0' }
npm warn EBADENGINE }
```
当前 Node.js 版本 (v20.15.0) 低于插件要求的最低版本 (v20.19.0)。虽然插件可能仍然可以工作，但建议更新 Node.js 版本以避免潜在问题。

## 相关文件路径
- 修改文件: `/System/Volumes/Data/webcode/service-edt-plat/frontend/vite.config.js`
- 本修复文档: `/System/Volumes/Data/webcode/service-edt-plat/frontend/docs/global_fix_esbuild_loader_error_v2.md`