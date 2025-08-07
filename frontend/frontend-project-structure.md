# 前端项目目录结构详细说明

## 完整目录结构

```
frontend/
├── public/                          # 公共静态资源
│   ├── favicon.ico                  # 网站图标
│   ├── index.html                   # HTML模板
│   ├── robots.txt                   # 搜索引擎爬虫规则
│   └── manifest.json                # PWA配置文件
├── src/                             # 源代码目录
│   ├── api/                         # API接口模块
│   │   ├── auth.js                  # 认证相关接口
│   │   ├── user.js                  # 用户相关接口
│   │   ├── teacher.js               # 教师相关接口
│   │   ├── student.js               # 学生相关接口
│   │   ├── course.js                # 课程相关接口
│   │   ├── order.js                 # 订单相关接口
│   │   ├── payment.js               # 支付相关接口
│   │   ├── admin.js                 # 管理员相关接口
│   │   └── index.js                 # API统一导出
│   ├── assets/                      # 静态资源
│   │   ├── images/                  # 图片资源
│   │   │   ├── logo/               # 平台Logo
│   │   │   ├── avatars/            # 默认头像
│   │   │   ├── banners/            # 轮播图
│   │   │   ├── icons/              # 图标资源
│   │   │   └── backgrounds/        # 背景图片
│   │   ├── styles/                  # 样式文件
│   │   │   ├── global.scss          # 全局样式
│   │   │   ├── variables.scss       # SCSS变量
│   │   │   ├── mixins.scss          # SCSS混入
│   │   │   ├── reset.scss           # 样式重置
│   │   │   ├── themes/              # 主题样式
│   │   │   │   ├── default.scss
│   │   │   │   └── dark.scss
│   │   │   └── components/          # 组件样式
│   │   │       ├── button.scss
│   │   │       ├── card.scss
│   │   │       └── form.scss
│   │   └── fonts/                   # 字体文件
│   │       ├── iconfont/           # 图标字体
│   │       └── custom/             # 自定义字体
│   ├── components/                  # 公共组件
│   │   ├── Layout/                  # 布局组件
│   │   │   ├── Header.vue          # 页面头部
│   │   │   ├── Footer.vue          # 页面底部
│   │   │   ├── Sidebar.vue         # 侧边栏
│   │   │   ├── Breadcrumb.vue      # 面包屑导航
│   │   │   ├── StudentLayout.vue   # 学生布局
│   │   │   ├── TeacherLayout.vue   # 教师布局
│   │   │   └── AdminLayout.vue     # 管理员布局
│   │   ├── Common/                  # 通用组件
│   │   │   ├── UploadAvatar.vue    # 头像上传组件
│   │   │   ├── FileUpload.vue      # 文件上传组件
│   │   │   ├── DataTable.vue       # 数据表格组件
│   │   │   ├── SearchForm.vue      # 搜索表单组件
│   │   │   ├── StatusTag.vue       # 状态标签组件
│   │   │   ├── PaginationWrapper.vue # 分页组件
│   │   │   ├── ConfirmDialog.vue   # 确认对话框
│   │   │   ├── LoadingSpinner.vue  # 加载动画
│   │   │   └── EmptyState.vue      # 空状态组件
│   │   ├── Auth/                    # 认证组件
│   │   │   ├── LoginForm.vue       # 登录表单
│   │   │   ├── RegisterForm.vue    # 注册表单
│   │   │   ├── CaptchaInput.vue    # 验证码输入
│   │   │   └── RoleSelector.vue    # 角色选择器
│   │   ├── Course/                  # 课程组件
│   │   │   ├── CourseCard.vue      # 课程卡片
│   │   │   ├── CourseFilter.vue    # 课程筛选
│   │   │   ├── CourseSchedule.vue  # 课程安排
│   │   │   └── EnrollButton.vue    # 报名按钮
│   │   ├── Teacher/                 # 教师组件
│   │   │   ├── TeacherCard.vue     # 教师卡片
│   │   │   ├── SubjectSelector.vue # 科目选择器
│   │   │   ├── CertificateUpload.vue # 证书上传
│   │   │   └── RateSettings.vue    # 费率设置
│   │   ├── Student/                 # 学生组件
│   │   │   ├── StudentProfile.vue  # 学生资料
│   │   │   ├── LearningProgress.vue # 学习进度
│   │   │   └── GoalsEditor.vue     # 目标编辑器
│   │   ├── Order/                   # 订单组件
│   │   │   ├── OrderCard.vue       # 订单卡片
│   │   │   ├── OrderStatus.vue     # 订单状态
│   │   │   ├── PaymentButton.vue   # 支付按钮
│   │   │   └── RefundForm.vue      # 退款表单
│   │   └── Charts/                  # 图表组件
│   │       ├── LineChart.vue       # 折线图
│   │       ├── BarChart.vue        # 柱状图
│   │       ├── PieChart.vue        # 饼图
│   │       └── StatCard.vue        # 统计卡片
│   ├── views/                       # 页面组件
│   │   ├── auth/                    # 认证页面
│   │   │   ├── Login.vue           # 登录页
│   │   │   ├── Register.vue        # 注册页
│   │   │   └── ForgotPassword.vue  # 忘记密码页
│   │   ├── student/                 # 学生端页面
│   │   │   ├── Dashboard.vue       # 学生仪表板
│   │   │   ├── CourseList.vue      # 课程列表
│   │   │   ├── CourseDetail.vue    # 课程详情
│   │   │   ├── OrderList.vue       # 订单列表
│   │   │   ├── OrderDetail.vue     # 订单详情
│   │   │   ├── Profile.vue         # 个人资料
│   │   │   └── Settings.vue        # 设置页面
│   │   ├── teacher/                 # 教师端页面
│   │   │   ├── Dashboard.vue       # 教师仪表板
│   │   │   ├── CourseManage.vue    # 课程管理
│   │   │   ├── StudentManage.vue   # 学生管理
│   │   │   ├── EarningsReport.vue  # 收入报告
│   │   │   ├── ProfileSetup.vue    # 资料设置
│   │   │   ├── Certification.vue   # 认证申请
│   │   │   ├── Schedule.vue        # 课程安排
│   │   │   └── Settings.vue        # 设置页面
│   │   ├── admin/                   # 管理员页面
│   │   │   ├── Dashboard.vue       # 管理员仪表板
│   │   │   ├── UserManage.vue      # 用户管理
│   │   │   ├── TeacherVerify.vue   # 教师审核
│   │   │   ├── CourseManage.vue    # 课程管理
│   │   │   ├── OrderManage.vue     # 订单管理
│   │   │   ├── PaymentManage.vue   # 支付管理
│   │   │   ├── Statistics.vue      # 数据统计
│   │   │   └── SystemSettings.vue  # 系统设置
│   │   └── common/                  # 公共页面
│   │       ├── Home.vue            # 首页
│   │       ├── About.vue           # 关于我们
│   │       ├── Contact.vue         # 联系我们
│   │       ├── Help.vue            # 帮助中心
│   │       ├── Privacy.vue         # 隐私政策
│   │       ├── Terms.vue           # 服务条款
│   │       ├── NotFound.vue        # 404页面
│   │       └── Forbidden.vue       # 403页面
│   ├── router/                      # 路由配置
│   │   ├── index.js                # 主路由文件
│   │   ├── student.js              # 学生端路由
│   │   ├── teacher.js              # 教师端路由
│   │   ├── admin.js                # 管理员路由
│   │   └── guards.js               # 路由守卫
│   ├── store/                       # 状态管理
│   │   ├── index.js                # Pinia配置
│   │   ├── modules/                # 状态模块
│   │   │   ├── auth.js             # 认证状态
│   │   │   ├── user.js             # 用户状态
│   │   │   ├── course.js           # 课程状态
│   │   │   ├── order.js            # 订单状态
│   │   │   ├── teacher.js          # 教师状态
│   │   │   ├── student.js          # 学生状态
│   │   │   ├── admin.js            # 管理员状态
│   │   │   └── app.js              # 应用状态
│   │   └── types.js                # 状态类型定义
│   ├── utils/                       # 工具函数
│   │   ├── auth.js                 # 认证工具
│   │   ├── request.js              # 请求配置
│   │   ├── storage.js              # 本地存储
│   │   ├── format.js               # 格式化工具
│   │   ├── validate.js             # 表单验证
│   │   ├── constants.js            # 常量定义
│   │   ├── helpers.js              # 辅助函数
│   │   ├── encryption.js           # 加密工具
│   │   └── date.js                 # 日期工具
│   ├── hooks/                       # 组合式函数
│   │   ├── useAuth.js              # 认证hook
│   │   ├── useTable.js             # 表格hook
│   │   ├── useForm.js              # 表单hook
│   │   ├── usePagination.js        # 分页hook
│   │   ├── useUpload.js            # 上传hook
│   │   └── useWebSocket.js         # WebSocket hook
│   ├── plugins/                     # 插件配置
│   │   ├── element-plus.js         # Element Plus配置
│   │   ├── axios.js                # Axios配置
│   │   ├── echarts.js              # ECharts配置
│   │   └── dayjs.js                # Day.js配置
│   ├── directives/                  # 自定义指令
│   │   ├── loading.js              # 加载指令
│   │   ├── permission.js           # 权限指令
│   │   └── lazyload.js             # 懒加载指令
│   ├── App.vue                      # 根组件
│   └── main.js                      # 入口文件
├── tests/                           # 测试文件
│   ├── unit/                       # 单元测试
│   │   ├── components/             # 组件测试
│   │   ├── utils/                  # 工具函数测试
│   │   └── stores/                 # 状态管理测试
│   └── e2e/                        # 端到端测试
│       ├── specs/                  # 测试用例
│       └── fixtures/               # 测试数据
├── docs/                           # 项目文档
│   ├── development-guide.md        # 开发指南
│   ├── component-guide.md          # 组件指南
│   ├── api-guide.md               # API指南
│   └── deployment-guide.md        # 部署指南
├── .env                            # 环境变量
├── .env.development                # 开发环境变量
├── .env.production                 # 生产环境变量
├── .env.staging                    # 预发布环境变量
├── vite.config.js                  # Vite配置
├── package.json                    # 依赖配置
├── package-lock.json               # 依赖锁定文件
├── tsconfig.json                   # TypeScript配置
├── .eslintrc.js                    # ESLint配置
├── .eslintignore                   # ESLint忽略文件
├── .prettierrc                     # Prettier配置
├── .prettierignore                 # Prettier忽略文件
├── .gitignore                      # Git忽略文件
├── .gitattributes                  # Git属性文件
├── Dockerfile                      # Docker构建文件
├── nginx.conf                      # Nginx配置
└── README.md                       # 项目说明
```

## 目录说明

### src/api/ - API接口模块
负责与后端API的交互，按功能模块划分：
- `auth.js`: 认证相关接口（登录、登出、令牌刷新等）
- `user.js`: 用户基础操作接口
- `teacher.js`: 教师专用接口
- `student.js`: 学生专用接口
- `course.js`: 课程相关接口
- `order.js`: 订单相关接口
- `payment.js`: 支付相关接口
- `admin.js`: 管理员专用接口

### src/assets/ - 静态资源
存放项目中使用的静态资源：
- `images/`: 图片资源，按类型分类存放
- `styles/`: 样式文件，包含全局样式、变量、混入等
- `fonts/`: 字体文件，包含图标字体和自定义字体

### src/components/ - 公共组件
可复用的Vue组件，按功能分类：
- `Layout/`: 布局相关组件
- `Common/`: 通用业务组件
- `Auth/`: 认证相关组件
- `Course/`: 课程相关组件
- `Teacher/`: 教师相关组件
- `Student/`: 学生相关组件
- `Order/`: 订单相关组件
- `Charts/`: 图表组件

### src/views/ - 页面组件
应用的页面级组件：
- `auth/`: 认证相关页面
- `student/`: 学生端页面
- `teacher/`: 教师端页面
- `admin/`: 管理员页面
- `common/`: 公共页面

### src/router/ - 路由配置
应用的路由配置：
- `index.js`: 主路由配置文件
- `student.js`: 学生端路由
- `teacher.js`: 教师端路由
- `admin.js`: 管理员路由
- `guards.js`: 路由守卫配置

### src/store/ - 状态管理
使用Pinia进行状态管理：
- `index.js`: Pinia配置文件
- `modules/`: 按功能划分的状态模块
- `types.js`: 状态类型定义

### src/utils/ - 工具函数
项目中使用的工具函数：
- `auth.js`: 认证相关工具
- `request.js`: HTTP请求配置
- `storage.js`: 本地存储操作
- `format.js`: 数据格式化工具
- `validate.js`: 表单验证规则
- `constants.js`: 常量定义

### src/hooks/ - 组合式函数
Vue 3 Composition API 的可复用逻辑：
- `useAuth.js`: 认证相关逻辑
- `useTable.js`: 表格操作逻辑
- `useForm.js`: 表单处理逻辑
- `usePagination.js`: 分页逻辑
- `useUpload.js`: 文件上传逻辑

### src/plugins/ - 插件配置
第三方插件的配置文件：
- `element-plus.js`: Element Plus UI库配置
- `axios.js`: HTTP客户端配置
- `echarts.js`: 图表库配置
- `dayjs.js`: 日期处理库配置

### src/directives/ - 自定义指令
Vue自定义指令：
- `loading.js`: 加载状态指令
- `permission.js`: 权限控制指令
- `lazyload.js`: 图片懒加载指令

### tests/ - 测试文件
项目测试相关文件：
- `unit/`: 单元测试文件
- `e2e/`: 端到端测试文件

## 文件命名规范

### 组件文件
- 使用PascalCase命名：`UserProfile.vue`
- 多个单词组合：`CourseDetail.vue`

### 工具文件
- 使用camelCase命名：`formatUtils.js`
- 功能明确：`dateHelpers.js`

### 样式文件
- 使用kebab-case命名：`global-styles.scss`
- 按功能分类：`component-styles.scss`

### 图片资源
- 使用kebab-case命名：`user-avatar.png`
- 包含尺寸信息：`logo-128x64.png`

## 代码组织原则

### 1. 单一职责
每个文件或模块只负责一个特定功能。

### 2. 分层架构
- 视图层（Views）：页面组件
- 组件层（Components）：可复用组件
- 服务层（API）：数据服务
- 工具层（Utils）：工具函数

### 3. 模块化
按功能模块组织代码，便于维护和扩展。

### 4. 可配置性
通过配置文件管理环境相关的设置。

## 开发规范

### 1. 组件开发规范
- 使用Vue 3 Composition API
- 统一的Props定义和验证
- 完整的事件文档
- 适当的插槽设计

### 2. 样式规范
- 使用SCSS预处理器
- 遵循BEM命名规范
- 响应式设计优先
- 主题变量统一管理

### 3. API调用规范
- 统一的错误处理
- 请求拦截器配置
- 响应数据格式化
- 加载状态管理

### 4. 状态管理规范
- 合理的状态划分
- 统一的Action定义
- 数据持久化策略
- 状态更新规范

这个目录结构设计确保了项目的可维护性、可扩展性和团队协作效率。 