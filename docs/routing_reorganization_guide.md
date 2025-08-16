# 路由和导航重新组织方案

## 概述

本方案基于对象类型、功能性和业务场景对现有路由进行重新分类和导航重组，提升用户体验和操作效率。

## 路由分类体系

### 1. 按用户角色分类
- **学生端 (Student)**: 面向学生用户的功能
- **教师端 (Teacher)**: 面向教师用户的功能
- **管理员端 (Admin)**: 面向平台管理员的功能
- **公共端 (Common)**: 所有用户可访问的功能

### 2. 按业务对象分类

#### 2.1 课程相关 (Course)
- 课程管理
- 课程创建/编辑
- 课程详情
- 课程内容管理

#### 2.2 任务相关 (Task)
- 教学任务管理
- 任务发布/编辑
- 任务详情
- 任务广场

#### 2.3 订单相关 (Order)
- 订单管理
- 接单管理
- 申请管理
- 交易记录

#### 2.4 用户相关 (User)
- 个人资料
- 用户管理
- 认证管理
- 学生管理

#### 2.5 沟通相关 (Communication)
- 消息中心
- 通知管理
- 面试安排
- 日程提醒

#### 2.6 社交互动 (Social)
- 收藏管理
- 点赞管理
- 关注管理
- 黑名单管理

#### 2.7 数据统计 (Analytics)
- 仪表板
- 课程分析
- 收入统计
- 系统日志

### 3. 按功能性分类

#### 3.1 核心功能 (Core)
- 仪表板
- 课程管理
- 任务管理
- 订单处理

#### 3.2 辅助功能 (Auxiliary)
- 消息通知
- 日程提醒
- 个人设置

#### 3.3 管理功能 (Management)
- 用户管理
- 内容审核
- 系统配置

## 重新组织后的导航结构

### 学生端导航 (StudentLayout)

#### 📊 学习中心 (Learning Center)
- **仪表板** - `/student/dashboard`
  - 学习概览、待办事项、推荐内容
- **我的课程** - `/student/courses`
  - 已购课程、学习进度、课程评价
- **任务广场** - `/tasks`
  - 浏览教学任务、筛选搜索

#### 📋 订单管理 (Order Management)
- **我的订单** - `/student/orders`
  - 订单列表、订单详情、订单状态跟踪
- **交易记录** - `/student/transactions`
  - 历史交易、支付记录、退款申请

#### 💬 沟通中心 (Communication Hub)
- **消息中心** - `/student/messages`
  - 私信聊天、系统消息、消息设置
- **通知管理** - `/student/notifications`
  - 订单通知、课程通知、系统通知
- **面试安排** - `/student/interviews`
  - 面试邀请、面试记录、面试反馈

#### 📅 个人助理 (Personal Assistant)
- **日程提醒** - `/student/reminder`
  - 课程提醒、面试提醒、自定义提醒
- **个人资料** - `/student/profile`
  - 基本信息、学习偏好、账户设置

#### 🎯 互动社区 (Social Interaction)
- **我的收藏** - `/student/collects`
  - 收藏的课程、教师、任务
- **我的关注** - `/student/relations/follows`
  - 关注的教师、动态更新
- **点赞管理** - `/student/likes`
  - 点赞的内容、点赞统计
- **黑名单管理** - `/student/relations/blocks`
  - 屏蔽用户、解除屏蔽

### 教师端导航 (TeacherLayout)

#### 📊 教学中心 (Teaching Center)
- **教师仪表板** - `/teacher/dashboard`
  - 教学概览、收入统计、学生动态
- **课程分析** - `/teacher/analytics`
  - 课程表现、学生反馈、改进建议
- **收入统计** - `/teacher/earnings`
  - 收入明细、提现记录、财务分析

#### 🎓 课程管理 (Course Management)
- **课程列表** - `/teacher/courses`
  - 我的课程、课程状态、学生数量
- **创建课程** - `/teacher/courses/create`
  - 新课程发布、课程设置、定价策略
- **课程内容管理** - `/teacher/courses/:id/content`
  - 课件上传、课程大纲、学习资料

#### 📚 任务管理 (Task Management)
- **我的任务** - `/teacher/tasks`
  - 已发布任务、任务状态、申请情况
- **发布任务** - `/teacher/tasks/create`
  - 新任务发布、任务描述、定价设置

#### 💼 订单处理 (Order Processing)
- **接单管理** - `/teacher/orders`
  - 待处理订单、进行中的订单、订单详情
- **申请管理** - `/teacher/applications`
  - 学生申请、申请审核、申请记录
- **教学交易** - `/teacher/transactions`
  - 交易记录、收入确认、交易评价

#### 👥 学生管理 (Student Management)
- **学生列表** - `/teacher/students`
  - 我的学生、学习进度、沟通记录
- **学生详情** - `/teacher/students/:id`
  - 学生档案、学习历史、评价记录

#### 💬 沟通中心 (Communication Hub)
- **消息中心** - `/teacher/messages`
  - 学生私信、系统通知、消息管理
- **面试安排** - `/teacher/interviews`
  - 面试邀请、面试安排、面试记录
- **日程提醒** - `/teacher/reminder`
  - 课程提醒、面试提醒、重要事项

#### 🎯 个人品牌 (Personal Brand)
- **个人资料** - `/teacher/profile`
  - 教师信息、教学经历、专业认证
- **教师认证** - `/teacher/certification`
  - 资质认证、技能认证、身份验证
- **我的收藏** - `/teacher/collects`
  - 收藏的内容、教学资源
- **社交互动** - `/teacher/relations/follows`
  - 关注管理、粉丝互动

### 管理员端导航 (AdminLayout)

#### 📊 系统总览 (System Overview)
- **管理仪表板** - `/admin/dashboard`
  - 平台数据、用户统计、运营指标
- **数据统计** - `/admin/analytics`
  - 业务数据、趋势分析、报表导出
- **财务管理** - `/admin/finance`
  - 收支明细、提现审核、财务报表

#### 👥 用户管理 (User Management)
- **用户管理** - `/admin/users`
  - 所有用户、用户详情、权限管理
- **教师审核** - `/admin/teacher-verify`
  - 认证审核、资质验证、审核记录

#### 📚 内容管理 (Content Management)
- **课程管理** - `/admin/courses`
  - 课程审核、违规处理、课程推荐
- **订单管理** - `/admin/orders`
  - 订单监控、纠纷处理、订单统计

#### 🔧 系统管理 (System Management)
- **系统设置** - `/admin/settings`
  - 平台配置、功能开关、参数设置
- **系统日志** - `/admin/logs`
  - 操作日志、异常记录、审计跟踪
- **通知管理** - `/admin/notifications`
  - 系统通知、公告发布、消息推送

## 路由重构建议

### 1. 路由命名规范
- 使用清晰的层级命名：`<角色>.<模块>.<功能>`
- 示例：`student.course.list`, `teacher.task.create`

### 2. URL结构优化
- 保持RESTful风格
- 使用语义化路径
- 示例：
  - `/student/courses/enrolled` (已报名课程)
  - `/teacher/courses/published` (已发布课程)
  - `/admin/users/teachers` (教师用户列表)

### 3. 导航菜单分组
- 按使用频率排序
- 按业务流程组织
- 提供快捷入口和收藏功能

### 4. 响应式设计
- 移动端适配
- 折叠菜单
- 面包屑导航

## 实施步骤

1. **第一阶段**: 更新布局文件导航结构
2. **第二阶段**: 优化路由命名和URL结构
3. **第三阶段**: 添加面包屑和导航辅助
4. **第四阶段**: 响应式导航优化
5. **第五阶段**: 用户个性化导航设置

## 技术实现

### 导航组件结构
```
Layout/
├── Header/
│   ├── Logo.vue
│   ├── MainNav.vue (按业务分组)
│   ├── UserMenu.vue
│   └── SearchBox.vue
├── Sidebar/ (可选，用于复杂管理界面)
└── Breadcrumb.vue
```

### 权限控制
- 基于角色的路由守卫
- 动态菜单生成
- 按钮级权限控制

通过此重新组织方案，用户能够更直观地找到所需功能，提升平台的整体用户体验。