# 教师收入接口测试文档

## 接口信息

**接口地址**: `GET /api/v1/courses/teachers/{teacher_id}/revenue`

**请求方式**: GET

**请求参数**:
- `teacher_id` (路径参数): 教师ID (整数)

**响应格式**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_revenue": 12500.50,
    "monthly_revenue": {
      "2024-01": 3500.00,
      "2024-02": 4200.50,
      "2024-03": 4800.00
    }
  }
}
```

## 测试步骤

### 1. 准备测试数据

在order_service数据库中插入测试数据：

```sql
-- 插入测试订单
INSERT INTO order_service.orders (id, user_id, course_id, total_amount, status, payment_status, created_at, updated_at) VALUES
(1, 1001, 1, 100.00, 'completed', 'paid', '2024-01-15 10:00:00', '2024-01-15 10:00:00'),
(2, 1002, 2, 150.00, 'completed', 'paid', '2024-01-20 14:30:00', '2024-01-20 14:30:00'),
(3, 1003, 1, 200.00, 'completed', 'paid', '2024-02-10 09:15:00', '2024-02-10 09:15:00'),
(4, 1004, 3, 300.00, 'completed', 'paid', '2024-02-25 16:45:00', '2024-02-25 16:45:00'),
(5, 1005, 2, 250.00, 'completed', 'paid', '2024-03-05 11:20:00', '2024-03-05 11:20:00');

-- 插入测试订单项
INSERT INTO order_service.order_items (id, order_id, course_id, course_name, teacher_id, teacher_name, price, quantity, created_at, updated_at) VALUES
(1, 1, 1, 'Go语言基础', 1, '张老师', 100.00, 1, '2024-01-15 10:00:00', '2024-01-15 10:00:00'),
(2, 2, 2, 'Python进阶', 1, '张老师', 150.00, 1, '2024-01-20 14:30:00', '2024-01-20 14:30:00'),
(3, 3, 1, 'Go语言基础', 1, '张老师', 200.00, 1, '2024-02-10 09:15:00', '2024-02-10 09:15:00'),
(4, 4, 3, 'JavaScript实战', 2, '李老师', 300.00, 1, '2024-02-25 16:45:00', '2024-02-25 16:45:00'),
(5, 5, 2, 'Python进阶', 1, '张老师', 250.00, 1, '2024-03-05 11:20:00', '2024-03-05 11:20:00');
```

### 2. 测试接口调用

**测试教师ID=1的收入**：

```bash
curl -X GET "http://localhost:8080/api/v1/courses/teachers/1/revenue"
```

**预期响应**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_revenue": 700.00,
    "monthly_revenue": {
      "2024-01": 250.00,
      "2024-02": 200.00,
      "2024-03": 250.00
    }
  }
}
```

**测试教师ID=2的收入**：

```bash
curl -X GET "http://localhost:8080/api/v1/courses/teachers/2/revenue"
```

**预期响应**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_revenue": 300.00,
    "monthly_revenue": {
      "2024-02": 300.00
    }
  }
}
```

### 3. 边界情况测试

**测试不存在的教师ID**：

```bash
curl -X GET "http://localhost:8080/api/v1/courses/teachers/999/revenue"
```

**预期响应**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_revenue": 0,
    "monthly_revenue": {}
  }
}
```

**测试无效的教师ID**：

```bash
curl -X GET "http://localhost:8080/api/v1/courses/teachers/abc/revenue"
```

**预期响应**：
```json
{
  "code": 400,
  "message": "Invalid teacher ID",
  "data": {
    "error": "strconv.ParseInt: parsing \"abc\": invalid syntax"
  }
}
```

## 实现说明

1. **总收入计算**：基于order_service.order_items表中指定teacher_id的所有已完成订单的收入总和
2. **月度收入**：按月份分组统计指定教师的收入，格式为YYYY-MM
3. **数据过滤**：只统计状态为'completed'且支付状态为'paid'的订单
4. **错误处理**：包含参数验证和数据库查询错误的处理

## 注意事项

- 接口为公开路由，无需认证即可访问
- 返回的收入数据为浮点数，保留两位小数
- 月度收入按订单创建时间进行分组
- 如果教师没有任何订单，返回的总收入为0，月度收入为空对象