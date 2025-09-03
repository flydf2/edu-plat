# 路由文件路径更新文档

## 更新时间

2024-01-15T00:00:00.000Z

## 更新目的

根据项目文件结构的调整，更新路由文件中指向 `/views/order`、`/views/course` 和 `/views/task` 目录的组件路径，确保路由配置与实际文件位置保持一致。

## 相关文件

- `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/router/admin.js`
- `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/router/student.js`
- `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/router/teacher.js`

## 目录结构变更

### order 目录结构
```
/views/order/
├── admin/
│   ├── OrderDetail.vue
│   └── OrderManagement.vue
├── student/
│   ├── OrderDetail.vue
│   ├── OrderList.vue
│   └── OrderManagement.vue
└── teacher/
    ├── Orders.vue
    └── OrdersDetail.vue
```

### course 目录结构
```
/views/course/
├── admin/
│   ├── CourseDetail.vue
│   └── CourseManagement.vue
├── student/
│   ├── CourseDetail.vue
│   ├── CourseLearn.vue
│   ├── CourseList.vue
│   └── CourseList.vue.back
└── teacher/
    ├── CourseContent.vue
    ├── CourseDetail.vue
    ├── CourseManage.vue
    ├── CourseManagement.vue
    ├── CreateCourse.vue
    └── CreateTask.vue
```

### task 目录结构
```
/views/task/
├── Applications.vue
├── Checkin-new.vue
├── Checkin.vue
├── CompleteTask.vue
├── CreateOrder-new.vue
├── CreateOrder.vue
├── CreateRequirement.vue
├── CreateTask.vue
├── Interviews.vue
├── Orders.vue
├── OrdersDetail.vue
├── RequirementList.vue
├── StudentInterviews.vue
├── TaskDetail.vue
├── TaskEdit.vue
├── TaskList.vue
├── TaskManagement.vue
├── TeacherInterviews.vue
├── Transactions.vue
└── common/
    ├── TaskDetail.vue
    ├── TaskMarket.vue
    └── TaskSearchResult.vue
```

## 路由配置更新内容

### 1. admin.js 文件更新

- **AdminOrderManagement**: 更新组件路径从 `../views/admin/OrderManagement.vue` 到 `../views/order/admin/OrderManagement.vue`
- **AdminOrderDetail**: 更新组件路径从 `../views/admin/OrderDetail.vue` 到 `../views/order/admin/OrderDetail.vue`

### 2. student.js 文件更新

- **StudentOrders**: 更新组件路径从 `../views/order/Orders.vue` 到 `../views/order/student/OrderList.vue`
- **StudentOrdersDetail**: 更新组件路径从 `../views/order/OrdersDetail.vue` 到 `../views/order/student/OrderDetail.vue`
- **StudentTransactions**: 更新组件路径从 `../views/order/Transactions.vue` 到 `../views/order/student/OrderManagement.vue`
- **MyOrderList**: 更新组件路径从 `../views/order/OrderList.vue` 到 `../views/order/student/OrderList.vue`

### 3. teacher.js 文件更新

- **TeacherOrders**: 更新组件路径从 `../views/task/Orders.vue` 到 `../views/order/teacher/Orders.vue`
- **TeacherOrdersDetail**: 更新组件路径从 `../views/task/OrdersDetail.vue` 到 `../views/order/teacher/OrdersDetail.vue`
- **TeacherTransactions**: 更新组件路径从 `../views/task/Transactions.vue` 到 `../views/order/teacher/Transactions.vue`

## 技术实现

所有更新均通过修改路由文件中的 `component` 属性实现，保持路由名称、路径和元数据不变，仅更新组件引用路径以匹配实际文件位置。

## 注意事项

1. 确保更新后的路径与实际文件结构完全匹配
2. 测试所有更新后的路由，确保页面能够正常加载
3. 如有需要，可根据实际业务需求调整路由配置

## 部署建议

在部署前进行全面测试，确保所有路由跳转和组件加载正常。