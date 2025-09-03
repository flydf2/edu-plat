const WebSocket = require('ws');

// 测试WebRTC推流
function testWebRTCPush() {
    const streamKey = '10_1e76d60919da9f2b41421ff38c9d1511';
    const ws = new WebSocket(`ws://localhost:8080/api/v1/live/ws/v2/publish/${streamKey}`);
    
    ws.on('open', () => {
        console.log('WebSocket连接已建立');
        
        // 发送WebRTC推流开始消息
        const message = {
            type: 'webrtc_push',
            action: 'start',
            stream_key: streamKey
        };
        
        console.log('发送消息:', JSON.stringify(message));
        ws.send(JSON.stringify(message));
    });
    
    ws.on('message', (data) => {
        try {
            const message = JSON.parse(data.toString());
            console.log('收到消息:', JSON.stringify(message, null, 2));
            
            if (message.type === 'webrtc_push_started') {
                console.log('✅ WebRTC推流准备就绪');
                
                // 发送WebRTC Offer消息
                const offerMessage = {
                    type: 'webrtc_push',
                    action: 'offer',
                    stream_key: streamKey,
                    sdp: 'v=0\\r\\no=- 0 2 IN IP4 127.0.0.1\\r\\n...'
                };
                
                console.log('发送Offer消息:', JSON.stringify(offerMessage));
                ws.send(JSON.stringify(offerMessage));
            } else if (message.type === 'webrtc_answer') {
                console.log('✅ 收到WebRTC应答');
                console.log('SDP:', message.sdp);
            } else if (message.type === 'error') {
                console.error('❌ 错误:', message.payload);
            }
        } catch (error) {
            console.error('解析消息失败:', error);
        }
    });
    
    ws.on('error', (error) => {
        console.error('WebSocket错误:', error);
    });
    
    ws.on('close', () => {
        console.log('WebSocket连接已关闭');
    });
    
    // 5秒后关闭连接
    setTimeout(() => {
        console.log('测试完成，关闭连接');
        ws.close();
        process.exit(0);
    }, 5000);
}

// 运行测试
console.log('开始测试WebRTC推流...');
testWebRTCPush();
