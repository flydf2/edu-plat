# 课程服务测试数据添加记录

## 操作概述

- **操作时间**：当前时间
- **操作目标**：为`course_service.courses`表添加30条测试数据
- **操作结果**：成功添加30条测试数据

## 表结构信息

`course_service.courses`表结构如下：

| 字段名       | 类型                          | 描述                |
|--------------|-------------------------------|---------------------|
| id           | bigint                        | 主键ID              |
| title        | varchar(255)                  | 课程标题            |
| description  | text                          | 课程描述            |
| cover_image  | varchar(255)                  | 封面图片            |
| price        | decimal(10,2)                 | 价格                |
| original_price | decimal(10,2)                | 原价                |
| category_id  | bigint                        | 分类ID              |
| teacher_id   | bigint                        | 讲师ID              |
| level        | varchar(50)                   | 难度级别            |
| duration     | bigint                        | 时长                |
| status       | enum('draft','published','archived') | 状态        |
| start_date   | datetime(3)                   | 开始日期            |
| end_date     | datetime(3)                   | 结束日期            |
| created_at   | datetime(3)                   | 创建时间            |
| updated_at   | datetime(3)                   | 更新时间            |
| deleted_at   | datetime(3)                   | 删除时间            |

## 测试数据说明

添加的30条测试数据涵盖了不同的课程分类、难度级别和价格区间，讲师ID范围为101-130。

## 验证结果

执行以下查询验证数据添加成功：
```sql
SELECT COUNT(*) AS total_courses FROM course_service.courses
```

返回结果：
```
+---------------+
| total_courses |
+---------------+
| 30            |
+---------------+
```