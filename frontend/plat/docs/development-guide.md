# 开发指南

## 快速开始

### 环境要求
- Node.js >= 16.0.0
- npm >= 8.0.0

### 安装依赖
```bash
npm install
```

### 启动开发服务器
```bash
npm run dev
```

### 构建生产版本
```bash
npm run build
```

## 开发规范

### 代码风格
- 使用 ESLint + Prettier 保证代码质量
- 遵循 Vue 3 官方风格指南
- 组件命名使用 PascalCase
- 文件命名使用 kebab-case

### Git 提交规范
- feat: 新功能
- fix: 修复bug
- docs: 文档更新
- style: 代码格式化
- refactor: 代码重构
- test: 测试相关
- chore: 构建或工具链相关

### 目录结构说明
请参考项目根目录的 `frontend-project-structure.md` 文档

## 常用命令

```bash
# 启动开发服务器
npm run dev

# 类型检查
npm run type-check

# 代码检查
npm run lint

# 代码格式化
npm run format

# 运行测试
npm run test

# 构建项目
npm run build

# 预览构建结果
npm run preview
```

## 开发流程

1. 创建功能分支
2. 开发功能
3. 编写测试
4. 代码审查
5. 合并到主分支

## 调试技巧

### Vue DevTools
安装 Vue DevTools 浏览器扩展进行调试

### 控制台调试
在开发环境下可以使用 `console.log` 进行调试

### 网络请求调试
使用浏览器开发者工具的网络面板查看API请求

## 性能优化

### 代码分割
使用路由懒加载和动态导入

### 图片优化
使用合适的图片格式和尺寸

### 缓存策略
合理配置浏览器缓存

## 常见问题

### Q: 如何解决端口冲突？
A: 修改 `vite.config.js` 中的 `server.port` 配置

### Q: 如何配置代理？
A: 在 `vite.config.js` 中的 `server.proxy` 进行配置

### Q: 如何添加新的环境变量？
A: 在 `.env` 文件中添加 `VITE_` 前缀的变量 