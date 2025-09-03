const WebSocket = require('ws');

// 测试配置
const config = {
    serverUrl: 'ws://localhost:8080',
    streamKey: 'test_ffmpeg_stream',
    roomId: 'test_room_001'
};

// 创建WebSocket连接
const ws = new WebSocket(`${config.serverUrl}/ws/publish/${config.streamKey}`);

ws.on('open', function open() {
    console.log('✅ WebSocket连接已建立');
    
    // 发送推流者加入房间消息
    const joinMessage = {
        type: 'publisher',
        action: 'join',
        room_id: config.roomId,
        stream_key: config.streamKey,
        timestamp: Date.now()
    };
    
    ws.send(JSON.stringify(joinMessage));
    console.log('📤 发送推流者加入房间消息:', joinMessage);
});

ws.on('message', function message(data) {
    try {
        const msg = JSON.parse(data);
        console.log('📥 收到消息:', JSON.stringify(msg, null, 2));
        
        // 根据消息类型处理
        switch (msg.type) {
            case 'connected':
                console.log('🎉 连接成功');
                break;
                
            case 'room_info':
                console.log('🏠 房间信息:', msg.payload);
                break;
                
            case 'publisher_joined':
                console.log('👤 推流者已加入房间');
                // 开始FFmpeg RTMP推流
                startFFmpegRTMPPush();
                break;
                
            case 'rtmp_ffmpeg_push_started':
                console.log('🚀 FFmpeg RTMP推流已启动');
                console.log('📺 RTMP URL:', msg.rtmp_url);
                console.log('⚙️ 配置:', msg.payload.config);
                break;
                
            case 'rtmp_ffmpeg_status':
                console.log('📊 FFmpeg推流状态:', msg.payload.status);
                break;
                
            case 'error':
                console.error('❌ 错误:', msg.payload);
                break;
                
            default:
                console.log('ℹ️ 其他消息:', msg.type);
        }
    } catch (error) {
        console.error('❌ 解析消息失败:', error);
    }
});

ws.on('error', function error(err) {
    console.error('❌ WebSocket错误:', err);
});

ws.on('close', function close() {
    console.log('🔌 WebSocket连接已关闭');
});

// 开始FFmpeg RTMP推流
function startFFmpegRTMPPush() {
    console.log('🎬 开始FFmpeg RTMP推流...');
    
    const ffmpegPushMessage = {
        type: 'rtmp_ffmpeg_push',
        action: 'start',
        stream_key: config.streamKey,
        payload: {
            input_source: 'testsrc',
            video_codec: 'libx264',
            audio_codec: 'aac',
            resolution: '1280x720',
            bitrate: '2000k',
            frame_rate: '30',
            duration: 0, // 无限推流
            preset: 'ultrafast',
            tune: 'zerolatency'
        },
        timestamp: Date.now()
    };
    
    ws.send(JSON.stringify(ffmpegPushMessage));
    console.log('📤 发送FFmpeg推流消息:', ffmpegPushMessage);
    
    // 5秒后查询状态
    setTimeout(() => {
        queryFFmpegStatus();
    }, 5000);
    
    // 10秒后停止推流
    setTimeout(() => {
        stopFFmpegPush();
    }, 10000);
}

// 查询FFmpeg推流状态
function queryFFmpegStatus() {
    console.log('🔍 查询FFmpeg推流状态...');
    
    const statusMessage = {
        type: 'rtmp_ffmpeg_push',
        action: 'status',
        stream_key: config.streamKey,
        timestamp: Date.now()
    };
    
    ws.send(JSON.stringify(statusMessage));
    console.log('📤 发送状态查询消息:', statusMessage);
}

// 停止FFmpeg推流
function stopFFmpegPush() {
    console.log('🛑 停止FFmpeg推流...');
    
    const stopMessage = {
        type: 'rtmp_ffmpeg_push',
        action: 'stop',
        stream_key: config.streamKey,
        timestamp: Date.now()
    };
    
    ws.send(JSON.stringify(stopMessage));
    console.log('📤 发送停止推流消息:', stopMessage);
    
    // 2秒后关闭连接
    setTimeout(() => {
        console.log('🔌 关闭WebSocket连接...');
        ws.close();
    }, 2000);
}

// 优雅关闭
process.on('SIGINT', function() {
    console.log('\n🛑 收到中断信号，正在关闭...');
    if (ws.readyState === WebSocket.OPEN) {
        ws.close();
    }
    process.exit(0);
});

console.log('🚀 FFmpeg RTMP推流测试客户端启动');
console.log(`📡 连接到: ${config.serverUrl}`);
console.log(`🔑 推流密钥: ${config.streamKey}`);
console.log(`🏠 房间ID: ${config.roomId}`);
console.log('⏰ 等待连接建立...');
