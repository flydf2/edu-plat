import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import aiService from '@/api/ai/ai';
import type { Message, SessionListItem } from '@/api/ai/ai';

export const useAIAssistantStore = defineStore('aiAssistant', () => {
  // 状态
  const messages = ref<Message[]>([]);
  const userType = ref<'student' | 'teacher'>('student');
  const sessionId = ref<string>('');
  const sessions = ref<SessionListItem[]>([]);
  const isLoading = ref<boolean>(false);
  const currentPage = ref<number>(1);
  const pageSize = ref<number>(10);
  const total = ref<number>(0);
  const totalPages = computed(() => Math.ceil(total.value / pageSize.value));

  // Getters
  const messageCount = computed(() => messages.value.length);
  const lastMessage = computed(() => messages.value[messages.value.length - 1]);

  // Actions
  async function createSession() {
    console.log('createSession: Setting isLoading = true');
    try {
      isLoading.value = true;
      const response = await aiService.createSession({
        name: userType.value === 'student' ? '学生会话' : '教师会话',
        model: 'llama3'
      });
      sessionId.value = response.data.session_id;
      console.log('createSession: Session created:', response.data.session_id);
      // 创建会话后更新会话列表
      await getSessions();
      return response.data.session_id;
    } catch (error) {
      console.error('创建会话失败:', error);
      throw error;
    } finally {
      console.log('createSession: Setting isLoading = false');
      isLoading.value = false;
    }
  }

  async function getSessionHistory() {
    if (!sessionId.value) return;

    try {
      isLoading.value = true;
      console.log('getSessionHistory: Fetching history for session:', sessionId.value);
      const response = await aiService.getSessionHistory(sessionId.value);
      console.log('getSessionHistory: Response:', response.data);
      
      const messagesData = response.data.messages;
      if (!messagesData || !Array.isArray(messagesData)) {
        console.log('getSessionHistory: No messages found, clearing messages');
        messages.value = [];
        return;
      }
      
      console.log('getSessionHistory: Found', messagesData.length, 'messages');
      messages.value = messagesData.map((msg: any) => ({
        id: `${msg.role}_${Date.parse(msg.timestamp)}`,
        content: msg.content,
        sender: msg.role === 'user' ? 'user' : 'ai',
        timestamp: Date.parse(msg.timestamp),
        userType: userType.value,
        status: 'sent'
      }));
    } catch (error) {
      console.error('获取会话历史失败:', error);
      throw error;
    } finally {
      isLoading.value = false;
    }
  }

  async function sendMessage(content: string) {
    console.log('Store sendMessage called with content:', content);
    if (!sessionId.value) {
      console.log('No session, creating one...');
      await createSession();
    }

    try {
      console.log('Adding user message to local state...');
      const userMessage: Message = {
        id: `user_${Date.now()}`,
        content,
        sender: 'user',
        timestamp: Date.now(),
        userType: userType.value,
        status: 'sending'
      };
      messages.value.push(userMessage);

      console.log('Sending message via API...');
      const response = await aiService.sendMessage({
        session_id: sessionId.value,
        message: content
      });
      console.log('API response received:', response);

      console.log('Updating user message status to sent...');
      const sentMessage = messages.value.find(msg => msg.id === userMessage.id);
      if (sentMessage) {
        sentMessage.status = 'sent';
      }

      console.log('Adding AI message to local state...');
      const aiMessage: Message = {
        id: `ai_${Date.now()}`,
        content: response.data.response,
        sender: 'ai',
        timestamp: Date.parse(response.data.timestamp),
        userType: userType.value
      };
      messages.value.push(aiMessage);

      // 发送消息后更新会话列表
      await getSessions();

      return userMessage;
    } catch (error) {
      console.error('发送消息失败:', error);
      const failedMessage = messages.value.find(msg => msg.sender === 'user' && msg.content === content && msg.status === 'sending');
      if (failedMessage) {
        failedMessage.status = 'failed';
      }
      throw error;
    }
  }

  function setUserType(type: 'student' | 'teacher') {
    userType.value = type;
    // 切换用户类型后创建新会话
    createSession();
  }

  function clearMessages() {
    messages.value = [];
  }

  async function retryMessage(messageId: string) {
    const message = messages.value.find(msg => msg.id === messageId);
    if (!message || message.sender !== 'user' || message.status !== 'failed') return;

    try {
      // 更新消息状态为发送中
      message.status = 'sending';

      // 通过API发送消息
      const response = await aiService.sendMessage({
        session_id: sessionId.value,
        message: message.content
      });

      // 更新消息状态为已发送
      message.status = 'sent';

      // 添加AI回复消息
      const aiMessage: Message = {
        id: `ai_${Date.now()}`,
        content: response.data.response,
        sender: 'ai',
        timestamp: Date.parse(response.data.timestamp),
        userType: userType.value
      };
      messages.value.push(aiMessage);

      // 重发消息后更新会话列表
      await getSessions();
    } catch (error) {
      console.error('重发消息失败:', error);
      // 更新消息状态为发送失败
      message.status = 'failed';
      throw error;
    }
  }

  async function getSessions(page: number = 1, size: number = 10) {
    console.log('getSessions: Fetching sessions...');
    try {
      isLoading.value = true;
      const response = await aiService.getSessions(page, size);
      console.log('getSessions: Response:', response.data);
      sessions.value = response.data.list;
      total.value = response.data.total;
      currentPage.value = page;
      pageSize.value = size;
    } catch (error) {
      console.error('获取会话列表失败:', error);
      throw error;
    } finally {
      isLoading.value = false;
    }
  }

  return {
    // 状态
    messages,
    userType,
    sessionId,
    sessions,
    isLoading,
    currentPage,
    pageSize,
    total,
    totalPages,
    // Getters
    messageCount,
    lastMessage,
    // Actions
    createSession,
    getSessionHistory,
    sendMessage,
    setUserType,
    clearMessages,
    retryMessage,
    getSessions
  };
});