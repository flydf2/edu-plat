# Course Service 数据库变更总结

## 概述
本文档总结了为支持新增API接口而进行的数据库变更，包括新增字段和新表的创建。

## 数据库信息
- **数据库名**: `course_service`
- **变更时间**: 2024年
- **变更类型**: 新增字段 + 新增表

## 变更详情

### 1. 现有表字段增强

#### course_service_enrollments 表
**新增字段**:
- `progress` - INT类型，默认值0，学习进度(0-100)
- `current_lesson_id` - BIGINT类型，可为空，当前学习的课时ID
- `last_study_time` - DATETIME类型，可为空，最后学习时间

**新增索引**:
- `idx_current_lesson_id` - 优化按当前课时查询
- `idx_last_study_time` - 优化按学习时间查询

### 2. 新增数据表

#### course_service_lesson_progress (课时进度表)
**用途**: 记录用户在每个课时的学习进度
**主要字段**:
- `id` - 主键
- `user_id` - 用户ID
- `course_id` - 课程ID  
- `lesson_id` - 课时ID
- `completed` - 是否完成
- `progress` - 进度百分比
- `completed_at` - 完成时间
- `study_time` - 学习时长(秒)

**索引**: 用户ID、课程ID、课时ID、完成状态、完成时间

#### course_service_learning_notes (学习笔记表)
**用途**: 存储用户在每个课时的学习笔记
**主要字段**:
- `id` - 主键
- `user_id` - 用户ID
- `course_id` - 课程ID
- `lesson_id` - 课时ID
- `notes` - 笔记内容(TEXT类型)

**索引**: 用户ID、课程ID、课时ID、创建时间、更新时间

#### course_service_study_records (学习记录表)
**用途**: 记录用户的学习时长，用于统计和分析
**主要字段**:
- `id` - 主键
- `user_id` - 用户ID
- `course_id` - 课程ID
- `lesson_id` - 课时ID
- `duration` - 学习时长(秒)
- `recorded_at` - 记录时间

**索引**: 用户ID、课程ID、课时ID、记录时间

#### course_service_quiz_results (测验结果表)
**用途**: 存储用户的测验答案和成绩
**主要字段**:
- `id` - 主键
- `user_id` - 用户ID
- `course_id` - 课程ID
- `lesson_id` - 课时ID
- `score` - 得分
- `answers` - 答案数组(JSON类型)
- `submitted_at` - 提交时间

**索引**: 用户ID、课程ID、课时ID、提交时间

## 表关系图

```
course_service_enrollments (报名表)
├── progress (学习进度)
├── current_lesson_id (当前课时)
└── last_study_time (最后学习时间)

course_service_lesson_progress (课时进度)
├── user_id → enrollments.user_id
├── course_id → enrollments.course_id
└── lesson_id → lessons.id

course_service_learning_notes (学习笔记)
├── user_id → enrollments.user_id
├── course_id → enrollments.course_id
└── lesson_id → lessons.id

course_service_study_records (学习记录)
├── user_id → enrollments.user_id
├── course_id → enrollments.course_id
└── lesson_id → lessons.id

course_service_quiz_results (测验结果)
├── user_id → enrollments.user_id
├── course_id → enrollments.course_id
└── lesson_id → lessons.id
```

## 性能优化

### 索引策略
1. **复合索引**: 为常用查询组合创建索引
2. **时间索引**: 为时间相关字段创建索引，支持时间范围查询
3. **状态索引**: 为状态字段创建索引，支持状态筛选

### 查询优化
1. **避免嵌套查询**: 使用JOIN和适当的索引
2. **分页支持**: 所有列表查询都支持分页
3. **软删除**: 使用deleted_at字段实现软删除，避免数据丢失

## 数据完整性

### 外键约束
- 所有新表都通过user_id、course_id、lesson_id与现有表关联
- 支持级联删除和更新（在应用层处理）

### 默认值
- 数值字段设置合理的默认值
- 时间字段支持NULL值，便于处理未设置的情况

### 数据类型
- 使用适当的数据类型和长度
- JSON字段支持灵活的答案存储
- TEXT字段支持长文本内容

## 备份和恢复

### 备份策略
1. **全量备份**: 定期备份整个数据库
2. **增量备份**: 记录变更日志，支持增量恢复
3. **测试环境**: 在测试环境验证迁移脚本

### 恢复流程
1. 停止应用服务
2. 执行数据库恢复
3. 验证数据完整性
4. 重启应用服务

## 监控和维护

### 性能监控
1. **慢查询监控**: 监控执行时间过长的SQL
2. **索引使用率**: 监控索引的使用情况
3. **表大小监控**: 监控表数据增长情况

### 维护任务
1. **定期清理**: 清理过期的软删除记录
2. **索引重建**: 定期重建碎片化的索引
3. **统计信息更新**: 更新表的统计信息

## 注意事项

1. **数据迁移**: 在生产环境执行前，先在测试环境验证
2. **应用兼容性**: 确保应用代码与新的数据库结构兼容
3. **性能影响**: 新增索引可能影响写入性能，需要监控
4. **存储空间**: 新表会增加存储空间需求，需要评估

## 总结

本次数据库变更成功为course-service添加了支持新API接口所需的所有数据结构和字段。变更遵循了数据库设计的最佳实践，包括适当的索引、数据类型选择和性能优化。所有变更都已完成并验证，可以支持新API接口的正常运行。
