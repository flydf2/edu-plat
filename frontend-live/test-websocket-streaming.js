/**
 * WebSocket流媒体测试脚本
 * 用于验证推流和观看功能
 */

// 测试推流功能
async function testPublishing() {
  console.log('开始测试推流功能...');
  
  try {
    // 获取媒体流
    const stream = await navigator.mediaDevices.getUserMedia({ 
      video: { width: 640, height: 480, frameRate: 30 },
      audio: true 
    });
    
    console.log('成功获取媒体流');
    
    // 创建WebSocket连接
    const ws = new WebSocket('ws://localhost:8098/api/v1/live/ws/publish/test-stream-key');
    
    ws.onopen = () => {
      console.log('WebSocket推流连接已建立');
      
      // 发送初始化消息
      ws.send(JSON.stringify({
        type: 'init',
        roomId: 'test-room',
        streamKey: 'test-stream-key',
        timestamp: Date.now()
      }));
      
      // 发送开始推流消息
      ws.send(JSON.stringify({
        type: 'start',
        timestamp: Date.now()
      }));
    };
    
    ws.onmessage = (event) => {
      console.log('收到服务器消息:', event.data);
    };
    
    ws.onerror = (error) => {
      console.error('WebSocket错误:', error);
    };
    
    ws.onclose = () => {
      console.log('WebSocket连接已关闭');
    };
    
    // 模拟发送媒体数据
    const mediaRecorder = new MediaRecorder(stream, {
      mimeType: 'video/webm;codecs=vp9,opus'
    });
    
    mediaRecorder.ondataavailable = (event) => {
      if (event.data && event.data.size > 0 && ws.readyState === WebSocket.OPEN) {
        console.log('发送媒体数据块:', event.data.size, 'bytes');
        ws.send(event.data);
      }
    };
    
    mediaRecorder.start(100); // 每100ms生成一个数据块
    
    // 5秒后停止测试
    setTimeout(() => {
      mediaRecorder.stop();
      ws.close();
      stream.getTracks().forEach(track => track.stop());
      console.log('推流测试完成');
    }, 5000);
    
  } catch (error) {
    console.error('推流测试失败:', error);
  }
}

// 测试观看功能
async function testWatching() {
  console.log('开始测试观看功能...');
  
  try {
    // 创建WebSocket连接
    const ws = new WebSocket('ws://localhost:8098/api/v1/live/ws/watch/test-room');
    
    ws.onopen = () => {
      console.log('WebSocket观看连接已建立');
    };
    
    ws.onmessage = (event) => {
      if (event.data instanceof ArrayBuffer) {
        console.log('收到音视频数据:', event.data.byteLength, 'bytes');
      } else {
        console.log('收到控制消息:', event.data);
      }
    };
    
    ws.onerror = (error) => {
      console.error('WebSocket观看错误:', error);
    };
    
    ws.onclose = () => {
      console.log('WebSocket观看连接已关闭');
    };
    
    // 10秒后停止测试
    setTimeout(() => {
      ws.close();
      console.log('观看测试完成');
    }, 10000);
    
  } catch (error) {
    console.error('观看测试失败:', error);
  }
}

// 运行测试
console.log('WebSocket流媒体测试');
console.log('请确保后端服务正在运行在 http://localhost:8098');

// 导出测试函数
window.testPublishing = testPublishing;
window.testWatching = testWatching;

console.log('在浏览器控制台中运行以下命令来测试:');
console.log('- testPublishing() // 测试推流');
console.log('- testWatching()   // 测试观看');