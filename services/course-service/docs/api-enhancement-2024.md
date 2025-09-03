# Course Service API 增强文档

## 概述
本文档记录了course-service中新增的API接口，这些接口与frontend中的enrollment.ts API保持一致。

## 新增的API接口

### 1. 报名状态管理
- **PUT** `/courses/enrollments/:enrollmentId/status` - 更新报名状态
  - 功能：更新指定报名的状态
  - 参数：`{ "status": "active|completed|cancelled|expired" }`
  - 权限：需要JWT认证

### 2. 学习进度管理
- **PUT** `/courses/:id/progress` - 更新学习进度
  - 功能：更新用户在指定课程的学习进度
  - 参数：`{ "progress": 0-100, "current_lesson_id": 课时ID, "last_study_time": "时间" }`
  - 权限：需要JWT认证

- **GET** `/courses/:id/learning-progress` - 获取学习进度详情
  - 功能：获取用户在指定课程的详细学习进度
  - 返回：课程ID、进度、当前课时、已完成课时、最后学习时间、总学习时长
  - 权限：需要JWT认证

- **POST** `/courses/:id/lessons/:lessonId/complete` - 标记课时完成
  - 功能：标记指定课时为已完成状态
  - 权限：需要JWT认证

### 3. 学习笔记管理
- **POST** `/courses/:id/lessons/:lessonId/notes` - 保存学习笔记
  - 功能：保存用户在指定课时的学习笔记
  - 参数：`{ "notes": "笔记内容" }`
  - 权限：需要JWT认证

- **GET** `/courses/:id/lessons/:lessonId/notes` - 获取学习笔记
  - 功能：获取用户在指定课时的学习笔记
  - 权限：需要JWT认证

### 4. 测验和学习时长
- **POST** `/courses/:id/lessons/:lessonId/quiz` - 提交测验答案
  - 功能：提交测验答案并获取结果
  - 参数：`{ "answers": [答案数组] }`
  - 返回：分数、正确数量、总数量、是否通过
  - 权限：需要JWT认证

- **POST** `/courses/:id/lessons/:lessonId/study-time` - 记录学习时长
  - 功能：记录用户在指定课时的学习时长
  - 参数：`{ "duration": 学习时长(秒) }`
  - 权限：需要JWT认证

## 新增的数据模型

### 1. LessonProgress (课时进度)
- 记录用户在每个课时的学习进度
- 包含完成状态、进度百分比、完成时间、学习时长等

### 2. LearningNotes (学习笔记)
- 存储用户在每个课时的学习笔记
- 支持创建和更新操作

### 3. StudyRecord (学习记录)
- 记录用户的学习时长
- 用于统计和分析学习行为

### 4. QuizResult (测验结果)
- 存储用户的测验答案和成绩
- 支持JSON格式的答案数组

## 修改的现有模型

### Enrollment (报名模型)
新增字段：
- `progress`: 学习进度(0-100)
- `current_lesson_id`: 当前学习的课时ID
- `last_study_time`: 最后学习时间

## 技术实现

### 架构层次
- Handler层：处理HTTP请求和响应
- Service层：业务逻辑处理
- Repository层：数据访问和持久化

### 数据库设计
- 所有新增表都遵循统一的命名规范：`course_service_*`
- 使用GORM作为ORM框架
- 支持软删除和时间戳

### 错误处理
- 统一的错误响应格式
- 详细的日志记录
- 适当的HTTP状态码

## 注意事项

1. **权限控制**：所有新增接口都需要JWT认证
2. **数据验证**：在Service层进行业务规则验证
3. **日志记录**：所有操作都有详细的日志记录
4. **事务处理**：涉及多表操作时使用数据库事务
5. **性能考虑**：避免嵌套查询，使用适当的索引

## 测试建议

1. 单元测试：测试Service层的业务逻辑
2. 集成测试：测试完整的API流程
3. 性能测试：测试高并发场景下的性能表现
4. 安全测试：验证权限控制和输入验证

## 部署说明

1. 需要执行数据库迁移脚本创建新表
2. 更新API文档
3. 配置监控和告警
4. 进行灰度发布测试
