#!/usr/bin/env node

/**
 * 测试推流到OSSRS服务器的功能
 * 这个脚本会：
 * 1. 启动SRS服务器
 * 2. 使用FFmpeg推流测试视频
 * 3. 检查HLS文件是否生成
 * 4. 验证播放地址是否可访问
 */

const { spawn } = require('child_process');
const fs = require('fs');
const path = require('path');

// 配置
const CONFIG = {
  rtmpUrl: 'rtmp://localhost:1935/live',
  streamKey: 'test_stream_001',
  hlsUrl: 'http://localhost:7080/live/test_stream_001/index.m3u8',
  hlsDir: path.join(process.env.HOME, 'service-edt-plat/services/live-service/data/srs/html/live'),
  testDuration: 30 // 测试推流时长（秒）
};

console.log('🚀 开始测试推流到OSSRS服务器功能...\n');

// 检查SRS服务器状态
async function checkSrsServer() {
  console.log('📡 检查SRS服务器状态...');
  
  return new Promise((resolve) => {
    const curl = spawn('curl', ['-s', 'http://localhost:1985/api/v1/versions']);
    
    curl.on('close', (code) => {
      if (code === 0) {
        console.log('✅ SRS服务器运行正常');
        resolve(true);
      } else {
        console.log('❌ SRS服务器未运行或无法访问');
        resolve(false);
      }
    });
    
    curl.on('error', () => {
      console.log('❌ 无法连接到SRS服务器');
      resolve(false);
    });
  });
}

// 启动SRS服务器
async function startSrsServer() {
  console.log('🚀 启动SRS服务器...');
  
  return new Promise((resolve) => {
    const startScript = path.join(__dirname, 'scripts/start-srs-custom.sh');
    
    if (!fs.existsSync(startScript)) {
      console.log('❌ 找不到启动脚本:', startScript);
      resolve(false);
      return;
    }
    
    const bash = spawn('bash', [startScript]);
    
    bash.stdout.on('data', (data) => {
      console.log(data.toString().trim());
    });
    
    bash.stderr.on('data', (data) => {
      console.log('启动脚本错误:', data.toString().trim());
    });
    
    bash.on('close', (code) => {
      if (code === 0) {
        console.log('✅ SRS服务器启动完成');
        resolve(true);
      } else {
        console.log('❌ SRS服务器启动失败');
        resolve(false);
      }
    });
  });
}

// 等待SRS服务器就绪
async function waitForSrsReady() {
  console.log('⏳ 等待SRS服务器就绪...');
  
  for (let i = 0; i < 30; i++) {
    if (await checkSrsServer()) {
      return true;
    }
    await new Promise(resolve => setTimeout(resolve, 1000));
  }
  
  return false;
}

// 使用FFmpeg推流测试视频
async function startTestStream() {
  console.log('🎬 开始测试推流...');
  
  return new Promise((resolve) => {
    const rtmpUrl = `${CONFIG.rtmpUrl}/${CONFIG.streamKey}`;
    console.log(`📡 推流地址: ${rtmpUrl}`);
    
    // 使用FFmpeg生成测试视频并推流
    const ffmpeg = spawn('ffmpeg', [
      '-f', 'lavfi',
      '-i', `testsrc=size=1280x720:rate=30:duration=${CONFIG.testDuration}`,
      '-f', 'lavfi',
      '-i', `sine=frequency=1000:duration=${CONFIG.testDuration}`,
      '-c:v', 'libx264',
      '-c:a', 'aac',
      '-tune', 'zerolatency',
      '-preset', 'ultrafast',
      '-t', CONFIG.testDuration.toString(),
      '-f', 'flv',
      rtmpUrl
    ]);
    
    ffmpeg.stdout.on('data', (data) => {
      console.log(`FFmpeg: ${data.toString().trim()}`);
    });
    
    ffmpeg.stderr.on('data', (data) => {
      const output = data.toString();
      if (output.includes('frame=') || output.includes('time=')) {
        process.stdout.write(`\r🎬 推流中... ${output.match(/time=(\S+)/)?.[1] || ''}`);
      }
    });
    
    ffmpeg.on('close', (code) => {
      console.log('\n');
      if (code === 0) {
        console.log('✅ 测试推流完成');
        resolve(true);
      } else {
        console.log('❌ 测试推流失败，退出码:', code);
        resolve(false);
      }
    });
    
    ffmpeg.on('error', (err) => {
      console.log('❌ FFmpeg执行错误:', err.message);
      resolve(false);
    });
  });
}

// 检查HLS文件是否生成
async function checkHlsFiles() {
  console.log('📁 检查HLS文件生成...');
  
  const streamDir = path.join(CONFIG.hlsDir, CONFIG.streamKey);
  const m3u8File = path.join(streamDir, 'index.m3u8');
  
  // 等待文件生成
  for (let i = 0; i < 20; i++) {
    if (fs.existsSync(m3u8File)) {
      console.log('✅ HLS播放列表文件已生成:', m3u8File);
      
      // 检查目录内容
      if (fs.existsSync(streamDir)) {
        const files = fs.readdirSync(streamDir);
        console.log('📁 流文件目录内容:', files);
        
        // 检查.ts片段文件
        const tsFiles = files.filter(f => f.endsWith('.ts'));
        if (tsFiles.length > 0) {
          console.log(`✅ 找到 ${tsFiles.length} 个视频片段文件`);
          return true;
        }
      }
      
      return true;
    }
    
    await new Promise(resolve => setTimeout(resolve, 1000));
  }
  
  console.log('❌ HLS文件未生成');
  return false;
}

// 验证播放地址
async function verifyPlayUrl() {
  console.log('🔍 验证播放地址...');
  
  return new Promise((resolve) => {
    const curl = spawn('curl', ['-s', '-I', CONFIG.hlsUrl]);
    
    curl.stdout.on('data', (data) => {
      const response = data.toString();
      if (response.includes('HTTP/1.1 200') || response.includes('HTTP/2 200')) {
        console.log('✅ HLS播放地址可访问');
        resolve(true);
      } else {
        console.log('❌ HLS播放地址无法访问');
        resolve(false);
      }
    });
    
    curl.on('error', () => {
      console.log('❌ 无法验证播放地址');
      resolve(false);
    });
    
    curl.on('close', (code) => {
      if (code !== 0) {
        console.log('❌ 播放地址验证失败');
        resolve(false);
      }
    });
  });
}

// 显示推流信息
function showStreamInfo() {
  console.log('\n📋 推流信息汇总:');
  console.log('━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━');
  console.log(`🎬 推流地址: ${CONFIG.rtmpUrl}/${CONFIG.streamKey}`);
  console.log(`📺 HLS播放地址: ${CONFIG.hlsUrl}`);
  console.log(`📁 HLS文件目录: ${CONFIG.hlsDir}/${CONFIG.streamKey}`);
  console.log(`🔗 SRS管理后台: http://localhost:7080`);
  console.log(`🔗 SRS API接口: http://localhost:1985/api/v1`);
  console.log('━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n');
}

// 主测试流程
async function main() {
  try {
    // 1. 检查SRS服务器状态
    let srsRunning = await checkSrsServer();
    
    // 2. 如果SRS未运行，启动它
    if (!srsRunning) {
      const started = await startSrsServer();
      if (!started) {
        console.log('❌ 无法启动SRS服务器，测试终止');
        return;
      }
      
      // 等待服务器就绪
      srsRunning = await waitForSrsReady();
      if (!srsRunning) {
        console.log('❌ SRS服务器启动超时，测试终止');
        return;
      }
    }
    
    // 3. 显示推流信息
    showStreamInfo();
    
    // 4. 开始测试推流
    const streamSuccess = await startTestStream();
    if (!streamSuccess) {
      console.log('❌ 推流测试失败');
      return;
    }
    
    // 5. 等待HLS文件生成
    console.log('⏳ 等待HLS文件生成...');
    const hlsSuccess = await checkHlsFiles();
    if (!hlsSuccess) {
      console.log('❌ HLS文件生成失败');
      return;
    }
    
    // 6. 验证播放地址
    const playSuccess = await verifyPlayUrl();
    if (!playSuccess) {
      console.log('❌ 播放地址验证失败');
      return;
    }
    
    // 7. 测试完成
    console.log('\n🎉 推流到OSSRS服务器测试完成！');
    console.log('✅ 所有功能正常工作');
    console.log('\n📱 现在可以使用以下地址观看直播:');
    console.log(`   HLS: ${CONFIG.hlsUrl}`);
    console.log(`   FLV: http://localhost:7080/live/${CONFIG.streamKey}.flv`);
    
  } catch (error) {
    console.error('❌ 测试过程中发生错误:', error);
  }
}

// 运行测试
if (require.main === module) {
  main();
}

module.exports = {
  checkSrsServer,
  startSrsServer,
  startTestStream,
  checkHlsFiles,
  verifyPlayUrl
};
