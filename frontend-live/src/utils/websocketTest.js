/**
 * WebSocket连接测试工具
 * 用于验证推流和观看端点 (支持V1/V2协议)
 */

class WebSocketTester {
  constructor() {
    this.connections = new Map();
  }

  /**
   * 测试推流端点连接
   * @param {string} streamKey - 推流密钥
   * @param {string} protocolVersion - 协议版本 ('v1' 或 'v2')
   * @returns {Promise<boolean>} 连接是否成功
   */
  async testPublishEndpoint(streamKey, protocolVersion = 'v1') {
    try {
      console.log('测试推流端点连接...');
      const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098';
      // 使用正确的URL格式，移除/ws前缀，因为端点已经包含/ws路径
      const baseUrl = wsBaseUrl.replace('/ws', '');
      const apiVersion = protocolVersion === 'v2' ? 'v2' : 'v1';
      const wsUrl = `${baseUrl}/api/${apiVersion}/live/ws/publish/${streamKey}`;
      
      console.log(`推流端点URL: ${wsUrl}`);
      
      return new Promise((resolve, reject) => {
        const timeout = setTimeout(() => {
          console.error('推流端点连接超时');
          resolve(false);
        }, 5000);
        
        const ws = new WebSocket(wsUrl);
        
        ws.onopen = () => {
          clearTimeout(timeout);
          console.log('推流端点连接成功');
          
          let testMessage = {};
          if (protocolVersion === 'v2') {
            // V2协议消息格式
            testMessage = {
              type: 'test',
              action: 'echo',
              data: {
                message: '推流端点连接测试 (V2)',
                timestamp: Date.now()
              }
            };
          } else {
            // V1协议消息格式
            testMessage = {
              type: 'test',
              message: '推流端点连接测试'
            };
          }
          
          ws.send(JSON.stringify(testMessage));
          ws.close();
          resolve(true);
        };
        
        ws.onerror = (error) => {
          clearTimeout(timeout);
          console.error('推流端点连接错误:', error);
          resolve(false);
        };
        
        ws.onclose = () => {
          console.log('推流端点连接已关闭');
        };
      });
    } catch (error) {
      console.error('测试推流端点连接失败:', error);
      return false;
    }
  }

  /**
   * 测试观看端点连接
   * @param {string} roomId - 房间ID
   * @param {string} protocolVersion - 协议版本 ('v1' 或 'v2')
   * @returns {Promise<boolean>} 连接是否成功
   */
  async testWatchEndpoint(roomId, protocolVersion = 'v1') {
    try {
      console.log('测试观看端点连接...');
      const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098';
      // 使用正确的URL格式，移除/ws前缀，因为端点已经包含/ws路径
      const baseUrl = wsBaseUrl.replace('/ws', '');
      const apiVersion = protocolVersion === 'v2' ? 'v2' : 'v1';
      const wsUrl = `${baseUrl}/api/${apiVersion}/live/ws/watch/${roomId}`;
      
      console.log(`观看端点URL: ${wsUrl}`);
      
      return new Promise((resolve, reject) => {
        const timeout = setTimeout(() => {
          console.error('观看端点连接超时');
          resolve(false);
        }, 5000);
        
        const ws = new WebSocket(wsUrl);
        
        ws.onopen = () => {
          clearTimeout(timeout);
          console.log('观看端点连接成功');
          
          let testMessage = {};
          if (protocolVersion === 'v2') {
            // V2协议消息格式
            testMessage = {
              type: 'test',
              action: 'echo',
              data: {
                message: '观看端点连接测试 (V2)',
                timestamp: Date.now()
              }
            };
          } else {
            // V1协议消息格式
            testMessage = {
              type: 'test',
              message: '观看端点连接测试'
            };
          }
          
          ws.send(JSON.stringify(testMessage));
          ws.close();
          resolve(true);
        };
        
        ws.onerror = (error) => {
          clearTimeout(timeout);
          console.error('观看端点连接错误:', error);
          resolve(false);
        };
        
        ws.onclose = () => {
          console.log('观看端点连接已关闭');
        };
      });
    } catch (error) {
      console.error('测试观看端点连接失败:', error);
      return false;
    }
  }

  /**
   * 同时测试推流和观看端点
   * @param {string} streamKey - 推流密钥
   * @param {string} roomId - 房间ID
   * @param {string} protocolVersion - 协议版本 ('v1' 或 'v2')
   */
  async testBothEndpoints(streamKey, roomId, protocolVersion = 'v1') {
    console.log('开始测试WebSocket端点...');
    
    const publishResult = await this.testPublishEndpoint(streamKey, protocolVersion);
    console.log(`推流端点测试结果: ${publishResult ? '成功' : '失败'}`);
    
    const watchResult = await this.testWatchEndpoint(roomId, protocolVersion);
    console.log(`观看端点测试结果: ${watchResult ? '成功' : '失败'}`);
    
    return {
      publish: publishResult,
      watch: watchResult
    };
  }
}

// 导出测试工具实例
export const websocketTester = new WebSocketTester();

// 如果在浏览器环境中运行，也可以直接测试
if (typeof window !== 'undefined') {
  window.websocketTester = websocketTester;
}

export default WebSocketTester;