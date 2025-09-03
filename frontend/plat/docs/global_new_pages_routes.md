# 线下家教平台新页面路由配置

根据《线下家教平台新页面开发分析报告》，以下是需要添加的页面路由配置。

## 公共页面路由配置

需要添加到 `src/router/index.ts` 中的 `baseRoutes` 数组：

```javascript
// 1. 教师展示页面
{
  path: '/teachers',
  name: 'TeacherList', 
  component: () => import('../views/common/TeacherList.vue'),
  meta: { title: '找老师', requiresAuth: false }
},

// 2. 教师详情页面
{
  path: '/teachers/:id',
  name: 'TeacherDetail',
  component: () => import('../views/common/TeacherDetail.vue'),
  meta: { title: '教师详情', requiresAuth: false }
},

// 3. 任务广场页面
{
  path: '/tasks',
  name: 'TaskMarket',
  component: () => import('../views/common/TaskMarket.vue'),
  meta: { title: '任务广场', requiresAuth: false }
}
```

## 学生端页面路由配置

需要添加到 `src/router/student.js` 中的 `studentRoutes` 数组：

```javascript
// 4. 发布家教需求
{
  path: 'tasks/create',
  name: 'StudentCreateTask',
  component: () => import('../views/student/CreateTask.vue'),
  meta: { title: '发布家教需求', requiresAuth: true, roles: ['student'] }
},

// 5. 我的任务管理
{
  path: 'tasks',
  name: 'StudentTaskManagement',
  component: () => import('../views/student/TaskManagement.vue'),
  meta: { title: '我的任务', requiresAuth: true, roles: ['student'] }
},

// 6. 任务接单页面
{
  path: 'tasks/apply',
  name: 'StudentApplyTasks',
  component: () => import('../views/student/ApplyTasks.vue'),
  meta: { title: '找教学任务', requiresAuth: true, roles: ['student'] }
},

// 7. 交易管理页面
{
  path: 'transactions',
  name: 'StudentTransactions',
  component: () => import('../views/student/Transactions.vue'),
  meta: { title: '我的交易', requiresAuth: true, roles: ['student'] }
},

// 8. 面试管理页面
{
  path: 'interviews',
  name: 'StudentInterviews',
  component: () => import('../views/student/Interviews.vue'),
  meta: { title: '面试安排', requiresAuth: true, roles: ['student'] }
},

// 9. 签到页面
{
  path: 'checkin/:transactionId',
  name: 'StudentCheckin',
  component: () => import('../views/student/Checkin.vue'),
  meta: { title: '签到', requiresAuth: true, roles: ['student'] }
}
```

## 教师端页面路由配置

需要添加到 `src/router/teacher.js` 中的 `teacherRoutes` 数组：

```javascript
// 10. 发布教学任务
{
  path: 'tasks/create',
  name: 'TeacherCreateTask',
  component: () => import('../views/teacher/CreateTask.vue'),
  meta: { title: '发布教学任务', requiresAuth: true, roles: ['teacher'] }
},

// 11. 我的教学任务
{
  path: 'tasks',
  name: 'TeacherTaskManagement',
  component: () => import('../views/teacher/TaskManagement.vue'),
  meta: { title: '我的教学任务', requiresAuth: true, roles: ['teacher'] }
},

// 12. 接单管理页面
{
  path: 'orders',
  name: 'TeacherOrders',
  component: () => import('../views/teacher/Orders.vue'),
  meta: { title: '接单管理', requiresAuth: true, roles: ['teacher'] }
},

// 13. 交易管理页面
{
  path: 'transactions',
  name: 'TeacherTransactions',
  component: () => import('../views/teacher/Transactions.vue'),
  meta: { title: '教学交易', requiresAuth: true, roles: ['teacher'] }
},

// 14. 面试管理页面
{
  path: 'interviews',
  name: 'TeacherInterviews',
  component: () => import('../views/teacher/Interviews.vue'),
  meta: { title: '面试安排', requiresAuth: true, roles: ['teacher'] }
},

// 15. 课程结束确认
{
  path: 'complete/:transactionId',
  name: 'TeacherCompleteTransaction',
  component: () => import('../views/teacher/CompleteTransaction.vue'),
  meta: { title: '课程结束确认', requiresAuth: true, roles: ['teacher'] }
}
```

## 路由添加说明

1. 公共页面路由直接添加到 `baseRoutes` 数组中
2. 学生端页面路由添加到 `studentRoutes` 数组中
3. 教师端页面路由添加到 `teacherRoutes` 数组中
4. 所有路由组件均使用懒加载方式导入
5. 确保添加适当的元信息（title、requiresAuth、roles）
6. 路由名称应与组件名称保持一致，便于维护

**文档创建时间：** 2024年12月30日
**文档版本：** v1.0