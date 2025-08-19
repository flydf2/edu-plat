# 📋 课程服务响应格式标准化文档

## 🎯 修改目标
统一课程服务API响应格式，提升接口一致性和可维护性，参考认证服务(auth-service)的响应格式标准。

## 📝 修改详情

### 📁 新增文件
| 文件路径 | 说明 |
|---------|------|
| `/services/course-service/internal/dto/response/standard_response.go` | 标准响应结构体定义 |

### 🏗️ 结构体定义

#### ✅ StandardResponse 结构体
```go
type StandardResponse struct {
    Code    int         `json:"code"`    // HTTP状态码
    Message string      `json:"message"` // 响应消息
    Data    interface{} `json:"data"`    // 响应数据
}
```

#### 🔧 构造函数
- `NewStandardSuccessResponse(data interface{}) StandardResponse`
- `NewStandardErrorResponse(code int, message string, details interface{}) StandardResponse`

### 🔄 修改的处理器函数

#### 📂 category_handler.go
| 函数名 | 功能 | 状态 |
|--------|------|------|
| `CreateCategory` | 创建分类 | ✅ 已更新 |
| `GetCategoryList` | 获取分类列表 | ✅ 已更新 |

#### 📂 course_handler.go
| 函数名 | 功能 | 状态 |
|--------|------|------|
| `CreateCourse` | 创建课程 | ✅ 已更新 |
| `GetCourseList` | 获取课程列表 | ✅ 已更新 |
| `GetCourseByID` | 根据ID获取课程 | ✅ 已更新 |
| `UpdateCourse` | 更新课程信息 | ✅ 已更新 |
| `DeleteCourse` | 删除课程 | ✅ 已更新 |
| `GetChaptersByCourseID` | 获取课程章节 | ✅ 已更新 |
| `GetLessonsByChapterID` | 获取章节课时 | ✅ 已更新 |

## 📊 响应格式规范

### ✅ 成功响应格式
```json
{
  "code": 200,
  "message": "Success",
  "data": {
    // 具体业务数据
  }
}
```

### ❌ 错误响应格式
```json
{
  "code": 400,
  "message": "错误描述",
  "details": {
    // 错误详情
  }
}
```

## 💻 使用示例

### 🟢 成功响应示例
```go
// 返回成功响应
c.JSON(http.StatusOK, response.NewStandardSuccessResponse(data))

// 示例输出
{
  "code": 200,
  "message": "Success",
  "data": {
    "id": 1,
    "name": "Go语言入门"
  }
}
```

### 🔴 错误响应示例
```go
// 返回错误响应
c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
  http.StatusBadRequest,
  "参数验证失败",
  map[string]interface{}{
    "error": "课程名称不能为空",
    "field": "name"
  },
))

// 示例输出
{
  "code": 400,
  "message": "参数验证失败",
  "details": {
    "error": "课程名称不能为空",
    "field": "name"
  }
}
```

## 📅 版本信息
- **修改时间**: 2023-11-08 10:15:30
- **版本**: v1.0.0
- **作者**: 课程服务开发团队

## 🚀 后续计划
- [ ] 添加分页响应格式标准
- [ ] 实现国际化支持
- [ ] 添加响应时间统计
- [ ] 集成Swagger文档自动生成