# 任务和接单管理模块设计文档

## 1. 模块概述

该模块将任务管理和接单管理功能独立出来，提供完整的教学任务发布、管理和接单流程。模块支持任务的创建、查看、编辑、删除，以及接单、确认、签到、完成等全流程操作。

## 2. 目录结构

```
src/views/task/
├── TaskManagement.vue    # 任务管理页面
├── CreateTask.vue        # 创建/编辑任务页面
├── TaskDetail.vue        # 任务详情页面
├── Orders.vue            # 接单管理页面
└── OrdersDetail.vue      # 订单详情页面
src/router/modules/
└── taskRoutes.ts         # 任务模块路由配置
```

## 3. 功能模块

### 3.1 任务管理

**功能描述**：教师发布和管理自己创建的教学任务。

**主要功能点**：
- 任务列表展示（支持筛选、搜索）
- 任务统计数据展示
- 任务创建、编辑、暂停、恢复和删除
- 任务详情查看

**页面组件**：TaskManagement.vue、CreateTask.vue、TaskDetail.vue

### 3.2 接单管理

**功能描述**：教师浏览可接单任务、申请接单并管理已接任务。

**主要功能点**：
- 可接单任务列表展示
- 任务搜索、筛选（支持关键词、科目、年级、状态、地图筛选）
- 申请接单
- 接单详情查看
- 任务流程管理（确认接单、签到、完成任务）
- 任务历史记录查看
- 与学员沟通功能

**页面组件**：Orders.vue、OrdersDetail.vue

## 4. 路由配置

任务模块提供了以下路由配置：

```javascript
// 教师任务管理路由
{
  path: '/teacher/task/create',
  name: 'CreateTask',
  component: () => import('../views/task/CreateTask.vue'),
  meta: {
    title: '创建任务',
    requiresAuth: true,
    role: 'teacher'
  }
},
{
  path: '/teacher/task/edit/:id',
  name: 'TaskEdit',
  component: () => import('../views/task/CreateTask.vue'),
  meta: {
    title: '编辑任务',
    requiresAuth: true,
    role: 'teacher'
  }
},
{
  path: '/teacher/task/management',
  name: 'TaskManagement',
  component: () => import('../views/task/TaskManagement.vue'),
  meta: {
    title: '任务管理',
    requiresAuth: true,
    role: 'teacher'
  }
},
{
  path: '/teacher/task/:id',
  name: 'TaskDetail',
  component: () => import('../views/task/TaskDetail.vue'),
  meta: {
    title: '任务详情',
    requiresAuth: true,
    role: 'teacher'
  }
},
// 接单管理路由
{
  path: '/teacher/orders',
  name: 'Orders',
  component: () => import('../views/task/Orders.vue'),
  meta: {
    title: '接单管理',
    requiresAuth: true,
    role: 'teacher'
  }
},
{
  path: '/teacher/orders/:id',
  name: 'OrdersDetail',
  component: () => import('../views/task/OrdersDetail.vue'),
  meta: {
    title: '接单详情',
    requiresAuth: true,
    role: 'teacher'
  }
}
```

## 5. 组件详细说明

### 5.1 TaskManagement.vue

任务管理页面，展示教师创建的所有任务列表，支持任务状态筛选、学科筛选、关键词搜索等功能，并提供任务操作按钮。

**主要组件**：
- 搜索筛选区
- 统计卡片（总任务数、招募中、进行中、已完成）
- 任务列表表格
- 分页组件

### 5.2 CreateTask.vue

创建和编辑任务页面，采用多步骤表单设计，包含以下步骤：

1. 学科与内容：设置任务标题、课程类型、教学科目、难度、教学内容描述
2. 时间安排：设置开始时间、结束时间、教学时长、教学频次
3. 服务范围：设置教学地点、服务半径、是否上门教学
4. 收费标准：设置教学费用、支付方式
5. 教学承诺：设置教师能够提供的服务承诺

### 5.3 TaskDetail.vue

任务详情页面，展示任务的详细信息，并提供任务操作功能：

**主要功能区**：
- 任务基本信息卡片
- 教学地点信息
- 任务描述
- 时间安排
- 收费标准
- 教学承诺
- 申请列表（学生申请信息）
- 操作按钮（编辑、暂停、恢复、取消任务）

### 5.4 Orders.vue

接单管理页面，展示所有可接单任务列表和教师已接任务。

**主要功能**：
- 搜索筛选（关键词、科目、年级、任务状态）
- 地图筛选功能
- 统计卡片（可接单、已申请、进行中、已完成任务数量）
- 任务列表展示
- 申请接单功能

### 5.5 OrdersDetail.vue

订单详情页面，展示任务详情和订单状态，并提供接单流程操作按钮。

**主要功能区**：
- 任务基本信息卡片
- 教学地点
- 任务描述
- 时间安排
- 收费标准
- 教学承诺
- 学员信息
- 任务历史记录
- 操作按钮（申请接单、确认接单、签到、完成任务、评价）
- 与学员沟通入口

## 6. 接口设计

模块使用以下API接口进行数据交互：

### 6.1 任务管理API
- `getTasks(params)`：获取任务列表
- `createTask(data)`：创建新任务
- `updateTask(id, data)`：更新任务信息
- `getTaskDetail(id)`：获取任务详情
- `deleteTask(id)`：删除任务
- `pauseTask(id)`：暂停任务招募
- `resumeTask(id)`：恢复任务招募
- `cancelTask(id)`：取消任务

### 6.2 接单管理API
- `getAvailableOrders(params)`：获取可接单任务列表
- `getOrderDetail(id)`：获取订单详情
- `applyForOrder(id)`：申请接单
- `confirmOrder(id)`：确认接单
- `signInForOrder(id)`：签到
- `completeOrder(id)`：完成任务
- `leaveReview(data)`：提交评价

## 7. 数据模型

### 7.1 任务模型

```javascript
{
  id: string,            // 任务ID
  title: string,         // 任务标题
  subject: string,       // 学科
  grade: string,         // 年级
  difficulty: string,    // 难度
  hours: number,         // 课时
  price: {
    amount: number,      // 价格金额
    unit: string         // 价格单位（每小时/每次/每课程）
  },
  status: string,        // 任务状态（招募中/暂停/进行中/已完成/已取消）
  created_at: string,    // 创建时间
  location: {
    address: string,     // 地址
    distance: number     // 距离
  },
  description: string,   // 任务描述
  schedule: {
    start_time: string,  // 开始时间
    end_time: string,    // 结束时间
    frequency: string    // 频次
  },
  commitments: string[], // 教学承诺
  applications: []       // 申请列表
}
```

### 7.2 订单模型

```javascript
{
  id: string,            // 订单ID
  task_id: string,       // 任务ID
  title: string,         // 任务标题
  subject: string,       // 学科
  grade: string,         // 年级
  hours: number,         // 课时
  price: {
    amount: number,      // 价格金额
    unit: string         // 价格单位
  },
  status: string,        // 订单状态（待确认/进行中/已完成/已取消）
  created_at: string,    // 创建时间
  location: {
    address: string,     // 地址
    distance: number     // 距离
  },
  description: string,   // 任务描述
  schedule: {},          // 时间安排
  payment: {},           // 支付信息
  commitments: [],       // 教学承诺
  student: {},           // 学员信息
  history: [],           // 历史记录
  applied: boolean       // 是否已申请
}
```

## 8. 技术实现要点

1. 使用Vue 3 Composition API进行组件开发
2. 使用Element Plus组件库构建UI界面
3. 使用Vue Router进行路由管理
4. 采用多步骤表单实现任务创建流程
5. 实现任务状态管理和接单流程控制
6. 支持响应式布局，适配不同屏幕尺寸
7. 实现数据加载状态和错误处理
8. 采用模块化设计，便于维护和扩展

## 9. 后续优化方向

1. 集成地图API，实现真实的地图筛选功能
2. 完善聊天功能，支持教师与学员实时沟通
3. 增加数据分析功能，展示任务完成情况和收入统计
4. 优化移动端体验，提供更好的触摸交互
5. 增加任务推荐算法，根据教师技能和偏好推荐合适的任务