#!/usr/bin/env node

/**
 * WebSocket连接测试脚本
 * 验证修复后的WebSocket推流端点是否正常工作
 */

const WebSocket = require('ws');

// 测试配置
const TEST_CONFIG = {
    wsUrl: 'ws://localhost:8098/api/v1/live/ws/publish',
    streamKey: 'test_stream_key_001',
    testDuration: 5000 // 5秒测试
};

console.log('🧪 开始WebSocket连接测试...');
console.log(`📡 WebSocket地址: ${TEST_CONFIG.wsUrl}/${TEST_CONFIG.streamKey}`);
console.log(`🔑 流密钥: ${TEST_CONFIG.streamKey}`);

// 创建WebSocket连接
const ws = new WebSocket(`${TEST_CONFIG.wsUrl}/${TEST_CONFIG.streamKey}`);

// 连接事件处理
ws.on('open', () => {
    console.log('✅ WebSocket连接已建立');
    
    // 发送初始化消息
    const initMsg = {
        type: 'init',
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
                console.log('🎯 推流服务已准备就绪');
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

// 超时处理
setTimeout(() => {
    if (ws.readyState === WebSocket.OPEN) {
        console.log('⏰ 测试完成，关闭连接');
        ws.close();
    }
}, TEST_CONFIG.testDuration);

console.log('⏳ 等待测试完成...');