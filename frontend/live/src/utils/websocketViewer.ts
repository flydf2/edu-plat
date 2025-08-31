/**
 * WebSocket观看器 V2
 * 实现通过WebSocket接收和播放视频流，支持WebSocket V2协议
 */

export class WebSocketViewer {
  private ws: WebSocket | null = null;
  private videoElement: HTMLVideoElement | null = null;
  private roomId: string = '';
  private onStreamStateChange: ((isPlaying: boolean) => void) | null = null;
  private mediaSource: MediaSource | null = null;
  private sourceBuffer: SourceBuffer | null = null;
  private queue: ArrayBuffer[] = [];
  private isPlaying: boolean = false;

  constructor(
    roomId: string,
    videoElement: HTMLVideoElement,
    onStreamStateChange?: (isPlaying: boolean) => void
  ) {
    this.roomId = roomId;
    this.videoElement = videoElement;
    this.onStreamStateChange = onStreamStateChange || null;
    
    console.log('WebSocket观看器初始化:', {
      roomId,
      videoElement
    });
  }

  /**
   * 连接到WebSocket V2观看端点
   */
  async connect(): Promise<boolean> {
    try {
      // 构建WebSocket观看URL - V2版本
      const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098';
      // 使用正确的V2观看端点
      const wsUrl = `${wsBaseUrl}/api/v2/live/ws/watch/${this.roomId}`;
      
      console.log('尝试连接WebSocket观看端点:', wsUrl);
      
      return new Promise((resolve, reject) => {
        // 设置连接超时
        const timeout = setTimeout(() => {
          console.warn('WebSocket连接超时');
          if (this.ws) {
            this.ws.close();
            this.ws = null;
          }
          resolve(false);
        }, 5000); // 5秒超时
        
        this.ws = new WebSocket(wsUrl);
        
        this.ws.onopen = () => {
          clearTimeout(timeout);
          console.log('WebSocket观看连接已建立');
          resolve(true);
        };
        
        this.ws.onerror = (error) => {
          clearTimeout(timeout);
          console.error('WebSocket观看连接错误:', error);
          resolve(false);
        };
        
        this.ws.onmessage = (event) => {
          this.handleWebSocketMessage(event);
        };
        
        this.ws.onclose = () => {
          clearTimeout(timeout);
          console.log('WebSocket观看连接已关闭');
          this.handleConnectionClosed();
        };
      });
    } catch (error) {
      console.error('连接WebSocket观看端点失败:', error);
      return false;
    }
  }

  /**
   * 处理WebSocket消息
   */
  private handleWebSocketMessage(event: MessageEvent): void {
    try {
      // 检查消息类型
      if (event.data instanceof ArrayBuffer) {
        // 二进制数据（音视频数据）
        this.handleBinaryData(event.data);
      } else if (typeof event.data === 'string') {
        // 文本数据（控制消息）
        this.handleTextData(event.data);
      } else {
        console.log('收到未知类型WebSocket数据:', typeof event.data);
      }
    } catch (error) {
      console.error('处理WebSocket消息失败:', error);
    }
  }

  /**
   * 处理二进制数据（音视频数据）
   */
  private handleBinaryData(data: ArrayBuffer): void {
    console.log('收到二进制数据:', {
      size: data.byteLength,
      bytes: data.byteLength,
      timestamp: Date.now()
    });
    
    // 如果还没有初始化MediaSource，先初始化
    if (!this.mediaSource) {
      this.initMediaSource();
    }
    
    // 将数据添加到队列
    this.queue.push(data);
    
    // 如果SourceBuffer已准备好，处理队列中的数据
    if (this.sourceBuffer && !this.sourceBuffer.updating) {
      this.processQueue();
    }
  }

  /**
   * 处理文本数据（控制消息）- 符合WebSocket V2协议
   */
  private handleTextData(data: string): void {
    try {
      const message = JSON.parse(data);
      console.log('收到WebSocket V2文本消息:', message);
      
      // 符合WebSocket V2协议的统一消息结构处理
      // 提取type和action字段进行双重判断
      const messageType = message.type;
      const messageAction = message.action;
      const messagePayload = message.payload;
      
      switch (messageType) {
        case 'connection':
          // 连接状态消息处理
          if (messageAction === 'connected') {
            console.log('WebSocket V2连接已建立:', messagePayload);
            // 可选：发送初始化观看者信息
            this.sendViewerInitMessage();
          }
          break;
        case 'room':
          // 房间相关消息处理
          if (messageAction === 'info') {
            console.log('房间信息:', messagePayload);
          }
          break;
        case 'stream':
          // 流状态消息处理
          if (messageAction === 'started') {
            console.log('直播已开始:', messagePayload);
            this.isPlaying = true;
            if (this.onStreamStateChange) {
              this.onStreamStateChange(true);
            }
          } else if (messageAction === 'stopped') {
            console.log('直播已结束:', messagePayload);
            this.isPlaying = false;
            if (this.onStreamStateChange) {
              this.onStreamStateChange(false);
            }
          } else if (messageAction === 'rtmp_push_started') {
            console.log('RTMP推流已开始:', messagePayload);
            this.isPlaying = true;
            if (this.onStreamStateChange) {
              this.onStreamStateChange(true);
            }
          } else if (messageAction === 'webrtc_push_started') {
            console.log('WebRTC推流已开始:', messagePayload);
            this.isPlaying = true;
            if (this.onStreamStateChange) {
              this.onStreamStateChange(true);
            }
          }
          break;
        case 'heartbeat':
          // 心跳消息，发送响应
          this.handleHeartbeat(message);
          break;
        case 'error':
          console.error('观看服务错误:', messagePayload);
          // 处理错误消息
          this.handleError(message);
          break;
        default:
          console.log('未知消息类型:', messageType, message);
      }
    } catch (error) {
      console.error('解析文本消息失败:', error);
    }
  }

  /**
   * 初始化MediaSource
   */
  private initMediaSource(): void {
    if (!this.videoElement) {
      console.error('视频元素未设置');
      return;
    }
    
    try {
      this.mediaSource = new MediaSource();
      this.videoElement.src = URL.createObjectURL(this.mediaSource);
      
      this.mediaSource.addEventListener('sourceopen', () => {
        try {
          // 创建SourceBuffer，使用与推流器匹配的WebM格式
          // 尝试多种编解码器配置以提高兼容性
          const codecs = [
            'video/webm; codecs="vp9, opus"',
            'video/webm; codecs="vp8, vorbis"',
            'video/webm; codecs="vp8"',
            'video/webm'
          ];
          
          let sourceBufferCreated = false;
          for (const codec of codecs) {
            try {
              if (MediaSource.isTypeSupported(codec)) {
                this.sourceBuffer = this.mediaSource!.addSourceBuffer(codec);
                sourceBufferCreated = true;
                console.log('成功创建SourceBuffer，使用编解码器:', codec);
                break;
              }
            } catch (e) {
              console.warn('尝试创建SourceBuffer失败:', codec, e);
            }
          }
          
          if (!sourceBufferCreated) {
            throw new Error('无法创建支持的SourceBuffer');
          }
          
          // 设置SourceBuffer事件处理
          if (this.sourceBuffer) {
            this.sourceBuffer.addEventListener('updateend', () => {
              // 处理队列中的下一个数据块
              if (this.queue.length > 0) {
                this.processQueue();
              }
            });
            
            this.sourceBuffer.addEventListener('error', (e) => {
              console.error('SourceBuffer错误:', e);
            });
          }
          
          console.log('MediaSource初始化成功');
        } catch (error) {
          console.error('创建SourceBuffer失败:', error);
        }
      });
    } catch (error) {
      console.error('初始化MediaSource失败:', error);
    }
  }

  /**
   * 处理数据队列
   */
  private processQueue(): void {
    if (!this.sourceBuffer || this.sourceBuffer.updating || this.queue.length === 0) {
      return;
    }
    
    try {
      // 取出队列中的第一个数据块
      const data = this.queue.shift();
      if (data) {
        // 添加到SourceBuffer
        console.log('处理队列数据:', {
          queueLength: this.queue.length,
          dataSize: data.byteLength
        });
        this.sourceBuffer.appendBuffer(data);
      }
    } catch (error) {
      console.error('处理数据队列失败:', error);
      // 将数据重新放回队列开头
      if (this.queue.length > 0) {
        this.queue.unshift(this.queue[0]);
      }
    }
  }

  /**
   * 处理连接关闭
   */
  private handleConnectionClosed(): void {
    console.log('WebSocket V2观看连接已关闭');
    this.isPlaying = false;
    if (this.onStreamStateChange) {
      this.onStreamStateChange(false);
    }
    
    // 清空队列
    this.queue = [];
    
    // 释放资源
    if (this.mediaSource) {
      try {
        if (this.sourceBuffer) {
          this.mediaSource.removeSourceBuffer(this.sourceBuffer);
        }
        URL.revokeObjectURL(this.videoElement?.src || '');
      } catch (error) {
        console.error('释放MediaSource资源失败:', error);
      }
      this.mediaSource = null;
      this.sourceBuffer = null;
    }
  }
  
  /**
   * 发送观看者初始化消息 - 符合WebSocket V2协议
   */
  private sendViewerInitMessage(): void {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      return;
    }
    
    const initMessage = {
      type: 'viewer',
      action: 'join',
      room_id: this.roomId,
      timestamp: Date.now()
    };
    
    console.log('发送观看者初始化消息:', initMessage);
    this.ws.send(JSON.stringify(initMessage));
  }
  
  /**
   * 处理心跳消息 - 符合WebSocket V2协议
   */
  private handleHeartbeat(message: any): void {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      return;
    }
    
    const heartbeatResponse = {
      type: 'heartbeat',
      action: 'response',
      timestamp: Date.now(),
      echo: message.timestamp || 0
    };
    
    console.log('发送心跳响应:', heartbeatResponse);
    this.ws.send(JSON.stringify(heartbeatResponse));
  }
  
  /**
   * 处理错误消息 - 符合WebSocket V2协议
   */
  private handleError(message: any): void {
    console.error('WebSocket V2错误消息:', message);
    
    // 根据错误类型进行不同处理
    const errorCode = message.code || 'unknown';
    const errorMessage = message.message || '未知错误';
    
    switch (errorCode) {
      case 'room_not_found':
        console.error('房间不存在:', errorMessage);
        break;
      case 'stream_not_available':
        console.error('流不可用:', errorMessage);
        break;
      case 'connection_refused':
        console.error('连接被拒绝:', errorMessage);
        break;
      default:
        console.error('其他错误:', errorMessage);
    }
  }

  /**
   * 断开连接
   */
  disconnect(): void {
    try {
      console.log('断开WebSocket观看连接');
      
      if (this.ws) {
        this.ws.close();
        this.ws = null;
      }
      
      this.handleConnectionClosed();
    } catch (error) {
      console.error('断开WebSocket观看连接失败:', error);
    }
  }

  /**
   * 检查是否正在播放
   */
  isCurrentlyPlaying(): boolean {
    return this.isPlaying;
  }
  
  /**
   * 获取连接状态
   */
  getConnectionState(): number {
    if (this.ws) {
      return this.ws.readyState;
    }
    return WebSocket.CLOSED;
  }
}