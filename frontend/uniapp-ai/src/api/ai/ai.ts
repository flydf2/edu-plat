import axios from 'axios';

export interface Session {
  id: string;
  userType: 'student' | 'teacher';
  createdAt: number;
  lastMessageAt: number;
}

export interface Message {
  id: string;
  content: string;
  sender: 'user' | 'ai';
  timestamp: number;
  userType?: 'student' | 'teacher';
}

export interface CreateSessionRequest {
  userType: 'student' | 'teacher';
}

export interface CreateSessionResponse {
  sessionId: string;
}

export interface SendMessageRequest {
  sessionId: string;
  message: string;
}

export interface SendMessageResponse {
  message: string;
}

export interface GetSessionHistoryResponse {
  messages: Message[];
}

const apiClient = axios.create({
  baseURL: 'http://localhost:9681/ha/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json'
  }
});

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
}

export default new AIService();