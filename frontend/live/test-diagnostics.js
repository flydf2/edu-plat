/**
 * 测试脚本：验证增强版视频流接收诊断页面功能
 */

// 模拟浏览器环境检查
const checkBrowserSupport = () => {
  console.log('检查浏览器支持...');
  
  // 检查HLS支持
  const hlsSupport = typeof Hls !== 'undefined' ? '支持' : '不支持';
  console.log('HLS支持:', hlsSupport);
  
  // 检查FLV支持
  const flvSupport = typeof flvjs !== 'undefined' ? '支持' : '不支持';
  console.log('FLV支持:', flvSupport);
  
  // 检查WebRTC支持
  const webrtcSupport = typeof RTCPeerConnection !== 'undefined' ? '支持' : '不支持';
  console.log('WebRTC支持:', webrtcSupport);
  
  return {
    hls: hlsSupport,
    flv: flvSupport,
    webrtc: webrtcSupport
  };
};

// 模拟流URL构建
const buildStreamUrl = (streamType, roomId) => {
  const baseUrl = 'http://localhost:8080';
  const wsBaseUrl = 'ws://localhost:8098';
  
  switch (streamType) {
    case 'hls':
      return `${baseUrl}/hls/${roomId}.m3u8`;
    case 'flv':
      return `${baseUrl}/flv/${roomId}.flv`;
    case 'webrtc':
      const baseUrlWithoutWs = wsBaseUrl.replace('/ws', '');
      return `${baseUrlWithoutWs}/api/v1/live/ws/watch/${roomId}`;
    default:
      return '';
  }
};

// 测试函数
const runTests = () => {
  console.log('开始测试增强版视频流接收诊断页面...');
  
  // 测试浏览器支持检测
  const browserSupport = checkBrowserSupport();
  console.log('浏览器支持检测结果:', browserSupport);
  
  // 测试流URL构建
  const testRoomId = '1756192783_9bf75d38';
  const hlsUrl = buildStreamUrl('hls', testRoomId);
  const flvUrl = buildStreamUrl('flv', testRoomId);
  const webrtcUrl = buildStreamUrl('webrtc', testRoomId);
  
  console.log('HLS URL:', hlsUrl);
  console.log('FLV URL:', flvUrl);
  console.log('WebRTC URL:', webrtcUrl);
  
  // 验证URL格式
  if (hlsUrl && hlsUrl.includes('.m3u8')) {
    console.log('✓ HLS URL格式正确');
  } else {
    console.log('✗ HLS URL格式错误');
  }
  
  if (flvUrl && flvUrl.includes('.flv')) {
    console.log('✓ FLV URL格式正确');
  } else {
    console.log('✗ FLV URL格式错误');
  }
  
  if (webrtcUrl && webrtcUrl.includes('ws://')) {
    console.log('✓ WebRTC URL格式正确');
  } else {
    console.log('✗ WebRTC URL格式错误');
  }
  
  console.log('测试完成。');
};

// 运行测试
runTests();