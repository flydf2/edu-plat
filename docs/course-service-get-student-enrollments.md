# 课程服务 - 获取学生报课信息接口开发

## 功能概述

开发了`/api/v1/courses/students/${studentId}`接口，用于获取指定学生的所有报课信息。该接口支持分页查询和条件过滤，并返回报课记录及相关课程信息。

## 修改文件列表

1. `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/handler/course_handler.go`
2. `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/service/course_service.go`
3. `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/repository/course_repository.go`

## 各文件修改详情

### 1. course_handler.go

- **路由注册**：在`RegisterRoutes`方法的受保护路由组中添加了`/students/:student_id`路由，映射到`GetStudentEnrollments`方法
- **方法实现**：添加了`GetStudentEnrollments`方法，实现了学生ID解析、分页处理、过滤参数构建、服务层调用及响应返回逻辑

### 2. course_service.go

- **接口定义**：在`CourseService`接口中添加了`GetStudentEnrollments`方法定义
- **方法实现**：在`courseService`结构体中添加了`GetStudentEnrollments`方法实现，调用仓库层方法获取数据

### 3. course_repository.go

- **接口定义**：在`CourseRepository`接口中添加了`GetStudentEnrollments`方法定义
- **方法实现**：在`courseRepository`结构体中添加了`GetStudentEnrollments`方法实现，包括查询构建、条件过滤、预加载课程信息、分页查询等逻辑

## 使用方法

### 请求URL
`GET /api/v1/courses/students/{studentId}`

### 请求参数

#### 路径参数
- `studentId`：学生ID，必填

#### 查询参数
- `page`：页码，默认为1
- `pageSize`：每页数量，默认为10
- `status`：报课状态过滤（可选）
- `courseId`：课程ID过滤（可选）

### 响应示例

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "userId": 1001,
        "courseId": 2001,
        "enrollTime": "2023-10-15T10:30:00Z",
        "status": "active",
        "Course": {
          "id": 2001,
          "title": "Python编程基础",
          "description": "Python入门课程",
          "teacherId": 3001,
          "price": 99.0
        }
      }
    ],
    "total": 10,
    "page": 1,
    "pageSize": 10
  }
}
```

## 注意事项

1. 接口需要认证，调用前需确保用户已登录并获得有效token
2. 学生ID需为有效的整数，否则会返回参数错误
3. 分页参数默认值为page=1，pageSize=10
4. 过滤参数`status`和`courseId`为可选参数，可根据需求添加
5. 响应中包含了报课记录及关联的课程信息，方便前端展示