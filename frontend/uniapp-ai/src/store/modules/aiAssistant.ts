import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import aiService from '@/api/ai/ai';
import type { Message } from '@/api/ai/ai';
import webSocketService from '@/api/ai/websocket';
import type { WebSocketMessage } from '@/api/ai/websocket';

export const useAIAssistantStore = defineStore('aiAssistant', () => {
  // 状态
  const messages = ref<Message[]>([]);
  const userType = ref<'student' | 'teacher'>('student');
  const connectionStatus = ref<'connected' | 'disconnected' | 'connecting'>('disconnected');
  const sessionId = ref<string>('');
  const isLoading = ref<boolean>(false);

  // Getters
  const messageCount = computed(() => messages.value.length);
  const lastMessage = computed(() => messages.value[messages.value.length - 1]);
  const isConnected = computed(() => connectionStatus.value === 'connected');

  // Actions
  async function createSession() {
    try {
      isLoading.value = true;
      const response = await aiService.createSession({
        userType: userType.value
      });
      sessionId.value = response.sessionId;
      return response.sessionId;
    } catch (error) {
      console.error('创建会话失败:', error);
      throw error;
    } finally {
      isLoading.value = false;
    }
  }

  async function getSessionHistory() {
    if (!sessionId.value) return;

    try {
      isLoading.value = true;
      const response = await aiService.getSessionHistory(sessionId.value);
      messages.value = response.messages;
    } catch (error) {
      console.error('获取会话历史失败:', error);
      throw error;
    } finally {
      isLoading.value = false;
    }
  }

  async function sendMessage(content: string) {
    if (!sessionId.value) {
      await createSession();
    }

    try {
      // 添加用户消息到本地
      const userMessage: Message = {
        id: `user_${Date.now()}`,
        content,
        sender: 'user',
        timestamp: Date.now(),
        userType: userType.value
      };
      messages.value.push(userMessage);

      // 通过WebSocket发送消息
      await webSocketService.send({
        type: 'chat',
        data: {
          sessionId: sessionId.value,
          message: content
        }
      });

      return userMessage;
    } catch (error) {
      console.error('发送消息失败:', error);
      // 移除失败的消息
      messages.value = messages.value.filter((msg: Message) => msg.sender !== 'user' || msg.content !== content);
      throw error;
    }
  }

  function receiveMessage(content: string) {
    const aiMessage: Message = {
      id: `ai_${Date.now()}`,
      content,
      sender: 'ai',
      timestamp: Date.now(),
      userType: userType.value
    };
    messages.value.push(aiMessage);
    return aiMessage;
  }

  function setUserType(type: 'student' | 'teacher') {
    userType.value = type;
    // 切换用户类型后创建新会话
    createSession();
  }

  function initWebSocket() {
    connectionStatus.value = 'connecting';
    
    webSocketService.onOpen(() => {
      connectionStatus.value = 'connected';
    });

    webSocketService.onClose(() => {
      connectionStatus.value = 'disconnected';
    });

    webSocketService.onError((error: Event) => {
      console.error('WebSocket错误:', error);
      connectionStatus.value = 'disconnected';
    });

    webSocketService.onMessage((message: WebSocketMessage) => {
      switch (message.type) {
        case 'chat':
          receiveMessage(message.data.message);
          break;
        case 'session':
          sessionId.value = message.data.sessionId;
          break;
        case 'error':
          console.error('WebSocket错误消息:', message.data.message);
          break;
      }
    });

    webSocketService.connect().catch((error: any) => {
      console.error('WebSocket连接失败:', error);
      connectionStatus.value = 'disconnected';
    });
  }

  function closeWebSocket() {
    webSocketService.close();
    connectionStatus.value = 'disconnected';
  }

  function clearMessages() {
    messages.value = [];
  }

  return {
    // 状态
    messages,
    userType,
    connectionStatus,
    sessionId,
    isLoading,
    // Getters
    messageCount,
    lastMessage,
    isConnected,
    // Actions
    createSession,
    getSessionHistory,
    sendMessage,
    receiveMessage,
    setUserType,
    initWebSocket,
    closeWebSocket,
    clearMessages
  };
});