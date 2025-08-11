# 课程服务响应格式标准化修改记录

## 修改背景
为了统一API响应格式，参考`auth-service-response-format.md`文档，对课程服务的处理器文件进行了响应格式标准化修改。

## 修改内容
1. 创建了标准响应结构体文件：
   - `/services/course-service/internal/dto/response/standard_response.go`
   - 定义了`StandardResponse`结构体及`NewStandardSuccessResponse`和`NewStandardErrorResponse`构造函数

2. 修改了以下处理器文件中的函数响应格式：
   - `category_handler.go`
     - `CreateCategory`
     - `GetCategoryList`
   - `course_handler.go`
     - `CreateCourse`
     - `GetCourseList`
     - `GetCourseByID`
     - `UpdateCourse`
     - `DeleteCourse`
     - `GetChaptersByCourseID`
     - `GetLessonsByChapterID`

## 标准响应格式说明
### 成功响应
```go
{
  "code": 200,
  "message": "Success",
  "data": {}
}
```

### 错误响应
```go
{
  "code": 400,
  "message": "Error message",
  "details": {}
}
```

## 构造函数使用示例
### 成功响应
```go
c.JSON(http.StatusOK, response.NewStandardSuccessResponse(data))
```

### 错误响应
```go
c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
  http.StatusBadRequest,
  "Invalid request",
  map[string]interface{}{"error": err.Error()},
))
```

## 修改时间
2023-11-08 10:15:30