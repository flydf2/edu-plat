export interface WebSocketMessage {
  type: 'session' | 'chat' | 'error';
  data: any;
}

export interface SessionMessage {
  sessionId: string;
}

export interface ChatMessage {
  message: string;
}

export interface ErrorMessage {
  message: string;
}

class WebSocketService {
  private socket: WebSocket | null = null;
  private url: string = 'ws://localhost:9681/ha/v1/ai/ws';
  private reconnectAttempts: number = 0;
  private maxReconnectAttempts: number = 3;
  private reconnectDelay: number = 1000;
  private messageHandlers: ((message: WebSocketMessage) => void)[] = [];
  private errorHandlers: ((error: Event) => void)[] = [];
  private closeHandlers: ((event: CloseEvent) => void)[] = [];
  private openHandlers: ((event: Event) => void)[] = [];

  /**
   * 连接WebSocket
   */
  connect(): Promise<WebSocket> {
    return new Promise((resolve, reject) => {
      if (this.socket && this.socket.readyState === WebSocket.OPEN) {
        resolve(this.socket);
        return;
      }

      try {
        this.socket = new WebSocket(this.url);

        this.socket.onopen = (event) => {
          this.reconnectAttempts = 0;
          this.openHandlers.forEach(handler => handler(event));
          resolve(this.socket!);
        };

        this.socket.onmessage = (event) => {
          try {
            const message: WebSocketMessage = JSON.parse(event.data);
            this.messageHandlers.forEach(handler => handler(message));
          } catch (error) {
            console.error('解析WebSocket消息失败:', error);
          }
        };

        this.socket.onerror = (error) => {
          this.errorHandlers.forEach(handler => handler(error));
          reject(error);
        };

        this.socket.onclose = (event) => {
          this.closeHandlers.forEach(handler => handler(event));
          this.handleReconnect();
        };
      } catch (error) {
        console.error('WebSocket连接失败:', error);
        reject(error);
      }
    });
  }

  /**
   * 处理重连
   */
  private handleReconnect() {
    if (this.reconnectAttempts < this.maxReconnectAttempts) {
      this.reconnectAttempts++;
      console.log(`WebSocket重连中... (${this.reconnectAttempts}/${this.maxReconnectAttempts})`);
      
      setTimeout(() => {
        this.connect().catch(error => {
          console.error('WebSocket重连失败:', error);
        });
      }, this.reconnectDelay * this.reconnectAttempts);
    } else {
      console.error('WebSocket重连失败，已达到最大尝试次数');
    }
  }

  /**
   * 发送消息
   */
  send(message: WebSocketMessage): Promise<void> {
    return new Promise((resolve, reject) => {
      if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
        this.connect()
          .then(socket => {
            socket.send(JSON.stringify(message));
            resolve();
          })
          .catch(error => {
            reject(error);
          });
      } else {
        try {
          this.socket.send(JSON.stringify(message));
          resolve();
        } catch (error) {
          reject(error);
        }
      }
    });
  }

  /**
   * 关闭连接
   */
  close(): void {
    if (this.socket) {
      this.socket.close();
      this.socket = null;
    }
  }

  /**
   * 注册消息处理函数
   */
  onMessage(handler: (message: WebSocketMessage) => void): void {
    this.messageHandlers.push(handler);
  }

  /**
   * 注册错误处理函数
   */
  onError(handler: (error: Event) => void): void {
    this.errorHandlers.push(handler);
  }

  /**
   * 注册关闭处理函数
   */
  onClose(handler: (event: CloseEvent) => void): void {
    this.closeHandlers.push(handler);
  }

  /**
   * 注册打开处理函数
   */
  onOpen(handler: (event: Event) => void): void {
    this.openHandlers.push(handler);
  }

  /**
   * 获取连接状态
   */
  getReadyState(): number {
    return this.socket ? this.socket.readyState : WebSocket.CLOSED;
  }

  /**
   * 检查连接是否打开
   */
  isConnected(): boolean {
    return !!this.socket && this.socket.readyState === WebSocket.OPEN;
  }
}

export default new WebSocketService();