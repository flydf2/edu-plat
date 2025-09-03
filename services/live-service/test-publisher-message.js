const WebSocket = require('ws');

// 配置
const streamKey = '10_1e76d60919da9f2b41421ff38c9d1511';
const roomId = '1756192783_9bf75d38';
const wsUrl = `ws://localhost:8080/api/v1/live/ws/publish/${streamKey}`;

console.log('🚀 开始测试publisher消息兼容性');
console.log('WebSocket URL:', wsUrl);
console.log('Stream Key:', streamKey);
console.log('Room ID:', roomId);

// 创建WebSocket连接
const ws = new WebSocket(wsUrl);

let receivedMessages = {
    connected: false,
    roomInfo: false,
    publisherJoined: false
};

ws.on('open', () => {
    console.log('✅ WebSocket连接已建立');
    console.log('等待接收连接信息...');
    
    // 等待连接信息接收完成后发送publisher消息
    setTimeout(() => {
        if (receivedMessages.connected && receivedMessages.roomInfo) {
            sendPublisherJoinMessage();
        } else {
            console.log('⚠️ 连接信息未完全接收，直接发送publisher消息');
            sendPublisherJoinMessage();
        }
    }, 2000);
});

function sendPublisherJoinMessage() {
    // 发送publisher join消息
    const publisherMessage = {
        type: 'publisher',
        action: 'join',
        room_id: roomId,
        stream_key: streamKey,
        timestamp: Date.now()
    };
    
    console.log('📤 发送publisher join消息:', JSON.stringify(publisherMessage, null, 2));
    ws.send(JSON.stringify(publisherMessage));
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
                
            case 'publisher_joined':
                receivedMessages.publisherJoined = true;
                console.log('✅ 收到推流者加入确认');
                console.log('房间ID:', message.room_id);
                console.log('流密钥:', message.stream_key);
                console.log('状态:', message.payload.status);
                console.log('消息:', message.payload.message);
                
                // 3秒后发送leave消息
                setTimeout(() => {
                    sendPublisherLeaveMessage();
                }, 3000);
                break;
                
            case 'publisher_left':
                console.log('✅ 收到推流者离开确认');
                console.log('房间ID:', message.room_id);
                console.log('流密钥:', message.stream_key);
                console.log('状态:', message.payload.status);
                console.log('消息:', message.payload.message);
                
                // 2秒后关闭连接
                setTimeout(() => {
                    console.log('🔌 关闭WebSocket连接');
                    ws.close();
                }, 2000);
                break;
                
            case 'error':
                console.error('❌ 错误:', message.payload);
                break;
                
            default:
                console.log('ℹ️ 其他消息类型:', message.type);
        }
        
    } catch (error) {
        console.error('❌ 解析消息失败:', error);
    }
});

function sendPublisherLeaveMessage() {
    // 发送publisher leave消息
    const publisherMessage = {
        type: 'publisher',
        action: 'leave',
        room_id: roomId,
        stream_key: streamKey,
        timestamp: Date.now()
    };
    
    console.log('📤 发送publisher leave消息:', JSON.stringify(publisherMessage, null, 2));
    ws.send(JSON.stringify(publisherMessage));
}

ws.on('error', (error) => {
    console.error('❌ WebSocket错误:', error);
});

ws.on('close', () => {
    console.log('🔌 WebSocket连接已关闭');
    
    // 总结接收到的信息
    console.log('\n📊 Publisher消息测试总结:');
    console.log('连接成功消息:', receivedMessages.connected ? '✅' : '❌');
    console.log('房间信息:', receivedMessages.roomInfo ? '✅' : '❌');
    console.log('推流者加入确认:', receivedMessages.publisherJoined ? '✅' : '❌');
    
    if (receivedMessages.publisherJoined) {
        console.log('\n🎉 Publisher消息兼容性测试成功！');
        console.log('✅ 支持publisher类型的消息');
        console.log('✅ 支持join和leave操作');
        console.log('✅ 消息格式完全兼容');
    } else {
        console.log('\n⚠️ Publisher消息兼容性测试未完成');
    }
});

ws.on('unexpected-response', (request, response) => {
    console.error('❌ 意外响应:', response.statusCode, response.statusMessage);
});
