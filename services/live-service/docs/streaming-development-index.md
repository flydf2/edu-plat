# 推流功能开发总览

## 文档导航

本目录包含推流功能完整开发文档，供前端和后端开发团队参考。

## 📚 文档列表

### 1. 核心开发指南
- **[streaming-development-guide.md](./streaming-development-guide.md)** - 推流功能开发总指南
  - 功能概述和技术架构
  - API接口设计
  - 部署配置指南
  - 开发注意事项
  - **测试指南** - 推流功能测试方法和验证步骤

### 2. 前端实现文档
- **[frontend-streaming-components.md](./frontend-streaming-components.md)** - 前端推流组件实现
  - 推流控制面板组件 (StreamControlPanel.vue)
  - 设备管理器组件 (DeviceManager.vue)
  - WebRTC推流服务类
  - 设备权限管理工具

### 3. 后端实现文档
- **[backend-publish-handler.md](./backend-publish-handler.md)** - 后端推流处理器实现
  - PublishHandler完整实现
  - API接口详细说明
  - 数据模型定义
  - 服务层架构

### 4. API参考文档
- **[frontend-api-reference.md](./frontend-api-reference.md)** - 前端API完整参考
  - 直播服务API接口
  - 用户服务API接口
  - 请求响应示例
- **[websocketv2-handler-api-reference.md](./websocketv2-handler-api-reference.md)** - WebSocket v2 Handler API参考
  - 完整的WebSocket v2接口文档
  - 消息格式和数据结构
  - 推流和观看流程
  - 使用示例和注意事项

### 5. 测试文档
- **[streaming-test-report.md](./streaming-test-report.md)** - 推流功能测试报告
  - 完整的推流测试过程和结果
  - 服务启动、推流、播放验证
  - 问题排查和解决方案

### 6. 问题修复文档
- **[ffmpeg-provider-mkfifo-fix.md](./ffmpeg-provider-mkfifo-fix.md)** - FFmpeg Provider mkfifo问题修复
  - 跨平台兼容性解决方案
  - 错误处理和调试方法
  - 测试验证步骤

### 7. 代码备份文档
- **[api-live-ts-backup.ts](./api-live-ts-backup.ts)** - Live API代码备份
- **[api-user-ts-backup.ts](./api-user-ts-backup.ts)** - User API代码备份
- **[api-files-changelog.md](./api-files-changelog.md)** - API文件变更日志

## 🚀 快速开始

### 开发流程建议

1. **阅读总指南** - 先阅读 `streaming-development-guide.md` 了解整体架构
2. **后端开发** - 参考 `backend-publish-handler.md` 实现后端API
3. **前端开发** - 参考 `frontend-streaming-components.md` 实现前端组件
4. **API对接** - 使用 `frontend-api-reference.md` 进行前后端对接
5. **测试验证** - 按照指南进行功能测试
6. **查看测试报告** - 参考 `streaming-test-report.md` 了解测试结果

### 核心功能模块

```
推流功能
├── 后端服务
│   ├── 推流处理器 (PublishHandler)
│   ├── 流媒体服务 (StreamServerService)
│   ├── 设备管理接口
│   └── 权限验证中间件
├── 前端组件
│   ├── 推流控制面板 (StreamControlPanel)
│   ├── 设备管理器 (DeviceManager)
│   ├── WebRTC推流服务 (WebRTCStreamService)
│   └── 权限管理工具 (DevicePermissions)
└── 流媒体服务
    ├── RTMP推流服务器
    ├── HLS分发服务
    └── 状态回调机制
```

## 🛠️ 技术栈

### 后端技术
- **语言**: Go 1.19+
- **框架**: Gin + GORM
- **认证**: JWT
- **数据库**: MySQL
- **缓存**: Redis

### 前端技术
- **框架**: Vue 3 + TypeScript
- **UI组件**: Element Plus
- **状态管理**: Pinia
- **HTTP客户端**: Axios
- **媒体API**: WebRTC + MediaDevices

### 流媒体技术
- **推流协议**: RTMP
- **播放协议**: HLS + FLV
- **服务器**: SRS (推荐) / FFmpeg
- **浏览器推流**: WebRTC

## 🔧 部署要求

### 服务端口配置
- **1935**: RTMP推流端口
- **7080**: HLS播放端口  
- **8098**: 直播服务API端口
- **1985**: SRS管理API端口

### 环境要求
- **HTTPS**: 生产环境必需 (WebRTC要求)
- **域名**: 配置正确的CORS策略
- **存储**: 足够的磁盘空间存储HLS文件
- **带宽**: 根据并发用户数配置适当带宽

## 📋 开发检查清单

### 后端开发
- [ ] 实现PublishHandler所有接口
- [ ] 配置流媒体服务器 (SRS/FFmpeg)
- [ ] 实现权限验证中间件
- [ ] 添加推流状态管理
- [ ] 实现设备测试接口
- [ ] 配置CORS跨域策略

### 前端开发
- [ ] 实现推流控制面板组件
- [ ] 实现设备管理器组件
- [ ] 集成WebRTC推流功能
- [ ] 实现设备权限管理
- [ ] 添加推流状态监控
- [ ] 实现错误处理机制

### 测试验证
- [ ] API接口联调测试
- [ ] 设备权限获取测试
- [ ] 推流开始/停止测试
- [ ] 多设备兼容性测试
- [ ] 网络异常处理测试
- [ ] 性能压力测试
- [ ] 参考测试报告验证功能完整性

## 🐛 故障排除

### 常见问题

1. **设备权限获取失败**
   - 检查浏览器权限设置
   - 确保使用HTTPS协议
   - 验证设备是否被其他应用占用

2. **推流连接失败**
   - 检查RTMP服务器状态
   - 验证推流地址和密钥
   - 检查网络连接和防火墙设置

3. **HLS播放失败**
   - 检查HLS文件生成
   - 验证播放地址可访问性
   - 检查CORS配置

4. **API调用失败**
   - 验证JWT Token有效性
   - 检查API接口地址
   - 查看服务器错误日志

## 📞 技术支持

如果在开发过程中遇到问题，请：

1. 首先查看相关文档和故障排除指南
2. 检查服务器日志和浏览器控制台错误
3. 参考代码示例和API文档
4. 联系开发团队获取技术支持

## 📝 更新日志

- **v1.0** (2024-01-01): 初始版本发布，包含完整推流功能实现
- **v1.1** (2025-08-26): 添加推流测试报告和完整的测试指南

---

**维护团队**: 直播平台开发团队  
**文档版本**: v1.1  
**最后更新**: 2025-08-26