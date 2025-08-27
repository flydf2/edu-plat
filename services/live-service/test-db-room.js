// 绕过认证直接操作数据库的测试脚本
const mysql = require('mysql2/promise');

console.log('🚀 连接数据库并创建测试房间...');

// 数据库配置
const dbConfig = {
  host: 'localhost',
  port: 3306,
  user: 'root',
  password: '12345678',
  database: 'live_service'
};

// 创建测试房间
async function createTestRoom() {
  let connection;
  
  try {
    // 连接数据库
    connection = await mysql.createConnection(dbConfig);
    console.log('✅ 数据库连接成功');
    
    // 生成测试数据
    const roomId = 'test_room_' + Date.now();
    const streamKey = 'test_stream_' + Date.now();
    const userId = 1; // 使用默认用户ID
    const title = 'WebSocket RTMP 测试房间';
    const description = '用于测试WebSocket到RTMP转发功能的测试房间';
    const category = 'test';
    
    // 插入测试房间数据
    console.log('📤 创建测试房间...');
    const [result] = await connection.execute(
      `INSERT INTO live_service_rooms 
       (room_id, user_id, title, description, category, stream_key, status, created_at, updated_at) 
       VALUES (?, ?, ?, ?, ?, ?, 'offline', NOW(), NOW())`,
      [roomId, userId, title, description, category, streamKey]
    );
    
    console.log(`✅ 房间创建成功，房间ID: ${roomId}`);
    console.log(`🔑 流密钥: ${streamKey}`);
    
    // 关闭连接
    await connection.end();
    
    return { roomId, streamKey };
  } catch (error) {
    console.error('❌ 操作失败:', error.message);
    
    // 关闭连接
    if (connection) {
      await connection.end();
    }
    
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
    // 检查是否安装了mysql2模块
    try {
      require.resolve('mysql2');
    } catch (e) {
      console.log('❌ 未找到mysql2模块，请运行: npm install mysql2');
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