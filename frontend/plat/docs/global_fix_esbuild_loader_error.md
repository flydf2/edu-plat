# esbuild Loader 错误修复文档

## 问题概述
在 Vite 构建过程中出现了 esbuild 转换错误：
`[plugin:vite:esbuild] Transform failed with 1 error: /System/Volumes/Data/webcode/service-edt-plat/frontend/node_modules/esbuild/lib/main.js:247:29: ERROR: "loader" must be a string`

## 原因分析
错误原因是在 `vite.config.js` 文件中，esbuild 配置使用了不正确的属性名。esbuild 要求：
- 当使用字符串形式时，使用 `loader` 属性
- 当使用对象形式配置多个文件类型时，应该使用 `loaders` 属性(复数形式)

我们的配置中错误地使用了 `loader` 属性来定义对象形式的加载器配置。

## 解决方案
将 `vite.config.js` 文件中的 `loader` 属性修改为 `loaders`：

```javascript
// 修改前
esbuild: {
  loader: { 
    '.js': 'jsx',
    '.vue': 'jsx'
  },
  target: 'es2020',
  drop: ['console', 'debugger']
}

// 修改后
esbuild: {
  loaders: { 
    '.js': 'jsx',
    '.vue': 'jsx'
  },
  target: 'es2020',
  drop: ['console', 'debugger']
}
```

## 修复结果
修改后，esbuild 将正确识别加载器配置，不再出现 "loader must be a string" 错误。

## 相关文件路径
- 修改文件: `/System/Volumes/Data/webcode/service-edt-plat/frontend/vite.config.js`
- 本修复文档: `/System/Volumes/Data/webcode/service-edt-plat/frontend/docs/global_fix_esbuild_loader_error.md`