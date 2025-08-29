#!/usr/bin/env node

/**
 * 创建测试直播间
 * 用于获取有效的stream key进行推流测试
 */

const http = require('http');

// 配置
const CONFIG = {
  host: 'localhost',
  port: 8098,
  apiPath: '/api/v1/live/rooms',
  method: 'POST'
};

// 测试房间数据
const testRoomData = {
  title: "WebSocket v2推流测试直播间",
  description: "用于测试WebSocket v2推流到OSSRS服务器的功能",
  category: "test",
  tags: "websocket,rtmp,ossrs,test",
  is_public: true,
  max_viewers: 100
};

console.log('🚀 开始创建测试直播间...\n');

// 创建房间
function createTestRoom() {
  return new Promise((resolve, reject) => {
    const postData = JSON.stringify(testRoomData);
    
    const options = {
      hostname: CONFIG.host,
      port: CONFIG.port,
      path: CONFIG.apiPath,
      method: CONFIG.method,
      headers: {
        'Content-Type': 'application/json',
        'Content-Length': Buffer.byteLength(postData),
        // 注意：这里需要有效的JWT token，暂时使用空值
        'Authorization': 'Bearer ' // 需要填入有效的JWT token
      }
    };

    console.log('📡 发送创建房间请求...');
    console.log('📍 地址:', `${CONFIG.host}:${CONFIG.port}${CONFIG.apiPath}`);
    console.log('📋 房间数据:', JSON.stringify(testRoomData, null, 2));
    console.log('');

    const req = http.request(options, (res) => {
      let data = '';
      
      res.on('data', (chunk) => {
        data += chunk;
      });
      
      res.on('end', () => {
        try {
          const response = JSON.parse(data);
          console.log('📨 服务器响应:');
          console.log('   状态码:', res.statusCode);
          console.log('   响应数据:', JSON.stringify(response, null, 2));
          
          if (res.statusCode === 200 || res.statusCode === 201) {
            if (response.code === 200) {
              console.log('\n✅ 测试房间创建成功！');
              console.log('📋 房间信息:');
              console.log('   房间ID:', response.data?.room_id);
              console.log('   推流密钥:', response.data?.stream_key);
              console.log('   推流地址:', response.data?.stream_url);
              console.log('   播放地址:', response.data?.play_url);
              
              // 保存房间信息到文件
              saveRoomInfo(response.data);
              
              resolve(response.data);
            } else {
              console.log('\n❌ 房间创建失败:', response.message);
              reject(new Error(response.message));
            }
          } else {
            console.log('\n❌ HTTP请求失败，状态码:', res.statusCode);
            reject(new Error(`HTTP ${res.statusCode}: ${response.message || 'Unknown error'}`));
          }
        } catch (error) {
          console.log('\n❌ 响应解析失败:', error.message);
          console.log('原始响应:', data);
          reject(error);
        }
      });
    });

    req.on('error', (error) => {
      console.log('\n❌ 请求失败:', error.message);
      reject(error);
    });

    req.write(postData);
    req.end();
  });
}

// 保存房间信息到文件
function saveRoomInfo(roomInfo) {
  const fs = require('fs');
  const filename = 'test-room-info.json';
  
  try {
    fs.writeFileSync(filename, JSON.stringify(roomInfo, null, 2));
    console.log(`💾 房间信息已保存到: ${filename}`);
  } catch (error) {
    console.log('⚠️  保存房间信息失败:', error.message);
  }
}

// 显示使用说明
function showUsage() {
  console.log('📖 使用说明:');
  console.log('━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━');
  console.log('1. 确保live-service服务正在运行');
  console.log('2. 需要有效的JWT token (修改脚本中的Authorization头)');
  console.log('3. 运行脚本创建测试房间');
  console.log('4. 使用返回的stream key进行推流测试');
  console.log('');
  console.log('🔧 获取JWT token的方法:');
  console.log('   - 登录系统获取token');
  console.log('   - 或使用测试token (如果配置了)');
  console.log('');
  console.log('📡 推流测试地址:');
  console.log(`   ws://${CONFIG.host}:${CONFIG.port}/api/v1/live/ws/publish/{stream_key}`);
  console.log('━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n');
}

// 主函数
async function main() {
  try {
    showUsage();
    
    // 检查是否需要JWT token
    if (!CONFIG.headers.Authorization.includes('Bearer ')) {
      console.log('⚠️  警告: 未设置JWT token，请求可能会失败');
      console.log('💡 请在脚本中设置有效的Authorization头\n');
    }
    
    // 创建测试房间
    const roomInfo = await createTestRoom();
    
    console.log('\n🎯 下一步操作:');
    console.log('1. 使用上面的stream key更新测试脚本');
    console.log('2. 运行WebSocket推流测试');
    console.log('3. 验证推流到OSSRS服务器');
    console.log('4. 检查HLS文件生成');
    
  } catch (error) {
    console.error('\n❌ 创建测试房间失败:', error.message);
    console.log('\n💡 可能的解决方案:');
    console.log('1. 检查live-service服务是否运行');
    console.log('2. 确认JWT token是否有效');
    console.log('3. 检查API端点是否正确');
    console.log('4. 查看服务日志获取更多信息');
  }
}

// 运行脚本
if (require.main === module) {
  main();
}

module.exports = {
  createTestRoom,
  testRoomData,
  CONFIG
};
