// 创建测试房间并获取流密钥的脚本
const axios = require('axios');
const crypto = require('crypto');

console.log('🚀 创建测试房间并获取流密钥...');

// 生成随机用户ID（在实际应用中，这应该来自认证系统）
const userId = Math.floor(Math.random() * 1000000);

// 创建测试房间
async function createTestRoom() {
  try {
    // 创建房间
    const roomData = {
      title: 'WebSocket RTMP 测试房间',
      description: '用于测试WebSocket到RTMP转发功能的测试房间',
      category: 'test',
      cover_url: 'https://example.com/cover.jpg'
    };

    console.log('📤 创建房间...');
    const createResponse = await axios.post('http://localhost:8098/api/v1/live/rooms', roomData, {
      headers: {
        'Authorization': 'Bearer test-token'  // 使用测试token
      }
    });
    const roomId = createResponse.data.data.id;
    console.log(`✅ 房间创建成功，房间ID: ${roomId}`);

    // 获取房间信息（包含流密钥）
    console.log('📥 获取房间信息...');
    const roomResponse = await axios.get(`http://localhost:8098/api/v1/live/rooms/${roomId}`, {
      headers: {
        'Authorization': 'Bearer test-token'  // 使用测试token
      }
    });
    const streamKey = roomResponse.data.data.stream_key;
    console.log(`🔑 获取到流密钥: ${streamKey}`);

    // 准备推流
    console.log('📤 准备推流...');
    await axios.post(`http://localhost:8098/api/v1/live/publish/${roomId}/prepare`, {}, {
      headers: {
        'Authorization': 'Bearer test-token'  // 使用测试token
      }
    });
    console.log('✅ 推流准备完成');

    return { roomId, streamKey };
  } catch (error) {
    console.error('❌ 创建测试房间失败:', error.response ? error.response.data : error.message);
    process.exit(1);
  }
}

// 测试WebSocket连接
async function testWebSocketConnection(streamKey) {
  console.log('\n🔌 测试WebSocket连接...');
  
  // 动态导入ws模块
  const WebSocket = await import('ws');
  const ws = new WebSocket.default(`ws://localhost:8098/api/v1/live/ws/publish/${streamKey}`);
  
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
      if (packetCount >= 20) {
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
    }, 500);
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

// 主函数
async function main() {
  try {
    // 检查是否安装了axios模块
    try {
      require.resolve('axios');
    } catch (e) {
      console.log('❌ 未找到axios模块，请运行: npm install axios');
      process.exit(1);
    }

    // 创建测试房间
    const { roomId, streamKey } = await createTestRoom();
    
    // 等待几秒钟让房间准备就绪
    await new Promise(resolve => setTimeout(resolve, 3000));
    
    // 测试WebSocket连接
    await testWebSocketConnection(streamKey);
    
    console.log('\n⏳ 测试进行中，请等待约15秒...');
  } catch (error) {
    console.error('❌ 测试失败:', error.message);
  }
}

// 运行主函数
main();