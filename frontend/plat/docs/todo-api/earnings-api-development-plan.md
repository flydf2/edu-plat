# 收入管理API接口开发计划

## 概述
为支持教师收入管理页面的完整功能，需要开发一套完整的收入管理API接口。这些接口将处理收入统计、提现管理、数据导出等核心功能。

## 需要开发的API接口

### 1. 收入概览接口
- **接口路径**: `GET /earnings/overview`
- **功能描述**: 获取教师的收入概览数据
- **返回数据**: 总收入、本月收入、销售课程数、学生总数、可提现余额等
- **权限要求**: 需要教师身份验证

### 2. 课程收入排行接口
- **接口路径**: `GET /earnings/course-rankings`
- **功能描述**: 获取教师课程的收入排行数据
- **查询参数**: limit (可选，限制返回数量)
- **返回数据**: 课程收入排行列表，包含趋势变化率

### 3. 收入明细接口
- **接口路径**: `GET /earnings/details`
- **功能描述**: 获取教师的收入明细列表
- **查询参数**: 
  - startDate: 开始日期
  - endDate: 结束日期
  - status: 收入状态
  - courseId: 课程ID
  - studentId: 学生ID
  - page: 页码
  - pageSize: 每页大小
  - sortBy: 排序字段
  - sortOrder: 排序顺序
- **返回数据**: 分页的收入明细数据

### 4. 收入趋势接口
- **接口路径**: `GET /earnings/trend`
- **功能描述**: 获取收入趋势数据，用于图表展示
- **查询参数**: timeRange (时间范围)
- **返回数据**: 日期数组、收入数组、学生数量数组

### 5. 余额查询接口
- **接口路径**: `GET /earnings/balance`
- **功能描述**: 获取教师的可提现余额信息
- **返回数据**: 可提现余额、待结算金额、总收入

### 6. 提现申请接口
- **接口路径**: `POST /earnings/withdrawal`
- **功能描述**: 提交提现申请
- **请求数据**: 提现金额、提现方式、备注、账户信息
- **返回数据**: 提现申请ID、状态、消息

### 7. 提现记录接口
- **接口路径**: `GET /earnings/withdrawal-history`
- **功能描述**: 获取提现记录列表
- **查询参数**: 分页参数、状态筛选、时间范围
- **返回数据**: 分页的提现记录数据

### 8. 取消提现接口
- **接口路径**: `POST /earnings/withdrawal/{id}/cancel`
- **功能描述**: 取消提现申请
- **路径参数**: 提现申请ID
- **返回数据**: 操作结果

### 9. 数据导出接口
- **接口路径**: `GET /earnings/export`
- **功能描述**: 导出收入明细数据
- **查询参数**: 同收入明细接口
- **返回数据**: Excel/CSV文件流

### 10. 收入统计报表接口
- **接口路径**: `GET /earnings/report`
- **功能描述**: 获取详细的收入统计报表
- **查询参数**: 时间范围等
- **返回数据**: 汇总数据、趋势数据、排行榜数据

## 数据库表设计

### 1. 收入记录表 (teacher_earnings)
```sql
CREATE TABLE teacher_earnings (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  teacher_id BIGINT NOT NULL COMMENT '教师ID',
  course_id BIGINT NOT NULL COMMENT '课程ID',
  student_id BIGINT NOT NULL COMMENT '学生ID',
  order_id BIGINT NOT NULL COMMENT '订单ID',
  order_no VARCHAR(50) NOT NULL COMMENT '订单号',
  amount DECIMAL(10,2) NOT NULL COMMENT '订单金额',
  commission DECIMAL(10,2) NOT NULL COMMENT '平台抽成',
  net_amount DECIMAL(10,2) NOT NULL COMMENT '实际收入',
  status ENUM('pending', 'settled', 'processing', 'failed') DEFAULT 'pending' COMMENT '结算状态',
  settlement_date DATETIME COMMENT '结算日期',
  remark TEXT COMMENT '备注',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_teacher_id (teacher_id),
  INDEX idx_course_id (course_id),
  INDEX idx_student_id (student_id),
  INDEX idx_order_id (order_id),
  INDEX idx_status (status),
  INDEX idx_created_at (created_at)
) COMMENT='教师收入记录表';
```

### 2. 提现记录表 (teacher_withdrawals)
```sql
CREATE TABLE teacher_withdrawals (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  teacher_id BIGINT NOT NULL COMMENT '教师ID',
  amount DECIMAL(10,2) NOT NULL COMMENT '提现金额',
  method ENUM('bank', 'alipay', 'wechat') NOT NULL COMMENT '提现方式',
  status ENUM('pending', 'processing', 'completed', 'failed', 'cancelled') DEFAULT 'pending' COMMENT '提现状态',
  account_info TEXT COMMENT '账户信息',
  remark TEXT COMMENT '备注',
  processed_at DATETIME COMMENT '处理时间',
  failure_reason TEXT COMMENT '失败原因',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_teacher_id (teacher_id),
  INDEX idx_status (status),
  INDEX idx_created_at (created_at)
) COMMENT='教师提现记录表';
```

### 3. 收入统计表 (teacher_earnings_stats)
```sql
CREATE TABLE teacher_earnings_stats (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  teacher_id BIGINT NOT NULL COMMENT '教师ID',
  stat_date DATE NOT NULL COMMENT '统计日期',
  daily_revenue DECIMAL(10,2) DEFAULT 0 COMMENT '日收入',
  daily_orders INT DEFAULT 0 COMMENT '日订单数',
  daily_students INT DEFAULT 0 COMMENT '日新增学生数',
  monthly_revenue DECIMAL(10,2) DEFAULT 0 COMMENT '月收入',
  monthly_orders INT DEFAULT 0 COMMENT '月订单数',
  monthly_students INT DEFAULT 0 COMMENT '月新增学生数',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uk_teacher_date (teacher_id, stat_date),
  INDEX idx_teacher_id (teacher_id),
  INDEX idx_stat_date (stat_date)
) COMMENT='教师收入统计表';
```

## 微服务架构

### 1. 收入管理服务 (Earnings Service)
- **职责**: 处理所有收入相关的业务逻辑
- **主要功能**:
  - 收入统计和计算
  - 提现申请处理
  - 数据报表生成
  - 余额管理

### 2. 订单服务 (Order Service)
- **职责**: 提供订单数据支持
- **接口**: 查询订单信息、订单状态等

### 3. 课程服务 (Course Service)
- **职责**: 提供课程数据支持
- **接口**: 查询课程信息、学生数量等

### 4. 用户服务 (User Service)
- **职责**: 提供用户身份验证和权限管理
- **接口**: 验证教师身份、获取用户信息等

## 开发优先级

### 高优先级 (第一阶段)
1. 收入概览接口
2. 收入明细接口
3. 余额查询接口
4. 提现申请接口

### 中优先级 (第二阶段)
1. 课程收入排行接口
2. 收入趋势接口
3. 提现记录接口
4. 取消提现接口

### 低优先级 (第三阶段)
1. 数据导出接口
2. 收入统计报表接口
3. 收入统计表优化

## 技术实现要点

### 1. 数据一致性
- 使用事务确保收入计算和余额更新的原子性
- 实现幂等性，避免重复提交

### 2. 性能优化
- 对统计数据进行预计算和缓存
- 使用数据库索引优化查询性能
- 实现分页查询，避免大数据量问题

### 3. 安全性
- 严格的权限验证
- 敏感数据加密
- 操作日志记录

### 4. 可扩展性
- 支持多种提现方式
- 可配置的抽成比例
- 灵活的统计维度

## 测试计划

### 1. 单元测试
- API接口逻辑测试
- 数据计算准确性测试
- 错误处理测试

### 2. 集成测试
- 微服务间通信测试
- 数据库操作测试
- 第三方支付接口测试

### 3. 性能测试
- 并发请求测试
- 大数据量查询测试
- 响应时间测试

## 部署和监控

### 1. 部署策略
- 使用Docker容器化部署
- 支持蓝绿部署和滚动更新
- 环境配置管理

### 2. 监控指标
- API响应时间
- 错误率统计
- 业务指标监控
- 系统资源使用情况

### 3. 日志管理
- 结构化日志记录
- 日志聚合和分析
- 异常告警机制

## 总结

收入管理API接口的开发将显著提升教师收入管理页面的功能完整性和用户体验。通过合理的架构设计和实现，可以确保系统的稳定性、性能和可扩展性。建议按照优先级分阶段实施，确保核心功能优先上线。
