const WebSocket = require('ws');

// 配置
const streamKey = '10_1e76d60919da9f2b41421ff38c9d1511';
const wsUrl = `ws://localhost:8080/api/v1/live/ws/publish/${streamKey}`;

console.log('🚀 开始测试推流格式上报功能');
console.log('WebSocket URL:', wsUrl);

// 创建WebSocket连接
const ws = new WebSocket(wsUrl);

ws.on('open', () => {
    console.log('✅ WebSocket连接已建立');
    
    // 上报推流格式信息
    const formatMessage = {
        type: 'stream_format',
        stream_key: streamKey,
        video_codec: 'H.264',
        audio_codec: 'AAC',
        video_bitrate: 2500,
        audio_bitrate: 128,
        video_width: 1920,
        video_height: 1080,
        frame_rate: 30,
        sample_rate: 44100,
        channels: 2,
        container: 'MP4'
    };
    
    console.log('📤 发送推流格式上报消息:', JSON.stringify(formatMessage, null, 2));
    ws.send(JSON.stringify(formatMessage));
});

ws.on('message', (data) => {
    try {
        const message = JSON.parse(data.toString());
        console.log('📥 收到消息:', JSON.stringify(message, null, 2));
        
        if (message.type === 'stream_format_reported') {
            console.log('✅ 推流格式上报成功');
            console.log('Stream Key:', message.stream_key);
            console.log('Payload:', message.payload);
            
            // 3秒后关闭连接
            setTimeout(() => {
                console.log('🔌 关闭WebSocket连接');
                ws.close();
            }, 3000);
        } else if (message.type === 'error') {
            console.error('❌ 错误:', message.payload);
        }
    } catch (error) {
        console.error('❌ 解析消息失败:', error);
    }
});

ws.on('error', (error) => {
    console.error('❌ WebSocket错误:', error);
});

ws.on('close', () => {
    console.log('🔌 WebSocket连接已关闭');
});

ws.on('unexpected-response', (request, response) => {
    console.error('❌ 意外响应:', response.statusCode, response.statusMessage);
});
