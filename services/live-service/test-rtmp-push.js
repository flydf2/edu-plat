const WebSocket = require('ws');

// 测试RTMP推流
function testRTMPPush() {
    const streamKey = '10_1e76d60919da9f2b41421ff38c9d1511';
    const ws = new WebSocket(`ws://localhost:8080/api/v1/live/ws/v2/publish/${streamKey}`);
    
    ws.on('open', () => {
        console.log('WebSocket连接已建立');
        
        // 发送RTMP推流开始消息
        const message = {
            type: 'rtmp_push',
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
            
            if (message.type === 'rtmp_push_started') {
                console.log('✅ RTMP推流开始成功');
                console.log('RTMP URL:', message.rtmp_url);
                
                // 3秒后停止推流
                setTimeout(() => {
                    const stopMessage = {
                        type: 'rtmp_push',
                        action: 'stop',
                        stream_key: streamKey
                    };
                    
                    console.log('发送停止推流消息:', JSON.stringify(stopMessage));
                    ws.send(JSON.stringify(stopMessage));
                }, 3000);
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
    
    // 8秒后关闭连接
    setTimeout(() => {
        console.log('测试完成，关闭连接');
        ws.close();
        process.exit(0);
    }, 8000);
}

// 运行测试
console.log('开始测试RTMP推流...');
testRTMPPush();
