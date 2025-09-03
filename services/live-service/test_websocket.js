// WebSocket测试脚本
const WebSocket = require('ws');

// 连接到WebSocket服务器
const ws = new WebSocket('ws://localhost:8098/api/v1/live/ws/publish/test_stream_key_002');

ws.on('open', function open() {
  console.log('WebSocket连接已建立');
  
  // 发送开始消息
  ws.send(JSON.stringify({
    type: 'start',
    timestamp: Date.now()
  }));
  
  // 模拟发送音视频数据
  let count = 0;
  const interval = setInterval(() => {
    // 创建模拟的音视频数据
    const dataSize = 1024 + Math.floor(Math.random() * 1000);
    const data = new Uint8Array(dataSize);
    for (let i = 0; i < dataSize; i++) {
      data[i] = Math.floor(Math.random() * 256);
    }
    
    // 发送二进制数据
    ws.send(data);
    console.log(`发送数据包 ${++count}，大小: ${dataSize} 字节`);
    
    // 发送100个数据包后停止
    if (count >= 100) {
      clearInterval(interval);
      
      // 发送停止消息
      ws.send(JSON.stringify({
        type: 'stop',
        timestamp: Date.now()
      }));
      
      // 关闭连接
      setTimeout(() => {
        ws.close();
      }, 1000);
    }
  }, 100);
});

ws.on('message', function incoming(data) {
  if (typeof data === 'string') {
    console.log('收到文本消息:', data);
  } else {
    console.log('收到二进制消息，大小:', data.length);
  }
});

ws.on('close', function close() {
  console.log('WebSocket连接已关闭');
});

ws.on('error', function error(err) {
  console.error('WebSocket错误:', err);
});