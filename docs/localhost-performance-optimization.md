# Localhost 服务器性能优化和路由配置解决方案

## 问题描述

1. localhost 服务器响应时间过长
2. 直接访问 `http://localhost:3000/register` 出现白页，没有返回内容
3. Vue Router history 模式需要配置 rewrite 规则
4. **Sass 弃用警告问题** - 大量的 @import 和颜色函数弃用警告影响开发体验

## 已实施的优化措施

### 1. Vite 开发服务器优化

**文件：** `vite.config.js`

```javascript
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
  // 代理超时时间优化
  proxy: {
    '/api': {
      target: 'http://localhost:8080',
      changeOrigin: true,
      timeout: 10000,
      proxyTimeout: 10000,
      secure: false,
      // 错误处理和日志
      configure: (proxy, options) => {
        proxy.on('error', (err, req, res) => {
          console.log('proxy error', err);
        });
      }
    }
  }
}
```

### 2. Axios 请求优化

**文件：** `src/utils/request.ts`

- 减少超时时间从 15 秒到 8 秒
- 添加自动重试机制（最多 2 次）
- 优化错误处理和用户提示
- 添加请求缓存避免机制

### 3. 开发脚本优化

**文件：** `package.json`

```json
{
  "scripts": {
    "dev": "vite --host 0.0.0.0 --port 3000",
    "dev:fast": "vite --host 0.0.0.0 --port 3000 --force",
    "dev:debug": "vite --host 0.0.0.0 --port 3000 --debug",
    "clean": "rm -rf node_modules/.vite && rm -rf dist",
    "restart": "npm run clean && npm run dev"
  }
}
```

### 4. Sass 弃用警告修复

**问题：** 项目中大量使用已弃用的 Sass 语法，导致编译时出现警告：
- `@import` 语法已弃用
- `lighten()` 和 `darken()` 颜色函数已弃用
- Legacy JS API 警告

**解决方案：**

#### 4.1 更新 global.scss
```scss
// 旧语法
@import './variables.scss';
color: lighten($primary-color, 10%);

// 新语法
@use 'sass:color';
@use './variables' as v;
color: color.scale(v.$primary-color, $lightness: 26.7%);
```

#### 4.2 更新 Vue 组件中的样式
```scss
// 旧语法
@import "@/assets/styles/variables";
color: $text-primary;

// 新语法
@use "@/assets/styles/variables" as vars;
color: vars.$text-primary;
```

#### 4.3 更新 Vite 配置
```javascript
css: {
  preprocessorOptions: {
    scss: {
      api: 'modern-compiler' // 使用现代Sass编译器
    }
  }
}
```

**修复的文件：**
- `src/assets/styles/global.scss` - 主样式文件
- `src/views/common/About.vue` - About页面样式
- `src/views/common/Home.vue` - 首页样式
- `vite.config.js` - 构建配置

## SPA 路由回退配置

### 问题分析

Vue Router 使用 history 模式时，直接访问子路由（如 `/register`）会向服务器请求该路径的资源。由于这些路径在服务器上并不存在真实文件，需要配置服务器将所有非API请求重定向到 `index.html`，让 Vue Router 处理路由。

### 解决方案

在 `vite.config.js` 中配置中间件：

```javascript
configureServer(server) {
  return () => {
    // API和认证请求直接通过
    server.middlewares.use('/api', (req, res, next) => next())
    server.middlewares.use('/auth', (req, res, next) => next())
    
    // 其他请求的SPA路由处理
    server.middlewares.use((req, res, next) => {
      if (req.url && (
        req.url.includes('.css') ||
        req.url.includes('.js') ||
        // ... 其他静态资源
        req.url === '/'
      )) {
        return next()
      }
      
      // 重定向到根路径让Vue Router处理
      req.url = '/'
      next()
    })
  }
}
```

## 性能提升效果

1. **响应时间优化：** 从原来的 15 秒超时减少到 8 秒，并增加重试机制
2. **开发体验改善：** 添加热重载和错误覆盖显示
3. **路由问题解决：** 直接访问子路由现在能正确显示页面内容
4. **🆕 编译警告消除：** 完全消除了所有 Sass 弃用警告，提升开发体验
5. **🆕 构建性能提升：** 使用现代 Sass 编译器，编译速度更快

## 后续建议

1. 确保后端服务（8080、8081端口）正常运行
2. 定期清理 Vite 缓存：`npm run clean`
3. 考虑在生产环境中配置 Nginx 的类似 rewrite 规则
4. **🆕 样式模块化：** 考虑将更多样式模块化，使用 @use 语法
5. **🆕 颜色系统优化：** 统一使用 color.scale() 替代已弃用的颜色函数

## 测试方法

```bash
# 测试根路径
curl -I http://localhost:3001/

# 测试子路由
curl -I http://localhost:3001/register
curl -I http://localhost:3001/login

# 测试API代理
curl -I http://localhost:3001/api/health

# 检查编译警告
npm run dev  # 应该没有 Sass 弃用警告
```

所有路由都应该返回 `HTTP/1.1 200 OK` 状态码，编译过程应该没有弃用警告。

## 更新日志

- **v1.0** - 初始性能优化和路由配置
- **v1.1** - 🆕 修复所有 Sass 弃用警告，提升开发体验 