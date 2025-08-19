# Task-Service 测试数据文档

## 数据库信息
- **数据库名**: task_service
- **配置文件**: /services/task-service/configs/config.yaml

## 数据表结构

### 1. users (用户表)
包含7个测试用户：3位老师、3位学生、1位管理员

| ID | 用户名 | 邮箱 | 角色 | 电话 |
|---|---|---|---|---|
| 1 | 张老师 | teacher1@example.com | teacher | 13800138001 |
| 2 | 李老师 | teacher2@example.com | teacher | 13800138002 |
| 3 | 王老师 | teacher3@example.com | teacher | 13800138003 |
| 4 | 小明同学 | student1@example.com | student | 13900139001 |
| 5 | 小红同学 | student2@example.com | student | 13900139002 |
| 6 | 小刚同学 | student3@example.com | student | 13900139003 |
| 7 | 管理员 | admin@example.com | admin | 13700137001 |

### 2. tasks (任务表)
包含6个测试任务：3个学生求助、3个老师授课

#### 学生求助任务
| ID | 标题 | 类型 | 科目 | 年级 | 价格 | 发布者 |
|---|---|---|---|---|---|---|
| 1 | 寻找数学家教 | tutoring_request | 数学 | 高二 | ¥200/小时 | 小明同学 |
| 2 | 英语口语提升 | tutoring_request | 英语 | 高三 | ¥300/小时 | 小红同学 |
| 3 | 物理竞赛辅导 | tutoring_request | 物理 | 高一 | ¥250/小时 | 小刚同学 |

#### 老师授课任务
| ID | 标题 | 类型 | 科目 | 年级 | 价格 | 发布者 |
|---|---|---|---|---|---|---|
| 4 | 资深数学家教 | teaching_offer | 数学 | 初高中 | ¥180/小时 | 张老师 |
| 5 | 英语专业辅导 | teaching_offer | 英语 | 初中-高中 | ¥220/小时 | 李老师 |
| 6 | 化学竞赛名师 | teaching_offer | 化学 | 高中 | ¥300/小时 | 王老师 |

### 3. applications (申请表)
包含8个申请记录

| ID | 任务ID | 申请人ID | 类型 | 状态 | 报价 | 消息 |
|---|---|---|---|---|---|---|
| 1 | 1 | 1 | teacher | pending | ¥180 | 5年数学教学经验，专门辅导函数和导数 |
| 2 | 1 | 2 | teacher | pending | ¥200 | 数学硕士，重点高中任教 |
| 3 | 1 | 3 | teacher | accepted | ¥150 | 985大学毕业，3年一对一经验 |
| 4 | 2 | 1 | teacher | pending | ¥280 | 英语专业八级，雅思教学经验 |
| 5 | 2 | 3 | teacher | rejected | ¥320 | 海外留学，雅思口语训练 |
| 6 | 4 | 4 | student | pending | ¥170 | 高一学生，想提高数学成绩 |
| 7 | 4 | 5 | student | pending | ¥160 | 初三学生，提前学习高中内容 |
| 8 | 5 | 6 | student | accepted | ¥200 | 初二学生，提高英语口语 |

### 4. transactions (交易表)
包含3个已确认的交易

| ID | 任务ID | 老师ID | 学生ID | 状态 | 开始时间 | 结束时间 | 价格 | 支付状态 |
|---|---|---|---|---|---|---|---|---|
| 1 | 1 | 3 | 4 | confirmed | 2024-02-01 14:00 | 2024-02-01 16:00 | ¥200 | paid |
| 2 | 2 | 1 | 5 | confirmed | 2024-02-05 19:00 | 2024-02-05 20:30 | ¥300 | paid |
| 3 | 5 | 2 | 6 | confirmed | 2024-02-10 10:00 | 2024-02-10 11:30 | ¥220 | pending |

### 5. checkin_records (签到记录表)
包含6条签到记录

| ID | 交易ID | 用户ID | 类型 | 签到时间 | 状态 |
|---|---|---|---|---|---|
| 1 | 1 | 3 | teacher | 2024-02-01 13:55 | success |
| 2 | 1 | 4 | student | 2024-02-01 13:58 | success |
| 3 | 1 | 3 | teacher | 2024-02-01 15:55 | success |
| 4 | 1 | 4 | student | 2024-02-01 15:58 | success |
| 5 | 2 | 1 | teacher | 2024-02-05 18:55 | success |
| 6 | 2 | 5 | student | 2024-02-05 19:00 | success |

## 数据特点

### 1. 用户分布
- **老师**: 3人，涵盖数学、英语、化学科目
- **学生**: 3人，涵盖初中、高中各年级
- **管理员**: 1人

### 2. 任务类型
- **学生求助**: 3个，涵盖数学、英语、物理
- **老师授课**: 3个，涵盖数学、英语、化学

### 3. 申请状态
- **待处理**: 5个申请
- **已接受**: 2个申请
- **已拒绝**: 1个申请

### 4. 交易状态
- **已确认**: 3个交易
- **已支付**: 2个交易
- **待支付**: 1个交易

### 5. 价格范围
- **最低**: ¥150/小时
- **最高**: ¥320/小时
- **平均**: ¥235/小时

## 测试场景覆盖

### 1. 用户场景
- 老师申请学生发布的任务
- 学生申请老师发布的授课
- 管理员管理所有数据

### 2. 任务场景
- 学生寻找家教老师
- 老师发布授课信息
- 任务申请和匹配

### 3. 交易场景
- 课程预约和确认
- 支付状态跟踪
- 签到记录管理

### 4. 地理位置
- 北京各区域覆盖
- 精确坐标定位
- 服务半径设置

### 5. 时间安排
- 灵活的上课时间
- 周频次设置
- 节假日安排

## 使用方法

### 查询示例

#### 查看所有任务
```sql
SELECT t.*, u.username as publisher 
FROM task_service.tasks t 
JOIN task_service.users u ON t.user_id = u.id 
ORDER BY t.created_at DESC;
```

#### 查看申请统计
```sql
SELECT 
    t.title,
    COUNT(a.id) as total_applications,
    SUM(CASE WHEN a.status = 'pending' THEN 1 ELSE 0 END) as pending_count,
    SUM(CASE WHEN a.status = 'accepted' THEN 1 ELSE 0 END) as accepted_count,
    SUM(CASE WHEN a.status = 'rejected' THEN 1 ELSE 0 END) as rejected_count
FROM task_service.tasks t
LEFT JOIN task_service.applications a ON t.id = a.task_id
GROUP BY t.id, t.title;
```

#### 查看活跃用户
```sql
SELECT 
    u.username,
    u.role,
    COUNT(t.id) as published_tasks,
    COUNT(a.id) as applications_made
FROM task_service.users u
LEFT JOIN task_service.tasks t ON u.id = t.user_id
LEFT JOIN task_service.applications a ON u.id = a.applicant_id
GROUP BY u.id, u.username, u.role;
```

## 数据完整性

### 外键约束
- applications.task_id → tasks.id
- transactions.task_id → tasks.id
- checkin_records.transaction_id → transactions.id

### 索引优化
- 用户ID索引
- 任务类型索引
- 申请状态索引
- 地理位置索引

### 数据验证
- 价格非负
- 时间合理性
- 状态值约束
- 必填字段检查

## 扩展建议

### 1. 增加更多测试数据
- 不同城市的用户
- 更多科目和年级
- 不同价格区间

### 2. 添加时间序列数据
- 历史交易记录
- 用户评价数据
- 学习进度跟踪

### 3. 丰富业务场景
- 退款流程
- 投诉处理
- 优惠活动