# 文件访问功能修复文档

## 问题描述
用户反馈通过URL `http://localhost:8088/a53b0f01-b127-4318-b227-daacafe7d79e.jpg` 无法访问已上传的图片文件。

## 问题分析
经过检查发现：
1. 文件确实存在于存储目录 `/data/upload/a53b0f01-b127-4318-b227-daacafe7d79e.jpg`
2. 服务没有配置静态文件服务路由
3. URL生成逻辑没有正确映射静态文件服务路径

## 解决方案

### 1. 配置静态文件服务
在 `cmd/http/main.go` 中添加静态文件服务配置：
```go
// 配置静态文件服务
// 将 /data/upload 目录映射到 /uploads 路径
router.Static("/uploads", conf.messageStorage.Directory)
```

### 2. 更新URL生成逻辑
修改 `internal/service/message_service.go` 中的 `GeneratemessageURL` 方法：
```go
// 从
return fmt.Sprintf("%s/%s", domain, relPath)

// 改为
return fmt.Sprintf("%s/uploads/%s", domain, relPath)
```

### 3. 端口冲突解决
由于端口8088被占用，临时将配置改为使用端口8089：
```yaml
server:
  http_port: 8089
  port: 8089
  domain: http://localhost:8089
```

## 验证结果

### 静态文件服务
- 成功配置 `/uploads` 路径映射到 `/data/upload` 目录
- 支持通过URL直接访问文件：
  - `http://localhost:8089/uploads/{messagename}`

### 文件访问测试
- 原文件：`http://localhost:8089/uploads/a53b0f01-b127-4318-b227-daacafe7d79e.jpg` ✅
- 其他测试文件：
  - `http://localhost:8089/uploads/7a89c2f7-6818-44b9-8884-69fa496e81c0.jpg` ✅
  - `http://localhost:8089/uploads/a7b18dd2-56ad-48a5-a8d8-571426788957.jpg` ✅

### API响应更新
所有文件相关API现在返回正确的文件URL：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "messageName": "test.jpg",
    "messageURL": "http://localhost:8089/uploads/a53b0f01-b127-4318-b227-daacafe7d79e.jpg",
    "messageSize": 107112,
    "messageType": "image/jpeg"
  }
}
```

## 使用说明

### 文件上传
1. 使用POST `/api/v1/messages/upload` 上传单个文件
2. 使用POST `/api/v1/messages/batch` 批量上传文件
3. 上传成功后，响应中会包含可直接访问的messageURL

### 文件访问
1. 通过API获取文件URL后，可直接在浏览器中访问
2. 文件URL格式：`http://localhost:8089/uploads/{messagename}`
3. 支持图片、PDF、文档等各种文件类型

## 注意事项
- 静态文件服务路径 `/uploads` 对应物理路径 `/data/upload`
- 文件URL中的域名可根据实际部署环境调整
- 建议在生产环境中配置CDN或反向代理以优化文件访问性能

## 后续优化
- [ ] 添加文件访问权限控制
- [ ] 支持文件缩略图生成
- [ ] 实现文件访问统计
- [ ] 添加防盗链保护