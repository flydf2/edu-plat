# 用户服务接口响应格式规范

## 修改目的
为了统一API接口响应格式，提供一致的用户体验，将用户服务所有接口的响应格式标准化为`{code: number, message: string, data: object}`结构。

## 修改内容
1. 创建了标准响应结构体`StandardResponse`和相应的构造函数
   - `NewStandardSuccessResponse(data interface{})`：用于成功响应
   - `NewStandardErrorResponse(code int, message string, data interface{})`：用于错误响应

2. 替换了所有处理器中的响应方法
   - 将`response.NewSuccessResponse`替换为`response.NewStandardSuccessResponse`\   - 将`response.NewErrorResponse`替换为`response.NewStandardErrorResponse`

3. 标准响应格式特点
   - 移除了`timestamp`字段
   - 错误响应不再使用`errors`字段，统一使用`data`字段
   - 确保`data`字段始终存在，即使为空也会返回`{}`

## 实现文件
- 标准响应定义：<mcfile name="standard_response.go" path="/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/dto/response/standard_response.go"></mcfile>
- 用户处理器：<mcfile name="user_handler.go" path="/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/handler/user_handler.go"></mcfile>
- 学生处理器：<mcfile name="student_handler.go" path="/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/handler/student_handler.go"></mcfile>
- 教师处理器：<mcfile name="teacher_handler.go" path="/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/handler/teacher_handler.go"></mcfile>

## 响应格式示例
### 成功响应
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "example",
    "email": "example@example.com"
  }
}
```

### 错误响应
```json
{
  "code": 400,
  "message": "参数错误",
  "data": {
    "error": "无效的用户ID"
  }
}
```

## 修改时间
2023-10-17 16:45:30