/**
 * 改进的实时RTMP推流服务 V2
 * 实现浏览器端到RTMP服务器的实时视频流推送，支持WebSocket V2协议
 * 注意：此版本不处理媒体数据块，仅用于状态管理和连接控制
 */
import { addNalStartCodes, hasNalStartCodes } from './nalUnitHelper';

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
  private isRecording: boolean = false; // 新增：录制状态
  private onStreamStateChange: ((isStreaming: boolean) => void) | null = null;
  private retryCount: number = 0;
  private maxRetries: number = 3;
  private useWebSocket: boolean = true;
  private chunkInterval: number = 50; // 50ms间隔，用于MediaRecorder数据块生成
  private videoBitrate: number = 3000000; // 3Mbps视频码率
  private audioBitrate: number = 128000; // 128kbps音频码率
  private streamType: string = 'rtmp'; // 新增：推流类型

  constructor(
    roomId: string, 
    pushUrl: string, 
    streamKey: string,
    onStreamStateChange?: (isStreaming: boolean) => void,
    streamType?: string // 新增参数
  ) {
    this.roomId = roomId;
    this.pushUrl = pushUrl;
    this.streamKey = streamKey;
    this.onStreamStateChange = onStreamStateChange || null;
    this.streamType = streamType || 'rtmp'; // 设置推流类型，默认为rtmp
    
    // 初始化状态
    this.isStreaming = false;
    this.isPaused = false;
    this.isRecording = false;
    
    console.log('改进的实时RTMP推流器 V2初始化:', {
        roomId,
        pushUrl,
        streamKey,
        streamType: this.streamType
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

      // 构建正确的WebSocket V2推流URL - 根据文档使用 /api/v2/live/ws/publish/:streamKey
      const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8080';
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
          // 发送初始化消息 - 符合WebSocket V2协议文档
          if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({
              type: this.getMessageType(),
              action: 'init',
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
   * 处理WebSocket V2消息 - 根据文档更新消息处理逻辑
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
        
        // 根据文档更新消息类型处理
        const messageType = message.type;
        
        switch (messageType) {
          case 'connected':
            // 连接成功消息
            console.log('WebSocket V2连接已建立:', message.payload);
            // 连接成功后，发送加入房间消息
            this.sendJoinRoomMessage();
            break;
          case 'stream-ready':
            // 推流服务已准备就绪
            console.log('推流服务已准备就绪:', message.payload);
            // 发送开始推流消息
            this.sendStartStreamMessage();
            break;
          case 'stream-started':
            // 推流已开始 - 这是真正的推流开始信号
            console.log('推流已开始:', message.payload);
            this.isStreaming = true;
            this.isPaused = false;
            if (this.onStreamStateChange) {
              this.onStreamStateChange(true);
            }
            break;
          case 'stream-stopped':
            // 推流已停止
            console.log('推流已停止:', message.payload);
            this.isStreaming = false;
            this.isPaused = false;
            if (this.onStreamStateChange) {
              this.onStreamStateChange(false);
            }
            break;
          case 'publisher_joined':
            // 推流者已加入房间
            console.log('推流者已加入房间:', message.payload);
            break;
          case 'publisher_ready':
            // 推流者已准备就绪
            console.log('推流者已准备就绪:', message.payload);
            break;
          case 'pong':
            // 心跳响应
            console.log('收到心跳响应:', message.timestamp);
            break;
          case 'error':
            console.error('推流服务错误:', message.payload);
            // 处理错误消息
            this.handleError(message);
            // 错误时停止推流
            this.stopStreaming();
            break;
          default:
            console.log('未知消息类型:', messageType, message);
        }
    } catch (error) {
      console.error('处理WebSocket V2消息失败:', error);
    }
  }

  /**
   * 发送加入房间消息 - 符合文档规范
   */
  private sendJoinRoomMessage(): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      const joinMessage = {
        type: this.getMessageType(),
        action: 'join',
        role: 'publisher',
        room_id: this.roomId,
        stream_key: this.streamKey,
        timestamp: Date.now()
      };
      console.log('发送加入房间消息:', joinMessage);
      this.ws.send(JSON.stringify(joinMessage));
    }
  }

  /**
   * 发送开始推流消息 - 符合文档规范
   */
  private sendStartStreamMessage(): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      const startMessage = {
        type: this.getMessageType(),
        action: 'start',
        stream_key: this.streamKey,
        timestamp: Date.now()
      };
      console.log('发送开始推流消息:', startMessage);
      this.ws.send(JSON.stringify(startMessage));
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
      
      // 重置状态
      this.isStreaming = false;
      this.isPaused = false;
      this.isRecording = false;
      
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
        // 数据块可用事件 - 现在要真正处理数据块并推流
        if (event.data && event.data.size > 0) {
          console.log('收到媒体数据块:', {
            size: event.data.size,
            type: event.data.type,
            timestamp: Date.now()
          });
          
          // 将音视频数据通过WebSocket发送到服务器进行推流
          this.sendVideoData(event.data);
        }
      };
      
      this.mediaRecorder.onstart = () => {
        console.log('MediaRecorder已开始录制');
        this.isRecording = true; // 设置录制状态为开始
        // 注意：此时只是录制开始，不是推流开始
        // 推流状态需要等待WebSocket服务器的确认消息
        this.retryCount = 0; // 重置重试计数
        
        // 发送准备就绪消息 - 符合文档规范
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: this.getMessageType(),
            action: 'ready',
            role: 'publisher',
            room_id: this.roomId,
            stream_key: this.streamKey,
            timestamp: Date.now()
          }));
        }
        
        // 通知状态变化
        if (this.onStreamStateChange) {
          this.onStreamStateChange(this.isStreaming);
        }
      };
      
      this.mediaRecorder.onstop = () => {
        console.log('MediaRecorder已停止录制');
        this.isRecording = false; // 重置录制状态
        this.isStreaming = false;
        this.isPaused = false;
        if (this.onStreamStateChange) {
          this.onStreamStateChange(false);
        }
        
        // 发送停止推流消息 - 符合文档规范
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: this.getMessageType(),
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
        
        // 发送暂停推流消息 - 符合文档规范
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: this.getMessageType(),
            action: 'pause',
            stream_key: this.streamKey,
            timestamp: Date.now()
          }));
        }
        
        // 通知状态变化
        if (this.onStreamStateChange) {
          this.onStreamStateChange(this.isStreaming);
        }
      };
      
      this.mediaRecorder.onresume = () => {
        console.log('MediaRecorder已恢复');
        this.isPaused = false;
        
        // 发送恢复推流消息 - 符合文档规范
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: this.getMessageType(),
            action: 'resume',
            stream_key: this.streamKey,
            timestamp: Date.now()
          }));
        }
        
        // 通知状态变化
        if (this.onStreamStateChange) {
          this.onStreamStateChange(this.isStreaming);
        }
      };
      
      // 开始录制，使用更短的时间间隔提高实时性
      this.mediaRecorder.start(this.chunkInterval);
      
      console.log('改进的实时RTMP推流已启动');
      return true;
    } catch (error) {
      console.error('启动改进的实时RTMP推流失败:', error);
      // 确保在出错时状态正确
      this.isStreaming = false;
      this.isRecording = false;
      this.isPaused = false;
      return false;
    }
  }

  /**
   * 发送音视频数据到服务器进行推流
   */
  private sendVideoData(videoData: Blob): void {
    try {
      if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
        console.warn('WebSocket未连接，无法发送音视频数据');
        return;
      }
      
      if (!this.isRecording) {
        console.warn('录制未开始，跳过音视频数据发送');
        return;
      }
      
      // 将Blob数据转换为ArrayBuffer并发送
      const reader = new FileReader();
      reader.onload = () => {
        if (reader.result instanceof ArrayBuffer) {
          let arrayBuffer = reader.result;
          
          // 检查是否需要添加NAL单元起始码
          // 对于H.264编码的视频数据，需要确保每个NAL单元都有起始码
          if (this.needsNalStartCodes(videoData.type)) {
            arrayBuffer = addNalStartCodes(arrayBuffer);
          }
          
          // 发送二进制音视频数据
          this.ws!.send(arrayBuffer);
          console.log('音视频数据已发送到服务器:', {
            size: videoData.size,
            type: videoData.type,
            timestamp: Date.now()
          });
        }
      };
      
      reader.onerror = (error) => {
        console.error('读取音视频数据失败:', error);
      };
      
      reader.readAsArrayBuffer(videoData);
      
    } catch (error) {
      console.error('发送音视频数据失败:', error);
    }
  }
  
  /**
   * 检查是否需要添加NAL单元起始码
   * @param mimeType - 数据的MIME类型
   * @returns 是否需要添加NAL单元起始码
   */
  private needsNalStartCodes(mimeType: string): boolean {
    // 对于H.264编码的视频数据需要添加NAL单元起始码
    return mimeType.includes('h264') || mimeType.includes('H264') || 
           mimeType.includes('avc') || mimeType.includes('AVC') ||
           mimeType.includes('x-h264');
  }
  
  /**
   * 为H.264视频数据添加NAL单元起始码
   * @param data - 原始视频数据
   * @returns 添加了起始码的视频数据
   */
  private addNalStartCodes(data: ArrayBuffer): ArrayBuffer {
    try {
      const uint8Data = new Uint8Array(data);
      
      // 检查是否已经包含NAL起始码
      if (this.hasNalStartCodes(uint8Data)) {
        console.log('数据已包含NAL起始码，无需添加');
        return data;
      }
      
      // 如果没有NAL起始码，添加基本的起始码
      const startCode = new Uint8Array([0x00, 0x00, 0x00, 0x01]);
      const newData = new Uint8Array(startCode.length + uint8Data.length);
      
      // 添加起始码
      newData.set(startCode, 0);
      // 添加原始数据
      newData.set(uint8Data, startCode.length);
      
      console.log('已为H.264数据添加NAL起始码');
      return newData.buffer;
    } catch (error) {
      console.error('添加NAL单元起始码失败:', error);
      // 如果处理失败，返回原始数据
      return data;
    }
  }
  
  /**
   * 检查数据是否已包含NAL起始码
   * @param data - 要检查的数据
   * @returns 是否包含NAL起始码
   */
  private hasNalStartCodes(data: Uint8Array): boolean {
    // 查找0x00000001或0x000001模式
    for (let i = 0; i < data.length - 4; i++) {
      // 检查4字节起始码 0x00000001
      if (data[i] === 0x00 && data[i+1] === 0x00 && data[i+2] === 0x00 && data[i+3] === 0x01) {
        return true;
      }
      // 检查3字节起始码 0x000001
      if (data[i] === 0x00 && data[i+1] === 0x00 && data[i+2] === 0x01) {
        return true;
      }
    }
    return false;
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
        // 发送停止消息 - 符合文档规范
        if (this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: this.getMessageType(),
            action: 'stop',
            stream_key: this.streamKey,
            timestamp: Date.now()
          }));
        }
        this.ws.close();
        this.ws = null;
      }
      
      // 重置所有状态
      this.isRecording = false;
      this.isStreaming = false;
      this.isPaused = false;
      
      // 通知状态变化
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
        this.isPaused = true;
        
        // 发送暂停消息 - 符合文档规范
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: this.getMessageType(),
            action: 'pause',
            stream_key: this.streamKey,
            timestamp: Date.now()
          }));
        }
        
        // 通知状态变化
        if (this.onStreamStateChange) {
          this.onStreamStateChange(this.isStreaming);
        }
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
        this.isPaused = false;
        
        // 发送恢复推流消息 - 符合文档规范
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
          this.ws.send(JSON.stringify({
            type: this.getMessageType(),
            action: 'resume',
            stream_key: this.streamKey,
            timestamp: Date.now()
          }));
        }
        
        // 通知状态变化
        if (this.onStreamStateChange) {
          this.onStreamStateChange(this.isStreaming);
        }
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
   * 检查是否正在录制
   */
  isCurrentlyRecording(): boolean {
    return this.isRecording;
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
   * 发送心跳消息 - 符合文档规范
   */
  sendHeartbeat(): void {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      return;
    }
    
    const heartbeatMessage = {
      type: 'ffmpeg',
      action: 'ping',
      timestamp: Date.now()
    };
    
    console.log('发送心跳消息:', heartbeatMessage);
    this.ws.send(JSON.stringify(heartbeatMessage));
  }
  
  /**
   * 处理错误消息 - 符合文档规范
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
        // 服务器错误时停止推流
        this.stopStreaming();
        break;
      case 'bandwidth_limit_exceeded':
        console.error('带宽限制超出:', errorMessage);
        // 可以考虑降低码率
        break;
      default:
        console.error('其他错误:', errorMessage);
        // 未知错误时也停止推流以确保状态一致
        this.stopStreaming();
    }
  }

  /**
   * 离开房间 - 符合文档规范
   */
  leaveRoom(): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      const leaveMessage = {
        type: 'ffmpeg',
        action: 'leave',
        role: 'publisher',
        room_id: this.roomId,
        stream_key: this.streamKey,
        timestamp: Date.now()
      };
      console.log('发送离开房间消息:', leaveMessage);
      this.ws.send(JSON.stringify(leaveMessage));
    }
  }

  /**
   * 获取当前推流状态的详细信息
   */
  getStreamStatus(): { 
    isStreaming: boolean; 
    isRecording: boolean; 
    isPaused: boolean;
    useWebSocket: boolean;
  } {
    return {
      isStreaming: this.isStreaming,
      isRecording: this.isRecording,
      isPaused: this.isPaused,
      useWebSocket: this.useWebSocket
    };
  }

  /**
   * 获取当前推流类型
   */
  getStreamType(): string {
    return this.streamType;
  }

  /**
   * 设置推流类型
   */
  setStreamType(streamType: string): void {
    this.streamType = streamType;
  }
  
  /**
   * 更新推流设置（包括推流类型）
   */
  updateStreamSettings(pushUrl: string, streamKey: string, streamType?: string): void {
    this.pushUrl = pushUrl;
    this.streamKey = streamKey;
    if (streamType) {
      this.streamType = streamType;
    }
  }
  
  /**
   * 根据推流类型获取消息类型
   */
  private getMessageType(): string {
    // 根据推流类型返回对应的消息类型
    switch (this.streamType) {
      case 'webrtc':
        return 'webrtc';
      case 'redis':
        return 'redis';
      case 'ffmpeg':
        return 'ffmpeg';
      case 'rtmp':
      default:
        return 'ffmpeg'; // RTMP默认使用ffmpeg类型
    }
  }
}