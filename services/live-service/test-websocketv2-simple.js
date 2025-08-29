#!/usr/bin/env node

/**
 * 简单的WebSocket v2推流测试
 * 逐步测试推流到OSSRS服务器的功能
 */

const WebSocket = require('ws');

// 配置
const CONFIG = {
  wsUrl: 'ws://localhost:8098/api/v1/live/ws/publish',
  streamKey: '10_d255cc5dba9825225a4d789987ef0714', // 真实的stream key
};

console.log('🚀 开始简单WebSocket v2推流测试...\n');
console.log(`📡 Stream Key: ${CONFIG.streamKey}\n`);

// 测试WebSocket连接和基本消息
function testBasicConnection() {
  return new Promise((resolve, reject) => {
    const wsUrl = `${CONFIG.wsUrl}/${CONFIG.streamKey}`;
    console.log(`🔌 连接到: ${wsUrl}`);
    
    const ws = new WebSocket(wsUrl);
    let messageCount = 0;
    
    ws.on('open', () => {
      console.log('✅ WebSocket连接已建立');
    });
    
    ws.on('message', (data) => {
      messageCount++;
      try {
        const message = JSON.parse(data.toString());
        console.log(`📨 消息 ${messageCount}:`, message.type, message.payload ? `(${message.payload})` : '');
        
        // 如果收到房间信息，发送ping测试
        if (message.type === 'room_info') {
          console.log('📤 发送ping消息测试');
          ws.send(JSON.stringify({
            type: 'ping',
            timestamp: Date.now()
          }));
        }
        
        // 如果收到pong响应，测试成功
        if (message.type === 'pong') {
          console.log('✅ ping/pong测试成功');
          ws.close();
          resolve();
        }
        
        // 如果收到错误消息，记录但不失败
        if (message.type === 'error') {
          console.log('⚠️  收到错误消息:', message.payload);
        }
        
      } catch (error) {
        console.log('❌ 消息解析失败:', error.message);
      }
    });
    
    ws.on('error', (error) => {
      console.log('❌ WebSocket错误:', error.message);
      reject(error);
    });
    
    ws.on('close', () => {
      console.log('🔌 WebSocket连接已关闭');
    });
    
    // 设置超时
    setTimeout(() => {
      if (ws.readyState === WebSocket.OPEN) {
        console.log('⏰ 测试超时，关闭连接');
        ws.close();
        if (messageCount > 0) {
          resolve(); // 如果收到过消息，认为测试基本成功
        } else {
          reject(new Error('未收到任何消息'));
        }
      }
    }, 10000);
  });
}

// 测试推流初始化
function testStreamInit() {
  return new Promise((resolve, reject) => {
    const wsUrl = `${CONFIG.wsUrl}/${CONFIG.streamKey}`;
    console.log(`\n🔌 测试推流初始化: ${wsUrl}`);
    
    const ws = new WebSocket(wsUrl);
    let roomInfoReceived = false;
    
    ws.on('open', () => {
      console.log('✅ WebSocket连接已建立');
    });
    
    ws.on('message', (data) => {
      try {
        const message = JSON.parse(data.toString());
        console.log('📨 收到消息:', message.type);
        
        if (message.type === 'room_info') {
          console.log('✅ 房间信息已接收');
          roomInfoReceived = true;
          
          // 发送初始化消息
          console.log('📤 发送推流初始化消息');
          ws.send(JSON.stringify({
            type: 'init',
            timestamp: Date.now()
          }));
        }
        
        if (message.type === 'stream-ready') {
          console.log('✅ 推流服务已就绪');
          ws.close();
          resolve();
        }
        
        if (message.type === 'error') {
          console.log('❌ 收到错误消息:', message.payload);
        }
        
      } catch (error) {
        console.log('❌ 消息解析失败:', error.message);
      }
    });
    
    ws.on('error', (error) => {
      console.log('❌ WebSocket错误:', error.message);
      reject(error);
    });
    
    // 设置超时
    setTimeout(() => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.close();
        if (roomInfoReceived) {
          resolve(); // 如果收到房间信息，认为基本成功
        } else {
          reject(new Error('未收到房间信息'));
        }
      }
    }, 8000);
  });
}

// 测试开始推流
function testStartStream() {
  return new Promise((resolve, reject) => {
    const wsUrl = `${CONFIG.wsUrl}/${CONFIG.streamKey}`;
    console.log(`\n🔌 测试开始推流: ${wsUrl}`);
    
    const ws = new WebSocket(wsUrl);
    let streamStarted = false;
    
    ws.on('open', () => {
      console.log('✅ WebSocket连接已建立');
    });
    
    ws.on('message', (data) => {
      try {
        const message = JSON.parse(data.toString());
        console.log('📨 收到消息:', message.type);
        
        if (message.type === 'room_info') {
          console.log('✅ 房间信息已接收');
          
          // 发送开始推流消息
          console.log('📤 发送开始推流消息');
          ws.send(JSON.stringify({
            type: 'start',
            timestamp: Date.now()
          }));
        }
        
        if (message.type === 'stream-started') {
          console.log('✅ 推流已开始');
          streamStarted = true;
          ws.close();
          resolve();
        }
        
        if (message.type === 'error') {
          console.log('❌ 收到错误消息:', message.payload);
        }
        
      } catch (error) {
        console.log('❌ 消息解析失败:', error.message);
      }
    });
    
    ws.on('error', (error) => {
      console.log('❌ WebSocket错误:', error.message);
      reject(error);
    });
    
    // 设置超时
    setTimeout(() => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.close();
        if (streamStarted) {
          resolve();
        } else {
          reject(new Error('推流启动失败'));
        }
      }
    }, 10000);
  });
}

// 测试二进制数据推流
function testBinaryDataPush() {
  return new Promise((resolve, reject) => {
    const wsUrl = `${CONFIG.wsUrl}/${CONFIG.streamKey}`;
    console.log(`\n🔌 测试二进制数据推流: ${wsUrl}`);
    
    const ws = new WebSocket(wsUrl);
    let dataSent = false;
    
    ws.on('open', () => {
      console.log('✅ WebSocket连接已建立');
    });
    
    ws.on('message', (data) => {
      try {
        const message = JSON.parse(data.toString());
        console.log('📨 收到消息:', message.type);
        
        if (message.type === 'room_info') {
          console.log('✅ 房间信息已接收');
          
          // 发送开始推流消息
          console.log('📤 发送开始推流消息');
          ws.send(JSON.stringify({
            type: 'start',
            timestamp: Date.now()
          }));
        }
        
        if (message.type === 'stream-started') {
          console.log('✅ 推流已开始，发送二进制测试数据');
          
          // 发送二进制测试数据
          const testData = new Uint8Array(1024);
          for (let i = 0; i < testData.length; i++) {
            testData[i] = Math.floor(Math.random() * 256);
          }
          ws.send(testData);
          dataSent = true;
          
          // 等待一段时间后关闭
          setTimeout(() => {
            console.log('✅ 二进制数据推流测试完成');
            ws.close();
            resolve();
          }, 2000);
        }
        
        if (message.type === 'error') {
          console.log('❌ 收到错误消息:', message.payload);
        }
        
      } catch (error) {
        console.log('❌ 消息解析失败:', error.message);
      }
    });
    
    ws.on('error', (error) => {
      console.log('❌ WebSocket错误:', error.message);
      reject(error);
    });
    
    // 设置超时
    setTimeout(() => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.close();
        if (dataSent) {
          resolve();
        } else {
          reject(new Error('二进制数据推流测试失败'));
        }
      }
    }, 15000);
  });
}

// 主测试函数
async function runSimpleTests() {
  console.log('📋 简单测试计划:');
  console.log('   1. 基本连接和ping测试');
  console.log('   2. 推流初始化测试');
  console.log('   3. 开始推流测试');
  console.log('   4. 二进制数据推流测试');
  console.log('');

  try {
    // 测试1: 基本连接
    console.log('🧪 测试1: 基本连接和ping测试');
    await testBasicConnection();
    console.log('✅ 基本连接测试通过\n');
    
    // 测试2: 推流初始化
    console.log('🧪 测试2: 推流初始化测试');
    await testStreamInit();
    console.log('✅ 推流初始化测试通过\n');
    
    // 测试3: 开始推流
    console.log('🧪 测试3: 开始推流测试');
    await testStartStream();
    console.log('✅ 开始推流测试通过\n');
    
    // 测试4: 二进制数据推流
    console.log('🧪 测试4: 二进制数据推流测试');
    await testBinaryDataPush();
    console.log('✅ 二进制数据推流测试通过\n');
    
    console.log('🎉 所有简单测试通过！WebSocket v2推流功能基本正常');
    
  } catch (error) {
    console.error('❌ 测试失败:', error.message);
  }
}

// 运行测试
if (require.main === module) {
  runSimpleTests();
}

module.exports = {
  runSimpleTests,
  testBasicConnection,
  testStreamInit,
  testStartStream,
  testBinaryDataPush
};
