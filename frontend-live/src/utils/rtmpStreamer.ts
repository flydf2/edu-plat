/**
 * RTMP推流服务
 * 实现浏览器端到RTMP服务器的视频流推送
 */

export class RTMPStreamer {
  private mediaRecorder: MediaRecorder | null = null;
  private mediaStream: MediaStream | null = null;
  private ws: WebSocket | null = null;
  private roomId: string = '';
  private pushUrl: string = '';
  private streamKey: string = '';
  private isStreaming: boolean = false;
  private chunks: Blob[] = [];
  private onStreamStateChange: ((isStreaming: boolean) => void) | null = null;
  private retryCount: number = 0;
  private maxRetries: number = 3;
  private useWebSocket: boolean = true;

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
    
    console.log('RTMP推流器初始化:', {
      roomId,
      pushUrl,
      streamKey
    });
  }

  /**
   * 初始化WebSocket连接到推流服务
   */
  private async initWebSocket(): Promise<boolean> {
    try {
      // 检查是否应该使用WebSocket
      if (!this.useWebSocket) {
        console.log('WebSocket被禁用，使用HTTP方式推流');
        return false;
      }

      // 构建WebSocket URL (需要后端支持WebSocket推流)
      const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098';
      // 使用推流密钥作为WebSocket连接标识
      const wsUrl = `${wsBaseUrl}/rtmp-publish/${this.streamKey}`;
      
      console.log('尝试连接WebSocket:', wsUrl);
      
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
          console.log('WebSocket连接已建立');
          // 发送初始化消息
          if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({
              type: 'init',
              roomId: this.roomId,
              streamKey: this.streamKey
            }));
          }
          resolve(true);
        };
        
        this.ws.onerror = (error) => {
          clearTimeout(timeout);
          console.error('WebSocket连接错误:', error);
          // 如果WebSocket连接失败，禁用WebSocket并使用HTTP方式
          this.useWebSocket = false;
          resolve(false);
        };
        
        this.ws.onmessage = (event) => {
          this.handleWebSocketMessage(event.data);
        };
        
        this.ws.onclose = () => {
          clearTimeout(timeout);
          console.log('WebSocket连接已关闭');
          if (this.isStreaming) {
            this.handleConnectionLost();
          }
        };
      });
    } catch (error) {
      console.error('初始化WebSocket失败:', error);
      // 如果WebSocket初始化失败，禁用WebSocket并使用HTTP方式
      this.useWebSocket = false;
      return false;
    }
  }

  /**
   * 处理WebSocket消息
   */
  private handleWebSocketMessage(data: string): void {
    try {
      // 尝试解析JSON消息
      let message;
      try {
        message = JSON.parse(data);
      } catch (e) {
        // 如果不是JSON格式，可能是二进制数据或其他格式
        console.log('收到WebSocket数据:', data.substring(0, 100) + '...');
        return;
      }
      
      switch (message.type) {
        case 'stream-ready':
          console.log('推流服务已准备就绪');
          break;
        case 'stream-started':
          console.log('推流已开始');
          this.isStreaming = true;
          if (this.onStreamStateChange) {
            this.onStreamStateChange(true);
          }
          break;
        case 'stream-stopped':
          console.log('推流已停止');
          this.isStreaming = false;
          if (this.onStreamStateChange) {
            this.onStreamStateChange(false);
          }
          break;
        case 'error':
          console.error('推流服务错误:', message.message);
          break;
        default:
          console.log('未知消息类型:', message.type, message);
      }
    } catch (error) {
      console.error('处理WebSocket消息失败:', error);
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
      await new Promise(resolve => setTimeout(resolve, 2000));
      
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
      
      console.log('开始RTMP推流，配置信息:', {
        pushUrl: this.pushUrl,
        streamKey: this.streamKey,
        useWebSocket: this.useWebSocket
      });
      
      // 尝试初始化WebSocket连接
      const wsConnected = await this.initWebSocket();
      if (!wsConnected) {
        console.warn('WebSocket连接失败或被禁用，将使用HTTP方式推流');
      }
      
      // 配置MediaRecorder
      const options = {
        mimeType: 'video/webm;codecs=vp9,opus', // 使用WebM格式
        videoBitsPerSecond: 2500000, // 2.5 Mbps
        audioBitsPerSecond: 128000   // 128 kbps
      };
      
      // 检查浏览器是否支持指定的MIME类型
      if (!MediaRecorder.isTypeSupported(options.mimeType)) {
        console.warn('不支持的MIME类型:', options.mimeType);
        // 尝试其他MIME类型
        const fallbackTypes = [
          'video/webm;codecs=vp8,opus',
          'video/webm;codecs=h264',
          'video/webm',
          'video/mp4'
        ];
        
        let foundSupported = false;
        for (const type of fallbackTypes) {
          if (MediaRecorder.isTypeSupported(type)) {
            options.mimeType = type;
            foundSupported = true;
            console.log('使用支持的MIME类型:', type);
            break;
          }
        }
        
        if (!foundSupported) {
          throw new Error('浏览器不支持任何可用的视频编码格式');
        }
      }
      
      console.log('使用MIME类型:', options.mimeType);
      
      // 创建MediaRecorder实例
      this.mediaRecorder = new MediaRecorder(stream, options);
      
      // 设置事件处理
      this.mediaRecorder.ondataavailable = (event) => {
        if (event.data && event.data.size > 0) {
          this.chunks.push(event.data);
          this.sendChunk(event.data);
        }
      };
      
      this.mediaRecorder.onstart = () => {
        console.log('MediaRecorder已开始录制');
        this.isStreaming = true;
        this.retryCount = 0; // 重置重试计数
        if (this.onStreamStateChange) {
          this.onStreamStateChange(true);
        }
      };
      
      this.mediaRecorder.onstop = () => {
        console.log('MediaRecorder已停止录制');
        this.isStreaming = false;
        if (this.onStreamStateChange) {
          this.onStreamStateChange(false);
        }
      };
      
      this.mediaRecorder.onerror = (event) => {
        console.error('MediaRecorder错误:', event);
        this.stopStreaming();
      };
      
      // 开始录制，每1000ms生成一个数据块
      this.mediaRecorder.start(1000);
      
      console.log('RTMP推流已启动');
      return true;
    } catch (error) {
      console.error('启动RTMP推流失败:', error);
      return false;
    }
  }

  /**
   * 发送数据块到服务器
   */
  private async sendChunk(chunk: Blob): Promise<void> {
    try {
      // 如果WebSocket连接可用，优先使用WebSocket
      if (this.useWebSocket && this.ws && this.ws.readyState === WebSocket.OPEN) {
        // 发送到WebSocket
        this.ws.send(chunk);
      } else {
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

  /**
   * 停止推流
   */
  stopStreaming(): void {
    try {
      console.log('停止RTMP推流');
      
      // 停止MediaRecorder
      if (this.mediaRecorder && this.mediaRecorder.state !== 'inactive') {
        this.mediaRecorder.stop();
      }
      
      // 清空数据块
      this.chunks = [];
      
      // 关闭WebSocket连接
      if (this.ws) {
        // 发送停止消息
        if (this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: 'stop'
          }));
        }
        this.ws.close();
        this.ws = null;
      }
      
      this.isStreaming = false;
      if (this.onStreamStateChange) {
        this.onStreamStateChange(false);
      }
      
      console.log('RTMP推流已停止');
    } catch (error) {
      console.error('停止RTMP推流失败:', error);
    }
  }

  /**
   * 检查是否正在推流
   */
  isCurrentlyStreaming(): boolean {
    return this.isStreaming;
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
}