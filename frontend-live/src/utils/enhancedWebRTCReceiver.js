/**
 * 增强版WebRTC流接收器
 * 用于处理WebRTC观看端点的完整信令和媒体流处理
 */

export class EnhancedWebRTCReceiver {
  constructor() {
    this.ws = null;
    this.isConnected = false;
    this.roomId = '';
    this.peerConnection = null;
    this.localStream = null;
    this.remoteStream = null;
    this.onMessageCallback = null;
    this.onStatusChangeCallback = null;
    this.onStreamCallback = null;
    this.configuration = {
      iceServers: [
        { urls: 'stun:stun.l.google.com:19302' },
        { urls: 'stun:stun1.l.google.com:19302' }
      ]
    };
  }

  /**
   * 连接到观看端点
   * @param {string} roomId - 房间ID
   * @param {function} onMessage - 消息回调函数
   * @param {function} onStatusChange - 状态变化回调函数
   * @param {function} onStream - 媒体流回调函数
   */
  async connect(roomId, onMessage = null, onStatusChange = null, onStream = null) {
    try {
      this.roomId = roomId;
      this.onMessageCallback = onMessage;
      this.onStatusChangeCallback = onStatusChange;
      this.onStreamCallback = onStream;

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
          
          // 清理资源
          this.cleanup();
          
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
   * @param {string|Blob|ArrayBuffer} data - 接收到的数据
   */
  handleMessage(data) {
    try {
      // 如果是Blob或ArrayBuffer数据，可能是音视频数据
      if (data instanceof Blob || data instanceof ArrayBuffer) {
        // 获取数据大小
        let dataSize = 0;
        if (data instanceof ArrayBuffer) {
          dataSize = data.byteLength;
        } else if (data instanceof Blob) {
          dataSize = data.size;
        }
        
        console.log('收到WebSocket二进制数据:', dataSize, 'bytes');
        if (this.onMessageCallback) {
          this.onMessageCallback({
            type: 'binary',
            data: data,
            size: dataSize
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

      // 处理特定类型的消息（根据整理的WebSocket消息类型）
      switch (message.type) {
        // 系统连接相关类型
        case 'connected':
          console.log('观看者已连接:', message.payload);
          break;
        case 'error':
          console.error('观看端点错误:', message.payload);
          if (this.onStatusChangeCallback) {
            this.onStatusChangeCallback('error', `服务端错误: ${message.payload}`);
          }
          break;
        case 'heartbeat':
          console.log('收到心跳消息');
          break;
          
        // 房间信息相关类型
        case 'room_info':
          console.log('房间信息:', message.payload);
          break;
          
        // 推流控制相关类型
        case 'init':
          console.log('推流初始化');
          break;
        case 'start':
          console.log('开始推流');
          break;
        case 'stop':
          console.log('停止推流');
          break;
        case 'pause':
          console.log('暂停推流');
          break;
        case 'resume':
          console.log('恢复推流');
          break;
        case 'watcher_join':
          console.log('观看者加入');
          break;
        case 'watcher_leave':
          console.log('观看者离开');
          break;
          
        // 推流状态相关类型
        case 'stream-ready':
          console.log('流已准备就绪');
          // 初始化PeerConnection
          this.initPeerConnection();
          break;
        case 'stream-started':
          console.log('推流已开始');
          break;
        case 'stream-stopped':
          console.log('推流已停止');
          break;
        case 'stream-paused':
          console.log('推流已暂停');
          break;
        case 'stream-resumed':
          console.log('推流已恢复');
          break;
          
        // 直播状态相关类型
        case 'stream_started':
          console.log('直播开始');
          break;
        case 'stream_stopped':
          console.log('直播结束');
          if (this.onStatusChangeCallback) {
            this.onStatusChangeCallback('ended', '流已结束');
          }
          break;
          
        // WebRTC相关类型
        case 'offer':
          console.log('收到SDP Offer');
          this.handleOffer(message.payload);
          break;
        case 'answer':
          console.log('收到SDP Answer');
          // 在观看端通常不会收到answer，但为了完整性保留
          break;
        case 'ice-candidate':
          console.log('收到ICE候选');
          this.handleIceCandidate(message.payload);
          break;
          
        default:
          console.log('未知消息类型:', message.type, message);
      }
    } catch (error) {
      console.error('处理WebSocket消息失败:', error);
    }
  }

  /**
   * 初始化PeerConnection
   */
  initPeerConnection() {
    try {
      console.log('初始化PeerConnection');
      
      // 创建RTCPeerConnection
      this.peerConnection = new RTCPeerConnection(this.configuration);
      
      // 设置事件处理
      this.peerConnection.onicecandidate = (event) => {
        if (event.candidate) {
          console.log('发送ICE候选');
          this.sendMessage({
            type: 'ice-candidate',
            payload: event.candidate
          });
        }
      };
      
      this.peerConnection.ontrack = (event) => {
        console.log('收到远程媒体轨道:', event.track.kind);
        if (!this.remoteStream) {
          this.remoteStream = new MediaStream();
          if (this.onStreamCallback) {
            this.onStreamCallback(this.remoteStream);
          }
        }
        this.remoteStream.addTrack(event.track);
      };
      
      this.peerConnection.oniceconnectionstatechange = () => {
        console.log('ICE连接状态变化:', this.peerConnection.iceConnectionState);
        if (this.onStatusChangeCallback) {
          this.onStatusChangeCallback('ice-state', this.peerConnection.iceConnectionState);
        }
      };
      
      this.peerConnection.onsignalingstatechange = () => {
        console.log('信令状态变化:', this.peerConnection.signalingState);
      };
      
      this.peerConnection.onconnectionstatechange = () => {
        console.log('连接状态变化:', this.peerConnection.connectionState);
        if (this.onStatusChangeCallback) {
          this.onStatusChangeCallback('connection-state', this.peerConnection.connectionState);
        }
      };
      
      console.log('PeerConnection初始化完成');
    } catch (error) {
      console.error('初始化PeerConnection失败:', error);
      if (this.onStatusChangeCallback) {
        this.onStatusChangeCallback('error', `PeerConnection初始化失败: ${error.message}`);
      }
    }
  }

  /**
   * 处理SDP Offer
   * @param {object} offer - SDP Offer
   */
  async handleOffer(offer) {
    try {
      if (!this.peerConnection) {
        console.warn('PeerConnection未初始化');
        return;
      }
      
      console.log('设置远程SDP Offer');
      await this.peerConnection.setRemoteDescription(new RTCSessionDescription(offer));
      
      console.log('创建SDP Answer');
      const answer = await this.peerConnection.createAnswer();
      
      console.log('设置本地SDP Answer');
      await this.peerConnection.setLocalDescription(answer);
      
      console.log('发送SDP Answer');
      this.sendMessage({
        type: 'answer',
        payload: answer
      });
    } catch (error) {
      console.error('处理SDP Offer失败:', error);
      if (this.onStatusChangeCallback) {
        this.onStatusChangeCallback('error', `处理SDP Offer失败: ${error.message}`);
      }
    }
  }

  /**
   * 处理ICE候选
   * @param {object} candidate - ICE候选
   */
  async handleIceCandidate(candidate) {
    try {
      if (!this.peerConnection) {
        console.warn('PeerConnection未初始化');
        return;
      }
      
      console.log('添加ICE候选');
      await this.peerConnection.addIceCandidate(new RTCIceCandidate(candidate));
    } catch (error) {
      console.error('处理ICE候选失败:', error);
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
      console.log('断开WebRTC接收器连接');
      
      // 清理资源
      this.cleanup();
      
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
      console.error('断开WebRTC接收器连接失败:', error);
    }
  }

  /**
   * 清理资源
   */
  cleanup() {
    try {
      console.log('清理WebRTC接收器资源');
      
      // 关闭PeerConnection
      if (this.peerConnection) {
        this.peerConnection.close();
        this.peerConnection = null;
      }
      
      // 停止本地媒体流
      if (this.localStream) {
        this.localStream.getTracks().forEach(track => track.stop());
        this.localStream = null;
      }
      
      // 清理远程媒体流
      if (this.remoteStream) {
        this.remoteStream = null;
      }
    } catch (error) {
      console.error('清理WebRTC接收器资源失败:', error);
    }
  }

  /**
   * 检查连接状态
   */
  isConnected() {
    return this.isConnected && this.ws && this.ws.readyState === WebSocket.OPEN;
  }
}

export default EnhancedWebRTCReceiver;