// FFmpeg测试脚本
const { spawn } = require('child_process');

console.log('🚀 测试FFmpeg是否能正常工作...');

// 测试FFmpeg版本
const ffmpegVersion = spawn('ffmpeg', ['-version']);

ffmpegVersion.stdout.on('data', (data) => {
  console.log(`✅ FFmpeg版本信息: ${data}`);
});

ffmpegVersion.stderr.on('data', (data) => {
  console.error(`❌ FFmpeg错误输出: ${data}`);
});

ffmpegVersion.on('close', (code) => {
  console.log(`FFmpeg版本检查退出码: ${code}`);
  
  if (code === 0) {
    console.log('✅ FFmpeg可以正常工作');
    testRtmpPush();
  } else {
    console.log('❌ FFmpeg无法正常工作');
  }
});

// 测试RTMP推流
function testRtmpPush() {
  console.log('\n🚀 测试RTMP推流...');
  
  // 使用FFmpeg生成测试视频并推送到RTMP服务器
  const ffmpegPush = spawn('ffmpeg', [
    '-f', 'lavfi',
    '-i', 'testsrc=size=1280x720:rate=30',
    '-vcodec', 'libx264',
    '-tune', 'zerolatency',
    '-preset', 'ultrafast',
    '-t', '10',
    '-f', 'flv',
    'rtmp://localhost:1935/live/test_stream'
  ]);

  ffmpegPush.stdout.on('data', (data) => {
    console.log(`FFmpeg stdout: ${data}`);
  });

  ffmpegPush.stderr.on('data', (data) => {
    console.log(`FFmpeg stderr: ${data}`);
  });

  ffmpegPush.on('close', (code) => {
    console.log(`FFmpeg推流测试退出码: ${code}`);
    if (code === 0) {
      console.log('✅ FFmpeg推流测试成功');
    } else {
      console.log('❌ FFmpeg推流测试失败');
    }
  });
}