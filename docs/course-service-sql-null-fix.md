# 课程服务SQL NULL值处理修复

## 问题描述

在`course_repository.go`文件中的`GetStudentAverageScore`函数中，当学生没有成绩记录时，SQL查询`AVG(score)`会返回NULL值。由于函数返回类型是`float64`，当尝试将NULL值扫描到float64类型变量时，会出现以下错误：

```
sql: Scan error on column index 0, name "average_score": converting NULL to float64 is unsupported
```

## 解决方案

修改SQL查询语句，使用`COALESCE`函数将NULL值转换为0：

```go
query := r.db.WithContext(ctx).Table("score_records").
    Select("COALESCE(AVG(score), 0) as average_score").
    Where("student_id = ?", studentID)
```

`COALESCE`函数会返回参数列表中的第一个非NULL值，确保即使没有成绩记录，也会返回0而不是NULL。

## 修改文件

- `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/repository/course_repository.go`

## 验证方法

1. 对于没有成绩记录的学生，函数现在应该返回0而不是错误
2. 对于有成绩记录的学生，函数正常计算并返回平均成绩

## 修复时间