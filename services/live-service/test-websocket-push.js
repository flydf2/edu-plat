// WebSocket推流测试脚本
// 使用Node.js运行此脚本: node test-websocket-push.js

const WebSocket = require('ws');
const fs = require('fs');

// 测试配置
const STREAM_KEY = '1_de76ce9bdc9c623461125cd50a8ee174';
const WEBSOCKET_URL = `ws://localhost:8098/api/v1/live/ws/publish/${STREAM_KEY}`;
const TEST_VIDEO_FILE = './test-video.flv'; // 测试视频文件路径

// 创建WebSocket连接
console.log('🚀 连接到WebSocket推流地址:', WEBSOCKET_URL);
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
  
  // 等待服务器响应后开始推流
  setTimeout(() => {
    const startMessage = {
      type: 'start',
      timestamp: Date.now()
    };
    
    ws.send(JSON.stringify(startMessage));
    console.log('📤 发送开始推流消息:', JSON.stringify(startMessage));
    
    // 开始发送视频数据
    sendVideoData();
  }, 1000);
});

ws.on('message', function incoming(data) {
  if (data instanceof Buffer) {
    // 二进制数据，可能是服务器返回的确认信息
    console.log('📥 收到二进制响应数据，大小:', data.length, '字节');
  } else {
    // 文本数据，解析JSON消息
    try {
      const message = JSON.parse(data);
      console.log('📥 收到消息:', message);
      
      // 根据消息类型处理
      switch (message.type) {
        case 'connected':
          console.log('🔗 连接成功确认');
          break;
        case 'stream-ready':
          console.log('🎬 推流服务已就绪');
          break;
        case 'stream-started':
          console.log('▶️ 推流已开始');
          break;
        case 'error':
          console.error('❌ 服务器错误:', message.payload);
          break;
        default:
          console.log('ℹ️ 未知消息类型:', message.type);
      }
    } catch (e) {
      console.log('📥 收到文本数据:', data.toString());
    }
  }
});

ws.on('error', function error(err) {
  console.error('❌ WebSocket连接错误:', err);
});

ws.on('close', function close() {
  console.log('🔚 WebSocket连接已关闭');
});

// 发送视频数据
function sendVideoData() {
  console.log('📹 开始发送视频数据...');
  
  // 检查测试视频文件是否存在
  if (!fs.existsSync(TEST_VIDEO_FILE)) {
    console.log('⚠️ 测试视频文件不存在:', TEST_VIDEO_FILE);
    console.log('💡 请提供一个FLV格式的测试视频文件');
    ws.close();
    return;
  }
  
  // 读取视频文件
  const videoData = fs.readFileSync(TEST_VIDEO_FILE);
  console.log('📄 读取视频文件，大小:', videoData.length, '字节');
  
  // 分块发送视频数据
  const chunkSize = 1024; // 每次发送1KB数据
  let offset = 0;
  
  const sendChunk = () => {
    if (offset >= videoData.length) {
      console.log('✅ 视频数据发送完成');
      // 发送停止消息
      const stopMessage = {
        type: 'stop',
        timestamp: Date.now()
      };
      ws.send(JSON.stringify(stopMessage));
      console.log('📤 发送停止推流消息:', JSON.stringify(stopMessage));
      return;
    }
    
    // 计算当前块的大小
    const currentChunkSize = Math.min(chunkSize, videoData.length - offset);
    const chunk = videoData.slice(offset, offset + currentChunkSize);
    
    // 发送二进制数据
    ws.send(chunk);
    console.log('📤 发送视频数据块，大小:', currentChunkSize, '字节，偏移量:', offset);
    
    // 更新偏移量
    offset += currentChunkSize;
    
    // 继续发送下一块数据
    setTimeout(sendChunk, 10); // 每10毫秒发送一块数据
  };
  
  // 开始发送数据
  sendChunk();
}

// 处理进程退出
process.on('SIGINT', function() {
  console.log('\n🛑 收到退出信号，关闭WebSocket连接...');
  ws.close();
  process.exit(0);
});