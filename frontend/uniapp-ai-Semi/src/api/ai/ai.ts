import axios from 'axios';

export interface Session {
  session_id: string;
  created_at: string;
}

export interface Message {
  id: string;
  content: string;
  sender: 'user' | 'ai';
  timestamp: number;
  userType?: 'student' | 'teacher';
  status?: 'sending' | 'sent' | 'failed';
  isStreaming?: boolean;
  isFinished?: boolean;
  messageType?: 'REASONING' | 'CONTENT';
}

export interface CreateSessionResponse {
  session_id: string;
  created_at: string;
}

export interface SendMessageRequest {
  session_id: string;
  message: string;
  model?: string;
  conversation_id?: string;
  temperature?: number;
  max_tokens?: number;
}

export interface SendMessageResponse {
  message: string;
  model: string;
  server: string;
  response_time: number;
  time: string;
  session_id: string;
  conversation_id: string;
}

export interface GetSessionHistoryResponse {
  session_id: string;
  messages: {
    role: 'user' | 'assistant';
    content: string;
    timestamp: string;
  }[];
}

export interface SessionListItem {
  session_id: string;
  title: string;
  created_at: string;
  updated_at: string;
  message_count?: number;
  latest_message?: string;
}

export interface GetSessionsResponse {
  list: SessionListItem[];
  total: number;
  page: number;
  size: number;
  sort: string;
  order: string;
}

export interface UpdateSessionRequest {
  title: string;
  description?: string;
}

export interface UpdateSessionResponse {
  message: string;
}

export interface DeleteSessionResponse {
  message: string;
}

export interface Model {
  name: string;
  description: string;
  is_default: boolean;
}

export interface GetModelsResponse {
  models: Model[];
}

export interface StatsResponse {
  total_sessions: number;
  total_messages: number;
  average_response_time: number;
}

const apiClient = axios.create({
  baseURL: '/ha/v1',
  timeout: 300000,
  headers: {
    'Content-Type': 'application/json'
  }
});

apiClient.interceptors.response.use(
  response => {
    console.log('API Response:', response.data);
    return response;
  },
  error => {
    console.error('API Error:', error);
    return Promise.reject(error);
  }
);

class AIService {
  /**
   * 创建新会话
   */
  async createSession(): Promise<CreateSessionResponse> {
    try {
      const response = await apiClient.post<CreateSessionResponse>('/ai/v2/session');
      return response.data;
    } catch (error) {
      console.error('创建会话失败:', error);
      throw error;
    }
  }

  /**
   * 获取会话历史
   */
  async getSessionHistory(sessionId: string, limit: number = 50, offset: number = 0): Promise<GetSessionHistoryResponse> {
    try {
      const response = await apiClient.get<GetSessionHistoryResponse>(`/ai/v2/session/${sessionId}`, {
        params: {
          limit,
          offset
        }
      });
      return response.data;
    } catch (error) {
      console.error('获取会话历史失败:', error);
      throw error;
    }
  }

  /**
   * 发送消息
   */
  async sendMessage(data: SendMessageRequest): Promise<SendMessageResponse> {
    try {
      const response = await apiClient.post<SendMessageResponse>('/ai/v2/chat', data);
      return response.data;
    } catch (error) {
      console.error('发送消息失败:', error);
      throw error;
    }
  }

  /**
   * 获取会话列表
   */
  async getSessions(page: number = 1, pageSize: number = 10, sort: string = 'updated_at', order: string = 'desc'): Promise<GetSessionsResponse> {
    try {
      const response = await apiClient.get<GetSessionsResponse>('/ai/v2/sessions', {
        params: {
          page,
          page_size: pageSize,
          sort,
          order
        }
      });
      return response.data;
    } catch (error) {
      console.error('获取会话列表失败:', error);
      throw error;
    }
  }

  /**
   * 更新会话信息
   */
  async updateSession(sessionId: string, data: UpdateSessionRequest): Promise<UpdateSessionResponse> {
    try {
      const response = await apiClient.put<UpdateSessionResponse>(`/ai/v2/session/${sessionId}`, data);
      return response.data;
    } catch (error) {
      console.error('更新会话失败:', error);
      throw error;
    }
  }

  /**
   * 删除会话
   */
  async deleteSession(sessionId: string): Promise<DeleteSessionResponse> {
    try {
      const response = await apiClient.delete<DeleteSessionResponse>(`/ai/v2/session/${sessionId}`);
      return response.data;
    } catch (error) {
      console.error('删除会话失败:', error);
      throw error;
    }
  }

  /**
   * 获取模型列表
   */
  async getModels(): Promise<Model[]> {
    try {
      const response = await apiClient.get<GetModelsResponse>('/ai/v2/models');
      return response.data.models;
    } catch (error) {
      console.error('获取模型列表失败:', error);
      throw error;
    }
  }

  /**
   * 获取统计信息
   */
  async getStats(): Promise<StatsResponse> {
    try {
      const response = await apiClient.get<StatsResponse>('/ai/v2/stats');
      return response.data;
    } catch (error) {
      console.error('获取统计信息失败:', error);
      throw error;
    }
  }

  /**
   * 建立 WebSocket 连接
   */
  connectWebSocket(sessionId: string, model?: string): WebSocket {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = window.location.hostname === 'localhost' ? 'localhost:9680' : window.location.host;
    const wsUrl = `${protocol}//${host}/ha/v1/ai/v2/ws?session_id=${sessionId}${model ? `&model=${model}` : ''}`;
    const ws = new WebSocket(wsUrl);
    
    ws.onopen = () => {
      console.log('WebSocket connected');
    };
    
    ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };
    
    ws.onclose = () => {
      console.log('WebSocket disconnected');
    };
    
    return ws;
  }

  /**
   * 通过 WebSocket 发送消息
   */
  sendWebSocketMessage(ws: WebSocket, sessionId: string, message: string, stream: boolean = true) {
    if (ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'chat',
        session_id: sessionId,
        message: message,
        stream: stream
      }));
    } else {
      console.error('WebSocket is not connected');
    }
  }
}

export default new AIService();