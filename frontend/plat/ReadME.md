# 家教平台前端应用 (EDT Platform Frontend)

[![Vue Version](https://img.shields.io/badge/Vue-3.3.8+-green.svg)](https://vuejs.org)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.2.2+-blue.svg)](https://www.typescriptlang.org)
[![Element Plus](https://img.shields.io/badge/Element%20Plus-2.4.4+-orange.svg)](https://element-plus.org)
[![Vite](https://img.shields.io/badge/Vite-5.0.4+-purple.svg)](https://vitejs.dev)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## 📖 项目简介

家教平台前端应用是基于Vue 3 + TypeScript + Element Plus构建的现代化单页应用(SPA)，采用组件化架构设计，提供完整的家教服务平台用户界面。支持学生、教师、管理员三种角色，涵盖课程管理、订单处理、即时通讯、文件管理等核心功能。

## 🏗️ 前端架构设计

### 整体架构图
```
┌─────────────────────────────────────────────────────────────┐
│                    前端应用层 (Frontend Layer)               │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │  用户界面   │  │  业务逻辑   │  │  数据管理   │        │
│  │   (Views)   │  │ (Composables)│  │   (Store)   │        │
│  └─────────────┘  └─────────────┘  └─────────────┘        │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │  路由管理   │  │  组件库     │  │  工具函数   │        │
│  │  (Router)   │  │(Components) │  │  (Utils)    │        │
│  └─────────────┘  └─────────────┘  └─────────────┘        │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │  HTTP客户端 │  │  状态管理   │  │  类型定义   │        │
│  │   (Axios)   │  │  (Pinia)    │  │  (Types)    │        │
│  └─────────────┘  └─────────────┘  └─────────────┘        │
├─────────────────────────────────────────────────────────────┤
│                    构建工具层 (Build Tools)                 │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │    Vite     │  │ TypeScript  │  │   ESLint    │        │
│  │   (Dev)     │  │  (Compiler) │  │  (Linter)   │        │
│  └─────────────┘  └─────────────┘  └─────────────┘        │
└─────────────────────────────────────────────────────────────┘
```

### 架构特点
- **组件化设计**: 基于Vue 3 Composition API的组件化架构
- **类型安全**: 全面使用TypeScript提供类型安全保障
- **状态管理**: 使用Pinia进行集中式状态管理
- **路由管理**: Vue Router 4支持动态路由和权限控制
- **模块化**: 按功能模块组织代码，高内聚低耦合

## 🚀 技术栈详解

### 核心框架
| 技术 | 版本 | 用途 | 说明 |
|------|------|------|------|
| **Vue 3** | 3.3.8+ | 前端框架 | 使用Composition API，支持Tree-shaking |
| **TypeScript** | 5.2.2+ | 类型系统 | 提供类型安全，支持ES2020特性 |
| **Vite** | 5.0.4+ | 构建工具 | 快速开发服务器，热模块替换 |

### UI组件库
| 技术 | 版本 | 用途 | 说明 |
|------|------|------|------|
| **Element Plus** | 2.4.4+ | UI组件库 | 基于Vue 3的企业级组件库 |
| **Element Plus Icons** | 2.1.0+ | 图标库 | 丰富的图标组件集合 |
| **SCSS** | 1.69.5+ | 样式预处理器 | 支持变量、嵌套、混入等特性 |

### 状态管理与路由
| 技术 | 版本 | 用途 | 说明 |
|------|------|------|------|
| **Pinia** | 2.1.7+ | 状态管理 | Vue 3官方推荐的状态管理库 |
| **Pinia PersistedState** | 3.2.0+ | 状态持久化 | 支持状态持久化到localStorage |
| **Vue Router** | 4.2.5+ | 路由管理 | 支持动态路由和权限控制 |

### 数据交互
| 技术 | 版本 | 用途 | 说明 |
|------|------|------|------|
| **Axios** | 1.6.2+ | HTTP客户端 | 支持请求拦截和响应拦截 |
| **Socket.io Client** | 4.7.4+ | WebSocket客户端 | 支持实时通信功能 |

### 功能增强库
| 技术 | 版本 | 用途 | 说明 |
|------|------|------|------|
| **ECharts** | 5.4.3+ | 图表库 | 支持多种图表类型 |
| **Vue ECharts** | 6.6.1+ | Vue图表组件 | ECharts的Vue封装 |
| **FullCalendar** | 5.11.5+ | 日历组件 | 支持日程管理和时间安排 |
| **Vue Quill** | 1.2.0+ | 富文本编辑器 | 支持富文本内容编辑 |
| **Marked** | 16.2.0+ | Markdown解析 | 支持Markdown内容渲染 |
| **Day.js** | 1.11.10+ | 日期处理 | 轻量级日期处理库 |

### 开发工具
| 技术 | 版本 | 用途 | 说明 |
|------|------|------|------|
| **ESLint** | 8.54.0+ | 代码检查 | 支持Vue和TypeScript规则 |
| **Prettier** | 3.1.0+ | 代码格式化 | 统一的代码风格 |
| **Vitest** | 0.34.6+ | 单元测试 | 基于Vite的测试框架 |
| **Cypress** | 13.6.1+ | E2E测试 | 端到端测试框架 |

## 📁 项目结构

```
frontend/
├── 📁 src/                          # 源代码目录
│   ├── 📁 api/                      # API接口定义
│   │   ├── 📁 auth/                 # 认证相关API
│   │   ├── 📁 course/               # 课程相关API
│   │   ├── 📁 user/                 # 用户相关API
│   │   ├── 📁 order/                # 订单相关API
│   │   └── 📁 common/               # 通用API
│   ├── 📁 assets/                   # 静态资源
│   │   ├── 📁 images/               # 图片资源
│   │   ├── 📁 icons/                # 图标资源
│   │   └── 📁 styles/               # 样式文件
│   │       ├── global.scss          # 全局样式
│   │       ├── variables.scss       # SCSS变量
│   │       └── mixins.scss          # SCSS混入
│   ├── 📁 components/               # 通用组件
│   │   ├── 📁 common/               # 基础组件
│   │   ├── 📁 business/             # 业务组件
│   │   └── 📁 layout/               # 布局组件
│   ├── 📁 composables/              # 组合式函数
│   │   ├── useAuth.ts               # 认证相关逻辑
│   │   ├── useUser.ts               # 用户相关逻辑
│   │   └── useApi.ts                # API调用逻辑
│   ├── 📁 config/                   # 配置文件
│   │   ├── api.config.ts            # API配置
│   │   ├── app.config.ts            # 应用配置
│   │   └── constants.ts             # 常量定义
│   ├── 📁 directives/               # 自定义指令
│   ├── 📁 hooks/                    # 自定义Hooks
│   ├── 📁 layout/                   # 布局组件
│   │   ├── DynamicLayout.vue        # 动态布局组件
│   │   ├── AdminLayout.vue          # 管理员布局
│   │   ├── TeacherLayout.vue        # 教师布局
│   │   └── StudentLayout.vue        # 学生布局
│   ├── 📁 plugins/                  # 插件配置
│   ├── 📁 router/                   # 路由配置
│   │   ├── index.ts                 # 主路由配置
│   │   ├── student.ts               # 学生路由
│   │   ├── teacher.ts               # 教师路由
│   │   └── admin.ts                 # 管理员路由
│   ├── 📁 store/                    # 状态管理
│   │   ├── index.ts                 # 主状态配置
│   │   ├── modules/                 # 状态模块
│   │   │   ├── auth.ts              # 认证状态
│   │   │   ├── user.ts              # 用户状态
│   │   │   └── app.ts               # 应用状态
│   │   └── types.ts                 # 状态类型定义
│   ├── 📁 types/                    # TypeScript类型定义
│   │   ├── api.types.ts             # API相关类型
│   │   ├── user.types.ts            # 用户相关类型
│   │   ├── course.types.ts          # 课程相关类型
│   │   └── common.types.ts          # 通用类型
│   ├── 📁 utils/                    # 工具函数
│   │   ├── request.ts               # HTTP请求封装
│   │   ├── auth.ts                  # 认证工具
│   │   ├── storage.ts               # 存储工具
│   │   └── common.ts                # 通用工具
│   ├── 📁 views/                    # 页面组件
│   │   ├── 📁 admin/                # 管理员页面
│   │   ├── 📁 teacher/              # 教师页面
│   │   ├── 📁 student/              # 学生页面
│   │   ├── 📁 common/               # 通用页面
│   │   ├── 📁 auth/                 # 认证页面
│   │   ├── 📁 course/               # 课程页面
│   │   ├── 📁 order/                # 订单页面
│   │   ├── 📁 message/              # 消息页面
│   │   ├── 📁 news/                 # 新闻页面
│   │   ├── 📁 notice/               # 通知页面
│   │   ├── 📁 task/                 # 任务页面
│   │   ├── 📁 reminder/             # 提醒页面
│   │   ├── 📁 relation/             # 关系页面
│   │   ├── 📁 like/                 # 点赞页面
│   │   ├── 📁 collect/              # 收藏页面
│   │   └── 📁 work/                 # 工作页面
│   ├── App.vue                      # 根组件
│   ├── main.ts                      # 应用入口
│   └── env.d.ts                     # 环境类型声明
├── 📁 public/                       # 公共资源
├── 📁 tests/                        # 测试文件
│   ├── 📁 unit/                     # 单元测试
│   └── 📁 e2e/                      # 端到端测试
├── 📁 docs/                         # 文档目录
├── 📁 scripts/                      # 脚本文件
├── package.json                      # 项目依赖配置
├── vite.config.js                    # Vite构建配置
├── tsconfig.json                     # TypeScript配置
├── .eslintrc.js                      # ESLint配置
├── .prettierrc                       # Prettier配置
└── README.md                         # 项目说明文档
```

## 🎯 核心功能模块

### 1. 用户认证模块
- **登录/注册**: 支持多种登录方式
- **权限控制**: 基于角色的访问控制(RBAC)
- **会话管理**: JWT token管理和刷新
- **用户信息**: 个人信息管理和修改

### 2. 课程管理模块
- **课程浏览**: 课程列表和搜索
- **课程详情**: 课程信息和评价
- **在线学习**: 课程内容学习
- **学习进度**: 学习记录和统计

### 3. 订单管理模块
- **订单创建**: 课程购买和预约
- **订单跟踪**: 订单状态管理
- **支付集成**: 多种支付方式
- **退款处理**: 退款申请和审核

### 4. 即时通讯模块
- **实时聊天**: WebSocket实时通信
- **消息管理**: 消息历史记录
- **通知系统**: 系统通知和提醒
- **群组管理**: 聊天群组功能

### 5. 文件管理模块
- **文件上传**: 支持多种文件格式
- **图片处理**: 图片压缩和裁剪
- **文档预览**: 在线文档查看
- **存储管理**: 文件存储和删除

### 6. 数据分析模块
- **学习统计**: 学习数据可视化
- **用户行为**: 用户行为分析
- **业务报表**: 业务数据统计
- **图表展示**: ECharts图表组件

## 🚀 快速开始

### 环境要求
- **Node.js**: 16.0.0+
- **npm**: 8.0.0+
- **Git**: 最新版本

### 1. 克隆项目
```bash
git clone https://github.com/your-org/service-edt-plat.git
cd service-edt-plat/frontend
```

### 2. 安装依赖
```bash
npm install
# 或者使用yarn
yarn install
```

### 3. 启动开发服务器
```bash
# 开发模式
npm run dev

# 快速启动（强制刷新）
npm run dev:fast

# 调试模式
npm run dev:debug
```

### 4. 构建生产版本
```bash
# 构建
npm run build

# 预览构建结果
npm run preview
```

## 🔧 开发配置

### 开发服务器配置
- **端口**: 3000
- **主机**: 0.0.0.0 (支持局域网访问)
- **热重载**: 启用HMR
- **代理**: 配置API代理到后端服务

### TypeScript配置
- **目标**: ES2020
- **模块**: ESNext
- **严格模式**: 启用所有严格检查
- **路径别名**: 支持@指向src目录

### 代码质量工具
- **ESLint**: 代码规范和错误检查
- **Prettier**: 代码格式化
- **TypeScript**: 类型检查

## 📚 开发指南

### 组件开发规范
1. **命名规范**: 使用PascalCase命名组件
2. **文件组织**: 按功能模块组织组件
3. **Props定义**: 使用TypeScript定义Props类型
4. **事件处理**: 使用emit定义组件事件

### 状态管理规范
1. **Store设计**: 按业务模块设计Store
2. **类型定义**: 为Store状态定义TypeScript类型
3. **持久化**: 重要状态使用持久化插件
4. **异步操作**: 使用actions处理异步逻辑

### API调用规范
1. **接口封装**: 在api目录下封装接口
2. **错误处理**: 统一的错误处理机制
3. **请求拦截**: 自动添加认证信息
4. **响应拦截**: 统一的响应数据处理

### 样式开发规范
1. **SCSS使用**: 充分利用SCSS特性
2. **变量管理**: 使用CSS变量管理主题
3. **组件样式**: 组件样式使用scoped
4. **响应式设计**: 支持移动端和桌面端

## 🧪 测试指南

### 单元测试
```bash
# 运行所有测试
npm run test

# 运行测试并生成覆盖率报告
npm run test:coverage

# 运行测试UI
npm run test:ui
```

### 端到端测试
```bash
# 启动Cypress
npm run test:e2e
```

### 代码质量检查
```bash
# 代码检查
npm run lint

# 自动修复
npm run lint:fix

# 代码格式化
npm run format

# 类型检查
npm run type-check
```

## 🚀 部署指南

### 开发环境部署
```bash
# 启动开发服务器
npm run dev
```

### 生产环境部署
```bash
# 构建生产版本
npm run build

# 部署到Web服务器
# 将dist目录内容部署到Web服务器根目录
```

### Docker部署
```dockerfile
# Dockerfile示例
FROM nginx:alpine
COPY dist/ /usr/share/nginx/html/
COPY nginx.conf /etc/nginx/nginx.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

## 📊 性能优化

### 构建优化
- **代码分割**: 按路由和组件分割代码
- **Tree Shaking**: 移除未使用的代码
- **压缩优化**: 使用Terser压缩代码
- **缓存策略**: 合理的缓存策略

### 运行时优化
- **懒加载**: 路由和组件懒加载
- **虚拟滚动**: 长列表使用虚拟滚动
- **图片优化**: 图片懒加载和压缩
- **内存管理**: 及时清理事件监听器

## 🔍 调试工具

### 开发工具
- **Vue DevTools**: Vue组件调试
- **Redux DevTools**: 状态管理调试
- **Network**: 网络请求调试
- **Console**: 控制台日志

### 性能监控
- **Lighthouse**: 性能评分
- **Web Vitals**: 核心Web指标
- **Performance**: 性能分析
- **Memory**: 内存使用分析

## 🤝 贡献指南

### 开发流程
1. Fork项目
2. 创建功能分支
3. 提交代码更改
4. 创建Pull Request

### 代码规范
- 遵循ESLint和Prettier配置
- 使用TypeScript编写代码
- 添加必要的注释和文档
- 编写单元测试

## 📄 许可证

本项目采用MIT许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 📞 联系我们

- **项目维护者**: EDT Platform Team
- **邮箱**: support@edt-platform.com
- **项目地址**: https://github.com/your-org/service-edt-plat

## 🙏 致谢

感谢所有为这个项目做出贡献的开发者和用户。

---

**注意**: 这是一个持续开发中的项目，某些功能可能仍在开发中。如有问题或建议，请提交Issue或联系开发团队。