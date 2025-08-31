/**
 * WebSocketMessageTest类的TypeScript类型声明
 * 用于测试WebSocket观看端点的消息接收情况 (支持V1/V2协议)
 */

export declare class WebSocketMessageTest {
  private ws;               // WebSocket实例
  private isConnected;      // 连接状态标志
  private roomId;           // 房间ID
  private protocolVersion;  // 协议版本 ('v1' 或 'v2')
  private messageCount;     // 接收到的消息总数
  private binaryDataCount;  // 接收到的二进制数据数量
  private textDataCount;    // 接收到的文本数据数量
  private messageTypes;     // 各种消息类型的计数Map

  /**
   * 构造函数
   */
  constructor();

  /**
   * 连接到观看端点
   * @param roomId 房间ID
   * @param protocolVersion 协议版本 ('v1' 或 'v2')，默认为'v1'
   * @returns 连接是否成功的Promise
   */
  connect(roomId: string, protocolVersion?: string): Promise<boolean>;

  /**
   * 处理接收到的消息
   * @param data 接收到的数据，可能是字符串或Blob
   */
  handleMessage(data: string | Blob): void;

  /**
   * 获取统计信息
   * @returns 包含连接状态和消息统计的对象
   */
  getStats(): {
    isConnected: boolean;
    protocolVersion: string;
    messageCount: number;
    binaryDataCount: number;
    textDataCount: number;
    messageTypes: Record<string, number>;
  };

  /**
   * 发送消息
   * @param message 要发送的消息对象
   * @returns 消息是否发送成功
   */
  sendMessage(message: object): boolean;

  /**
   * 断开连接
   */
  disconnect(): void;

  /**
   * 检查连接状态
   * @returns 当前连接状态
   */
  isConnected(): boolean;

  /**
   * 获取当前使用的协议版本
   * @returns 协议版本字符串 ('v1' 或 'v2')
   */
  getProtocolVersion(): string;
}

/**
 * 测试WebSocket消息接收的函数
 * @param roomId 房间ID，默认值为'1756192783_9bf75d38'
 * @param duration 测试持续时间，默认值为30000毫秒
 * @returns WebSocketMessageTest实例或null（如果测试失败）
 */
export declare function testWebSocketMessages(roomId?: string, duration?: number): Promise<WebSocketMessageTest | null>;

// 默认导出WebSocketMessageTest类
export default WebSocketMessageTest;