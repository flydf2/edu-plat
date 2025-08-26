/**
 * WebSocket消息类型分析工具
 * 用于分析WebSocket观看端点接收到的消息类型和内容
 */

export class WebSocketMessageAnalyzer {
  constructor() {
    this.ws = null;
    this.isConnected = false;
    this.roomId = '';
    this.messages = [];
    this.messageStats = {
      total: 0,
      binary: 0,
      json: 0,
      text: 0,
      byType: {}
    };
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
      this.messageStats.total++;
      
      const messageInfo = {
        id: this.messageStats.total,
        timestamp: new Date().toISOString(),
        type: '',
        size: 0,
        content: ''
      };

      // 如果是Blob数据，可能是音视频数据
      if (data instanceof Blob) {
        this.messageStats.binary++;
        messageInfo.type = 'binary';
        messageInfo.size = data.size;
        messageInfo.content = `Binary data: ${data.size} bytes`;
        console.log(`[${this.messageStats.total}] 收到二进制数据: ${data.size} bytes`);
      } else {
        // 尝试解析JSON消息
        try {
          const message = JSON.parse(data);
          this.messageStats.json++;
          messageInfo.type = 'json';
          messageInfo.content = JSON.stringify(message, null, 2);
          
          // 统计消息类型
          const messageType = message.type || 'unknown';
          this.messageStats.byType[messageType] = (this.messageStats.byType[messageType] || 0) + 1;
          
          console.log(`[${this.messageStats.total}] 收到JSON消息:`, message);
        } catch (e) {
          // 如果不是JSON格式，可能是文本数据
          this.messageStats.text++;
          messageInfo.type = 'text';
          messageInfo.content = data;
          console.log(`[${this.messageStats.total}] 收到文本数据:`, data.substring(0, 100) + '...');
        }
      }

      this.messages.push(messageInfo);
      
      // 限制消息数量
      if (this.messages.length > 1000) {
        this.messages.shift();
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
      ...this.messageStats,
      isConnected: this.isConnected,
      messages: this.messages.slice(-30) // 返回最近30条消息
    };
  }

  /**
   * 获取详细的消息分析
   */
  getDetailedAnalysis() {
    const analysis = {
      connectionStatus: this.isConnected ? '已连接' : '未连接',
      totalMessages: this.messageStats.total,
      messageTypeDistribution: this.messageStats.byType,
      binaryDataCount: this.messageStats.binary,
      jsonDataCount: this.messageStats.json,
      textDataCount: this.messageStats.text,
      recentMessages: this.messages.slice(-10)
    };
    
    return analysis;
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
}

// 简单测试函数
export async function analyzeWebSocketMessages(roomId = '1756192783_9bf75d38', duration = 30000) {
  const analyzer = new WebSocketMessageAnalyzer();
  
  try {
    console.log('开始分析WebSocket消息...');
    await analyzer.connect(roomId);
    console.log('WebSocket连接已建立!');
    
    // 等待指定时间后断开连接
    setTimeout(() => {
      const analysis = analyzer.getDetailedAnalysis();
      console.log('消息分析结果:', JSON.stringify(analysis, null, 2));
      analyzer.disconnect();
      console.log('分析完成，连接已断开');
    }, duration);
    
    return analyzer;
  } catch (error) {
    console.error('WebSocket消息分析失败:', error.message);
    return null;
  }
}

export default WebSocketMessageAnalyzer;