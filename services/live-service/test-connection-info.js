const WebSocket = require('ws');

// 配置
const streamKey = '10_1e76d60919da9f2b41421ff38c9d1511';
const wsUrl = `ws://localhost:8080/api/v1/live/ws/publish/${streamKey}`;

console.log('🚀 开始测试连接成功后自动接收房间信息和推流格式信息');
console.log('WebSocket URL:', wsUrl);

// 创建WebSocket连接
const ws = new WebSocket(wsUrl);

let receivedMessages = {
    connected: false,
    roomInfo: false,
    streamFormatInfo: false
};

ws.on('open', () => {
    console.log('✅ WebSocket连接已建立');
    console.log('等待接收连接信息...');
});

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
                
            case 'stream_format_info':
                receivedMessages.streamFormatInfo = true;
                console.log('✅ 收到推流格式信息');
                const format = message.payload;
                console.log('视频编码:', format.video_codec);
                console.log('音频编码:', format.audio_codec);
                console.log('分辨率:', `${format.video_width}x${format.video_height}`);
                console.log('帧率:', format.frame_rate);
                break;
                
            case 'error':
                console.error('❌ 错误:', message.payload);
                break;
                
            default:
                console.log('ℹ️ 其他消息类型:', message.type);
        }
        
        // 检查是否已收到所有必要信息
        checkAllMessagesReceived();
        
    } catch (error) {
        console.error('❌ 解析消息失败:', error);
    }
});

function checkAllMessagesReceived() {
    if (receivedMessages.connected && receivedMessages.roomInfo) {
        console.log('\n🎉 连接信息接收完成！');
        console.log('✅ 连接成功消息: 已接收');
        console.log('✅ 房间信息: 已接收');
        
        if (receivedMessages.streamFormatInfo) {
            console.log('✅ 推流格式信息: 已接收');
        } else {
            console.log('ℹ️ 推流格式信息: 未接收（可能尚未上报）');
        }
        
        // 3秒后关闭连接
        setTimeout(() => {
            console.log('🔌 关闭WebSocket连接');
            ws.close();
        }, 3000);
    }
}

ws.on('error', (error) => {
    console.error('❌ WebSocket错误:', error);
});

ws.on('close', () => {
    console.log('🔌 WebSocket连接已关闭');
    
    // 总结接收到的信息
    console.log('\n📊 连接信息接收总结:');
    console.log('连接成功消息:', receivedMessages.connected ? '✅' : '❌');
    console.log('房间信息:', receivedMessages.roomInfo ? '✅' : '❌');
    console.log('推流格式信息:', receivedMessages.streamFormatInfo ? '✅' : '❌');
});

ws.on('unexpected-response', (request, response) => {
    console.error('❌ 意外响应:', response.statusCode, response.statusMessage);
});
