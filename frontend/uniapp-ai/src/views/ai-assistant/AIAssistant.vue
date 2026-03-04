<template>
  <div class="ai-assistant-container">
    <!-- 用户类型选择 -->
    <UserTypeSelector
      :current-type="userType"
      @type-changed="handleUserTypeChange"
    />

    <!-- 连接状态 -->
    <div class="connection-status" :class="connectionStatus">
      <el-icon :size="16">{{ connectionIcon }}</el-icon>
      <span>{{ connectionText }}</span>
    </div>

    <!-- 消息列表 -->
    <div class="message-list" ref="messageListRef">
      <ChatMessage
        v-for="message in messages"
        :key="message.id"
        :message="message"
        :is-user="message.sender === 'user'"
      />
      <div v-if="isLoading" class="loading-message">
        <el-icon class="is-loading"><Loading /></el-icon>
        <span>AI正在思考...</span>
      </div>
    </div>

    <!-- 消息输入 -->
    <MessageInput
      :placeholder="inputPlaceholder"
      :is-loading="isLoading"
      @message-send="handleSendMessage"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue';
import { useAIAssistantStore } from '@/store/modules/aiAssistant';
import ChatMessage from '@/components/ai-assistant/ChatMessage.vue';
import MessageInput from '@/components/ai-assistant/MessageInput.vue';
import UserTypeSelector from '@/components/ai-assistant/UserTypeSelector.vue';
import { Connection, Loading } from '@element-plus/icons-vue';

const aiAssistantStore = useAIAssistantStore();
const messageListRef = ref<HTMLElement | null>(null);

// 状态
const messages = computed(() => aiAssistantStore.messages);
const userType = computed(() => aiAssistantStore.userType);
const connectionStatus = computed(() => aiAssistantStore.connectionStatus);
const isLoading = computed(() => aiAssistantStore.isLoading);

// 计算属性
const connectionIcon = computed(() => {
  switch (connectionStatus.value) {
    case 'connected':
      return Connection;
    case 'connecting':
      return Loading;
    case 'disconnected':
      return Connection;
    default:
      return Connection;
  }
});

const connectionText = computed(() => {
  switch (connectionStatus.value) {
    case 'connected':
      return '已连接';
    case 'connecting':
      return '连接中...';
    case 'disconnected':
      return '未连接';
    default:
      return '未知状态';
  }
});

const inputPlaceholder = computed(() => {
  return userType.value === 'student' 
    ? '请输入您的学习需求，例如："我需要数学家教"' 
    : '请输入您的教学需求，例如："我想找学生教数学"';
});

// 方法
function handleUserTypeChange(type: 'student' | 'teacher') {
  aiAssistantStore.setUserType(type);
}

async function handleSendMessage(message: string) {
  try {
    await aiAssistantStore.sendMessage(message);
    scrollToBottom();
  } catch (error) {
    console.error('发送消息失败:', error);
    // 可以添加错误提示
  }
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
  // 初始化WebSocket连接
  aiAssistantStore.initWebSocket();
  
  // 创建会话
  await aiAssistantStore.createSession();
  
  // 获取会话历史
  await aiAssistantStore.getSessionHistory();
  
  // 滚动到底部
  scrollToBottom();
});

onUnmounted(() => {
  // 关闭WebSocket连接
  aiAssistantStore.closeWebSocket();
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

.connection-status {
  padding: 8px 16px;
  font-size: 12px;
  text-align: center;
  border-bottom: 1px solid #e8e8e8;
}

.connection-status.connected {
  background-color: #f6ffed;
  color: #52c41a;
}

.connection-status.connecting {
  background-color: #fffbe6;
  color: #faad14;
}

.connection-status.disconnected {
  background-color: #fff1f0;
  color: #f5222d;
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

/* 滚动条样式 */
.message-list::-webkit-scrollbar {
  width: 6px;
}

.message-list::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.message-list::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.message-list::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}
</style>