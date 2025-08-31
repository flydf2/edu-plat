# 家教平台直播客户端

基于Vue 3 + TypeScript + Element Plus构建的直播客户端应用。

## ✨ 功能特色

- 🎥 **高清直播观看** - 支持HLS、FLV多种格式
- 💬 **实时聊天互动** - WebSocket实时通信
- 🔐 **用户认证系统** - JWT认证，角色权限管理
- 📱 **响应式设计** - 适配PC、平板、手机
- 🎨 **现代化UI** - Element Plus组件库
- ⚡ **高性能** - Vite构建工具，快速开发体验

## 🏗️ 技术栈

- **前端框架**: Vue 3.3.8 + TypeScript
- **UI组件库**: Element Plus 2.4.4
- **状态管理**: Pinia 2.1.7
- **路由**: Vue Router 4.2.5
- **构建工具**: Vite 5.0.4
- **视频播放**: Video.js + HLS.js
- **实时通信**: Socket.IO Client
- **HTTP客户端**: Axios 1.6.2

## 🚀 快速开始

### 环境要求

- Node.js >= 16.0.0
- npm >= 8.0.0

### 安装依赖

```bash
npm install
```

### 配置环境

项目提供了完整的配置脚本，可以快速设置不同环境：

```bash
# 设置开发环境
./setup-config.sh dev

# 设置测试环境
./setup-config.sh test

# 设置生产环境
./setup-config.sh prod
```

### 验证配置

```bash
# 验证配置是否正确
./verify-config.sh
```

### 开发环境运行

```bash
# 使用启动脚本（推荐）
./start.sh

# 或直接运行
npm run dev

# 调试模式
npm run dev:debug

# 快速模式（强制重新构建）
npm run dev:fast
```

访问 http://localhost:3001

### 构建生产版本

```bash
npm run build
```

## 📁 项目结构

```
frontend-live/
├── src/
│   ├── api/           # API接口
│   │   ├── auth.ts    # 认证服务API
│   │   ├── live.ts    # 直播服务API
│   │   └── user.ts    # 用户服务API
│   ├── components/    # 公共组件
│   ├── config/        # 配置文件
│   │   ├── app.ts     # 应用配置
│   │   ├── constants.ts # 常量定义
│   │   └── index.ts   # 配置导出
│   ├── layout/        # 布局组件
│   ├── router/        # 路由配置
│   ├── store/         # 状态管理
│   ├── utils/         # 工具函数
│   ├── views/         # 页面组件
│   ├── App.vue        # 根组件
│   └── main.ts        # 入口文件
├── public/            # 静态资源
├── .env               # 通用环境变量
├── .env.development   # 开发环境变量
├── .env.production    # 生产环境变量
├── .env.template      # 环境变量模板
├── package.json       # 依赖配置
├── vite.config.js     # Vite配置
├── tsconfig.json      # TypeScript配置
├── Dockerfile         # Docker配置
├── nginx.conf         # Nginx配置
├── start.sh          # 启动脚本
├── setup-config.sh   # 配置脚本
├── verify-config.sh  # 验证脚本
├── CONFIG_FILES.md   # 配置文件说明
└── README.md         # 项目说明
```

## ⚙️ 配置说明

### 环境配置

项目使用多层环境配置：

- `.env` - 通用配置，所有环境都会加载
- `.env.development` - 开发环境配置
- `.env.production` - 生产环境配置
- `.env.local` - 本地覆盖配置（优先级最高）

### API服务配置

不同微服务的API域名配置：

**开发环境**:
- 直播服务: `http://localhost:8098/api/v1`
- 认证服务: `http://localhost:8080/api/v1`
- 用户服务: `http://localhost:8080/api/v1`

**生产环境**:
- 通过nginx反向代理，使用相对路径
- 直播服务: `/api/v1`
- 认证服务: `/api/v1`
- 用户服务: `/api/v1`

### 代理配置

开发环境下，API请求会被代理到相应的后端服务：

- `/api/live/*` → `http://localhost:8098/api/v1/*` (直播服务)
- `/api/auth/*` → `http://localhost:8080/api/v1/auth/*` (认证服务)
- `/api/user/*` → `http://localhost:8080/api/v1/users/*` (用户服务)
- `/hls/*` → `http://localhost:8080/hls/*` (HLS视频流)
- `/flv/*` → `http://localhost:8080/flv/*` (FLV视频流)

## 👥 用户角色

- **学生** - 观看直播、参与互动、查看回放
- **教师** - 创建直播、管理课程、推流直播
- **管理员** - 平台管理、用户管理、数据统计

## 🎯 主要页面

- `/live/home` - 直播首页
- `/live/room/:roomId` - 直播间观看
- `/live/create` - 创建直播（教师）
- `/live/manage` - 直播管理（教师）
- `/live/studio/:roomId` - 直播间管理（教师）
- `/auth/login` - 用户登录
- `/auth/register` - 用户注册

## 🛠️ 开发说明

### 代码规范

- 使用 ESLint + Prettier 进行代码格式化
- 组件命名采用 PascalCase
- 文件命名采用 kebab-case
- 遵循 Vue 3 Composition API 编写风格

### 样式规范

- 使用 SCSS 预处理器
- 采用 BEM 命名规范
- 响应式设计，移动端优先

### 配置文件说明

详细的配置文件说明请查看 [CONFIG_FILES.md](./CONFIG_FILES.md)

### 脚本命令

```bash
# 开发
npm run dev          # 启动开发服务器
npm run dev:debug    # 调试模式启动
npm run dev:fast     # 快速模式启动

# 构建
npm run build        # 构建生产版本
npm run preview      # 预览构建结果

# 代码质量
npm run lint         # 代码检查
npm run lint:fix     # 自动修复
npm run format       # 格式化代码
npm run type-check   # 类型检查

# 工具
npm run clean        # 清理缓存
npm run restart      # 清理并重启
./setup-config.sh    # 设置环境配置
./verify-config.sh   # 验证配置
./start.sh           # 启动脚本
```

## 📞 联系我们

如有问题，请联系开发团队：
- 邮箱: dev@edt-platform.com
- 项目地址: https://github.com/edt-platform/service-edt-plat

---

© 2024 家教平台. All rights reserved.