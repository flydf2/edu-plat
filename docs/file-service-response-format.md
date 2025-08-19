# 📋 文件服务响应格式标准化文档

## 🎯 修改目标
统一文件服务API响应格式，提升接口一致性和可维护性，参考课程服务(course-service)的响应格式标准。

## 📝 修改详情

### 📁 新增文件
| 文件路径 | 说明 |
|---------|------|
| `/services/file-service/internal/dto/response/standard_response.go` | 标准响应结构体定义 |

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

#### 📂 file_handler.go
| 函数名 | 功能 | 状态 | 主要变更 |
|--------|------|------|----------|
| `UploadFile` | 单文件上传 | ✅ 已更新 | 所有响应统一为标准格式 |
| `BatchUploadFiles` | 批量文件上传 | ✅ 已更新 | 所有响应统一为标准格式 |
| `GetFileByID` | 获取单个文件信息 | ✅ 已更新 | 所有响应统一为标准格式 |
| `GetUserFiles` | 获取用户文件列表 | ✅ 已更新 | 所有响应统一为标准格式 |
| `UpdateFile` | 更新文件信息 | ✅ 已更新 | 所有响应统一为标准格式 |
| `DeleteFile` | 删除文件 | ✅ 已更新 | 所有响应统一为标准格式 |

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
  "data": {
    // 错误详情
  }
}
```

## 💻 使用示例

### 🟢 成功响应示例
```go
// 文件上传成功
c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(uploadResponse))

// 示例输出
{
  "code": 201,
  "message": "Success",
  "data": {
    "id": 1,
    "fileName": "example.pdf",
    "fileURL": "https://example.com/uploads/2024/01/example.pdf",
    "fileSize": 102400,
    "fileType": "application/pdf",
    "createdAt": "2024-01-15T10:30:00Z"
  }
}
```

### 🔴 错误响应示例
```go
// 文件大小超限
c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
  http.StatusBadRequest,
  "文件大小超限",
  map[string]interface{}{
    "error": "文件大小超过限制",
    "maxSize": 52428800,
    "actualSize": 104857600,
  },
))

// 示例输出
{
  "code": 400,
  "message": "文件大小超限",
  "data": {
    "error": "文件大小超过限制",
    "maxSize": 52428800,
    "actualSize": 104857600
  }
}
```

## 🔄 变更对比

### 修改前响应格式
```go
// 错误响应
c.JSON(http.StatusBadRequest, gin.H{"error": "File size exceeds maximum limit"})

// 输出：
// {"error": "File size exceeds maximum limit"}
```

### 修改后响应格式
```go
// 错误响应
c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
  http.StatusBadRequest,
  "文件大小超限",
  map[string]interface{}{
    "error": "文件大小超过限制",
    "maxSize": maxFileSize,
    "actualSize": header.Size,
  },
))

// 输出：
// {
//   "code": 400,
//   "message": "文件大小超限",
//   "data": {
//     "error": "文件大小超过限制",
//     "maxSize": 52428800,
//     "actualSize": 104857600
//   }
// }
```

## 📅 版本信息
- **修改时间**: 2024-01-15 15:30:00
- **版本**: v1.0.0
- **作者**: 文件服务开发团队
- **参考标准**: 课程服务响应格式规范

## 🚀 后续计划
- [ ] 添加文件预览功能响应格式
- [ ] 实现文件分片上传响应格式
- [ ] 添加文件访问权限验证响应格式
- [ ] 集成OpenAPI文档自动生成