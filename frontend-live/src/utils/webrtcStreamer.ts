/**
 * WebRTC推流服务
 * 实现浏览器端到服务器的实时视频流推送
 */

export class WebRTCStreamer {
  private pc: RTCPeerConnection | null = null;
  private localStream: MediaStream | null = null;
  private ws: WebSocket | null = null;
  private roomId: string = '';
  private isStreaming: boolean = false;
  private onStreamStateChange: ((isStreaming: boolean) => void) | null = null;

  constructor(roomId: string, onStreamStateChange?: (isStreaming: boolean) => void) {
    this.roomId = roomId;
    this.onStreamStateChange = onStreamStateChange || null;
  }

  /**
   * 初始化WebRTC连接
   */
  private initPeerConnection(): void {
    // 创建RTCPeerConnection实例
    this.pc = new RTCPeerConnection({
      iceServers: [
        { urls: 'stun:stun.l.google.com:19302' },
        { urls: 'stun:stun1.l.google.com:19302' }
      ]
    });

    // 监听ICE候选
    this.pc.onicecandidate = (event) => {
      if (event.candidate && this.ws) {
        this.ws.send(JSON.stringify({
          type: 'ice-candidate',
          candidate: event.candidate
        }));
      }
    };

    // 监听连接状态变化
    this.pc.onconnectionstatechange = () => {
      console.log('PeerConnection状态:', this.pc?.connectionState);
      if (this.pc?.connectionState === 'connected') {
        console.log('WebRTC连接已建立');
      } else if (this.pc?.connectionState === 'failed') {
        console.error('WebRTC连接失败');
        this.stopStreaming();
      }
    };

    // 添加本地媒体流到PeerConnection
    if (this.localStream) {
      this.localStream.getTracks().forEach(track => {
        if (this.pc) {
          this.pc.addTrack(track, this.localStream!);
        }
      });
    }
  }

  /**
   * 连接到WebSocket信令服务器
   */
  private connectWebSocket(): Promise<void> {
    return new Promise((resolve, reject) => {
      const wsUrl = `${import.meta.env.VITE_WS_URL || 'ws://localhost:8098/ws'}/publish/${this.roomId}`;
      this.ws = new WebSocket(wsUrl);

      this.ws.onopen = () => {
        console.log('WebSocket连接已建立');
        resolve();
      };

      this.ws.onerror = (error) => {
        console.error('WebSocket连接错误:', error);
        reject(new Error('WebSocket连接失败'));
      };

      this.ws.onmessage = (event) => {
        this.handleWebSocketMessage(event.data);
      };

      this.ws.onclose = () => {
        console.log('WebSocket连接已关闭');
        this.stopStreaming();
      };
    });
  }

  /**
   * 处理WebSocket消息
   */
  private handleWebSocketMessage(data: string): void {
    try {
      const message = JSON.parse(data);
      
      switch (message.type) {
        case 'offer':
          this.handleOffer(message.offer);
          break;
        case 'answer':
          this.handleAnswer(message.answer);
          break;
        case 'ice-candidate':
          this.handleIceCandidate(message.candidate);
          break;
        case 'start-stream':
          this.handleStartStream();
          break;
        case 'stop-stream':
          this.handleStopStream();
          break;
        default:
          console.log('未知消息类型:', message.type);
      }
    } catch (error) {
      console.error('处理WebSocket消息失败:', error);
    }
  }

  /**
   * 处理Offer
   */
  private async handleOffer(offer: RTCSessionDescriptionInit): Promise<void> {
    if (!this.pc) return;

    try {
      await this.pc.setRemoteDescription(new RTCSessionDescription(offer));
      const answer = await this.pc.createAnswer();
      await this.pc.setLocalDescription(answer);

      if (this.ws) {
        this.ws.send(JSON.stringify({
          type: 'answer',
          answer: answer
        }));
      }
    } catch (error) {
      console.error('处理Offer失败:', error);
    }
  }

  /**
   * 处理Answer
   */
  private async handleAnswer(answer: RTCSessionDescriptionInit): Promise<void> {
    if (!this.pc) return;

    try {
      await this.pc.setRemoteDescription(new RTCSessionDescription(answer));
    } catch (error) {
      console.error('处理Answer失败:', error);
    }
  }

  /**
   * 处理ICE候选
   */
  private handleIceCandidate(candidate: RTCIceCandidateInit): void {
    if (!this.pc) return;

    try {
      this.pc.addIceCandidate(new RTCIceCandidate(candidate));
    } catch (error) {
      console.error('处理ICE候选失败:', error);
    }
  }

  /**
   * 处理开始推流指令
   */
  private handleStartStream(): void {
    console.log('收到开始推流指令');
    this.isStreaming = true;
    if (this.onStreamStateChange) {
      this.onStreamStateChange(true);
    }
  }

  /**
   * 处理停止推流指令
   */
  private handleStopStream(): void {
    console.log('收到停止推流指令');
    this.stopStreaming();
  }

  /**
   * 开始推流
   */
  async startStreaming(constraints: MediaStreamConstraints = { 
    video: { width: 1280, height: 720, frameRate: 30 }, 
    audio: true 
  }): Promise<boolean> {
    try {
      // 获取媒体流
      this.localStream = await navigator.mediaDevices.getUserMedia(constraints);
      
      // 初始化WebRTC连接
      this.initPeerConnection();
      
      // 连接WebSocket信令服务器
      await this.connectWebSocket();
      
      // 创建Offer
      if (this.pc) {
        const offer = await this.pc.createOffer();
        await this.pc.setLocalDescription(offer);
        
        // 发送Offer到信令服务器
        if (this.ws) {
          this.ws.send(JSON.stringify({
            type: 'offer',
            offer: offer
          }));
        }
      }
      
      this.isStreaming = true;
      if (this.onStreamStateChange) {
        this.onStreamStateChange(true);
      }
      
      console.log('推流已开始');
      return true;
    } catch (error) {
      console.error('开始推流失败:', error);
      this.stopStreaming();
      return false;
    }
  }

  /**
   * 停止推流
   */
  stopStreaming(): void {
    this.isStreaming = false;
    
    // 停止媒体流
    if (this.localStream) {
      this.localStream.getTracks().forEach(track => track.stop());
      this.localStream = null;
    }
    
    // 关闭PeerConnection
    if (this.pc) {
      this.pc.close();
      this.pc = null;
    }
    
    // 关闭WebSocket连接
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
    
    if (this.onStreamStateChange) {
      this.onStreamStateChange(false);
    }
    
    console.log('推流已停止');
  }

  /**
   * 获取本地媒体流
   */
  getLocalStream(): MediaStream | null {
    return this.localStream;
  }

  /**
   * 检查是否正在推流
   */
  isCurrentlyStreaming(): boolean {
    return this.isStreaming;
  }

  /**
   * 更新媒体约束
   */
  async updateConstraints(constraints: MediaStreamConstraints): Promise<boolean> {
    try {
      // 停止当前流
      if (this.localStream) {
        this.localStream.getTracks().forEach(track => track.stop());
      }
      
      // 获取新的媒体流
      this.localStream = await navigator.mediaDevices.getUserMedia(constraints);
      
      // 更新PeerConnection中的轨道
      if (this.pc) {
        // 移除旧轨道
        const senders = this.pc.getSenders();
        senders.forEach(sender => {
          if (sender.track) {
            this.pc?.removeTrack(sender);
          }
        });
        
        // 添加新轨道
        this.localStream.getTracks().forEach(track => {
          this.pc?.addTrack(track, this.localStream!);
        });
      }
      
      return true;
    } catch (error) {
      console.error('更新媒体约束失败:', error);
      return false;
    }
  }
}

// 导出单例实例
export const webrtcStreamer = new WebRTCStreamer('');