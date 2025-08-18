# 课程服务表名规范化更新记录

## 更新概述
为了统一数据库表名命名规范，避免表名冲突，本次更新对course-service中的所有表名进行了规范化处理，统一添加了服务前缀`course_service_`。

## 修改内容

### 模型文件更新

1. **Category模型**
   - 文件路径：`internal/model/category.go`
   - 修改：将TableName方法返回值从`"categories"`更新为`"course_service_categories"`

2. **ScoreRecord模型**
   - 文件路径：`internal/model/score_record.go`
   - 修改：将TableName方法返回值从`"score_records"`更新为`"course_service_score_records"`

3. **Class模型**
   - 文件路径：`internal/model/class.go`
   - 修改：添加TableName方法，返回`"course_service_classes"`

4. **新增Comment模型**
   - 文件路径：`internal/model/comment.go`
   - 修改：创建新模型，添加TableName方法，返回`"course_service_comments"`

5. **新增RatingSummary模型**
   - 文件路径：`internal/model/rating_summary.go`
   - 修改：创建新模型，添加TableName方法，返回`"course_service_rating_summaries"`

### 迁移文件更新

1. **成绩记录迁移文件**
   - 文件路径：`migrations/20231215100000_create_score_records_table.go`
   - 修改：更新索引操作中的表名为`"course_service_score_records"`

2. **评论相关迁移文件**
   - 文件路径：`migrations/20231115100000_create_comment_tables.go`
   - 修改：将创建和删除表的SQL语句中的表名分别更新为`"course_service_comments"`和`"course_service_rating_summaries"`

### 仓库层代码更新

1. **课程仓库**
   - 文件路径：`internal/repository/course_repository.go`
   - 修改：更新GetStudentAverageScore方法中的表名引用为`"course_service_score_records"`

### 测试脚本更新

1. **测试数据生成脚本**
   - 文件路径：`scripts/gen_score_records_test_data.go`
   - 修改：更新索引操作中的表名为`"course_service_score_records"`

## 模型表名列表

| 模型名称 | 表名 |
|---------|------|
| Course | course_service_courses |
| Chapter | course_service_chapters |
| Lesson | course_service_lessons |
| Enrollment | course_service_enrollments |
| Category | course_service_categories |
| Class | course_service_classes |
| ScoreRecord | course_service_score_records |
| Comment | course_service_comments |
| RatingSummary | course_service_rating_summaries |

## 注意事项

1. 所有新创建的模型都应该遵循表名规范化命名规则，添加服务前缀
2. 数据库迁移时应确保表名与模型定义一致
3. 使用原生SQL查询时，应直接使用完整的表名（包括服务前缀）
4. 后续新增功能时，应继续遵循此命名规范

---
更新日期：2024-03-21
更新人：Trae AI