/**
 * RTMP推流测试脚本
 * 用于验证RTMP推流功能
 */

// 测试RTMP推流地址和密钥
const testStreamConfig = {
  roomId: '1756192783_9bf75d38',
  pushUrl: 'rtmp://localhost:1935/live/1756192783_9bf75d38_10_1e76d60919da9f2b41421ff38c9d1511',
  streamKey: '10_1e76d60919da9f2b41421ff38c9d1511'
};

console.log('RTMP推流测试配置:', testStreamConfig);

// 检查环境变量
console.log('环境变量检查:');
console.log('- VITE_WS_URL:', import.meta.env.VITE_WS_URL);
console.log('- VITE_LIVE_SERVICE_URL:', import.meta.env.VITE_LIVE_SERVICE_URL);

// 检查浏览器支持
console.log('浏览器功能检查:');
console.log('- MediaRecorder支持:', typeof MediaRecorder !== 'undefined');
console.log('- WebSocket支持:', typeof WebSocket !== 'undefined');
console.log('- navigator.mediaDevices支持:', typeof navigator.mediaDevices !== 'undefined');

if (typeof MediaRecorder !== 'undefined') {
  console.log('- 支持的MIME类型:');
  const mimeTypes = [
    'video/webm;codecs=vp9,opus',
    'video/webm;codecs=vp8,opus',
    'video/webm;codecs=h264',
    'video/webm',
    'video/mp4'
  ];
  
  mimeTypes.forEach(type => {
    const supported = MediaRecorder.isTypeSupported(type);
    console.log(`  ${type}: ${supported ? '支持' : '不支持'}`);
  });
}

export { testStreamConfig };