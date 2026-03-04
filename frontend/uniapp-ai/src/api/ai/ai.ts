import axios from 'axios';

export interface Session {
  session_id: string;
  name?: string;
  model?: string;
  created_at: string;
}

export interface Message {
  id: string;
  content: string;
  sender: 'user' | 'ai';
  timestamp: number;
  userType?: 'student' | 'teacher';
  status?: 'sending' | 'sent' | 'failed';
}

export interface CreateSessionRequest {
  name?: string;
  model?: string;
}

export interface CreateSessionResponse {
  code: number;
  message: string;
  data: Session;
}

export interface SendMessageRequest {
  session_id: string;
  message: string;
}

export interface SendMessageResponse {
  code: number;
  message: string;
  data: {
    session_id: string;
    response: string;
    timestamp: string;
  };
}

export interface SendMessageResponseDirect {
  message: string;
  model: string;
  server: string;
  time: string;
  session_id: string;
}

export interface GetSessionHistoryResponse {
  code: number;
  message: string;
  data: {
    session_id: string;
    name?: string;
    messages: {
      role: 'user' | 'assistant';
      content: string;
      timestamp: string;
    }[];
  };
}

export interface SessionListItem {
  session_id: string;
  created_at: string;
  updated_at: string;
  title: string;
  latest_message: string;
  message_count: number;
}

export interface GetSessionsResponse {
  code: number;
  message: string;
  data: {
    list: SessionListItem[];
    page: number;
    size: number;
    total: number;
  };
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
    const data = response.data;
    
    if (data && typeof data === 'object') {
      if ('code' in data && 'data' in data) {
        return response;
      } else if ('session_id' in data || 'response' in data || 'messages' in data) {
        return {
          ...response,
          data: {
            code: 200,
            message: 'success',
            data: data
          }
        };
      } else if ('message' in data && 'model' in data && 'server' in data && 'time' in data && 'session_id' in data) {
        return {
          ...response,
          data: {
            code: 200,
            message: 'success',
            data: {
              session_id: data.session_id,
              response: data.message,
              timestamp: data.time
            }
          }
        };
      } else if ('list' in data && 'page' in data && 'size' in data && 'total' in data) {
        return {
          ...response,
          data: {
            code: 200,
            message: 'success',
            data: data
          }
        };
      } else if (Array.isArray(data)) {
        return {
          ...response,
          data: {
            code: 200,
            message: 'success',
            data: {
              list: data,
              page: 1,
              size: data.length,
              total: data.length
            }
          }
        };
      }
    }
    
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
  async createSession(data: CreateSessionRequest): Promise<CreateSessionResponse> {
    try {
      const response = await apiClient.post<CreateSessionResponse>('/ai/session', data);
      return response.data;
    } catch (error) {
      console.error('创建会话失败:', error);
      throw error;
    }
  }

  /**
   * 获取会话历史
   */
  async getSessionHistory(sessionId: string): Promise<GetSessionHistoryResponse> {
    try {
      const response = await apiClient.get<GetSessionHistoryResponse>(`/ai/session/${sessionId}`);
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
      const response = await apiClient.post<SendMessageResponse>('/ai/chat', data);
      return response.data;
    } catch (error) {
      console.error('发送消息失败:', error);
      throw error;
    }
  }

  /**
   * 获取会话列表
   */
  async getSessions(page: number = 1, size: number = 10): Promise<GetSessionsResponse> {
    try {
      const response = await apiClient.get<GetSessionsResponse>('/ai/sessions', {
        params: {
          page,
          size
        }
      });
      return response.data;
    } catch (error) {
      console.error('获取会话列表失败:', error);
      throw error;
    }
  }
}

export default new AIService();