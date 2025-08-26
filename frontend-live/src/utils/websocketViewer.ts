/**
 * WebSocket观看器
 * 实现通过WebSocket接收和播放视频流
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
   * 连接到WebSocket观看端点
   */
  async connect(): Promise<boolean> {
    try {
      // 构建WebSocket观看URL
      const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098';
      // 使用正确的观看端点
      const wsUrl = `${wsBaseUrl}/api/v1/live/ws/watch/${this.roomId}`;
      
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
   * 处理文本数据（控制消息）
   */
  private handleTextData(data: string): void {
    try {
      const message = JSON.parse(data);
      console.log('收到文本消息:', message);
      
      switch (message.type) {
        case 'connected':
          console.log('WebSocket连接已建立:', message.payload);
          break;
        case 'room_info':
          console.log('房间信息:', message.payload);
          break;
        case 'stream_started':
          console.log('直播已开始:', message.payload);
          this.isPlaying = true;
          if (this.onStreamStateChange) {
            this.onStreamStateChange(true);
          }
          break;
        case 'stream_stopped':
          console.log('直播已结束:', message.payload);
          this.isPlaying = false;
          if (this.onStreamStateChange) {
            this.onStreamStateChange(false);
          }
          break;
        case 'heartbeat':
          // 心跳消息，无需特殊处理
          break;
        case 'error':
          console.error('观看服务错误:', message.payload);
          break;
        default:
          console.log('未知消息类型:', message.type, message);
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
          this.sourceBuffer.addEventListener('updateend', () => {
            // 处理队列中的下一个数据块
            if (this.queue.length > 0) {
              this.processQueue();
            }
          });
          
          this.sourceBuffer.addEventListener('error', (e) => {
            console.error('SourceBuffer错误:', e);
          });
          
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
    console.log('WebSocket观看连接已关闭');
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