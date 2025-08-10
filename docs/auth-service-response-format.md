# Auth Service 接口响应格式规范

## 修改背景
为了统一服务接口的响应格式，提高前后端交互的一致性，对auth-service的所有接口响应格式进行了标准化改造。

## 标准响应格式定义
采用以下标准响应格式：
```go
// StandardResponse 标准响应结构
type StandardResponse struct {
	Code    int         `json:"code"`    // 状态码
	Message string      `json:"message"` // 消息描述
	Data    interface{} `json:"data"`    // 数据内容
}
```

## 响应方法
提供以下构造函数用于创建标准响应：

### 成功响应
```go
// NewStandardSuccessResponse 创建标准成功响应
func NewStandardSuccessResponse(data interface{}) StandardResponse {
	return StandardResponse{
		Code:    200,
		Message: "success",
		Data:    data,
	}
}
```

### 错误响应
```go
// NewStandardErrorResponse 创建标准错误响应
func NewStandardErrorResponse(code int, message string, data interface{}) StandardResponse {
	// 确保data不为nil
	if data == nil {
		data = map[string]interface{}{}
	}
	return StandardResponse{
		Code:    code,
		Message: message,
		Data:    data,
	}
}
```

## 实现文件
- 标准响应定义: `/System/Volumes/Data/webcode/service-edt-plat/services/auth-service/internal/dto/response/standard_response.go`
- 修改的处理器: `/System/Volumes/Data/webcode/service-edt-plat/services/auth-service/internal/handler/auth_handler.go`

## 响应示例

### 成功响应
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

### 错误响应
```json
{
  "code": 401,
  "message": "Invalid username or password",
  "data": {}
}
```

## 修改内容
1. 创建了标准响应结构体及构造函数
2. 更新了auth_handler.go中的所有接口响应，替换为标准响应格式
3. 移除了原有的timestamp字段
4. 统一使用data字段存储响应数据
5. 确保data字段在所有响应中都存在

## 修改时间
2023-10-17 16:45:30