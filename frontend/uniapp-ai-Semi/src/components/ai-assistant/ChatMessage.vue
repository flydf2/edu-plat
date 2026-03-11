<template>
  <div class="chat-message" :class="{ 'user-message': isUser, 'ai-message': !isUser, 'reasoning-message': !isUser && message.messageType === 'REASONING' }">
    <div class="message-avatar">
      <el-avatar :size="40" :src="avatarUrl" />
    </div>
    <div class="message-content" ref="messageContentRef">
      <div class="message-header">
        <span class="message-sender">{{ senderName }}</span>
        <div class="message-time-status">
          <span class="message-time">{{ formatTime(message.timestamp) }}</span>
          <span v-if="isUser" class="message-status" :class="message.status">
            <el-icon v-if="message.status === 'sending'" class="is-loading"><Loading /></el-icon>
            <el-icon v-else-if="message.status === 'sent'" class="status-sent"><Check /></el-icon>
            <el-icon v-else-if="message.status === 'failed'" class="status-failed"><Warning /></el-icon>
          </span>
        </div>
      </div>
      <div class="message-body" v-if="isUser">{{ message.content }}</div>
      <div class="message-body markdown-content" v-else v-html="renderedContent"></div>
      <div v-if="isUser && message.status === 'failed'" class="message-actions">
        <el-button size="small" type="primary" link @click="$emit('retry', message.id)">
          重新发送
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted, nextTick } from 'vue';
import { marked } from 'marked';
import DOMPurify from 'dompurify';
import type { Message } from '@/api/ai/ai';
import { Loading, Check, Warning } from '@element-plus/icons-vue';

interface Props {
  message: Message;
  isUser: boolean;
}

const props = defineProps<Props>();
const emit = defineEmits<{
  (e: 'retry', messageId: string): void;
}>();

const messageContentRef = ref<HTMLElement | null>(null);

// 滚动到底部
function scrollToBottom() {
  nextTick(() => {
    if (messageContentRef.value) {
      messageContentRef.value.scrollTop = messageContentRef.value.scrollHeight;
    }
  });
}

// 监听消息内容变化，自动滚动到底部
watch(() => props.message.content, () => {
  if (!props.isUser && props.message.messageType === 'REASONING') {
    scrollToBottom();
  }
}, { deep: true });

// 组件挂载后滚动到底部
onMounted(() => {
  if (!props.isUser && props.message.messageType === 'REASONING') {
    scrollToBottom();
  }
});

const senderName = computed(() => {
  return props.isUser ? '您' : 'AI助手';
});

const avatarUrl = computed(() => {
  return props.isUser 
    ? 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png' 
    : 'https://cube.elemecdn.com/9/c2/f0ee8a3c7c9638a54940382568c9dpng.png';
});

const renderedContent = computed(() => {
  if (props.isUser) {
    return props.message.content;
  }
  try {
    marked.setOptions({
      breaks: true,
      gfm: true
    });
    const html = marked.parse(props.message.content);
    if (typeof html === 'string') {
      return DOMPurify.sanitize(html);
    } else {
      return DOMPurify.sanitize('');
    }
  } catch (error) {
    console.error('Markdown parsing error:', error);
    return props.message.content;
  }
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

.reasoning-message .message-content {
  background-color: #f5f7fa;
  border-left: 3px solid #1890ff;
  font-style: italic;
  opacity: 0.8;
  max-height: 200px;
  overflow-y: auto;
  overflow-x: hidden;
  display: flex;
  flex-direction: column;
}

.reasoning-message .message-body {
  flex: 1;
  overflow-y: auto;
}

/* 滚动条样式 */
.reasoning-message .message-content::-webkit-scrollbar {
  width: 6px;
}

.reasoning-message .message-content::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.reasoning-message .message-content::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.reasoning-message .message-content::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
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

.message-time-status {
  display: flex;
  align-items: center;
  gap: 4px;
}

.message-time {
  font-size: 11px;
}

.message-status {
  display: flex;
  align-items: center;
}

.message-status.sending {
  color: #faad14;
}

.message-status.sent {
  color: #52c41a;
}

.message-status.failed {
  color: #f5222d;
}

.message-status .el-icon {
  font-size: 12px;
}

.message-actions {
  margin-top: 8px;
  display: flex;
  justify-content: flex-end;
}

.message-body {
  font-size: 14px;
  line-height: 1.4;
  word-break: break-word;
}

.markdown-content {
  line-height: 1.6;
}

.markdown-content :deep(h1),
.markdown-content :deep(h2),
.markdown-content :deep(h3),
.markdown-content :deep(h4),
.markdown-content :deep(h5),
.markdown-content :deep(h6) {
  margin-top: 1em;
  margin-bottom: 0.5em;
  font-weight: 600;
}

.markdown-content :deep(p) {
  margin: 0.5em 0;
}

.markdown-content :deep(ul),
.markdown-content :deep(ol) {
  margin: 0.5em 0;
  padding-left: 1.5em;
}

.markdown-content :deep(li) {
  margin: 0.25em 0;
}

.markdown-content :deep(code) {
  background-color: #f5f5f5;
  padding: 2px 4px;
  border-radius: 3px;
  font-family: 'Courier New', monospace;
  font-size: 0.9em;
}

.markdown-content :deep(pre) {
  background-color: #f5f5f5;
  padding: 12px;
  border-radius: 4px;
  overflow-x: auto;
  margin: 0.5em 0;
}

.markdown-content :deep(pre code) {
  background-color: transparent;
  padding: 0;
}

.markdown-content :deep(blockquote) {
  border-left: 4px solid #ddd;
  padding-left: 12px;
  margin: 0.5em 0;
  color: #666;
}

.markdown-content :deep(a) {
  color: #1890ff;
  text-decoration: none;
}

.markdown-content :deep(a:hover) {
  text-decoration: underline;
}

.markdown-content :deep(strong) {
  font-weight: 600;
}

.markdown-content :deep(em) {
  font-style: italic;
}
</style>
