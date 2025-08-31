# 家教平台前端开发计划

## 项目概述

本项目旨在开发家教平台的PC网站前端，基于Vue.js框架和Element UI组件库，为学生、教师和管理员提供完整的在线家教服务体验。

## 技术栈

### 核心框架
- **Vue.js 3.x**: 渐进式JavaScript框架
- **Vue Router 4.x**: 官方路由管理器
- **Vuex/Pinia**: 状态管理
- **TypeScript**: 类型安全的JavaScript超集

### UI组件库
- **Element Plus**: Vue 3专用的UI组件库
- **@element-plus/icons-vue**: Element Plus图标库

### 开发工具
- **Vite**: 前端构建工具
- **ESLint**: 代码质量检查
- **Prettier**: 代码格式化
- **Sass/SCSS**: CSS预处理器

### 网络请求
- **Axios**: HTTP客户端
- **Socket.io-client**: WebSocket通信（用于实时消息）

### 其他工具
- **Day.js**: 日期处理库
- **Echarts/Chart.js**: 数据图表
- **Vue3-print-nb**: 打印功能
- **File-saver**: 文件下载

## 项目架构

### 目录结构

```
frontend/
├── public/                          # 静态资源
│   ├── favicon.ico
│   └── index.html
├── src/
│   ├── api/                         # API接口
│   │   ├── auth.js                  # 认证相关接口
│   │   ├── user.js                  # 用户相关接口
│   │   ├── course.js                # 课程相关接口
│   │   ├── order.js                 # 订单相关接口
│   │   ├── payment.js               # 支付相关接口
│   │   └── request.js               # 请求拦截器配置
│   ├── assets/                      # 静态资源
│   │   ├── images/
│   │   ├── styles/
│   │   │   ├── global.scss          # 全局样式
│   │   │   ├── variables.scss       # SCSS变量
│   │   │   └── mixins.scss          # SCSS混入
│   │   └── fonts/
│   ├── components/                  # 公共组件
│   │   ├── Layout/                  # 布局组件
│   │   │   ├── Header.vue
│   │   │   ├── Sidebar.vue
│   │   │   ├── Footer.vue
│   │   │   └── Breadcrumb.vue
│   │   ├── Common/                  # 通用组件
│   │   │   ├── UploadAvatar.vue
│   │   │   ├── DataTable.vue
│   │   │   ├── SearchForm.vue
│   │   │   ├── StatusTag.vue
│   │   │   └── PaginationWrapper.vue
│   │   ├── Auth/                    # 认证组件
│   │   │   ├── LoginForm.vue
│   │   │   ├── RegisterForm.vue
│   │   │   └── CaptchaInput.vue
│   │   └── Charts/                  # 图表组件
│   │       ├── LineChart.vue
│   │       ├── BarChart.vue
│   │       └── PieChart.vue
│   ├── views/                       # 页面组件
│   │   ├── auth/                    # 认证页面
│   │   │   ├── Login.vue
│   │   │   └── Register.vue
│   │   ├── student/                 # 学生端页面
│   │   │   ├── Dashboard.vue
│   │   │   ├── CourseList.vue
│   │   │   ├── CourseDetail.vue
│   │   │   ├── OrderList.vue
│   │   │   ├── OrderDetail.vue
│   │   │   └── Profile.vue
│   │   ├── teacher/                 # 教师端页面
│   │   │   ├── Dashboard.vue
│   │   │   ├── CourseManage.vue
│   │   │   ├── StudentManage.vue
│   │   │   ├── EarningsReport.vue
│   │   │   ├── ProfileSetup.vue
│   │   │   └── Certification.vue
│   │   ├── admin/                   # 管理员页面
│   │   │   ├── Dashboard.vue
│   │   │   ├── UserManage.vue
│   │   │   ├── TeacherVerify.vue
│   │   │   ├── CourseManage.vue
│   │   │   ├── OrderManage.vue
│   │   │   └── Statistics.vue
│   │   └── common/                  # 公共页面
│   │       ├── Home.vue
│   │       ├── About.vue
│   │       ├── Contact.vue
│   │       └── NotFound.vue
│   ├── router/                      # 路由配置
│   │   ├── index.js                 # 主路由文件
│   │   ├── student.js               # 学生端路由
│   │   ├── teacher.js               # 教师端路由
│   │   └── admin.js                 # 管理员路由
│   ├── store/                       # 状态管理
│   │   ├── index.js                 # Vuex/Pinia配置
│   │   ├── modules/
│   │   │   ├── auth.js              # 认证状态
│   │   │   ├── user.js              # 用户状态
│   │   │   ├── course.js            # 课程状态
│   │   │   └── order.js             # 订单状态
│   │   └── types.js                 # 状态类型定义
│   ├── utils/                       # 工具函数
│   │   ├── auth.js                  # 认证工具
│   │   ├── request.js               # 请求配置
│   │   ├── storage.js               # 本地存储
│   │   ├── format.js                # 格式化工具
│   │   ├── validate.js              # 表单验证
│   │   └── constants.js             # 常量定义
│   ├── plugins/                     # 插件配置
│   │   ├── element-plus.js
│   │   └── axios.js
│   ├── App.vue                      # 根组件
│   └── main.js                      # 入口文件
├── tests/                           # 测试文件
│   ├── unit/
│   └── e2e/
├── .env                             # 环境变量
├── .env.development                 # 开发环境变量
├── .env.production                  # 生产环境变量
├── vite.config.js                   # Vite配置
├── package.json                     # 依赖配置
├── tsconfig.json                    # TypeScript配置
├── .eslintrc.js                     # ESLint配置
├── .prettierrc                      # Prettier配置
└── README.md                        # 项目说明
```

## 用户角色与页面规划

### 1. 公共页面

#### 首页 (Home)
- **功能**: 平台介绍、优质教师展示、热门课程推荐
- **组件**: Banner轮播、教师卡片、课程列表
- **API**: 获取推荐教师和课程

#### 登录页 (Login)
- **功能**: 用户登录、验证码验证
- **组件**: 登录表单、验证码输入
- **API**: `/api/v1/auth/login`, `/api/v1/auth/captcha`

#### 注册页 (Register)
- **功能**: 用户注册、角色选择
- **组件**: 注册表单、角色选择器
- **API**: `/users/register`

### 2. 学生端页面

#### 学生仪表板 (Student Dashboard)
- **功能**: 学习进度、课程安排、最新消息
- **组件**: 进度卡片、日历组件、消息列表
- **API**: 获取学生概览数据

#### 课程列表 (Course List)
- **功能**: 浏览所有课程、搜索筛选
- **组件**: 课程卡片、搜索表单、分页器
- **API**: `/teachers`, 课程搜索接口

#### 课程详情 (Course Detail)
- **功能**: 查看课程详情、教师信息、在线报名
- **组件**: 课程介绍、教师资料、报名表单
- **API**: `/teachers/{id}`, 报名接口

#### 订单管理 (Order Management)
- **功能**: 查看订单历史、订单状态跟踪
- **组件**: 订单列表、状态标签、详情弹窗
- **API**: 订单相关接口

#### 个人资料 (Student Profile)
- **功能**: 编辑个人信息、学习目标设置
- **组件**: 信息表单、头像上传
- **API**: `/students/{id}/profile`

### 3. 教师端页面

#### 教师仪表板 (Teacher Dashboard)
- **功能**: 收入统计、学生管理、课程安排
- **组件**: 统计图表、学生列表、日历
- **API**: 教师统计接口

#### 课程管理 (Course Management)
- **功能**: 创建课程、编辑课程信息
- **组件**: 课程表单、章节编辑器
- **API**: 课程CRUD接口

#### 学生管理 (Student Management)
- **功能**: 查看报名学生、学习进度跟踪
- **组件**: 学生列表、进度表格
- **API**: `/students`, 学生查询接口

#### 收入报告 (Earnings Report)
- **功能**: 收入统计、提现申请
- **组件**: 收入图表、提现表单
- **API**: 收入统计接口

#### 教师认证 (Teacher Certification)
- **功能**: 提交认证申请、上传证书
- **组件**: 认证表单、文件上传
- **API**: `/teachers/{id}/certification`

#### 教师资料 (Teacher Profile)
- **功能**: 编辑教学信息、设置课时费
- **组件**: 资料表单、科目选择
- **API**: `/teachers/{id}/profile`

### 4. 管理员页面

#### 管理员仪表板 (Admin Dashboard)
- **功能**: 平台概览、数据统计
- **组件**: 统计卡片、图表面板
- **API**: 管理员统计接口

#### 用户管理 (User Management)
- **功能**: 用户列表、状态管理
- **组件**: 用户表格、操作按钮
- **API**: `/users`

#### 教师审核 (Teacher Verification)
- **功能**: 教师认证审核、资质验证
- **组件**: 审核表单、文件预览
- **API**: `/teachers/{id}/verification`

#### 课程管理 (Course Management)
- **功能**: 课程审核、分类管理
- **组件**: 课程表格、分类树
- **API**: 课程管理接口

#### 订单管理 (Order Management)
- **功能**: 订单监控、退款处理
- **组件**: 订单表格、退款表单
- **API**: 订单管理接口

## 状态管理设计

### Auth Store
```javascript
{
  isAuthenticated: false,
  user: null,
  token: null,
  refreshToken: null,
  permissions: []
}
```

### User Store
```javascript
{
  profile: null,
  teacherProfile: null,
  studentProfile: null
}
```

### Course Store
```javascript
{
  courseList: [],
  currentCourse: null,
  categories: [],
  enrollments: []
}
```

### Order Store
```javascript
{
  orderList: [],
  currentOrder: null,
  paymentStatus: null
}
```

## API集成方案

### 请求拦截器配置
- 自动添加Authorization头
- 请求参数统一处理
- 错误统一处理

### 响应拦截器配置
- Token自动刷新
- 错误消息统一提示
- 状态码统一处理

### API模块化
- 按功能模块划分API文件
- 统一的请求格式
- 类型定义和文档

## 开发规范

### 编码规范
- 组件命名：PascalCase
- 文件命名：kebab-case
- 变量命名：camelCase
- 常量命名：UPPER_SNAKE_CASE

### 组件规范
- 单文件组件格式
- Props类型验证
- 事件命名规范
- 插槽使用规范

### 样式规范
- 使用SCSS预处理器
- BEM命名方法论
- 响应式设计原则
- 主题变量统一管理

## 开发阶段规划

### 第一阶段：基础框架搭建（1-2周）
1. 项目初始化和依赖安装
2. 目录结构创建
3. 基础配置文件设置
4. 通用组件开发
5. 路由和状态管理配置

### 第二阶段：认证系统开发（1周）
1. 登录/注册页面开发
2. 认证状态管理
3. 路由守卫配置
4. 权限控制实现

### 第三阶段：用户系统开发（2-3周）
1. 学生端页面开发
2. 教师端页面开发
3. 个人资料管理
4. 头像上传功能

### 第四阶段：课程系统开发（2-3周）
1. 课程列表和详情页
2. 课程搜索和筛选
3. 课程管理界面
4. 报名功能实现

### 第五阶段：订单支付系统（2周）
1. 订单管理界面
2. 支付流程集成
3. 订单状态跟踪
4. 退款申请功能

### 第六阶段：管理后台开发（2周）
1. 管理员仪表板
2. 用户管理功能
3. 教师审核功能
4. 数据统计展示

### 第七阶段：优化和测试（1-2周）
1. 性能优化
2. 单元测试编写
3. 端到端测试
4. 浏览器兼容性测试

## 部署方案

### 开发环境
- 本地开发服务器配置
- 热重载和调试配置
- API代理配置

### 生产环境
- 静态资源打包优化
- CDN配置
- Nginx配置
- Docker容器化部署

## 技术难点和解决方案

### 1. 权限控制
- 基于角色的权限管理
- 动态路由配置
- 页面级和功能级权限控制

### 2. 文件上传
- 头像上传和裁剪
- 证书文件上传
- 进度显示和错误处理

### 3. 实时通信
- WebSocket连接管理
- 消息推送和通知
- 连接断开重连机制

### 4. 数据缓存
- 页面数据缓存策略
- 接口请求缓存
- 本地存储管理

### 5. 性能优化
- 懒加载和代码分割
- 图片压缩和懒加载
- 虚拟滚动实现

## 测试策略

### 单元测试
- 组件测试
- 工具函数测试
- API接口测试

### 集成测试
- 页面流程测试
- 状态管理测试
- 路由跳转测试

### 端到端测试
- 用户操作流程测试
- 跨浏览器兼容性测试
- 性能测试

## 后续扩展计划

### 移动端适配
- 响应式设计优化
- 移动端专用组件
- 触控操作优化

### 功能扩展
- 在线直播功能
- 即时聊天系统
- 智能推荐算法

### 性能优化
- 服务端渲染(SSR)
- 渐进式Web应用(PWA)
- 微前端架构

## 风险评估

### 技术风险
- 浏览器兼容性问题
- 第三方依赖更新风险
- 性能瓶颈问题

### 项目风险
- 需求变更风险
- 进度延期风险
- 人员配置风险

### 解决措施
- 制定详细的技术方案
- 建立风险预警机制
- 保持团队沟通顺畅 