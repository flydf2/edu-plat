// WebSocket连接测试脚本
const WebSocket = require('ws');

// 使用之前获取的stream_key
const STREAM_KEY = '1_de76ce9bdc9c623461125cd50a8ee174';
const WEBSOCKET_URL = `ws://localhost:8098/api/v1/live/ws/publish/${STREAM_KEY}`;

console.log('🚀 正在连接到WebSocket地址:', WEBSOCKET_URL);

// 创建WebSocket连接
const ws = new WebSocket(WEBSOCKET_URL);

ws.on('open', function open() {
  console.log('✅ WebSocket连接已建立');
  
  // 发送初始化消息
  const initMessage = {
    type: 'init',
    timestamp: Date.now()
  };
  
  ws.send(JSON.stringify(initMessage));
  console.log('📤 发送初始化消息:', JSON.stringify(initMessage));
  
  // 等待一段时间后发送开始推流消息
  setTimeout(() => {
    const startMessage = {
      type: 'start',
      timestamp: Date.now()
    };
    
    ws.send(JSON.stringify(startMessage));
    console.log('📤 发送开始推流消息:', JSON.stringify(startMessage));
    
    // 发送一些测试数据
    sendTestData();
  }, 2000);
});

ws.on('message', function incoming(data) {
  if (data instanceof Buffer) {
    console.log('📥 收到二进制数据，大小:', data.length, '字节');
  } else {
    try {
      const message = JSON.parse(data);
      console.log('📥 收到消息:', message);
    } catch (e) {
      console.log('📥 收到数据:', data.toString());
    }
  }
});

ws.on('error', function error(err) {
  console.error('❌ WebSocket连接错误:', err);
});

ws.on('close', function close() {
  console.log('🔚 WebSocket连接已关闭');
});

// 发送测试数据
function sendTestData() {
  console.log('📹 开始发送测试数据...');
  
  // 发送一些测试数据
  for (let i = 0; i < 10; i++) {
    setTimeout(() => {
      // 创建一些测试二进制数据
      const testData = Buffer.from(`Test data packet ${i + 1}`, 'utf8');
      ws.send(testData);
      console.log(`📤 发送测试数据包 ${i + 1}，大小: ${testData.length} 字节`);
    }, i * 500);
  }
  
  // 10秒后关闭连接
  setTimeout(() => {
    console.log('✅ 测试完成，关闭连接');
    ws.close();
  }, 10000);
}

// 处理进程退出
process.on('SIGINT', function() {
  console.log('\n🛑 收到退出信号，关闭WebSocket连接...');
  ws.close();
  process.exit(0);
});