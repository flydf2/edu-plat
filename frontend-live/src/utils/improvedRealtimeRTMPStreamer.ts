/**
 * 改进的实时RTMP推流服务 V2
 * 实现浏览器端到RTMP服务器的实时视频流推送，优化了延迟和质量，支持WebSocket V2协议
 */

export class ImprovedRealtimeRTMPStreamer {
  private wsTypeConfig: string = '';
  private mediaRecorder: MediaRecorder | null = null;
  private mediaStream: MediaStream | null = null;
  private ws: WebSocket | null = null;
  private roomId: string = '';
  private pushUrl: string = '';
  private streamKey: string = '';
  private isStreaming: boolean = false;
  private isPaused: boolean = false;
  private onStreamStateChange: ((isStreaming: boolean) => void) | null = null;
  private retryCount: number = 0;
  private maxRetries: number = 3;
  private useWebSocket: boolean = true;
  private chunkInterval: number = 50; // 50ms间隔，显著提高实时性
  private videoBitrate: number = 3000000; // 3Mbps视频码率
  private audioBitrate: number = 128000; // 128kbps音频码率

  constructor(
    roomId: string, 
    pushUrl: string, 
    streamKey: string,
    onStreamStateChange?: (isStreaming: boolean) => void
  ) {
    this.roomId = roomId;
    this.pushUrl = pushUrl;
    this.streamKey = streamKey;
    this.onStreamStateChange = onStreamStateChange || null;
    
    console.log('改进的实时RTMP推流器 V2初始化:', {
        roomId,
        pushUrl,
        streamKey
      });
  }

  /**
   * 初始化WebSocket V2连接到推流服务
   */
  private async initWebSocket(): Promise<boolean> {
    try {
      // 检查是否应该使用WebSocket
      if (!this.useWebSocket) {
        console.log('WebSocket被禁用，使用HTTP方式推流');
        return false;
      }

      // 构建正确的WebSocket V2推流URL
      const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098';
      // 使用正确的V2格式URL
      const wsUrl = `${wsBaseUrl}/api/v2/live/ws/publish/${this.streamKey}`;
      
      console.log('尝试连接WebSocket V2推流端点:', wsUrl);
      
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
          console.log('WebSocket V2推流连接已建立');
          // 发送初始化消息 - 符合WebSocket V2协议
          if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({
              type: 'publisher',
              action: 'join',
              room_id: this.roomId,
              stream_key: this.streamKey,
              timestamp: Date.now()
            }));
          }
          resolve(true);
        };
        
        this.ws.onerror = (error) => {
          clearTimeout(timeout);
          console.error('WebSocket V2推流连接错误:', error);
          // 如果WebSocket连接失败，禁用WebSocket并使用HTTP方式
          this.useWebSocket = false;
          resolve(false);
        };
        
        this.ws.onmessage = (event) => {
          this.handleWebSocketMessage(event.data);
        };
        
        this.ws.onclose = () => {
          clearTimeout(timeout);
          console.log('WebSocket V2推流连接已关闭');
          if (this.isStreaming && !this.isPaused) {
            this.handleConnectionLost();
          }
        };
      });
    } catch (error) {
      console.error('初始化WebSocket V2推流连接失败:', error);
      // 如果WebSocket初始化失败，禁用WebSocket并使用HTTP方式
      this.useWebSocket = false;
      return false;
    }
  }

  /**
   * 处理WebSocket V2消息
   */
  private handleWebSocketMessage(data: string | Blob): void {
    try {
      // 如果是Blob数据，可能是音视频数据，直接忽略
        if (data instanceof Blob) {
          console.log('收到WebSocket V2二进制数据:', data.size, 'bytes');
          return;
        }
      
      // 尝试解析JSON消息
      let message;
      try {
        message = JSON.parse(data);
      } catch (e) {
        // 如果不是JSON格式，可能是二进制数据或其他格式
          console.log('收到WebSocket V2数据:', data.substring(0, 100) + '...');
          return;
      }
      
      console.log('收到WebSocket V2消息:', message);
        
        // 符合WebSocket V2协议的统一消息结构处理
        const messageType = message.type;
        const messageAction = message.action;
        const messagePayload = message.payload;
        
        switch (messageType) {
          case 'connection':
            // 连接状态消息处理
            if (messageAction === 'connected') {
              console.log('WebSocket V2连接已建立:', messagePayload);
            } else if (messageAction === 'refused') {
              console.error('WebSocket V2连接被拒绝:', messagePayload);
            }
            break;
          case 'stream':
            // 流状态消息处理
            if (messageAction === 'ready') {
              console.log('推流服务已准备就绪:', messagePayload);
            } else if (messageAction === 'started') {
              console.log('推流已开始:', messagePayload);
              this.isStreaming = true;
              this.isPaused = false;
              if (this.onStreamStateChange) {
                this.onStreamStateChange(true);
              }
            } else if (messageAction === 'stopped') {
              console.log('推流已停止:', messagePayload);
              this.isStreaming = false;
              this.isPaused = false;
              if (this.onStreamStateChange) {
                this.onStreamStateChange(false);
              }
            } else if (messageAction === 'paused') {
              console.log('推流已暂停:', messagePayload);
              this.isPaused = true;
            } else if (messageAction === 'resumed') {
              console.log('推流已恢复:', messagePayload);
              this.isPaused = false;
            } else if (messageAction === 'rtmp_push_started') {
              console.log('RTMP推流已开始:', messagePayload);
            } else if (messageAction === 'webrtc_push_started') {
              console.log('WebRTC推流已开始:', messagePayload);
            }
            break;
          case 'heartbeat':
            // 心跳消息，发送响应
            this.handleHeartbeat(message);
            break;
          case 'error':
            console.error('推流服务错误:', messagePayload);
            // 处理错误消息
            this.handleError(message);
            break;
          default:
            console.log('未知消息类型:', messageType, message);
        }
    } catch (error) {
      console.error('处理WebSocket V2消息失败:', error);
    }
  }

  /**
   * 处理连接丢失
   */
  private async handleConnectionLost(): Promise<void> {
    if (this.retryCount < this.maxRetries) {
      this.retryCount++;
      console.log(`连接丢失，尝试重新连接 (${this.retryCount}/${this.maxRetries})`);
      
      // 等待一段时间后重试
      await new Promise(resolve => setTimeout(resolve, 1000)); // 缩短重试间隔
      
      // 重新开始推流
      if (this.mediaStream) {
        await this.startStreamingWithStream(this.mediaStream);
      }
    } else {
      console.error('达到最大重试次数，停止推流');
      this.stopStreaming();
    }
  }

  /**
   * 使用现有的媒体流开始推流
   */
  async startStreamingWithStream(stream: MediaStream): Promise<boolean> {
    try {
      this.mediaStream = stream;
      
      console.log('开始改进的实时RTMP推流，配置信息:', {
        roomId: this.roomId,
        pushUrl: this.pushUrl,
        streamKey: this.streamKey,
        useWebSocket: this.useWebSocket,
        chunkInterval: this.chunkInterval,
        videoBitrate: this.videoBitrate,
        audioBitrate: this.audioBitrate
      });
      
      // 尝试初始化WebSocket连接
      const wsConnected = await this.initWebSocket();
      if (!wsConnected) {
        console.warn('WebSocket连接失败或被禁用，将使用HTTP方式推流');
      }
      
      // 配置MediaRecorder - 优先使用更兼容的格式
      const options = {
        mimeType: '', // 先不设置，让浏览器自动选择最佳格式
        videoBitsPerSecond: this.videoBitrate,
        audioBitsPerSecond: this.audioBitrate
      };
      
      // 按优先级尝试不同的MIME类型，优先选择更兼容的格式
      const preferredTypes = [
        'video/webm;codecs=vp8,opus',  // VP8 + Opus，兼容性最好
        'video/webm;codecs=h264,opus', // H.264 + Opus，兼容性好
        'video/webm;codecs=vp9,opus',  // VP9 + Opus，质量高但兼容性稍差
        'video/webm',                   // 纯WebM，让浏览器自动选择编码器
        'video/mp4'                     // MP4格式
      ];
      
      let foundSupported = false;
      for (const type of preferredTypes) {
        if (MediaRecorder.isTypeSupported(type)) {
          options.mimeType = type;
          foundSupported = true;
          console.log('使用支持的MIME类型:', type);
          break;
        }
      }
      
      if (!foundSupported) {
        // 如果都不支持，让浏览器自动选择
        console.warn('预定义的MIME类型都不支持，让浏览器自动选择');
        options.mimeType = '';
      }
      
      console.log('最终使用的MIME类型:', options.mimeType || '浏览器自动选择');
      
      // 创建MediaRecorder实例
      this.mediaRecorder = new MediaRecorder(stream, options);
      
      // 设置事件处理
      this.mediaRecorder.ondataavailable = (event) => {
        if (event.data && event.data.size > 0) {
          this.processMediaChunk(event.data);
        }
      };
      
      this.mediaRecorder.onstart = () => {
        console.log('MediaRecorder已开始录制');
        this.isStreaming = true;
        this.isPaused = false;
        this.retryCount = 0; // 重置重试计数
        if (this.onStreamStateChange) {
          this.onStreamStateChange(true);
        }
        
        // 发送开始推流消息 - 符合WebSocket V2协议
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(this.wsTypeConfig);
        }
      };
      
      this.mediaRecorder.onstop = () => {
        console.log('MediaRecorder已停止录制');
        this.isStreaming = false;
        this.isPaused = false;
        if (this.onStreamStateChange) {
          this.onStreamStateChange(false);
        }
        
        // 发送停止推流消息 - 符合WebSocket V2协议
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: 'stream',
            action: 'stop',
            stream_key: this.streamKey,
            timestamp: Date.now()
          }));
        }
      };
      
      this.mediaRecorder.onerror = (event) => {
        console.error('MediaRecorder错误:', event);
        this.stopStreaming();
      };
      
      this.mediaRecorder.onpause = () => {
        console.log('MediaRecorder已暂停');
        this.isPaused = true;
        
        // 发送暂停推流消息 - 符合WebSocket V2协议
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: 'stream',
            action: 'pause',
            stream_key: this.streamKey,
            timestamp: Date.now()
          }));
        }
      };
      
      this.mediaRecorder.onresume = () => {
        console.log('MediaRecorder已恢复');
        this.isPaused = false;
        
        // 发送恢复推流消息 - 符合WebSocket V2协议
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: 'stream',
            action: 'resume',
            stream_key: this.streamKey,
            timestamp: Date.now()
          }));
        }
      };
      
      // 开始录制，使用更短的时间间隔提高实时性
      this.mediaRecorder.start(this.chunkInterval);
      
      console.log('改进的实时RTMP推流已启动');
      return true;
    } catch (error) {
      console.error('启动改进的实时RTMP推流失败:', error);
      return false;
    }
  }

  /**
   * 处理媒体数据块
   */
  private async processMediaChunk(chunk: Blob): Promise<void> {
    try {
      // 发送数据块
      await this.sendChunk(chunk);
    } catch (error) {
      console.error('处理媒体数据块失败:', error);
    }
  }

  /**
   * 发送数据块到服务器
   */
  private async sendChunk(chunk: Blob): Promise<void> {
    try {
      // 如果WebSocket连接可用，优先使用WebSocket
      if (this.useWebSocket && this.ws && this.ws.readyState === WebSocket.OPEN) {
        // 记录发送的数据块信息
        console.log('通过WebSocket发送数据块:', {
          size: chunk.size,
          type: chunk.type,
          timestamp: Date.now(),
          wsReadyState: this.ws.readyState
        });
        // 发送到WebSocket
        this.ws.send(chunk);
      } else {
        console.log('WebSocket不可用，使用HTTP方式发送数据:', {
          useWebSocket: this.useWebSocket,
          wsExists: !!this.ws,
          wsReadyState: this.ws ? this.ws.readyState : 'N/A'
        });
        // 否则使用HTTP POST方式发送
        await this.sendChunkViaHttp(chunk);
      }
    } catch (error) {
      console.error('发送数据块失败:', error);
    }
  }

  /**
   * 通过HTTP发送数据块
   */
  private async sendChunkViaHttp(chunk: Blob): Promise<void> {
    try {
      // 构建推流URL
      // 注意：这需要后端支持HTTP分块上传
      const baseUrl = import.meta.env.VITE_LIVE_SERVICE_URL || 'http://localhost:8098/api/v1';
      const uploadUrl = `${baseUrl}/live/publish/${this.roomId}/chunk`;
      
      const formData = new FormData();
      formData.append('chunk', chunk);
      formData.append('streamKey', this.streamKey);
      
      console.log('通过HTTP发送数据块到:', uploadUrl);
      
      const response = await fetch(uploadUrl, {
        method: 'POST',
        body: formData
      });
      
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`HTTP ${response.status}: ${response.statusText} - ${errorText}`);
      }
      
      console.log('数据块发送成功');
    } catch (error) {
      console.error('通过HTTP发送数据块失败:', error);
      // 如果HTTP发送失败，可能需要重新考虑推流策略
    }
  }

  sendFormatMessage(formatMessage: string): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(formatMessage);
    }
  }
  /**
   * 停止推流
   */
  stopStreaming(): void {
    try {
      console.log('停止改进的实时RTMP推流');
      
      // 停止MediaRecorder
      if (this.mediaRecorder && this.mediaRecorder.state !== 'inactive') {
        this.mediaRecorder.stop();
      }
      
      // 关闭WebSocket连接
      if (this.ws) {
        // 发送停止消息 - 符合WebSocket V2协议
        if (this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: 'stream',
            action: 'stop',
            stream_key: this.streamKey,
            timestamp: Date.now()
          }));
        }
        this.ws.close();
        this.ws = null;
      }
      
      this.isStreaming = false;
      this.isPaused = false;
      if (this.onStreamStateChange) {
        this.onStreamStateChange(false);
      }
      
      console.log('改进的实时RTMP推流已停止');
    } catch (error) {
      console.error('停止改进的实时RTMP推流失败:', error);
    }
  }

  /**
   * 暂停推流
   */
  pauseStreaming(): void {
    try {
      console.log('暂停改进的实时RTMP推流');
      
      if (this.mediaRecorder && this.mediaRecorder.state === 'recording') {
        this.mediaRecorder.pause();
      }
      
      // 发送暂停消息 - 符合WebSocket V2协议
      if (this.ws && this.ws.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify({
          type: 'stream',
          action: 'pause',
          stream_key: this.streamKey,
          timestamp: Date.now()
        }));
      }
      
      console.log('改进的实时RTMP推流已暂停');
    } catch (error) {
      console.error('暂停改进的实时RTMP推流失败:', error);
    }
  }

  /**
   * 恢复推流
   */
  resumeStreaming(): void {
    try {
      console.log('恢复改进的实时RTMP推流');
      
      if (this.mediaRecorder && this.mediaRecorder.state === 'paused') {
        this.mediaRecorder.resume();
      }
      
      // 发送恢复消息 - 符合WebSocket V2协议
      if (this.ws && this.ws.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify({
          type: 'stream',
          action: 'resume',
          stream_key: this.streamKey,
          timestamp: Date.now()
        }));
      }
      
      console.log('改进的实时RTMP推流已恢复');
    } catch (error) {
      console.error('恢复改进的实时RTMP推流失败:', error);
    }
  }

  /**
   * 检查是否正在推流
   */
  isCurrentlyStreaming(): boolean {
    return this.isStreaming;
  }

  /**
   * 检查是否已暂停
   */
  isCurrentlyPaused(): boolean {
    return this.isPaused;
  }

  /**
   * 获取当前媒体流
   */
  getMediaStream(): MediaStream | null {
    return this.mediaStream;
  }

  /**
   * 更新推流设置
   */
  updateStreamSettings(pushUrl: string, streamKey: string): void {
    this.pushUrl = pushUrl;
    this.streamKey = streamKey;
  }
  
  /**
   * 启用或禁用WebSocket
   */
  setUseWebSocket(use: boolean): void {
    this.useWebSocket = use;
  }

  /**
   * 设置WebSocket类型配置
   */
  setWsTypeConfig(config: string): void {
    this.wsTypeConfig = config;
  }
  /**
   * 设置数据块间隔时间（毫秒）
   */
  setChunkInterval(interval: number): void {
    this.chunkInterval = interval;
  }
  
  /**
   * 设置视频码率
   */
  setVideoBitrate(bitrate: number): void {
    this.videoBitrate = bitrate;
  }
  
  /**
   * 设置音频码率
   */
  setAudioBitrate(bitrate: number): void {
    this.audioBitrate = bitrate;
  }
  
  /**
   * 获取当前使用的录制格式
   */
  getRecordingFormat(): string {
    if (this.mediaRecorder) {
      return this.mediaRecorder.mimeType || 'unknown';
    }
    return 'unknown';
  }
  
  /**
   * 获取录制格式的MIME类型（用于播放）
   */
  getRecordingMimeType(): string {
    const format = this.getRecordingFormat();
    
    // 根据录制格式返回对应的MIME类型
    if (format.includes('webm')) {
      if (format.includes('vp8')) {
        return 'video/webm;codecs=vp8,opus';
      } else if (format.includes('vp9')) {
        return 'video/webm;codecs=vp9,opus';
      } else if (format.includes('h264')) {
        return 'video/webm;codecs=h264,opus';
      } else {
        return 'video/webm';
      }
    } else if (format.includes('mp4')) {
      return 'video/mp4';
    }
    
    // 默认返回WebM格式
    return 'video/webm';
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
      stream_key: this.streamKey,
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
      case 'invalid_stream_key':
        console.error('无效的流密钥:', errorMessage);
        this.stopStreaming();
        break;
      case 'stream_conflict':
        console.error('流冲突:', errorMessage);
        this.stopStreaming();
        break;
      case 'server_error':
        console.error('服务器错误:', errorMessage);
        break;
      case 'bandwidth_limit_exceeded':
        console.error('带宽限制超出:', errorMessage);
        // 可以考虑降低码率
        break;
      default:
        console.error('其他错误:', errorMessage);
    }
  }
}