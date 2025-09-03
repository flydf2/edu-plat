// WebSocket到RTMP转发测试脚本
const WebSocket = require('ws');
const crypto = require('crypto');

console.log('🚀 开始测试WebSocket到RTMP转发功能...');

// 检查是否安装了ws模块
try {
  require.resolve('ws');
} catch (e) {
  console.log('❌ 未找到ws模块，请运行: npm install ws');
  process.exit(1);
}

// 生成测试流密钥
const streamKey = 'test_stream_' + crypto.randomBytes(4).toString('hex');
console.log(`🧪 使用测试流密钥: ${streamKey}`);

// 测试WebSocket连接
function testWebSocketConnection() {
  console.log('\n🔌 测试WebSocket连接...');
  
  const wsUrl = `ws://localhost:8098/api/v1/live/ws/publish/${streamKey}`;
  
  console.log(`连接到: ${wsUrl}`);
  
  const ws = new WebSocket(wsUrl);
  
  ws.on('open', function open() {
    console.log('✅ WebSocket连接成功');
    
    // 发送初始化消息
    const initMsg = {
      type: 'init',
      timestamp: Date.now()
    };
    
    ws.send(JSON.stringify(initMsg));
    console.log('📤 发送初始化消息');
    
    // 发送开始推流消息
    setTimeout(() => {
      const startMsg = {
        type: 'start',
        timestamp: Date.now()
      };
      
      ws.send(JSON.stringify(startMsg));
      console.log('📤 发送开始推流消息');
    }, 1000);
    
    // 发送测试的二进制数据
    let packetCount = 0;
    const sendInterval = setInterval(() => {
      if (packetCount >= 10) {
        clearInterval(sendInterval);
        // 发送停止消息
        const stopMsg = {
          type: 'stop',
          timestamp: Date.now()
        };
        ws.send(JSON.stringify(stopMsg));
        console.log('📤 发送停止推流消息');
        
        // 5秒后关闭连接
        setTimeout(() => {
          console.log('🔒 关闭WebSocket连接');
          ws.close();
        }, 5000);
        return;
      }
      
      // 创建一些测试的二进制数据（模拟音视频数据）
      const packetSize = 1024 + Math.floor(Math.random() * 4096); // 1KB到5KB的随机数据包
      const testData = Buffer.alloc(packetSize, `TestPacket_${packetCount}_Time_${Date.now()}`);
      ws.send(testData);
      console.log(`📤 发送测试数据包 ${packetCount + 1} (${packetSize} bytes)`);
      packetCount++;
    }, 1000);
  });
  
  ws.on('message', function incoming(data) {
    if (typeof data === 'string') {
      try {
        const msg = JSON.parse(data);
        console.log('📥 收到文本消息:', JSON.stringify(msg, null, 2));
      } catch (e) {
        console.log('📥 收到文本消息:', data);
      }
    } else {
      console.log('📥 收到二进制消息:', data.length, 'bytes');
    }
  });
  
  ws.on('error', function error(err) {
    console.error('❌ WebSocket错误:', err.message);
  });
  
  ws.on('close', function close(code, reason) {
    console.log('🔒 WebSocket连接已关闭');
    console.log(`   关闭代码: ${code}`);
    if (reason) {
      console.log(`   关闭原因: ${reason}`);
    }
  });
}

// 运行测试
testWebSocketConnection();

console.log('\n⏳ 测试进行中，请等待约15秒...');