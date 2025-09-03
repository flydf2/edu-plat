/**
 * 增强版WebRTC流接收器类型声明
 */

export class EnhancedWebRTCReceiver {
  constructor();
  
  /**
   * 连接到观看端点
   * @param roomId - 房间ID
   * @param onMessage - 消息回调函数
   * @param onStatusChange - 状态变化回调函数
   * @param onStream - 媒体流回调函数
   */
  connect(
    roomId: string,
    onMessage?: (message: any) => void,
    onStatusChange?: (status: string, description: string) => void,
    onStream?: (stream: MediaStream) => void
  ): Promise<boolean>;
  
  /**
   * 断开连接
   */
  disconnect(): void;
  
  /**
   * 检查连接状态
   */
  isConnected(): boolean;
}

export default EnhancedWebRTCReceiver;