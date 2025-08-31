# 订单相关路由更新文档

## 更新说明

按照项目架构调整需求，将订单相关页面独立处理，从原有的task和student目录迁移到专门的order目录中进行模块化管理。

## 学生端路由更新

以下学生端订单相关路由的组件路径已更新：

1. **StudentOrders**
   - 旧路径：`../views/task/Orders.vue`
   - 新路径：`../views/order/Orders.vue`
   - 路由名称：StudentOrders
   - 路由路径：/student/orders

2. **StudentOrdersDetail**
   - 旧路径：`../views/task/OrdersDetail.vue`
   - 新路径：`../views/order/OrdersDetail.vue`
   - 路由名称：StudentOrdersDetail
   - 路由路径：/student/orders/:id

3. **StudentTransactions**
   - 旧路径：`../views/task/Transactions.vue`
   - 新路径：`../views/order/Transactions.vue`
   - 路由名称：StudentTransactions
   - 路由路径：/student/transactions

4. **StudentCheckin**
   - 旧路径：`../views/task/Checkin.vue`
   - 新路径：`../views/order/Checkin.vue`
   - 路由名称：StudentCheckin
   - 路由路径：/student/checkin/:transactionId

5. **MyOrderList**
   - 旧路径：`../views/student/OrderList.vue`
   - 新路径：`../views/order/OrderList.vue`
   - 路由名称：MyOrderList
   - 路由路径：/student/orderlist

## 教师端路由更新

以下教师端订单相关路由的组件路径已更新：

1. **TeacherOrders**
   - 旧路径：`../views/task/Orders.vue`
   - 新路径：`../views/order/Orders.vue`
   - 路由名称：TeacherOrders
   - 路由路径：/teacher/orders

2. **TeacherOrdersDetail**
   - 旧路径：`../views/task/OrdersDetail.vue`
   - 新路径：`../views/order/OrdersDetail.vue`
   - 路由名称：TeacherOrdersDetail
   - 路由路径：/teacher/orders/:id

3. **TeacherTransactions**
   - 旧路径：`../views/task/Transactions.vue`
   - 新路径：`../views/order/Transactions.vue`
   - 路由名称：TeacherTransactions
   - 路由路径：/teacher/transactions

## 文件结构变更

- 新增目录：`src/views/order/`
- 原有的订单相关组件从`src/views/task/`和`src/views/student/`迁移到`src/views/order/`

## 技术实现

路由更新通过修改`src/router/student.js`和`src/router/teacher.js`文件中的组件导入路径实现，确保路由配置与新的文件结构保持一致。

## 注意事项

1. 请确保对应组件文件已经正确迁移到新的目录位置
2. 如果存在相关的导航链接，请确保导航链接的路径与路由配置一致
3. 如发现路由无法正常访问，请检查组件文件是否存在于新的路径下

## 更新时间

2024-01-15T00:00:00.000Z

## 相关文件

- `src/router/student.js`
- `src/router/teacher.js`
- `src/views/order/` 目录下的相关组件文件