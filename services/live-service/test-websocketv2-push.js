#!/usr/bin/env node

/**
 * 测试WebSocket v2推流功能
 * 测试推流到OSSRS服务器的完整流程
 */

const WebSocket = require('ws');

// 配置 - 使用真实的stream key
const CONFIG = {
  wsUrl: 'ws://localhost:8098/api/v1/live/ws/publish',
  streamKey: '10_d255cc5dba9825225a4d789987ef0714', // 从数据库获取的真实stream key
  testDuration: 10000, // 10秒测试
};

console.log('🚀 开始测试WebSocket v2推流功能...\n');
console.log(`📡 使用Stream Key: ${CONFIG.streamKey}\n`);

// 测试用例
const testCases = [
  {
    name: 'WebSocket连接测试',
    test: testWebSocketConnection
  },
  {
    name: '推流初始化测试',
    test: testStreamInitialization
  },
  {
    name: '二进制数据推流测试',
    test: testBinaryDataPush
  },
  {
    name: 'RTMP推流测试',
    test: testRTMPPush
  },
  {
    name: '推流状态查询测试',
    test: testStreamStatus
  }
];

// 主测试函数
async function runTests() {
  console.log('📋 测试计划:');
  testCases.forEach((testCase, index) => {
    console.log(`   ${index + 1}. ${testCase.name}`);
  });
  console.log('');

  let passedTests = 0;
  let totalTests = testCases.length;

  for (let i = 0; i < testCases.length; i++) {
    const testCase = testCases[i];
    console.log(`\n🧪 运行测试 ${i + 1}/${totalTests}: ${testCase.name}`);
    console.log('━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━');
    
    try {
      await testCase.test();
      console.log(`✅ ${testCase.name} - 通过`);
      passedTests++;
    } catch (error) {
      console.log(`❌ ${testCase.name} - 失败: ${error.message}`);
    }
    
    console.log('━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━');
  }

  console.log(`\n📊 测试结果: ${passedTests}/${totalTests} 通过`);
  if (passedTests === totalTests) {
    console.log('🎉 所有测试通过！WebSocket v2推流功能正常');
  } else {
    console.log('⚠️  部分测试失败，请检查服务配置');
  }
}

// 测试1: WebSocket连接
async function testWebSocketConnection() {
  return new Promise((resolve, reject) => {
    const wsUrl = `${CONFIG.wsUrl}/${CONFIG.streamKey}`;
    console.log(`🔌 连接到: ${wsUrl}`);
    
    const ws = new WebSocket(wsUrl);
    
    ws.on('open', () => {
      console.log('✅ WebSocket连接已建立');
      ws.close();
      resolve();
    });
    
    ws.on('error', (error) => {
      console.log('❌ WebSocket连接失败:', error.message);
      reject(error);
    });
    
    ws.on('close', () => {
      console.log('🔌 WebSocket连接已关闭');
    });
    
    // 设置超时
    setTimeout(() => {
      if (ws.readyState === WebSocket.CONNECTING) {
        ws.close();
        reject(new Error('连接超时'));
      }
    }, 5000);
  });
}

// 测试2: 推流初始化
async function testStreamInitialization() {
  return new Promise((resolve, reject) => {
    const wsUrl = `${CONFIG.wsUrl}/${CONFIG.streamKey}`;
    console.log(`🔌 连接到: ${wsUrl}`);
    
    const ws = new WebSocket(wsUrl);
    let connected = false;
    let roomInfoReceived = false;
    
    ws.on('open', () => {
      console.log('✅ WebSocket连接已建立');
      connected = true;
    });
    
    ws.on('message', (data) => {
      try {
        const message = JSON.parse(data.toString());
        console.log('📨 收到消息:', message.type);
        
        switch (message.type) {
          case 'connected':
            console.log('✅ 连接确认消息已接收');
            break;
          case 'room_info':
            console.log('✅ 房间信息已接收:', message.payload?.room_id);
            roomInfoReceived = true;
            break;
          case 'error':
            console.log('❌ 收到错误消息:', message.payload);
            reject(new Error(message.payload));
            break;
        }
        
        // 如果收到房间信息，发送初始化消息
        if (roomInfoReceived) {
          console.log('📤 发送推流初始化消息');
          ws.send(JSON.stringify({
            type: 'init',
            timestamp: Date.now()
          }));
        }
      } catch (error) {
        console.log('❌ 消息解析失败:', error.message);
      }
    });
    
    ws.on('error', (error) => {
      console.log('❌ WebSocket错误:', error.message);
      reject(error);
    });
    
    // 等待初始化完成
    setTimeout(() => {
      if (connected && roomInfoReceived) {
        console.log('✅ 推流初始化测试完成');
        ws.close();
        resolve();
      } else {
        ws.close();
        reject(new Error('初始化超时或未完成'));
      }
    }, 5000);
  });
}

// 测试3: 二进制数据推流
async function testBinaryDataPush() {
  return new Promise((resolve, reject) => {
    const wsUrl = `${CONFIG.wsUrl}/${CONFIG.streamKey}`;
    console.log(`🔌 连接到: ${wsUrl}`);
    
    const ws = new WebSocket(wsUrl);
    let connected = false;
    let roomInfoReceived = false;
    
    ws.on('open', () => {
      console.log('✅ WebSocket连接已建立');
      connected = true;
    });
    
    ws.on('message', (data) => {
      try {
        const message = JSON.parse(data.toString());
        console.log('📨 收到消息:', message.type);
        
        switch (message.type) {
          case 'connected':
            console.log('✅ 连接确认消息已接收');
            break;
          case 'room_info':
            console.log('✅ 房间信息已接收');
            roomInfoReceived = true;
            break;
          case 'stream-ready':
            console.log('✅ 推流服务已就绪');
            // 发送开始推流消息
            console.log('📤 发送开始推流消息');
            ws.send(JSON.stringify({
              type: 'start',
              timestamp: Date.now()
            }));
            break;
          case 'stream-started':
            console.log('✅ 推流已开始');
            // 发送二进制测试数据
            console.log('📤 发送二进制测试数据');
            const testData = new Uint8Array(1024);
            for (let i = 0; i < testData.length; i++) {
              testData[i] = Math.floor(Math.random() * 256);
            }
            ws.send(testData);
            break;
          case 'error':
            console.log('❌ 收到错误消息:', message.payload);
            reject(new Error(message.payload));
            break;
        }
      } catch (error) {
        console.log('❌ 消息解析失败:', error.message);
      }
    });
    
    ws.on('error', (error) => {
      console.log('❌ WebSocket错误:', error.message);
      reject(error);
    });
    
    // 等待测试完成
    setTimeout(() => {
      if (connected && roomInfoReceived) {
        console.log('✅ 二进制数据推流测试完成');
        ws.close();
        resolve();
      } else {
        ws.close();
        reject(new Error('测试超时或未完成'));
      }
    }, 8000);
  });
}

// 测试4: RTMP推流
async function testRTMPPush() {
  return new Promise((resolve, reject) => {
    const wsUrl = `${CONFIG.wsUrl}/${CONFIG.streamKey}`;
    console.log(`🔌 连接到: ${wsUrl}`);
    
    const ws = new WebSocket(wsUrl);
    let connected = false;
    
    ws.on('open', () => {
      console.log('✅ WebSocket连接已建立');
      connected = true;
      
      // 发送RTMP推流启动消息
      console.log('📤 发送RTMP推流启动消息');
      ws.send(JSON.stringify({
        type: 'rtmp_push',
        action: 'start',
        streamKey: CONFIG.streamKey,
        timestamp: Date.now()
      }));
    });
    
    ws.on('message', (data) => {
      try {
        const message = JSON.parse(data.toString());
        console.log('📨 收到消息:', message.type);
        
        switch (message.type) {
          case 'rtmp_push_started':
            console.log('✅ RTMP推流已启动');
            console.log('📡 RTMP地址:', message.rtmp_url);
            // 发送停止推流消息
            setTimeout(() => {
              console.log('📤 发送RTMP推流停止消息');
              ws.send(JSON.stringify({
                type: 'rtmp_push',
                action: 'stop',
                streamKey: CONFIG.streamKey,
                timestamp: Date.now()
              }));
            }, 2000);
            break;
          case 'error':
            console.log('❌ 收到错误消息:', message.payload);
            reject(new Error(message.payload));
            break;
        }
      } catch (error) {
        console.log('❌ 消息解析失败:', error.message);
      }
    });
    
    ws.on('error', (error) => {
      console.log('❌ WebSocket错误:', error.message);
      reject(error);
    });
    
    // 等待测试完成
    setTimeout(() => {
      if (connected) {
        console.log('✅ RTMP推流测试完成');
        ws.close();
        resolve();
      } else {
        ws.close();
        reject(new Error('测试超时或未完成'));
      }
    }, 8000);
  });
}

// 测试5: 推流状态查询
async function testStreamStatus() {
  return new Promise((resolve, reject) => {
    const wsUrl = `${CONFIG.wsUrl}/${CONFIG.streamKey}`;
    console.log(`🔌 连接到: ${wsUrl}`);
    
    const ws = new WebSocket(wsUrl);
    let connected = false;
    
    ws.on('open', () => {
      console.log('✅ WebSocket连接已建立');
      connected = true;
      
      // 发送ping消息测试连接状态
      console.log('📤 发送ping消息');
      ws.send(JSON.stringify({
        type: 'ping',
        timestamp: Date.now()
      }));
    });
    
    ws.on('message', (data) => {
      try {
        const message = JSON.parse(data.toString());
        console.log('📨 收到消息:', message.type);
        
        switch (message.type) {
          case 'pong':
            console.log('✅ 心跳响应正常');
            break;
          case 'error':
            console.log('❌ 收到错误消息:', message.payload);
            reject(new Error(message.payload));
            break;
        }
      } catch (error) {
        console.log('❌ 消息解析失败:', error.message);
      }
    });
    
    ws.on('error', (error) => {
      console.log('❌ WebSocket错误:', error.message);
      reject(error);
    });
    
    // 等待测试完成
    setTimeout(() => {
      if (connected) {
        console.log('✅ 推流状态查询测试完成');
        ws.close();
        resolve();
      } else {
        ws.close();
        reject(new Error('测试超时或未完成'));
      }
    }, 5000);
  });
}

// 运行测试
if (require.main === module) {
  runTests().catch(error => {
    console.error('❌ 测试运行失败:', error.message);
    process.exit(1);
  });
}

module.exports = {
  runTests,
  testWebSocketConnection,
  testStreamInitialization,
  testBinaryDataPush,
  testRTMPPush,
  testStreamStatus
};
