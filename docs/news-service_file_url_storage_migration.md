# news-service 文件上传功能迁移为URL存储

## 迁移日期
2023-xx-xx

## 主要变更

本迁移将 news-service 的文件上传功能完全修改为使用用户提供的URL地址进行存储。

### 核心修改

1. **文件服务接口重构**
   - 移除了 `UploadFile` 和 `BatchUploadFiles` 方法
   - 添加了 `SaveFileURL` 方法用于保存文件URL信息
   - 将 `GenerateFileURL` 重命名为 `GetFileURL`，简化了实现逻辑
   - 删除了 `FileUploadRequest` 结构
   - 移除了本地存储相关的依赖包（io, os, path/filepath）

2. **文件处理器更新**
   - 将 `/api/v1/files` POST 接口从 `UploadFile` 替换为 `SaveFileURL`
   - 新接口接收 JSON 格式的请求体，包含文件名、文件URL、文件大小和文件类型
   - 完善了 `DeleteFile` 方法的实现，添加了实际的服务调用

3. **主程序配置调整**
   - 移除了文件存储目录的中间件配置
   - 移除了静态文件服务路由 `/uploads`

## 功能变更说明

### 从本地文件存储转变为URL存储

1. **数据模型变化**
   - `FilePath` 字段现在存储的是完整的URL地址，而不是本地文件路径
   - 模型注释已更新，明确指出该字段存储URL信息

2. **API接口变化**
   - 原文件上传接口不再支持文件二进制上传
   - 新接口要求客户端提供完整的文件URL地址
   - 接口请求格式从 `multipart/form-data` 改为 `application/json`

3. **文件管理流程**
   - 不再需要服务器本地存储文件
   - 文件删除操作只删除数据库记录，不涉及实际文件删除
   - 文件URL直接使用客户端提供的值

## 新API请求示例

```json
POST /api/v1/files
{
  "file_name": "example.jpg",
  "file_url": "https://example.com/images/example.jpg",
  "file_size": 1024000,
  "file_type": "image/jpeg"
}
```

## 注意事项

1. **客户端兼容性**
   - 所有使用该服务的客户端需要更新以适应新的API接口
   - 客户端需要负责文件的实际上传存储，并提供可访问的URL

2. **安全考虑**
   - 服务端不再处理文件内容，减少了潜在的安全风险
   - 建议在客户端或网关层添加对文件URL的验证

3. **存储依赖**
   - 系统不再依赖本地文件系统存储，降低了存储管理复杂度
   - 存储成本转移至外部存储服务

## 验证结果

- ✅ 代码编译成功
- ✅ 核心文件服务功能重构完成
- ✅ API接口更新适配
- ✅ 配置清理完成

此迁移简化了服务架构，移除了本地文件存储的复杂性，使系统更加轻量级和易于维护。