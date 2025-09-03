/**
 * WebSocket观看端点测试工具
 * 用于测试和验证WebRTC观看端点连接
 */

export class WebSocketWatcherTest {
  constructor() {
    this.ws = null;
    this.isConnected = false;
    this.roomId = '';
    this.onMessageCallback = null;
    this.onStatusChangeCallback = null;
  }

  /**
   * 连接到观看端点
   * @param {string} roomId - 房间ID
   * @param {function} onMessage - 消息回调函数
   * @param {function} onStatusChange - 状态变化回调函数
   */
  async connect(roomId, onMessage = null, onStatusChange = null) {
    try {
      this.roomId = roomId;
      this.onMessageCallback = onMessage;
      this.onStatusChangeCallback = onStatusChange;

      // 构建正确的WebSocket观看端点URL
      const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098';
      // 修复WebSocket URL构建逻辑
      const baseUrlWithoutWs = wsBaseUrl.replace('/ws', '');
      const watchUrl = `${baseUrlWithoutWs}/api/v1/live/ws/watch/${roomId}`;

      console.log('尝试连接WebSocket观看端点:', watchUrl);

      // 更新状态
      if (this.onStatusChangeCallback) {
        this.onStatusChangeCallback('connecting', `正在连接到 ${watchUrl}`);
      }

      return new Promise((resolve, reject) => {
        // 设置连接超时
        const timeout = setTimeout(() => {
          console.warn('WebSocket连接超时');
          if (this.ws) {
            this.ws.close();
            this.ws = null;
          }
          if (this.onStatusChangeCallback) {
            this.onStatusChangeCallback('error', '连接超时');
          }
          reject(new Error('连接超时'));
        }, 5000); // 5秒超时

        this.ws = new WebSocket(watchUrl);

        this.ws.onopen = () => {
          clearTimeout(timeout);
          this.isConnected = true;
          console.log('WebSocket观看端点连接已建立');
          
          if (this.onStatusChangeCallback) {
            this.onStatusChangeCallback('connected', '连接已建立');
          }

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
          
          if (this.onStatusChangeCallback) {
            this.onStatusChangeCallback('error', `连接错误: ${errorMessage}`);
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
              case 1001:
                closeReason = '端点离开';
                break;
              case 1002:
                closeReason = '协议错误';
                break;
              case 1003:
                closeReason = '不支持的数据类型';
                break;
              case 1006:
                closeReason = '连接异常中断';
                break;
              case 1007:
                closeReason = '数据格式错误';
                break;
              case 1008:
                closeReason = '违反政策';
                break;
              case 1009:
                closeReason = '消息过大';
                break;
              case 1010:
                closeReason = '缺少扩展';
                break;
              case 1011:
                closeReason = '服务器内部错误';
                break;
              case 1012:
                closeReason = '服务重启';
                break;
              case 1013:
                closeReason = '临时过载';
                break;
              case 1014:
                closeReason = '网关超时';
                break;
              case 1015:
                closeReason = 'TLS握手失败';
                break;
              default:
                closeReason = `连接关闭 (代码: ${event.code})`;
            }
          }
          
          if (this.onStatusChangeCallback) {
            this.onStatusChangeCallback('disconnected', closeReason);
          }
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
      
      if (this.onStatusChangeCallback) {
        this.onStatusChangeCallback('error', `连接失败: ${errorMessage}`);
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
      // 如果是Blob数据，可能是音视频数据
      if (data instanceof Blob) {
        console.log('收到WebSocket二进制数据:', data.size, 'bytes');
        if (this.onMessageCallback) {
          this.onMessageCallback({
            type: 'binary',
            data: data,
            size: data.size
          });
        }
        return;
      }

      // 尝试解析JSON消息
      let message;
      try {
        message = JSON.parse(data);
      } catch (e) {
        // 如果不是JSON格式，可能是文本数据
        console.log('收到WebSocket文本数据:', data.substring(0, 100) + '...');
        if (this.onMessageCallback) {
          this.onMessageCallback({
            type: 'text',
            data: data
          });
        }
        return;
      }

      console.log('收到WebSocket消息:', message);

      if (this.onMessageCallback) {
        this.onMessageCallback(message);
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
        
        if (this.onStatusChangeCallback) {
          this.onStatusChangeCallback('disconnected', '已断开连接');
        }
        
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

export default WebSocketWatcherTest;