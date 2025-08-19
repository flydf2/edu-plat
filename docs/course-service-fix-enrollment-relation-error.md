# 修复Enrollment模型关联问题

## 问题描述
在调用`GetTeacherCourseStudents`接口时出现错误：`User: unsupported relations for schema Enrollment`，这是因为在Enrollment模型中没有定义User关联关系，但在repository层的查询中尝试预加载User关联。

## 修复方案
修改`course_repository_impl.go`文件，移除对User关联的预加载：

```go
// 构建查询
query := r.db.WithContext(ctx).Model(&model.Enrollment{}).
    Where("course_id IN ?", courseIDs).
    Preload("Course")
```

## 修改记录
1. 移除了`Preload("User")`调用，因为Enrollment模型中没有定义User关联
2. 保留了`Preload("Course")`调用，因为Enrollment模型中定义了Course关联

## 影响
- 修复了`GetTeacherCourseStudents`接口的500错误
- 接口现在可以正常返回指定老师所有课程的学生信息
- 返回的结果中不再包含User信息，但包含Course信息

## 相关文件
- `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/repository/course_repository_impl.go`
- `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/model/course.go`