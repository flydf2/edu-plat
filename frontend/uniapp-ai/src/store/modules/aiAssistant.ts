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
  const useWebSocket = ref<boolean>(false);
  const useWebSocketStream = ref<boolean>(true);
  const wsConnection = ref<WebSocket | null>(null);

  // Getters
  const messageCount = computed(() => messages.value.length);
  const lastMessage = computed(() => messages.value[messages.value.length - 1]);

  // Actions
  async function createSession() {
    console.log('createSession: Setting isLoading = true');
    try {
      isLoading.value = true;
      const response = await aiService.createSession();
      sessionId.value = response.session_id;
      console.log('createSession: Session created:', response.session_id);
      // 清空消息列表
      messages.value = [];
      // 创建会话后更新会话列表
      await getSessions();
      // 如果使用 WebSocket 模式，则连接 WebSocket
      if (useWebSocket.value) {
        connectWebSocket();
      }
      return response.session_id;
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
      console.log('getSessionHistory: Response:', response);
      
      const messagesData = response.messages;
      if (!messagesData || !Array.isArray(messagesData)) {
        console.log('getSessionHistory: No messages found, clearing messages');
        messages.value = [];
        return;
      }
      
      console.log('getSessionHistory: Found', messagesData.length, 'messages');
      messages.value = messagesData.map((msg: { role: string; content: string; timestamp: string }) => ({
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
      const sentMessage = messages.value.find((msg: Message) => msg.id === userMessage.id);
      if (sentMessage) {
        sentMessage.status = 'sent';
      }

      console.log('Adding AI message to local state...');
      const aiMessage: Message = {
        id: `ai_${Date.now()}`,
        content: response.message,
        sender: 'ai',
        timestamp: Date.parse(response.time),
        userType: userType.value
      };
      messages.value.push(aiMessage);

      // 发送消息后更新会话列表
      await getSessions();

      return userMessage;
    } catch (error) {
      console.error('发送消息失败:', error);
      const failedMessage = messages.value.find((msg: Message) => msg.sender === 'user' && msg.content === content && msg.status === 'sending');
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
    const message = messages.value.find((msg: Message) => msg.id === messageId);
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
        content: response.message,
        sender: 'ai',
        timestamp: Date.parse(response.time),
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
      console.log('getSessions: Response:', response);
      sessions.value = response.list;
      total.value = response.total;
      currentPage.value = page;
      pageSize.value = size;
    } catch (error) {
      console.error('获取会话列表失败:', error);
      throw error;
    } finally {
      isLoading.value = false;
    }
  }

  function toggleWebSocket() {
    useWebSocket.value = !useWebSocket.value;
    // 如果切换到 WebSocket 模式且当前有会话，则建立连接
    if (useWebSocket.value && sessionId.value) {
      connectWebSocket();
    } else {
      // 如果切换到 HTTP 模式，关闭 WebSocket 连接
      disconnectWebSocket();
    }
  }

  function connectWebSocket() {
    if (!sessionId.value) {
      console.warn('No session ID, cannot connect WebSocket');
      return;
    }

    disconnectWebSocket();

    const ws = aiService.connectWebSocket(sessionId.value);
    wsConnection.value = ws;

    ws.onmessage = (event: MessageEvent) => {
      try {
        const data = JSON.parse(event.data);
        console.log('WebSocket message received:', data);

        if (data.type === 'chat') {
          // 查找同类型的未完成消息
          let targetMessage = null;
          for (let i = messages.value.length - 1; i >= 0; i--) {
            const msg = messages.value[i];
            if (msg.sender === 'ai' && !msg.isFinished && msg.messageType === data.message_type) {
              targetMessage = msg;
              break;
            }
          }

          if (targetMessage) {
            // 追加内容到现有消息
            targetMessage.content += data.message;
          } else {
            // 查找最后一条用户消息的位置
            let lastUserMessageIndex = -1;
            for (let i = messages.value.length - 1; i >= 0; i--) {
              if (messages.value[i].sender === 'user') {
                lastUserMessageIndex = i;
                break;
              }
            }

            // 创建新的 AI 消息
            const newMessage = {
              id: `ai_${Date.now()}`,
              content: data.message,
              sender: 'ai',
              timestamp: Date.now(),
              userType: userType.value,
              isStreaming: data.stream === true,
              isFinished: data.is_finished === true,
              messageType: data.message_type as 'REASONING' | 'CONTENT'
            };

            // 查找插入位置，确保 REASONING 类型在 CONTENT 类型之前
            let insertIndex = lastUserMessageIndex + 1;
            for (let i = lastUserMessageIndex + 1; i < messages.value.length; i++) {
              const msg = messages.value[i];
              if (msg.sender === 'ai') {
                // 如果当前消息是 CONTENT 类型，而新消息是 REASONING 类型，插入到当前位置
                if (msg.messageType === 'CONTENT' && data.message_type === 'REASONING') {
                  insertIndex = i;
                  break;
                }
                // 如果当前消息是 REASONING 类型，而新消息也是 REASONING 类型，插入到当前位置之后
                if (msg.messageType === 'REASONING' && data.message_type === 'REASONING') {
                  insertIndex = i + 1;
                }
                // 如果当前消息是 REASONING 类型，而新消息是 CONTENT 类型，继续向后查找
                if (msg.messageType === 'REASONING' && data.message_type === 'CONTENT') {
                  continue;
                }
              }
            }

            // 插入新消息
            messages.value.splice(insertIndex, 0, newMessage);
          }

          // 检查是否为流式输出结束
          if (data.stream === true && data.is_finished === true) {
            // 处理完成消息
            if (targetMessage) {
              targetMessage.isStreaming = false;
              targetMessage.isFinished = true;
            } else {
              // 查找最后一条同类型的消息
              let lastSameTypeMessage = null;
              for (let i = messages.value.length - 1; i >= 0; i--) {
                const msg = messages.value[i];
                if (msg.sender === 'ai' && msg.messageType === data.message_type) {
                  lastSameTypeMessage = msg;
                  break;
                }
              }
              if (lastSameTypeMessage && lastSameTypeMessage.isStreaming) {
                lastSameTypeMessage.isStreaming = false;
                lastSameTypeMessage.isFinished = true;
              }
            }
          }
        } else if (data.type === 'message') {
          if (data.is_streaming && !data.is_finished) {
            // 处理流式输出
            const lastMessage = messages.value[messages.value.length - 1];
            if (lastMessage && lastMessage.sender === 'ai' && lastMessage.isStreaming) {
              // 追加内容到现有消息
              lastMessage.content += data.message;
            } else {
              // 创建新的 AI 消息
              messages.value.push({
                id: `ai_${Date.now()}`,
                content: data.message,
                sender: 'ai',
                timestamp: Date.now(),
                userType: userType.value,
                isStreaming: true,
                isFinished: false
              });
            }
          } else if (data.is_finished) {
            // 处理完成消息
            const lastMessage = messages.value[messages.value.length - 1];
            if (lastMessage && lastMessage.sender === 'ai' && lastMessage.isStreaming) {
              lastMessage.isStreaming = false;
              lastMessage.isFinished = true;
            }
          }
        }
      } catch (error) {
        console.error('Failed to parse WebSocket message:', error);
      }
    };

    ws.onclose = () => {
      console.log('WebSocket disconnected');
      wsConnection.value = null;
    };

    ws.onerror = (error: Event) => {
      console.error('WebSocket error:', error);
      wsConnection.value = null;
    };
  }

  function disconnectWebSocket() {
    if (wsConnection.value) {
      wsConnection.value.close();
      wsConnection.value = null;
    }
  }

  async function sendMessageViaWebSocket(content: string) {
    if (!sessionId.value) {
      console.log('No session, creating one...');
      await createSession();
    }

    if (!wsConnection.value || wsConnection.value.readyState !== WebSocket.OPEN) {
      console.error('WebSocket is not connected');
      throw new Error('WebSocket is not connected');
    }

    try {
      console.log('Adding user message to local state...');
      const userMessage: Message = {
        id: `user_${Date.now()}`,
        content,
        sender: 'user',
        timestamp: Date.now(),
        userType: userType.value,
        status: 'sent'
      };
      messages.value.push(userMessage);

      console.log('Sending message via WebSocket...');
      aiService.sendWebSocketMessage(wsConnection.value, sessionId.value, content, useWebSocketStream.value);

      return userMessage;
    } catch (error) {
      console.error('发送消息失败:', error);
      throw error;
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
    useWebSocket,
    useWebSocketStream,
    wsConnection,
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
    getSessions,
    toggleWebSocket,
    connectWebSocket,
    disconnectWebSocket,
    sendMessageViaWebSocket
  };
});