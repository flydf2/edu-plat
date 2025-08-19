# 线下家教平台新页面开发分析报告

## 📋 项目概述

基于现有在线课程平台，开发线下家教任务服务平台。现有系统主要支持在线课程管理，而新需求是线下家教任务发布与撮合服务。

## 🎯 功能需求总结

### 核心业务流程
1. **用户注册认证** - 用户可认证为教师或学生
2. **教师展示** - 展示所有认证教师信息
3. **任务发布** - 学生发布家教需求，教师发布教学任务
4. **任务撮合** - 教师接单学生任务，学生报名教师任务
5. **沟通确认** - 双方联系确认合作意向
6. **面试流程** - 腾讯会议面试或直接确认
7. **交易执行** - 签到上课，验证码确认完成
8. **状态控制** - 教师有未完成交易时限制发布和接单

## 📊 现有页面功能分析

### ✅ 已有功能（可复用）
- 用户注册/登录系统 (`/auth/Register.vue`, `/auth/Login.vue`)
- 教师认证功能 (`/teacher/Certification.vue`)
- 用户个人资料管理 (`/teacher/Profile.vue`, `/student/Profile.vue`)
- 消息系统 (`/teacher/Messages.vue`, `/student/Messages.vue`)
- 通知系统 (`/notice/NotificationList.vue`)
- 日程提醒 (`/reminder/Reminder.vue`)
- 基础布局组件 (`/layout/StudentLayout.vue`, `/layout/TeacherLayout.vue`)

### ❌ 缺失功能（需新开发）
- 任务发布与管理系统
- 地理位置定位服务
- 接单撮合机制
- 签到验证系统
- 腾讯会议集成
- 教师展示页面

## 🆕 需要新开发的页面清单

### 🌐 公共页面（3个）

#### 1. 教师展示页面 `/teachers`
**路由配置：** 添加到 baseRoutes
```javascript
{
  path: '/teachers',
  name: 'TeacherList', 
  component: () => import('../views/common/TeacherList.vue'),
  meta: { title: '找老师', requiresAuth: false }
}
```

**页面功能：**
- 教师列表展示（卡片布局）
- 筛选器：学科、年级、价格区间、距离
- 搜索功能：姓名、学科关键词
- 排序：评分、价格、距离、最新认证
- 分页加载
- 教师详情快速预览

**技术要点：**
- 集成地图API获取用户位置
- 实现地理位置距离计算
- 响应式卡片布局设计

#### 2. 教师详情页面 `/teachers/:id`
**路由配置：** 添加到 baseRoutes
```javascript
{
  path: '/teachers/:id',
  name: 'TeacherDetail',
  component: () => import('../views/common/TeacherDetail.vue'),
  meta: { title: '教师详情', requiresAuth: false }
}
```

**页面功能：**
- 教师个人信息展示
- 教学经验和专业认证
- 学生评价和评分统计
- 可授课时间表显示
- 地理服务范围地图
- 历史教学成果展示
- 联系教师按钮（需登录）

#### 3. 任务广场页面 `/tasks`
**路由配置：** 添加到 baseRoutes
```javascript
{
  path: '/tasks',
  name: 'TaskMarket',
  component: () => import('../views/common/TaskMarket.vue'),
  meta: { title: '任务广场', requiresAuth: false }
}
```

**页面功能：**
- 任务列表展示（学生需求 + 教师任务）
- 任务类型切换（家教需求/教学任务）
- 地理位置筛选（地图选择区域）
- 学科、年级、时间、价格筛选
- 任务状态标识
- 任务详情快速查看

### 👨‍🎓 学生端新页面（6个）

#### 4. 发布家教需求 `/student/tasks/create`
**路由配置：** 添加到 studentRoutes
```javascript
{
  path: 'tasks/create',
  name: 'StudentCreateTask',
  component: () => import('../views/student/CreateTask.vue'),
  meta: { title: '发布家教需求', requiresAuth: true, roles: ['student'] }
}
```

**页面功能：**
- 分步骤表单设计
  - 步骤1：学科选择和学习内容描述
  - 步骤2：时间安排（日期、时长、频率）
  - 步骤3：地理位置设置（地图选点、地址输入）
  - 步骤4：预算设置和人数选择
  - 步骤5：特殊要求和期望描述
- 表单验证和错误提示
- 草稿保存功能
- 发布预览确认

**技术要点：**
- 集成地图选择组件
- 时间选择器组件
- 分步骤表单状态管理

#### 5. 我的任务管理 `/student/tasks`
**路由配置：** 添加到 studentRoutes
```javascript
{
  path: 'tasks',
  name: 'StudentTaskManagement',
  component: () => import('../views/student/TaskManagement.vue'),
  meta: { title: '我的任务', requiresAuth: true, roles: ['student'] }
}
```

**页面功能：**
- 任务列表（不同状态标签页）
  - 招募中：显示接单教师数量
  - 进行中：显示确认的教师信息
  - 已完成：显示历史记录
  - 已取消：显示取消原因
- 接单教师列表查看
- 联系教师功能（3次机会限制显示）
- 任务编辑/删除操作
- 确认/拒绝教师操作

**技术要点：**
- 任务状态管理
- 联系次数限制控制
- 实时状态更新

#### 6. 任务接单页面 `/student/tasks/apply`
**路由配置：** 添加到 studentRoutes
```javascript
{
  path: 'tasks/apply',
  name: 'StudentApplyTasks',
  component: () => import('../views/student/ApplyTasks.vue'),
  meta: { title: '找教学任务', requiresAuth: true, roles: ['student'] }
}
```

**页面功能：**
- 教师发布任务列表
- 任务筛选和搜索
- 任务详情查看
- 报名申请提交
- 报名状态跟踪
- 已报名任务管理

#### 7. 交易管理页面 `/student/transactions`
**路由配置：** 添加到 studentRoutes
```javascript
{
  path: 'transactions',
  name: 'StudentTransactions',
  component: () => import('../views/student/Transactions.vue'),
  meta: { title: '我的交易', requiresAuth: true, roles: ['student'] }
}
```

**页面功能：**
- 交易订单列表
  - 待面试：显示面试时间和会议链接
  - 待上课：显示签到按钮和上课信息
  - 进行中：显示课程状态和结束按钮
  - 已完成：显示评价和总结
- 腾讯会议链接跳转
- 签到功能入口
- 验证码输入确认完成
- 课程评价提交

#### 8. 面试管理页面 `/student/interviews`
**路由配置：** 添加到 studentRoutes
```javascript
{
  path: 'interviews',
  name: 'StudentInterviews',
  component: () => import('../views/student/Interviews.vue'),
  meta: { title: '面试安排', requiresAuth: true, roles: ['student'] }
}
```

**页面功能：**
- 待面试教师列表
- 面试时间显示
- 腾讯会议链接和密码
- 面试结果确认（通过/不通过）
- 直接确认跳过面试选项
- 面试记录查看

#### 9. 签到页面 `/student/checkin/:transactionId`
**路由配置：** 添加到 studentRoutes
```javascript
{
  path: 'checkin/:transactionId',
  name: 'StudentCheckin',
  component: () => import('../views/student/Checkin.vue'),
  meta: { title: '签到', requiresAuth: true, roles: ['student'] }
}
```

**页面功能：**
- 显示上课地点信息
- 地理位置验证
- 签到二维码扫描
- 签到状态确认
- 等待教师确认
- 开始上课确认

### 👨‍🏫 教师端新页面（6个）

#### 10. 发布教学任务 `/teacher/tasks/create`
**路由配置：** 添加到 teacherRoutes
```javascript
{
  path: 'tasks/create',
  name: 'TeacherCreateTask',
  component: () => import('../views/teacher/CreateTask.vue'),
  meta: { title: '发布教学任务', requiresAuth: true, roles: ['teacher'] }
}
```

**页面功能：**
- 分步骤表单设计
  - 步骤1：教学学科和内容描述
  - 步骤2：授课时间安排
  - 步骤3：地理服务范围设置
  - 步骤4：学生人数和收费标准
  - 步骤5：教学效果承诺
- 任务发布前置条件检查
- 草稿保存功能

#### 11. 我的教学任务 `/teacher/tasks`
**路由配置：** 添加到 teacherRoutes
```javascript
{
  path: 'tasks',
  name: 'TeacherTaskManagement',
  component: () => import('../views/teacher/TaskManagement.vue'),
  meta: { title: '我的教学任务', requiresAuth: true, roles: ['teacher'] }
}
```

**页面功能：**
- 教学任务列表管理
- 报名学生列表查看
- 无限制联系学生
- 确认/拒绝学生报名
- 任务编辑/删除操作

#### 12. 接单管理页面 `/teacher/orders`
**路由配置：** 添加到 teacherRoutes
```javascript
{
  path: 'orders',
  name: 'TeacherOrders',
  component: () => import('../views/teacher/Orders.vue'),
  meta: { title: '接单管理', requiresAuth: true, roles: ['teacher'] }
}
```

**页面功能：**
- 学生家教需求列表
- 需求筛选和搜索
- 接单申请提交
- 接单状态跟踪
- 等待学生联系状态

#### 13. 交易管理页面 `/teacher/transactions`
**路由配置：** 添加到 teacherRoutes
```javascript
{
  path: 'transactions',
  name: 'TeacherTransactions',
  component: () => import('../views/teacher/Transactions.vue'),
  meta: { title: '教学交易', requiresAuth: true, roles: ['teacher'] }
}
```

**页面功能：**
- 教学交易订单列表
- 腾讯会议创建和管理
- 签到确认功能
- 验证码生成
- 交易前置条件状态显示

#### 14. 面试管理页面 `/teacher/interviews`
**路由配置：** 添加到 teacherRoutes
```javascript
{
  path: 'interviews',
  name: 'TeacherInterviews',
  component: () => import('../views/teacher/Interviews.vue'),
  meta: { title: '面试安排', requiresAuth: true, roles: ['teacher'] }
}
```

**页面功能：**
- 待面试学生列表
- 腾讯会议创建和管理
- 面试结果记录
- 直接确认功能

#### 15. 课程结束确认 `/teacher/complete/:transactionId`
**路由配置：** 添加到 teacherRoutes
```javascript
{
  path: 'complete/:transactionId',
  name: 'TeacherCompleteTransaction',
  component: () => import('../views/teacher/CompleteTransaction.vue'),
  meta: { title: '课程结束确认', requiresAuth: true, roles: ['teacher'] }
}
```

**页面功能：**
- 生成唯一验证码
- 学生身份验证
- 课程完成确认
- 课程总结提交
- 评价学生表现

## 🔧 技术集成需求

### 新增技术组件
1. **地图服务集成**
   - 腾讯地图 API 或高德地图 API
   - 地理位置获取和距离计算
   - 地图选择器组件

2. **腾讯会议 API**
   - 会议创建和管理
   - 会议链接生成
   - 参会人员管理

3. **二维码功能**
   - 二维码生成组件
   - 二维码扫描组件
   - 签到验证机制

4. **实时通讯增强**
   - WebSocket 连接管理
   - 实时状态同步
   - 消息推送机制

### API 接口设计
```
# 任务相关
POST /api/tasks/create          # 创建任务
GET  /api/tasks                 # 任务列表
PUT  /api/tasks/:id             # 更新任务
DELETE /api/tasks/:id           # 删除任务

# 接单相关  
POST /api/tasks/:id/apply       # 申请接单
GET  /api/applications          # 我的申请
PUT  /api/applications/:id      # 更新申请状态

# 交易相关
POST /api/transactions/create   # 创建交易
GET  /api/transactions          # 交易列表
PUT  /api/transactions/:id      # 更新交易状态
POST /api/transactions/:id/checkin    # 签到
POST /api/transactions/:id/complete   # 完成确认

# 面试相关
POST /api/interviews/create     # 创建面试
PUT  /api/interviews/:id        # 更新面试结果

# 地理位置
GET  /api/location/distance     # 距离计算
POST /api/location/validate     # 位置验证
```

## 📊 开发工作量评估

| 模块 | 页面数量 | 复杂度 | 预估工期 | 备注 |
|------|---------|--------|----------|------|
| 公共页面 | 3个 | 中等 | 5-7天 | 包含地图集成 |
| 学生端页面 | 6个 | 中高 | 8-10天 | 包含签到和面试功能 |
| 教师端页面 | 6个 | 中高 | 8-10天 | 包含交易状态控制 |
| API接口开发 | - | 高 | 10-12天 | 后端接口开发 |
| 技术集成 | - | 高 | 3-5天 | 地图、会议、二维码 |
| 测试和优化 | - | 中 | 3-4天 | 功能测试和优化 |
| **总计** | **15个** | - | **37-48天** | **约7-9周** |

## 🎯 开发优先级建议

### 第一阶段：核心功能（2-3周）
1. 任务发布和管理系统
2. 基础接单撮合机制  
3. 简单的交易流程

### 第二阶段：增强功能（2-3周）
1. 地图定位集成
2. 面试管理系统
3. 签到验证系统

### 第三阶段：完善功能（2-3周）
1. 腾讯会议集成
2. 实时通讯优化
3. 教师状态控制机制

## 📝 注意事项

1. **数据库设计**：需要重新设计任务、交易、面试等相关表结构
2. **权限控制**：教师发布和接单的前置条件检查
3. **地理位置隐私**：合理保护用户位置信息
4. **支付集成**：可能需要集成支付系统
5. **消息通知**：实时状态更新和消息推送机制

---

**文档创建时间：** 2024年12月30日  
**文档版本：** v1.0  
**更新频率：** 根据开发进度定期更新
