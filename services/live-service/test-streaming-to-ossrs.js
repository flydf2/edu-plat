const WebSocket = require('ws');

// 配置
const streamKey = '10_1e76d60919da9f2b41421ff38c9d1511';
const wsUrl = `ws://localhost:8080/api/v1/live/ws/publish/${streamKey}`;

console.log('🚀 开始测试推流到OSSRS功能');
console.log('WebSocket URL:', wsUrl);
console.log('Stream Key:', streamKey);

// 创建WebSocket连接
const ws = new WebSocket(wsUrl);

let receivedMessages = {
    connected: false,
    roomInfo: false,
    rtmpStarted: false
};

ws.on('open', () => {
    console.log('✅ WebSocket连接已建立');
    console.log('等待接收连接信息...');
    
    // 等待连接信息接收完成后开始推流测试
    setTimeout(() => {
        if (receivedMessages.connected && receivedMessages.roomInfo) {
            startStreamingTest();
        } else {
            console.log('⚠️ 连接信息未完全接收，直接开始推流测试');
            startStreamingTest();
        }
    }, 2000);
});

function startStreamingTest() {
    console.log('\n🎬 开始推流测试...');
    
    // 1. 启动RTMP推流
    console.log('📤 发送RTMP推流开始消息');
    const rtmpStartMessage = {
        type: 'rtmp_push',
        action: 'start',
        stream_key: streamKey
    };
    ws.send(JSON.stringify(rtmpStartMessage));
    
    // 2. 等待RTMP推流启动确认
    setTimeout(() => {
        if (receivedMessages.rtmpStarted) {
            console.log('✅ RTMP推流已启动，开始发送音视频数据');
            sendStreamingData();
        } else {
            console.log('❌ RTMP推流启动失败');
        }
    }, 1000);
}

function sendStreamingData() {
    console.log('\n📹 开始发送音视频数据...');
    
    // 模拟发送音视频数据包
    const dataPackets = [
        Buffer.from('video_frame_001', 'utf8'),
        Buffer.from('audio_frame_001', 'utf8'),
        Buffer.from('video_frame_002', 'utf8'),
        Buffer.from('audio_frame_002', 'utf8'),
        Buffer.from('video_frame_003', 'utf8'),
        Buffer.from('audio_frame_003', 'utf8')
    ];
    
    let packetIndex = 0;
    const sendInterval = setInterval(() => {
        if (packetIndex < dataPackets.length) {
            const data = dataPackets[packetIndex];
            console.log(`📤 发送数据包 ${packetIndex + 1}/${dataPackets.length}: ${data.length} bytes`);
            
            // 发送二进制数据
            ws.send(data);
            packetIndex++;
        } else {
            clearInterval(sendInterval);
            console.log('✅ 所有数据包发送完成');
            
            // 3秒后停止推流
            setTimeout(() => {
                stopStreaming();
            }, 3000);
        }
    }, 500); // 每500ms发送一个数据包
}

function stopStreaming() {
    console.log('\n🛑 停止推流...');
    
    // 发送RTMP推流停止消息
    const rtmpStopMessage = {
        type: 'rtmp_push',
        action: 'stop',
        stream_key: streamKey
    };
    ws.send(JSON.stringify(rtmpStopMessage));
    
    // 2秒后关闭连接
    setTimeout(() => {
        console.log('🔌 关闭WebSocket连接');
        ws.close();
    }, 2000);
}

ws.on('message', (data) => {
    try {
        const message = JSON.parse(data.toString());
        console.log('📥 收到消息:', JSON.stringify(message, null, 2));
        
        switch (message.type) {
            case 'connected':
                receivedMessages.connected = true;
                console.log('✅ 收到连接成功消息');
                break;
                
            case 'room_info':
                receivedMessages.roomInfo = true;
                console.log('✅ 收到房间信息');
                console.log('房间ID:', message.payload.room_id);
                console.log('房间标题:', message.payload.title);
                break;
                
            case 'rtmp_push_started':
                receivedMessages.rtmpStarted = true;
                console.log('✅ RTMP推流启动成功');
                console.log('RTMP URL:', message.rtmp_url);
                console.log('Stream Key:', message.stream_key);
                break;
                
            case 'error':
                console.error('❌ 错误:', message.payload);
                break;
                
            default:
                console.log('ℹ️ 其他消息类型:', message.type);
        }
        
    } catch (error) {
        // 二进制消息，这是音视频数据
        console.log('📥 收到二进制数据:', data.length, 'bytes');
    }
});

ws.on('error', (error) => {
    console.error('❌ WebSocket错误:', error);
});

ws.on('close', () => {
    console.log('🔌 WebSocket连接已关闭');
    
    // 总结测试结果
    console.log('\n📊 推流到OSSRS测试总结:');
    console.log('连接成功消息:', receivedMessages.connected ? '✅' : '❌');
    console.log('房间信息:', receivedMessages.roomInfo ? '✅' : '❌');
    console.log('RTMP推流启动:', receivedMessages.rtmpStarted ? '✅' : '❌');
    
    if (receivedMessages.rtmpStarted) {
        console.log('\n🎉 推流到OSSRS测试成功！');
        console.log('✅ WebSocket连接建立');
        console.log('✅ RTMP推流启动');
        console.log('✅ 音视频数据发送');
        console.log('✅ 推流停止');
        console.log('\n📝 注意：当前实现为框架代码，实际推流需要：');
        console.log('1. 实现音视频格式转换（H.264/AAC等）');
        console.log('2. 实现完整的RTMP协议栈');
        console.log('3. 或使用专门的推流库（如FFmpeg）');
    } else {
        console.log('\n⚠️ 推流到OSSRS测试未完成');
    }
});

ws.on('unexpected-response', (request, response) => {
    console.error('❌ 意外响应:', response.statusCode, response.statusMessage);
});
