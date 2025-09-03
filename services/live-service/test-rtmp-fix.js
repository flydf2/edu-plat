#!/usr/bin/env node

/**
 * RTMP推流修复验证测试脚本
 * 测试修复后的推流功能是否正常工作
 */

const WebSocket = require('ws');

// 测试配置
const TEST_CONFIG = {
    wsUrl: 'ws://localhost:8098/api/v1/live/ws/publish',
    streamKey: '10_1e76d60919da9f2b41421ff38c9d1511',
    roomId: 'test_room_001',
    testDuration: 10000 // 10秒测试
};

console.log('🚀 开始RTMP推流修复验证测试...');
console.log(`📡 WebSocket地址: ${TEST_CONFIG.wsUrl}/${TEST_CONFIG.streamKey}`);
console.log(`🔑 流密钥: ${TEST_CONFIG.streamKey}`);
console.log(`🏠 房间ID: ${TEST_CONFIG.roomId}`);

// 创建WebSocket连接
const ws = new WebSocket(`${TEST_CONFIG.wsUrl}/${TEST_CONFIG.streamKey}`);

// 连接事件处理
ws.on('open', () => {
    console.log('✅ WebSocket连接已建立');
    
    // 发送初始化消息
    const initMsg = {
        type: 'init',
        room_id: TEST_CONFIG.roomId,
        stream_key: TEST_CONFIG.streamKey,
        timestamp: Date.now()
    };
    
    console.log('📤 发送初始化消息:', JSON.stringify(initMsg));
    ws.send(JSON.stringify(initMsg));
});

// 消息处理
ws.on('message', (data) => {
    try {
        const message = JSON.parse(data.toString());
        console.log('📥 收到消息:', JSON.stringify(message, null, 2));
        
        // 根据消息类型处理
        switch (message.type) {
            case 'stream-ready':
                console.log('🎯 推流服务已准备就绪，发送开始推流消息');
                sendStartMessage();
                break;
                
            case 'stream-started':
                console.log('🎬 推流已开始，开始发送测试数据');
                startSendingTestData();
                break;
                
            case 'rtmp_push_started':
                console.log('📹 RTMP推流已启动');
                break;
                
            case 'error':
                console.error('❌ 收到错误消息:', message.payload);
                break;
                
            default:
                console.log('ℹ️  收到其他消息类型:', message.type);
        }
    } catch (error) {
        console.error('❌ 解析消息失败:', error);
    }
});

// 错误处理
ws.on('error', (error) => {
    console.error('❌ WebSocket错误:', error);
});

// 连接关闭处理
ws.on('close', (code, reason) => {
    console.log(`🔌 WebSocket连接已关闭: ${code} - ${reason}`);
});

// 发送开始推流消息
function sendStartMessage() {
    const startMsg = {
        type: 'start',
        room_id: TEST_CONFIG.roomId,
        stream_key: TEST_CONFIG.streamKey,
        timestamp: Date.now()
    };
    
    console.log('📤 发送开始推流消息:', JSON.stringify(startMsg));
    ws.send(JSON.stringify(startMsg));
}

// 开始发送测试数据
function startSendingTestData() {
    console.log('📊 开始发送测试音视频数据...');
    
    let frameCount = 0;
    const dataInterval = setInterval(() => {
        // 模拟音视频数据包
        const testData = generateTestData();
        
        // 发送二进制数据
        if (ws.readyState === WebSocket.OPEN) {
            ws.send(testData);
            frameCount++;
            
            if (frameCount % 10 === 0) {
                console.log(`📦 已发送 ${frameCount} 个数据包`);
            }
        }
        
        // 测试结束后停止
        if (frameCount >= 100) {
            clearInterval(dataInterval);
            console.log('✅ 测试数据发送完成');
            
            // 发送停止推流消息
            setTimeout(() => {
                sendStopMessage();
            }, 1000);
        }
    }, 100); // 每100ms发送一个数据包
}

// 生成测试数据
function generateTestData() {
    // 模拟MPEG-TS格式的音视频数据
    const data = Buffer.alloc(1024);
    
    // 填充一些测试数据
    for (let i = 0; i < data.length; i++) {
        data[i] = Math.floor(Math.random() * 256);
    }
    
    // 添加一些标识符
    data[0] = 0x47; // MPEG-TS同步字节
    data[1] = 0x40; // 传输错误指示符
    
    return data;
}

// 发送停止推流消息
function sendStopMessage() {
    const stopMsg = {
        type: 'stop',
        room_id: TEST_CONFIG.roomId,
        stream_key: TEST_CONFIG.streamKey,
        timestamp: Date.now()
    };
    
    console.log('📤 发送停止推流消息:', JSON.stringify(stopMsg));
    ws.send(JSON.stringify(stopMsg));
    
    // 延迟关闭连接
    setTimeout(() => {
        console.log('🔌 关闭WebSocket连接');
        ws.close();
    }, 2000);
}

// 超时处理
setTimeout(() => {
    if (ws.readyState === WebSocket.OPEN) {
        console.log('⏰ 测试超时，关闭连接');
        ws.close();
    }
}, TEST_CONFIG.testDuration + 5000);

console.log('⏳ 等待测试完成...');
