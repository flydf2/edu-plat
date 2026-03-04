<template>
  <div class="message-input-container">
    <el-input
      v-model="inputMessage"
      type="textarea"
      :rows="2"
      :placeholder="placeholder"
      @keyup.enter.exact="handleEnterKey"
      @keyup.enter.shift="handleShiftEnterKey"
      resize="none"
    />
    <el-button
      type="primary"
      :disabled="!inputMessage.trim() || isLoading"
      @click="sendMessage"
      :loading="isLoading"
    >
      发送
    </el-button>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';

interface Props {
  placeholder?: string;
  isLoading?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  placeholder: '请输入消息...',
  isLoading: false
});

const emit = defineEmits<{
  (e: 'message-send', message: string): void;
}>();

const inputMessage = ref('');

function sendMessage() {
  const message = inputMessage.value.trim();
  console.log('MessageInput sendMessage called:', message, 'isLoading:', props.isLoading);
  if (message && !props.isLoading) {
    console.log('Emitting message-send event:', message);
    emit('message-send', message);
    inputMessage.value = '';
  }
}

function handleEnterKey() {
  sendMessage();
}

function handleShiftEnterKey() {
  // Shift + Enter 插入换行
  inputMessage.value += '\n';
}
</script>

<style scoped>
.message-input-container {
  display: flex;
  gap: 12px;
  padding: 16px;
  background-color: #fff;
  border-top: 1px solid #e8e8e8;
  align-items: flex-end;
}

:deep(.el-textarea) {
  flex: 1;
  min-height: 80px;
}

:deep(.el-textarea__inner) {
  border-radius: 8px;
  resize: none;
}

.el-button {
  align-self: flex-end;
  margin-bottom: 4px;
}
</style>