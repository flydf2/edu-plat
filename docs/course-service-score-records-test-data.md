# 成绩记录功能测试数据生成

## 功能概述
本文档记录了如何为course-service的score_records表创建测试数据。通过运行提供的脚本，可以自动创建数据表（如果不存在）并生成100条测试数据。

## 修改文件列表
- `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/scripts/gen_score_records_test_data.go`: 生成测试数据的Go脚本
- 本文档: `/System/Volumes/Data/webcode/service-edt-plat/docs/course-service-score-records-test-data.md`

## 脚本实现详情
脚本 `gen_score_records_test_data.go` 实现了以下功能：
1. 加载项目配置文件 `config.yaml`
2. 连接MySQL数据库
3. 使用GORM自动迁移创建score_records表
4. 添加索引（与迁移文件中定义的一致）
5. 生成100条测试数据并插入数据库

## 运行方法
1. 确保已经安装了Go环境和项目依赖
2. 确保MySQL服务正在运行且配置正确
3. 导航到脚本目录：
   ```bash
   cd /System/Volumes/Data/webcode/service-edt-plat/services/course-service/scripts
   ```
4. 运行脚本：
   ```bash
   go run gen_score_records_test_data.go
   ```

## 测试数据说明
生成的测试数据包含以下字段：
- `student_id`: 1-50之间的随机整数，表示学生ID
- `course_id`: 1-20之间的随机整数，表示课程ID
- `lesson_id`: 1-100之间的随机整数，表示课时ID
- `score`: 50-100之间的随机浮点数（保留两位小数），表示成绩
- `type`: 随机从`exam`, `assignment`, `quiz`, `project`, `participation`中选择，表示成绩类型
- `created_at`和`updated_at`: 随机生成的过去30天内的时间

## 注意事项
1. 运行脚本前，请确保`config.yaml`中的数据库配置正确
2. 脚本会先清空score_records表中的现有数据，然后再插入新数据
3. 如果表已存在，脚本会自动添加缺失的索引
4. 运行脚本需要Go环境和项目依赖
5. 生成的数据仅用于测试目的

## 数据结构验证
运行脚本后，可以通过以下SQL语句验证数据是否成功插入：
```sql
SELECT COUNT(*) FROM score_records;
SELECT * FROM score_records LIMIT 10;
```