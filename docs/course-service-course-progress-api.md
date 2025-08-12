# 课程服务 - 获取学生课程进度接口文档

## 接口概述

本接口用于获取指定学生的课程进度信息，包括课程ID、课程名称、教师姓名和进度百分比。

## 接口详情

### URL
`/api/v1/courses/students/:student_id/course-progress`

### 方法
GET

### 参数

#### 路径参数
- `student_id`: 学生ID (整数，必填)

#### 查询参数
- `page`: 页码 (整数，可选，默认值: 1)
- `pageSize`: 每页数量 (整数，可选，默认值: 10)

### 请求示例
```
GET /api/v1/courses/students/123/course-progress?page=1&pageSize=10
```

### 响应示例

#### 成功响应
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "course_id": 1,
        "course_name": "数学基础",
        "teacher_name": "张老师",
        "progress": 75
      },
      {
        "course_id": 2,
        "course_name": "编程入门",
        "teacher_name": "李老师",
        "progress": 40
      }
    ],
    "total": 2,
    "page": 1,
    "pageSize": 10
  }
}
```

#### 错误响应
```json
{
  "code": 400,
  "message": "Invalid student ID",
  "data": {
    "error": "strconv.ParseInt: parsing \"abc\": invalid syntax"
  }
}
```

## 实现说明

1. **处理器函数**: `GetCourseProgress`
2. **文件路径**: `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/handler/course_handler.go`
3. **主要逻辑**: 
   - 解析学生ID
   - 获取分页参数
   - 调用服务层方法 `h.service.GetCourseProgress` 获取课程进度数据
   - 返回标准格式的响应

## 注意事项

1. 接口需要JWT认证，请在请求头中携带有效的Authorization令牌
2. 当学生没有课程记录时，返回空列表
3. 进度值为0-100的整数，表示完成百分比