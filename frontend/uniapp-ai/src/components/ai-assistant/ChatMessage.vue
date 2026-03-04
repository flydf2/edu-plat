<template>
  <div class="chat-message" :class="{ 'user-message': isUser, 'ai-message': !isUser }">
    <div class="message-avatar">
      <el-avatar :size="40" :src="avatarUrl" />
    </div>
    <div class="message-content">
      <div class="message-header">
        <span class="message-sender">{{ senderName }}</span>
        <span class="message-time">{{ formatTime(message.timestamp) }}</span>
      </div>
      <div class="message-body">{{ message.content }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import type { Message } from '@/api/ai/ai';

interface Props {
  message: Message;
  isUser: boolean;
}

const props = defineProps<Props>();

const senderName = computed(() => {
  return props.isUser ? '您' : 'AI助手';
});

const avatarUrl = computed(() => {
  return props.isUser 
    ? 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png' 
    : 'https://cube.elemecdn.com/9/c2/f0ee8a3c7c9638a54940382568c9dpng.png';
});

function formatTime(timestamp: number): string {
  const date = new Date(timestamp);
  return date.toLocaleTimeString('zh-CN', {
    hour: '2-digit',
    minute: '2-digit'
  });
}
</script>

<style scoped>
.chat-message {
  display: flex;
  margin-bottom: 16px;
  align-items: flex-start;
}

.user-message {
  flex-direction: row-reverse;
}

.message-avatar {
  margin: 0 12px;
}

.message-content {
  max-width: 70%;
  padding: 12px;
  border-radius: 8px;
  background-color: #f5f5f5;
  position: relative;
}

.user-message .message-content {
  background-color: #e6f7ff;
  border-bottom-right-radius: 2px;
}

.ai-message .message-content {
  background-color: #f0f0f0;
  border-bottom-left-radius: 2px;
}

.message-header {
  display: flex;
  justify-content: space-between;
  margin-bottom: 4px;
  font-size: 12px;
  color: #999;
}

.message-sender {
  font-weight: 500;
}

.message-time {
  font-size: 11px;
}

.message-body {
  font-size: 14px;
  line-height: 1.4;
  word-break: break-word;
}
</style>