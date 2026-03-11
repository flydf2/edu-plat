# SRS推流回调接口实现

## 概述

实现了SRS（Simple Realtime Server）推流回调接口，用于处理推流生命周期事件，包括推流开始/结束、播放开始/结束、DVR录制等回调。

## 回调接口列表

根据 `configs/custom_srs.conf` 配置，实现了以下回调接口：

### 1. 推流开始回调
- **URL**: `POST /api/v1/live/publish/callback/on_publish`
- **功能**: 处理推流开始事件
- **处理逻辑**:
  - 更新房间状态为"live"
  - 更新推流状态为"active"
  - 记录推流开始日志

### 2. 推流结束回调
- **URL**: `POST /api/v1/live/publish/callback/on_unpublish`
- **功能**: 处理推流结束事件
- **处理逻辑**:
  - 更新房间状态为"ended"
  - 更新推流状态为"inactive"
  - 记录推流结束日志

### 3. 播放开始回调
- **URL**: `POST /api/v1/live/publish/callback/on_play`
- **功能**: 处理播放开始事件
- **处理逻辑**:
  - 增加观看者数量
  - 记录播放开始日志

### 4. 播放结束回调
- **URL**: `POST /api/v1/live/publish/callback/on_stop`
- **功能**: 处理播放结束事件
- **处理逻辑**:
  - 减少观看者数量
  - 记录播放结束日志

### 5. DVR录制回调
- **URL**: `POST /api/v1/live/publish/callback/on_dvr`
- **功能**: 处理DVR录制完成事件
- **处理逻辑**:
  - 更新房间录制信息
  - 记录录制文件信息（URL、文件路径、时长、大小）

## 请求参数结构

所有回调接口使用统一的请求参数结构：

```go
type SRSCallbackRequest struct {
    Action   string `json:"action" form:"action"`     // 回调动作
    ClientID string `json:"client_id" form:"client_id"` // 客户端ID
    IP       string `json:"ip" form:"ip"`             // 客户端IP
    VHost    string `json:"vhost" form:"vhost"`       // 虚拟主机
    App      string `json:"app" form:"app"`           // 应用名称
    Stream   string `json:"stream" form:"stream"`     // 流名称
    Param    string `json:"param" form:"param"`       // 参数
    Duration int64  `json:"duration" form:"duration"` // 持续时间（DVR用）
    Size     int64  `json:"size" form:"size"`         // 文件大小（DVR用）
    URL      string `json:"url" form:"url"`           // 文件URL（DVR用）
    File     string `json:"file" form:"file"`         // 文件路径（DVR用）
}
```

## 响应结构

所有回调接口返回统一的响应结构：

```go
type SRSCallbackResponse struct {
    Code    int    `json:"code"`    // 响应码，0表示成功
    Message string `json:"message"` // 响应消息
}
```

## 实现架构

### 1. SRSCallbackHandler

```go
type SRSCallbackHandler struct {
    liveRoomService   service.LiveRoomService
    streamService     service.StreamService
    streamRepo        *repository.LiveRoomStreamRepository
    logger            *zap.Logger
}
```

### 2. 核心方法

- `OnPublish()` - 推流开始回调处理
- `OnUnpublish()` - 推流结束回调处理
- `OnPlay()` - 播放开始回调处理
- `OnStop()` - 播放结束回调处理
- `OnDVR()` - DVR录制回调处理
- `RegisterRoutes()` - 注册路由

### 3. 辅助方法

- `updateRoomStatus()` - 更新房间状态
- `updateStreamStatus()` - 更新推流状态
- `incrementViewerCount()` - 增加观看者数量
- `decrementViewerCount()` - 减少观看者数量
- `updateRoomRecording()` - 更新房间录制信息

## 数据流程

### 推流开始流程
```
SRS推流开始 → on_publish回调 → 更新房间状态为live → 更新推流状态为active → 记录日志
```

### 推流结束流程
```
SRS推流结束 → on_unpublish回调 → 更新房间状态为ended → 更新推流状态为inactive → 记录日志
```

### 播放流程
```
用户开始播放 → on_play回调 → 增加观看者数量 → 记录日志
用户停止播放 → on_stop回调 → 减少观看者数量 → 记录日志
```

### DVR录制流程
```
录制完成 → on_dvr回调 → 更新录制信息 → 记录文件信息 → 记录日志
```

## 配置集成

### SRS配置文件 (custom_srs.conf)

```nginx
http_hooks {
    enabled         on;
    
    # 推流开始回调
    on_publish      http://localhost:8098/api/v1/live/publish/callback/on_publish;
    
    # 推流结束回调
    on_unpublish    http://localhost:8098/api/v1/live/publish/callback/on_unpublish;
    
    # 播放开始回调
    on_play         http://localhost:8098/api/v1/live/publish/callback/on_play;
    
    # 播放结束回调
    on_stop         http://localhost:8098/api/v1/live/publish/callback/on_stop;
    
    # DVR回调
    on_dvr          http://localhost:8098/api/v1/live/publish/callback/on_dvr;
}
```

## 依赖注入

### 1. 创建处理器

```go
srsCallbackHandler := handler.NewSRSCallbackHandler(
    liveRoomService, 
    streamService, 
    liveRoomStreamRepo, 
    underlyingLogger
)
```

### 2. 注册路由

```go
// 在main.go中注册
liveDI.SRSCallbackHandler.RegisterRoutes(apiV1)
```

## 错误处理

### 1. 参数验证
- 使用 `c.ShouldBind()` 进行参数绑定和验证
- 参数错误时返回400状态码

### 2. 业务逻辑错误
- 数据库操作失败时记录错误日志
- 不影响SRS回调响应，确保SRS正常工作

### 3. 日志记录
- 所有回调事件都记录详细日志
- 包含关键参数信息便于调试

## 扩展功能

### 待实现功能

1. **房间状态更新**：
   - 实现 `updateRoomStatus()` 方法
   - 通过 `liveRoomService` 更新房间状态

2. **观看者数量管理**：
   - 实现 `incrementViewerCount()` 和 `decrementViewerCount()` 方法
   - 实时更新房间观看者数量

3. **录制信息管理**：
   - 实现 `updateRoomRecording()` 方法
   - 保存录制文件信息到数据库

## 测试建议

### 1. 单元测试
- 测试每个回调方法的参数处理
- 测试错误情况下的响应

### 2. 集成测试
- 使用SRS实际推流测试回调
- 验证数据库状态更新

### 3. 压力测试
- 测试高并发回调处理
- 验证系统稳定性

## 监控指标

### 1. 回调统计
- 各类型回调的调用次数
- 回调响应时间
- 回调成功率

### 2. 业务指标
- 推流开始/结束次数
- 播放开始/结束次数
- 录制文件生成数量

## 修改文件列表

1. **新增文件**：
   - `internal/handler/srs_callback_handler.go` - SRS回调处理器

2. **修改文件**：
   - `internal/di/di.go` - 添加SRSCallbackHandler依赖注入
   - `cmd/http/main.go` - 注册SRS回调路由

3. **文档**：
   - `docs/srs-callback-interfaces.md` - 本文档

## 修改时间

- 创建时间：2025年1月27日
- 状态：已完成基础实现
- 待完善：业务逻辑实现（房间状态更新、观看者数量管理等）
