# 课程服务 API 实现文档

## 概述
本文档详细描述了课程服务中与前端CourseDetail.vue页面相关的API接口实现。

## 已实现的接口

### 1. 获取课程详情
- **接口路径**: `/courses/:id`
- **请求方法**: GET
- **功能描述**: 获取指定ID的课程详细信息
- **参数**: 
  - `id`: 课程ID (路径参数)
- **返回值**: 
  ```go
  type Course struct {
    ID            int64     `json:"id"`
    Title         string    `json:"title"`
    Category      string    `json:"category"`
    Image         string    `json:"image"`
    Price         float64   `json:"price"`
    OriginalPrice float64   `json:"originalPrice,omitempty"`
    TeacherID     int64     `json:"teacherId"`
    Rating        float64   `json:"rating"`
    ReviewCount   int64     `json:"reviewCount"`
    StudentCount  int64     `json:"studentCount"`
    Description   string    `json:"description"`
    Outline       []Section `json:"outline"`
    Reviews       []Review  `json:"reviews"`
  }
  ```
- **实现位置**: 
  - 处理器: `services/course-service/internal/handler/course_handler.go` 中的 `GetCourseByID` 方法
  - 服务: `services/course-service/internal/service/course_service_impl.go` 中的 `GetCourseByID` 方法

### 2. 检查用户报名状态
- **接口路径**: `/courses/:id/check-enrollment`
- **请求方法**: GET
- **功能描述**: 检查当前用户是否已报名指定课程
- **参数**: 
  - `id`: 课程ID (路径参数)
  - `userID`: 用户ID (从认证上下文获取)
- **返回值**: 
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "enrolled": true
    }
  }
  ```
- **实现位置**: 
  - 处理器: 需要新增
  - 服务: `services/course-service/internal/service/course_service_impl.go` 中的 `CheckEnrollment` 方法

### 3. 学员报名课程
- **接口路径**: `/courses/:id/enroll`
- **请求方法**: POST
- **功能描述**: 学员报名指定课程
- **参数**: 
  - `id`: 课程ID (路径参数)
  - `userID`: 用户ID (从认证上下文获取)
- **返回值**: 
  ```json
  {
    "code": 200,
    "message": "报名成功",
    "data": null
  }
  ```
- **实现位置**: 
  - 处理器: `services/course-service/internal/handler/course_handler.go` 中的 `EnrollCourse` 方法
  - 服务: `services/course-service/internal/service/course_service_impl.go` 中的 `EnrollCourse` 方法

## 需要调用的其他服务接口

### 1. 获取教师信息
- **所属服务**: 用户服务
- **接口路径**: `/teachers/:id`
- **请求方法**: GET
- **功能描述**: 获取指定ID的教师信息
- **参数**: 
  - `id`: 教师ID (路径参数)
- **返回值**: 
  ```go
  type TeacherProfile struct {
    ID              int64    `json:"id"`
    Name            string   `json:"name"`
    Avatar          string   `json:"avatar"`
    Title           string   `json:"title"`
    Education       string   `json:"education"`
    Major           string   `json:"major"`
    University      string   `json:"university"`
    ExperienceYears int      `json:"experienceYears"`
    Subjects        []string `json:"subjects"`
    Introduction    string   `json:"introduction"`
  }
  ```
- **实现位置**: 
  - 处理器: `services/user-service/internal/handler/teacher_handler.go` 中的 `GetTeacherByID` 方法

### 2. 添加课程收藏
- **所属服务**: 课程服务
- **接口路径**: `/courses/:id/favorite`
- **请求方法**: POST
- **功能描述**: 添加课程到收藏
- **参数**: 
  - `id`: 课程ID (路径参数)
  - `userID`: 用户ID (从认证上下文获取)
- **返回值**: 
  ```json
  {
    "code": 200,
    "message": "收藏成功",
    "data": null
  }
  ```
- **实现状态**: 待实现

## 接口调用关系
1. 页面加载时，调用 `GetCourseByID` 获取课程详情
2. 使用课程详情中的 `TeacherID` 调用 `GetTeacherByID` 获取教师信息
3. 调用 `CheckEnrollment` 检查用户报名状态
4. 用户点击"立即报名"按钮时，调用 `EnrollCourse` 接口
5. 用户点击"收藏"按钮时，调用 `添加课程收藏` 接口

## 实现建议
1. 为 `CheckEnrollment` 方法添加对应的HTTP接口
2. 实现 `添加课程收藏` 功能的接口和业务逻辑
3. 确保所有接口都遵循项目的响应格式规范
4. 添加适当的错误处理和日志记录

## 文档更新记录
- 创建时间: 2023-11-22
- 更新时间: 2023-11-22