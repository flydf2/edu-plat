/**
 * WebSocket流接收诊断工具
 * 用于诊断WebSocket观看端点的连接和流接收问题
 */

export class WebSocketStreamDiagnostics {
  constructor() {
    this.ws = null;
    this.isConnected = false;
    this.roomId = '';
    this.peerConnection = null;
    this.remoteStream = null;
    this.diagnostics = {
      connection: {
        status: 'disconnected',
        timestamp: null,
        error: null
      },
      messages: {
        total: 0,
        byType: {},
        lastMessage: null
      },
      stream: {
        status: 'no-stream',
        hasRemoteStream: false,
        trackCount: 0,
        trackTypes: []
      },
      peerConnection: {
        status: 'not-initialized',
        iceState: null,
        signalingState: null,
        connectionState: null
      }
    };
  }

  /**
   * 运行完整诊断
   * @param {string} roomId - 房间ID
   */
  async runDiagnostics(roomId) {
    try {
      this.roomId = roomId;
      console.log('开始WebSocket流接收诊断...');
      
      // 1. 测试WebSocket连接
      await this.testWebSocketConnection();
      
      // 2. 等待一段时间接收消息
      await this.waitForMessages(10000); // 等待10秒
      
      // 3. 检查流状态
      this.checkStreamStatus();
      
      // 4. 生成诊断报告
      return this.generateReport();
    } catch (error) {
      console.error('诊断过程中发生错误:', error);
      this.diagnostics.connection.error = error.message;
      return this.generateReport();
    }
  }

  /**
   * 测试WebSocket连接
   */
  async testWebSocketConnection() {
    try {
      this.diagnostics.connection.status = 'connecting';
      this.diagnostics.connection.timestamp = new Date().toISOString();
      
      // 构建正确的WebSocket观看端点URL
      const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098';
      // 修复WebSocket URL构建逻辑
      const baseUrlWithoutWs = wsBaseUrl.replace('/ws', '');
      const watchUrl = `${baseUrlWithoutWs}/api/v1/live/ws/watch/${this.roomId}`;
      
      console.log('尝试连接WebSocket观看端点:', watchUrl);
      
      return new Promise((resolve, reject) => {
        // 设置连接超时
        const timeout = setTimeout(() => {
          console.warn('WebSocket连接超时');
          this.diagnostics.connection.status = 'timeout';
          this.diagnostics.connection.error = '连接超时';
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
          this.diagnostics.connection.status = 'connected';
          this.diagnostics.connection.timestamp = new Date().toISOString();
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
          this.diagnostics.connection.status = 'error';
          this.diagnostics.connection.error = error.message || '连接错误';
          reject(new Error(error.message || '连接错误'));
        };
        
        this.ws.onmessage = (event) => {
          this.handleMessage(event.data);
        };
        
        this.ws.onclose = (event) => {
          clearTimeout(timeout);
          this.isConnected = false;
          this.diagnostics.connection.status = 'closed';
          console.log('WebSocket观看端点连接已关闭', event);
        };
      });
    } catch (error) {
      console.error('测试WebSocket连接失败:', error);
      this.diagnostics.connection.status = 'error';
      this.diagnostics.connection.error = error.message;
      throw error;
    }
  }

  /**
   * 处理接收到的消息
   * @param {string|Blob} data - 接收到的数据
   */
  handleMessage(data) {
    try {
      this.diagnostics.messages.total++;
      
      // 记录最后一条消息
      this.diagnostics.messages.lastMessage = {
        id: this.diagnostics.messages.total,
        timestamp: new Date().toISOString(),
        type: '',
        size: 0
      };
      
      // 如果是Blob数据，可能是音视频数据
      if (data instanceof Blob) {
        this.diagnostics.messages.byType.binary = (this.diagnostics.messages.byType.binary || 0) + 1;
        this.diagnostics.messages.lastMessage.type = 'binary';
        this.diagnostics.messages.lastMessage.size = data.size;
        console.log(`[${this.diagnostics.messages.total}] 收到二进制数据: ${data.size} bytes`);
        
        // 如果收到二进制数据，可能意味着有流数据
        this.diagnostics.stream.status = 'receiving-stream';
        this.diagnostics.stream.hasRemoteStream = true;
      } else {
        // 尝试解析JSON消息
        try {
          const message = JSON.parse(data);
          this.diagnostics.messages.byType.json = (this.diagnostics.messages.byType.json || 0) + 1;
          this.diagnostics.messages.lastMessage.type = 'json';
          
          // 统计消息类型
          const messageType = message.type || 'unknown';
          this.diagnostics.messages.byType[messageType] = (this.diagnostics.messages.byType[messageType] || 0) + 1;
          
          console.log(`[${this.diagnostics.messages.total}] 收到JSON消息:`, message);
          
          // 处理特定类型的消息
          switch (messageType) {
            case 'stream-ready':
              this.diagnostics.stream.status = 'stream-ready';
              break;
            case 'offer':
              this.diagnostics.stream.status = 'offer-received';
              this.handleOffer(message.payload);
              break;
            case 'ice-candidate':
              this.handleIceCandidate(message.payload);
              break;
            case 'stream-ended':
              this.diagnostics.stream.status = 'stream-ended';
              break;
          }
        } catch (e) {
          // 如果不是JSON格式，可能是文本数据
          this.diagnostics.messages.byType.text = (this.diagnostics.messages.byType.text || 0) + 1;
          this.diagnostics.messages.lastMessage.type = 'text';
          console.log(`[${this.diagnostics.messages.total}] 收到文本数据:`, data.substring(0, 100) + '...');
        }
      }
    } catch (error) {
      console.error('处理WebSocket消息失败:', error);
    }
  }

  /**
   * 处理SDP Offer
   * @param {object} offer - SDP Offer
   */
  async handleOffer(offer) {
    try {
      console.log('初始化PeerConnection以处理SDP Offer');
      this.initPeerConnection();
      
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
   * 初始化PeerConnection
   */
  initPeerConnection() {
    try {
      console.log('初始化PeerConnection');
      this.diagnostics.peerConnection.status = 'initializing';
      
      // 创建RTCPeerConnection
      this.peerConnection = new RTCPeerConnection({
        iceServers: [
          { urls: 'stun:stun.l.google.com:19302' },
          { urls: 'stun:stun1.l.google.com:19302' }
        ]
      });
      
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
        this.diagnostics.stream.trackCount++;
        this.diagnostics.stream.trackTypes.push(event.track.kind);
        
        if (!this.remoteStream) {
          this.remoteStream = new MediaStream();
          this.diagnostics.stream.hasRemoteStream = true;
          this.diagnostics.stream.status = 'stream-received';
        }
        this.remoteStream.addTrack(event.track);
      };
      
      this.peerConnection.oniceconnectionstatechange = () => {
        this.diagnostics.peerConnection.iceState = this.peerConnection.iceConnectionState;
        console.log('ICE连接状态变化:', this.peerConnection.iceConnectionState);
      };
      
      this.peerConnection.onsignalingstatechange = () => {
        this.diagnostics.peerConnection.signalingState = this.peerConnection.signalingState;
        console.log('信令状态变化:', this.peerConnection.signalingState);
      };
      
      this.peerConnection.onconnectionstatechange = () => {
        this.diagnostics.peerConnection.connectionState = this.peerConnection.connectionState;
        console.log('连接状态变化:', this.peerConnection.connectionState);
      };
      
      this.diagnostics.peerConnection.status = 'initialized';
      console.log('PeerConnection初始化完成');
    } catch (error) {
      console.error('初始化PeerConnection失败:', error);
      this.diagnostics.peerConnection.status = 'error';
    }
  }

  /**
   * 等待消息
   * @param {number} duration - 等待时间(毫秒)
   */
  async waitForMessages(duration) {
    return new Promise((resolve) => {
      setTimeout(() => {
        console.log(`等待${duration}毫秒接收消息完成`);
        resolve();
      }, duration);
    });
  }

  /**
   * 检查流状态
   */
  checkStreamStatus() {
    console.log('检查流状态');
    // 这里可以添加更多流状态检查逻辑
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
   * 生成诊断报告
   */
  generateReport() {
    const report = {
      timestamp: new Date().toISOString(),
      roomId: this.roomId,
      diagnostics: { ...this.diagnostics }
    };
    
    console.log('诊断报告:', JSON.stringify(report, null, 2));
    return report;
  }

  /**
   * 断开连接
   */
  disconnect() {
    try {
      console.log('断开WebSocket流接收诊断连接');
      
      // 关闭PeerConnection
      if (this.peerConnection) {
        this.peerConnection.close();
        this.peerConnection = null;
      }
      
      // 清理远程媒体流
      if (this.remoteStream) {
        this.remoteStream = null;
      }
      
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
        this.diagnostics.connection.status = 'disconnected';
        console.log('WebSocket观看端点连接已断开');
      }
    } catch (error) {
      console.error('断开WebSocket流接收诊断连接失败:', error);
    }
  }
}

// 简单诊断函数
export async function runStreamDiagnostics(roomId = '1756192783_9bf75d38') {
  const diagnostics = new WebSocketStreamDiagnostics();
  
  try {
    console.log('开始运行WebSocket流接收诊断...');
    const report = await diagnostics.runDiagnostics(roomId);
    diagnostics.disconnect();
    console.log('诊断完成');
    return report;
  } catch (error) {
    console.error('WebSocket流接收诊断失败:', error.message);
    diagnostics.disconnect();
    return null;
  }
}

export default WebSocketStreamDiagnostics;