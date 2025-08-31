/**
 * 简单的WebSocket连接测试脚本
 * 用于快速测试WebSocket观看端点连接
 */

export class SimpleWebSocketTest {
  constructor() {
    this.ws = null;
    this.isConnected = false;
  }

  /**
   * 连接到观看端点
   * @param {string} roomId - 房间ID
   */
  async connect(roomId) {
    try {
      // 构建正确的WebSocket观看端点URL
      const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098';
      // 修复WebSocket URL构建逻辑
      const baseUrlWithoutWs = wsBaseUrl.replace('/ws', '');
      const watchUrl = `${baseUrlWithoutWs}/api/v1/live/ws/watch/${roomId}`;

      console.log('尝试连接WebSocket观看端点:', watchUrl);

      return new Promise((resolve, reject) => {
        // 设置连接超时
        const timeout = setTimeout(() => {
          console.warn('WebSocket连接超时');
          if (this.ws) {
            this.ws.close();
            this.ws = null;
          }
          reject(new Error('连接超时'));
        }, 5000); // 5秒超时

        this.ws = new WebSocket(watchUrl);

        this.ws.onopen = () => {
          clearTimeout(timeout);
          this.isConnected = true;
          console.log('WebSocket观看端点连接已建立');
          resolve(true);
        };

        this.ws.onerror = (error) => {
          clearTimeout(timeout);
          console.error('WebSocket观看端点连接错误:', error);
          
          // 改进错误信息处理
          let errorMessage = '连接失败';
          if (error && typeof error === 'object') {
            if (error.message) {
              errorMessage = error.message;
            } else if (error.type) {
              errorMessage = error.type;
            } else {
              errorMessage = 'WebSocket连接错误';
            }
          } else if (typeof error === 'string') {
            errorMessage = error;
          }
          
          reject(new Error(errorMessage));
        };

        this.ws.onmessage = (event) => {
          console.log('收到WebSocket消息:', event.data);
        };

        this.ws.onclose = (event) => {
          clearTimeout(timeout);
          this.isConnected = false;
          console.log('WebSocket观看端点连接已关闭', event);
          
          // 处理关闭原因
          let closeReason = '连接已关闭';
          if (event && event.code) {
            switch (event.code) {
              case 1000:
                closeReason = '正常关闭';
                break;
              case 1006:
                closeReason = '连接异常中断';
                break;
              case 1011:
                closeReason = '服务器内部错误';
                break;
              default:
                closeReason = `连接关闭 (代码: ${event.code})`;
            }
          }
          
          console.log('连接关闭原因:', closeReason);
        };
      });
    } catch (error) {
      console.error('连接WebSocket观看端点失败:', error);
      
      // 改进错误信息处理
      let errorMessage = '连接失败';
      if (error && typeof error === 'object' && error.message) {
        errorMessage = error.message;
      } else if (typeof error === 'string') {
        errorMessage = error;
      }
      
      throw new Error(errorMessage);
    }
  }

  /**
   * 断开连接
   */
  disconnect() {
    try {
      if (this.ws) {
        this.ws.close();
        this.ws = null;
        this.isConnected = false;
        console.log('WebSocket观看端点连接已断开');
      }
    } catch (error) {
      console.error('断开WebSocket连接失败:', error);
    }
  }

  /**
   * 检查连接状态
   */
  isConnected() {
    return this.isConnected && this.ws && this.ws.readyState === WebSocket.OPEN;
  }
}

// 简单测试函数
export async function testWebSocketConnection(roomId = '1756192783_9bf75d38') {
  const tester = new SimpleWebSocketTest();
  
  try {
    console.log('开始测试WebSocket连接...');
    await tester.connect(roomId);
    console.log('WebSocket连接测试成功!');
    
    // 保持连接5秒后断开
    setTimeout(() => {
      tester.disconnect();
      console.log('测试完成，连接已断开');
    }, 5000);
    
    return true;
  } catch (error) {
    console.error('WebSocket连接测试失败:', error.message);
    return false;
  }
}

export default SimpleWebSocketTest;