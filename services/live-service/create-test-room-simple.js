#!/usr/bin/env node

/**
 * 简化的测试房间创建脚本
 * 尝试不同的认证方式创建测试房间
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

console.log('🚀 开始创建测试直播间（简化版）...\n');

// 尝试不同的认证方式创建房间
async function tryCreateRoom() {
  const authMethods = [
    { name: '无认证', headers: {} },
    { name: '空Bearer', headers: { 'Authorization': 'Bearer ' } },
    { name: '测试token', headers: { 'Authorization': 'Bearer test-token-123' } },
    { name: '跳过认证', headers: { 'X-Skip-Auth': 'true' } }
  ];

  for (const method of authMethods) {
    console.log(`🔐 尝试认证方式: ${method.name}`);
    
    try {
      const result = await createRoomWithAuth(method.headers);
      if (result) {
        console.log(`✅ 使用 ${method.name} 成功创建房间！`);
        return result;
      }
    } catch (error) {
      console.log(`❌ ${method.name} 失败: ${error.message}`);
    }
    
    console.log('---');
  }
  
  throw new Error('所有认证方式都失败了');
}

// 使用指定认证头创建房间
function createRoomWithAuth(authHeaders) {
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
        ...authHeaders
      }
    };

    const req = http.request(options, (res) => {
      let data = '';
      
      res.on('data', (chunk) => {
        data += chunk;
      });
      
      res.on('end', () => {
        try {
          const response = JSON.parse(data);
          
          if (res.statusCode === 200 || res.statusCode === 201) {
            if (response.code === 200) {
              resolve(response.data);
            } else {
              reject(new Error(response.message || 'Unknown error'));
            }
          } else {
            reject(new Error(`HTTP ${res.statusCode}: ${response.message || 'Unknown error'}`));
          }
        } catch (error) {
          reject(new Error(`响应解析失败: ${error.message}`));
        }
      });
    });

    req.on('error', (error) => {
      reject(new Error(`请求失败: ${error.message}`));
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

// 显示房间信息
function displayRoomInfo(roomInfo) {
  console.log('\n🎉 测试房间创建成功！');
  console.log('━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━');
  console.log('📋 房间信息:');
  console.log(`   房间ID: ${roomInfo.room_id || 'N/A'}`);
  console.log(`   推流密钥: ${roomInfo.stream_key || 'N/A'}`);
  console.log(`   推流地址: ${roomInfo.stream_url || 'N/A'}`);
  console.log(`   播放地址: ${roomInfo.play_url || 'N/A'}`);
  console.log(`   状态: ${roomInfo.status || 'N/A'}`);
  console.log('━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━');
}

// 显示下一步操作
function showNextSteps(roomInfo) {
  console.log('\n🎯 下一步操作:');
  console.log('1. 使用上面的stream key更新测试脚本');
  console.log('2. 运行WebSocket推流测试');
  console.log('3. 验证推流到OSSRS服务器');
  console.log('4. 检查HLS文件生成');
  
  if (roomInfo.stream_key) {
    console.log('\n📡 推流测试地址:');
    console.log(`   ws://${CONFIG.host}:${CONFIG.port}/api/v1/live/ws/publish/${roomInfo.stream_key}`);
    
    console.log('\n🔧 更新测试脚本:');
    console.log(`   将 streamKey 更新为: "${roomInfo.stream_key}"`);
  }
}

// 主函数
async function main() {
  try {
    console.log('📖 使用说明:');
    console.log('━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━');
    console.log('1. 确保live-service服务正在运行');
    console.log('2. 脚本会自动尝试不同的认证方式');
    console.log('3. 成功后使用返回的stream key进行推流测试');
    console.log('━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n');
    
    // 尝试创建房间
    const roomInfo = await tryCreateRoom();
    
    // 显示房间信息
    displayRoomInfo(roomInfo);
    
    // 保存房间信息
    saveRoomInfo(roomInfo);
    
    // 显示下一步操作
    showNextSteps(roomInfo);
    
  } catch (error) {
    console.error('\n❌ 创建测试房间失败:', error.message);
    console.log('\n💡 可能的解决方案:');
    console.log('1. 检查live-service服务是否运行');
    console.log('2. 检查数据库连接是否正常');
    console.log('3. 查看服务日志获取更多信息');
    console.log('4. 手动创建房间或使用现有房间');
  }
}

// 运行脚本
if (require.main === module) {
  main();
}

module.exports = {
  tryCreateRoom,
  createRoomWithAuth,
  testRoomData,
  CONFIG
};
