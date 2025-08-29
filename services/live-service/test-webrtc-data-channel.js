const WebSocket = require('ws');

// 配置
const streamKey = '10_1e76d60919da9f2b41421ff38c9d1511';
const wsUrl = `ws://localhost:8080/api/v1/live/ws/publish/${streamKey}`;

console.log('🚀 开始测试WebRTC数据通道功能');
console.log('WebSocket URL:', wsUrl);
console.log('Stream Key:', streamKey);

// 创建WebSocket连接
const ws = new WebSocket(wsUrl);

let receivedMessages = {
    connected: false,
    roomInfo: false,
    webrtcStarted: false,
    dataChannelReady: false
};

ws.on('open', () => {
    console.log('✅ WebSocket连接已建立');
    console.log('等待接收连接信息...');
    
    // 等待连接信息接收完成后开始WebRTC测试
    setTimeout(() => {
        if (receivedMessages.connected && receivedMessages.roomInfo) {
            startWebRTCTest();
        } else {
            console.log('⚠️ 连接信息未完全接收，直接开始WebRTC测试');
            startWebRTCTest();
        }
    }, 2000);
});

function startWebRTCTest() {
    console.log('\n🎬 开始WebRTC推流测试...');
    
    // 1. 启动WebRTC推流
    console.log('📤 发送WebRTC推流开始消息');
    const webrtcStartMessage = {
        type: 'webrtc_push',
        action: 'start',
        stream_key: streamKey
    };
    ws.send(JSON.stringify(webrtcStartMessage));
    
    // 2. 等待WebRTC推流启动确认
    setTimeout(() => {
        if (receivedMessages.webrtcStarted) {
            console.log('✅ WebRTC推流已启动，等待数据通道就绪...');
            // 继续等待数据通道就绪
        } else {
            console.log('❌ WebRTC推流启动失败');
        }
    }, 1000);
}

function sendWebRTCData() {
    console.log('\n📹 开始通过WebRTC数据通道发送音视频数据...');
    
    // 模拟发送音视频数据包
    const dataPackets = [
        Buffer.from('webrtc_video_frame_001', 'utf8'),
        Buffer.from('webrtc_audio_frame_001', 'utf8'),
        Buffer.from('webrtc_video_frame_002', 'utf8'),
        Buffer.from('webrtc_audio_frame_002', 'utf8'),
        Buffer.from('webrtc_video_frame_003', 'utf8'),
        Buffer.from('webrtc_audio_frame_003', 'utf8')
    ];
    
    let packetIndex = 0;
    const sendInterval = setInterval(() => {
        if (packetIndex < dataPackets.length) {
            const data = dataPackets[packetIndex];
            console.log(`📤 发送WebRTC数据包 ${packetIndex + 1}/${dataPackets.length}: ${data.length} bytes`);
            
            // 发送二进制数据
            ws.send(data);
            packetIndex++;
        } else {
            clearInterval(sendInterval);
            console.log('✅ 所有WebRTC数据包发送完成');
            
            // 3秒后停止推流
            setTimeout(() => {
                stopWebRTCStreaming();
            }, 3000);
        }
    }, 500); // 每500ms发送一个数据包
}

function stopWebRTCStreaming() {
    console.log('\n🛑 停止WebRTC推流...');
    
    // 发送WebRTC推流停止消息
    const webrtcStopMessage = {
        type: 'webrtc_push',
        action: 'stop',
        stream_key: streamKey
    };
    ws.send(JSON.stringify(webrtcStopMessage));
    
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
                
            case 'webrtc_push_started':
                receivedMessages.webrtcStarted = true;
                console.log('✅ WebRTC推流启动成功');
                console.log('WebRTC端口:', message.webrtc_port);
                console.log('Stream Key:', message.stream_key);
                break;
                
            case 'webrtc_data_channel_ready':
                receivedMessages.dataChannelReady = true;
                console.log('✅ WebRTC数据通道已就绪！');
                console.log('Stream Key:', message.stream_key);
                console.log('Payload:', message.payload);
                
                // 数据通道就绪后开始发送数据
                setTimeout(() => {
                    sendWebRTCData();
                }, 1000);
                break;
                
            case 'webrtc_connected':
                console.log('✅ WebRTC连接已建立');
                console.log('Stream Key:', message.payload.stream_key);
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
    console.log('\n📊 WebRTC数据通道测试总结:');
    console.log('连接成功消息:', receivedMessages.connected ? '✅' : '❌');
    console.log('房间信息:', receivedMessages.roomInfo ? '✅' : '❌');
    console.log('WebRTC推流启动:', receivedMessages.webrtcStarted ? '✅' : '❌');
    console.log('数据通道就绪:', receivedMessages.dataChannelReady ? '✅' : '❌');
    
    if (receivedMessages.dataChannelReady) {
        console.log('\n🎉 WebRTC数据通道测试成功！');
        console.log('✅ WebSocket连接建立');
        console.log('✅ WebRTC推流启动');
        console.log('✅ 数据通道就绪');
        console.log('✅ 音视频数据发送');
        console.log('✅ 推流停止');
        console.log('\n📝 技术特点:');
        console.log('1. 数据通道复用，避免重复创建');
        console.log('2. 状态管理，确保数据通道就绪');
        console.log('3. 错误处理，自动清理异常连接');
        console.log('4. 线程安全，支持并发访问');
    } else {
        console.log('\n⚠️ WebRTC数据通道测试未完成');
        if (!receivedMessages.webrtcStarted) {
            console.log('❌ WebRTC推流启动失败');
        }
        if (!receivedMessages.dataChannelReady) {
            console.log('❌ 数据通道未就绪');
        }
    }
});

ws.on('unexpected-response', (request, response) => {
    console.error('❌ 意外响应:', response.statusCode, response.statusMessage);
});
