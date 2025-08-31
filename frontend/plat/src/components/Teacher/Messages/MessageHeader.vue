<template>
  <div class="message-header">
    <div class="chat-title">
      <img :src="getChatAvatar(chat)" :alt="chat.name" class="title-avatar" />
      <span>{{ chat.name }}</span>
      <el-tag v-if="chat.type === 'group'" size="small" type="info">群聊</el-tag>
    </div>
    <div class="chat-actions">
      <el-button v-if="chat.type === 'group'" type="text" @click="$emit('show-members')">成员</el-button>
      <el-button type="text" @click="$emit('clear-chat')">清空</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Chat } from '@/api/message'

interface Props {
  chat: Chat
}

defineProps<Props>()
defineEmits<{
  'show-members': []
  'clear-chat': []
}>()

const getChatAvatar = (_chat: Chat) => {
  return 'https://picsum.photos/48/48'
}
</script>

<style lang="scss" scoped>
.message-header {
  display: flex;
  justify-content: space-between;
  align-items: center;

  .chat-title {
    display: flex;
    align-items: center;
    gap: 12px;

    .title-avatar {
      width: 32px;
      height: 32px;
      border-radius: 50%;
      object-fit: cover;
    }

    span {
      font-weight: 600;
      font-size: 16px;
    }
  }

  .chat-actions {
    display: flex;
    gap: 16px;
  }
}
</style>