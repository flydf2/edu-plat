<template>
  <div class="ai-assistant-container">
    <!-- 用户类型选择 -->
    <UserTypeSelector
      :current-type="userType"
      @type-changed="handleUserTypeChange"
    />

    <!-- 主内容区 -->
    <div class="main-content">
      <!-- 会话列表 -->
      <div class="sessions-sidebar" v-show="showSessions">
        <div class="sidebar-header">
          <h3>会话列表</h3>
          <semi-button type="primary" size="small" @click="createNewSession">
            <semi-icon :icon="Plus" />
            新会话
          </semi-button>
        </div>
        <div class="sessions-list">
          <div
            v-for="session in sessions"
            :key="session.session_id"
            class="session-item"
            :class="{ active: session.session_id === sessionId }"
            @click="switchSession(session.session_id)"
          >
            <div class="session-info">
              <div class="session-title">
                {{ session.title || session.latest_message || '新会话' }}
              </div>
              <div class="session-meta">
                <span class="message-count">{{ session.message_count }} 条消息</span>
                <span class="timestamp">{{ formatTime(session.updated_at) }}</span>
              </div>
            </div>
          </div>
        </div>
        <div class="sessions-pagination" v-if="total > 0">
          <semi-pagination
            v-model:current="currentPage"
            v-model:pageSize="pageSize"
            :pageSizeOptions="[10, 20, 50]"
            :total="total"
            @pageSizeChange="handleSizeChange"
            @pageChange="handleCurrentChange"
          />
        </div>
      </div>

      <!-- 消息区域 -->
      <div class="chat-area">
        <!-- 会话操作栏 -->
        <div class="chat-header">
          <semi-button theme="borderless" @click="toggleSessions">
            <semi-icon :icon="Menu" />
            会话
          </semi-button>
          <h3>AI助手</h3>
          <div class="chat-header-controls">
            <semi-switch
              v-model="useWebSocket"
              :label="useWebSocket ? 'WebSocket' : 'HTTP'"
              @change="handleWebSocketToggle"
            />
            <semi-switch
              v-if="useWebSocket"
              v-model="useWebSocketStream"
              :label="useWebSocketStream ? '流式' : '非流式'"
              @change="handleWebSocketStreamToggle"
            />
          </div>
        </div>

        <!-- 消息列表 -->
        <div class="message-list" ref="messageListRef">
          <semi-ai-chat-dialogue
            :chats="semiMessages"
            align="leftRight"
            mode="bubble"
          />
          <div v-if="isLoading" class="loading-message">
            <semi-icon :icon="Loading" class="is-loading" />
            <span>AI正在思考...</span>
          </div>
        </div>

        <!-- 消息输入 -->
        <div class="message-input-container">
          <semi-ai-chat-input
            :placeholder="inputPlaceholder"
            :disabled="isLoading"
            @send="handleSendMessage"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue';
import { useAIAssistantStore } from '@/store/modules/aiAssistant';
import UserTypeSelector from '@/components/ai-assistant/UserTypeSelector.vue';
import { Loading, Menu, Plus } from '@douyinfe/semi-icons';
import { showToast } from '@douyinfe/semi-ui';
import { AIChatDialogue, AIChatInput } from '@douyinfe/semi-ui';

const aiAssistantStore = useAIAssistantStore();
const messageListRef = ref<HTMLElement | null>(null);
const showSessions = ref<boolean>(false);

// 状态
const messages = computed(() => aiAssistantStore.messages);
const userType = computed(() => aiAssistantStore.userType);
const sessionId = computed(() => aiAssistantStore.sessionId);
const sessions = computed(() => aiAssistantStore.sessions);
const isLoading = computed(() => aiAssistantStore.isLoading);
const currentPage = computed({
  get: () => aiAssistantStore.currentPage,
  set: (value) => {}
});
const pageSize = computed({
  get: () => aiAssistantStore.pageSize,
  set: (value) => {}
});
const total = computed(() => aiAssistantStore.total);
const useWebSocket = computed({
  get: () => aiAssistantStore.useWebSocket,
  set: (value) => {}
});

const useWebSocketStream = computed({
  get: () => aiAssistantStore.useWebSocketStream,
  set: (value) => {}
});

// 转换消息格式为 Semi Design 所需格式
const semiMessages = computed(() => {
  return messages.value.map(message => {
    const content = message.content;
    const contentItems = [];
    
    if (message.messageType === 'REASONING') {
      contentItems.push({
        type: 'reasoning',
        content: content
      });
    } else {
      contentItems.push({
        type: 'text',
        content: content
      });
    }
    
    return {
      id: message.id,
      role: message.sender === 'user' ? 'user' : 'assistant',
      content: contentItems,
      createdAt: new Date(message.timestamp),
      status: message.status || 'success'
    };
  });
});

// 计算属性
const inputPlaceholder = computed(() => {
  return userType.value === 'student' 
    ? '请输入您的学习需求，例如："我需要数学家教"' 
    : '请输入您的教学需求，例如："我想找学生教数学"';
});

// 方法
function handleUserTypeChange(type: 'student' | 'teacher') {
  aiAssistantStore.setUserType(type);
}

function handleWebSocketToggle(value: boolean) {
  aiAssistantStore.toggleWebSocket();
  if (value) {
    showToast('已切换到 WebSocket 模式', { type: 'success' });
  } else {
    showToast('已切换到 HTTP 模式', { type: 'success' });
  }
}

function handleWebSocketStreamToggle(value: boolean) {
  aiAssistantStore.useWebSocketStream = value;
  if (value) {
    showToast('已启用 WebSocket 流式消息', { type: 'success' });
  } else {
    showToast('已禁用 WebSocket 流式消息', { type: 'success' });
  }
}

async function handleSendMessage(message: string) {
  console.log('AIAssistant handleSendMessage called:', message);
  try {
    console.log('Calling aiAssistantStore.sendMessage...');
    if (useWebSocket.value) {
      await aiAssistantStore.sendMessageViaWebSocket(message);
    } else {
      await aiAssistantStore.sendMessage(message);
    }
    console.log('Message sent successfully');
    scrollToBottom();
  } catch (error) {
    console.error('发送消息失败:', error);
    showToast('发送消息失败，请稍后重试', { type: 'error' });
  }
}

async function handleRetryMessage(messageId: string) {
  try {
    await aiAssistantStore.retryMessage(messageId);
    showToast('消息已重新发送', { type: 'success' });
  } catch (error) {
    console.error('重发消息失败:', error);
    showToast('重发消息失败，请稍后重试', { type: 'error' });
  }
}

async function createNewSession() {
  try {
    await aiAssistantStore.createSession();
    showToast('新会话创建成功', { type: 'success' });
  } catch (error) {
    console.error('创建会话失败:', error);
    showToast('创建会话失败，请稍后重试', { type: 'error' });
  }
}

async function switchSession(newSessionId: string) {
  try {
    aiAssistantStore.sessionId = newSessionId;
    await aiAssistantStore.getSessionHistory();
    if (useWebSocket.value) {
      aiAssistantStore.connectWebSocket();
    }
    scrollToBottom();
  } catch (error) {
    console.error('切换会话失败:', error);
    showToast('切换会话失败，请稍后重试', { type: 'error' });
  }
}

function toggleSessions() {
  showSessions.value = !showSessions.value;
}

function formatTime(timestamp: string) {
  const date = new Date(timestamp);
  return date.toLocaleString('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  });
}

async function handleSizeChange(size: number) {
  await aiAssistantStore.getSessions(1, size);
}

async function handleCurrentChange(page: number) {
  await aiAssistantStore.getSessions(page, aiAssistantStore.pageSize);
}

function scrollToBottom() {
  setTimeout(() => {
    if (messageListRef.value) {
      messageListRef.value.scrollTop = messageListRef.value.scrollHeight;
    }
  }, 100);
}

// 生命周期
onMounted(async () => {
  console.log('AIAssistant onMounted');
  
  // 获取会话列表
  await aiAssistantStore.getSessions();
  console.log('Sessions loaded, session count:', aiAssistantStore.sessions.length);
  
  if (aiAssistantStore.sessions.length > 0) {
    // 使用第一个会话
    const firstSession = aiAssistantStore.sessions[0];
    if (firstSession) {
      aiAssistantStore.sessionId = firstSession.session_id;
      console.log('Using first session:', firstSession.session_id);
      
      // 获取会话历史
      await aiAssistantStore.getSessionHistory();
      console.log('Session history loaded, message count:', aiAssistantStore.messages.length);
    }
  } else {
    // 如果没有会话，创建一个新会话
    await aiAssistantStore.createSession();
    console.log('No sessions found, created new session:', aiAssistantStore.sessionId);
    
    // 获取会话历史
    await aiAssistantStore.getSessionHistory();
    console.log('Session history loaded, message count:', aiAssistantStore.messages.length);
  }
  
  // 滚动到底部
  scrollToBottom();
});

// 监听消息变化，自动滚动到底部
watch(messages, () => {
  scrollToBottom();
}, { deep: true });
</script>

<style scoped>
.ai-assistant-container {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background-color: #fff;
}

.main-content {
  display: flex;
  flex: 1;
  overflow: hidden;
}

/* 会话列表侧边栏 */
.sessions-sidebar {
  width: 300px;
  background-color: #f5f7fa;
  border-right: 1px solid #e8e8e8;
  display: flex;
  flex-direction: column;
}

.sidebar-header {
  padding: 16px;
  border-bottom: 1px solid #e8e8e8;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.sidebar-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #333;
}

.sessions-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.session-item {
  padding: 12px;
  margin-bottom: 8px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.session-item:hover {
  background-color: #e6f7ff;
}

.session-item.active {
  background-color: #1890ff;
  color: #fff;
}

.session-title {
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 4px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.session-meta {
  font-size: 12px;
  opacity: 0.7;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

/* 聊天区域 */
.chat-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.chat-header {
  padding: 12px 16px;
  border-bottom: 1px solid #e8e8e8;
  display: flex;
  align-items: center;
  justify-content: space-between;
  background-color: #fff;
}

.chat-header-controls {
  display: flex;
  align-items: center;
  gap: 16px;
}

.chat-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #333;
}

.message-list {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
  background-color: #fafafa;
}

.loading-message {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 12px;
  color: #999;
  font-size: 14px;
  gap: 8px;
}

.message-input-container {
  border-top: 1px solid #e8e8e8;
  padding: 16px;
  background-color: #fff;
}

/* 滚动条样式 */
.message-list::-webkit-scrollbar,
.sessions-list::-webkit-scrollbar {
  width: 6px;
}

.message-list::-webkit-scrollbar-track,
.sessions-list::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.message-list::-webkit-scrollbar-thumb,
.sessions-list::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.message-list::-webkit-scrollbar-thumb:hover,
.sessions-list::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}

.sessions-pagination {
  padding: 12px;
  border-top: 1px solid #e8e8e8;
  background-color: #fff;
  display: flex;
  justify-content: center;
  align-items: center;
  overflow-x: auto;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .sessions-sidebar {
    width: 260px;
  }
  
  .sessions-pagination {
    padding: 8px;
  }
}
</style>