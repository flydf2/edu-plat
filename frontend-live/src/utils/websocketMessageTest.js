/**
 * WebSocket连接和消息接收测试脚本
 * 用于测试WebSocket观看端点的消息接收情况
 */

export class WebSocketMessageTest {
  constructor() {
    this.ws = null;
    this.isConnected = false;
    this.roomId = '';
    this.messageCount = 0;
    this.binaryDataCount = 0;
    this.textDataCount = 0;
    this.messageTypes = new Map();
  }

  /**
   * 连接到观看端点
   * @param {string} roomId - 房间ID
   */
  async connect(roomId) {
    try {
      this.roomId = roomId;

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
          
          // 发送初始化消息
          if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({
              type: 'watcher_join',
              roomId: this.roomId,
              timestamp: Date.now()
            }));
          }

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
          this.handleMessage(event.data);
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
   * 处理接收到的消息
   * @param {string|Blob} data - 接收到的数据
   */
  handleMessage(data) {
    try {
      this.messageCount++;
      
      // 如果是Blob数据，可能是音视频数据
      if (data instanceof Blob) {
        this.binaryDataCount++;
        console.log(`[${this.messageCount}] 收到WebSocket二进制数据: ${data.size} bytes`);
        return;
      }

      // 尝试解析JSON消息
      let message;
      try {
        message = JSON.parse(data);
        this.textDataCount++;
        
        // 记录消息类型
        const messageType = message.type || 'unknown';
        this.messageTypes.set(messageType, (this.messageTypes.get(messageType) || 0) + 1);
        
        console.log(`[${this.messageCount}] 收到WebSocket JSON消息:`, message);
      } catch (e) {
        // 如果不是JSON格式，可能是文本数据
        this.textDataCount++;
        console.log(`[${this.messageCount}] 收到WebSocket文本数据:`, data.substring(0, 100) + '...');
        return;
      }

      // 处理特定类型的消息
      switch (message.type) {
        case 'connected':
          console.log('观看者已连接:', message.payload);
          break;
        case 'stream-ready':
          console.log('流已准备就绪');
          break;
        case 'offer':
          console.log('收到SDP Offer');
          break;
        case 'answer':
          console.log('收到SDP Answer');
          break;
        case 'ice-candidate':
          console.log('收到ICE候选');
          break;
        case 'stream-ended':
          console.log('流已结束');
          break;
        case 'error':
          console.error('观看端点错误:', message.payload);
          break;
        default:
          console.log('未知消息类型:', message.type, message);
      }
    } catch (error) {
      console.error('处理WebSocket消息失败:', error);
    }
  }

  /**
   * 获取统计信息
   */
  getStats() {
    return {
      isConnected: this.isConnected,
      messageCount: this.messageCount,
      binaryDataCount: this.binaryDataCount,
      textDataCount: this.textDataCount,
      messageTypes: Object.fromEntries(this.messageTypes)
    };
  }

  /**
   * 发送消息
   * @param {object} message - 要发送的消息
   */
  sendMessage(message) {
    if (this.ws && this.isConnected && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(message));
      return true;
    }
    return false;
  }

  /**
   * 断开连接
   */
  disconnect() {
    try {
      if (this.ws) {
        // 发送离开消息
        if (this.isConnected && this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: 'watcher_leave',
            roomId: this.roomId,
            timestamp: Date.now()
          }));
        }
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

// 测试函数
export async function testWebSocketMessages(roomId = '1756192783_9bf75d38', duration = 30000) {
  const tester = new WebSocketMessageTest();
  
  try {
    console.log('开始测试WebSocket消息接收...');
    await tester.connect(roomId);
    console.log('WebSocket连接已建立!');
    
    // 等待指定时间后断开连接
    setTimeout(() => {
      const stats = tester.getStats();
      console.log('测试统计信息:', stats);
      tester.disconnect();
      console.log('测试完成，连接已断开');
    }, duration);
    
    return tester;
  } catch (error) {
    console.error('WebSocket消息接收测试失败:', error.message);
    return null;
  }
}

export default WebSocketMessageTest;