sequenceDiagram
    participant U as 用户(主播)
    participant F as 前端应用
    participant B as 后端服务
    participant W as WebSocket连接
    participant V as 观看者
    participant VS as 观看者前端

    title WebSocket推流和观看数据流向时序图

    Note over U,B: 1. 推流连接建立阶段
    U->>F: 启动推流
    F->>B: HTTP GET /ws/publish/{streamKey}
    B->>W: 升级为WebSocket连接
    W-->>F: 连接成功消息
    F->>W: 发送init初始化消息
    
    Note over V,VS: 2. 观看连接建立阶段
    V->>VS: 进入直播间
    VS->>B: HTTP GET /ws/watch/{roomId}
    B->>W: 升级为WebSocket连接
    W-->>VS: 连接成功消息
    B->>VS: 发送房间信息
    loop 心跳保持
        W-->>VS: 发送心跳消息
    end
    
    Note over U,B: 3. 开始推流阶段
    U->>F: 开始录制音视频
    F->>W: 发送start控制消息
    W->>B: 接收start消息
    B->>B: 调用StartStream更新房间状态
    B->>W: 返回stream-started确认
    W->>F: 接收stream-started消息
    W->>W: 广播stream_started给所有观看者
    W-->>VS: 接收直播开始通知
    
    Note over U,V: 4. 音视频数据传输阶段
    loop 音视频数据传输
        U->>F: 生成音视频数据块
        F->>W: 发送二进制音视频数据
        W->>B: 接收二进制数据
        B->>B: 处理并广播数据
        W->>W: 广播二进制数据给所有观看者
        W-->>VS: 接收音视频数据
        VS->>VS: MediaSource解码播放
    end
    
    Note over U,B: 5. 推流控制阶段
    U->>F: 暂停/恢复/停止推流
    F->>W: 发送pause/resume/stop控制消息
    W->>B: 接收控制消息
    B->>B: 处理控制命令
    B->>W: 返回处理结果
    W->>F: 接收确认消息
    W->>W: 广播状态变化给观看者
    W-->>VS: 接收状态变化通知
    
    Note over U,V: 6. 连接断开阶段
    U->>F: 停止推流
    F->>W: 发送stop消息并断开连接
    W->>B: 处理连接断开
    B->>B: 调用StopStream更新房间状态
    W->>W: 广播stream_stopped给观看者
    W-->>VS: 接收直播结束通知
    V->>VS: 离开直播间
    VS->>W: 断开观看连接