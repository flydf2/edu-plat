<template>
  <div class="chat-list">
    <el-card class="chat-list-card">
      <template #header>
        <div class="card-header">
          <span>聊天列表</span>
          <el-badge :value="totalUnreadCount" class="unread-badge" :hidden="totalUnreadCount === 0">
            <el-button type="primary" size="small" @click="$emit('new-chat')">新建聊天</el-button>
          </el-badge>
        </div>
      </template>
      
      <div class="chat-search">
        <el-input
          v-model="searchQuery"
          placeholder="搜索聊天"
          :prefix-icon="Search"
          clearable
          @input="handleSearch"
        />
      </div>

      <div class="chat-list-content">
        <div
          v-for="chat in filteredChats"
          :key="chat.id"
          :class="['chat-item', { active: currentChatId === chat.id }]"
          @click="selectChat(chat)"
        >
          <div class="chat-avatar">
            <img :src="getChatAvatar(chat)" :alt="chat.name" />
            <div v-if="(chat.unread_count || 0) > 0" class="unread-dot">{{ chat.unread_count || 0 }}</div>
          </div>
          <div class="chat-info">
            <div class="chat-name">{{ chat.name }}</div>
            <div class="chat-last-message">{{ chat.last_message || '暂无消息' }}</div>
            <div class="chat-time">{{ formatChatTime(chat.last_message_time || '') }}</div>
          </div>
        </div>
        
        <div v-if="filteredChats.length === 0" class="empty-chat">
          <el-empty :description="chats.length === 0 ? '暂无聊天' : '未找到匹配聊天'" />
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { Search } from '@element-plus/icons-vue'
import type { Chat } from '@/api/message'

interface Props {
  chats: Chat[]
  currentChatId?: number
  totalUnreadCount: number
}

const props = defineProps<Props>()
const emit = defineEmits<{
  select: [chat: Chat]
  'new-chat': []
  search: [query: string]
}>()

const searchQuery = ref('')

const filteredChats = computed(() => {
  if (!searchQuery.value.trim()) {
    return props.chats
  }
  
  const query = searchQuery.value.toLowerCase()
  return props.chats.filter(chat => 
    chat.name.toLowerCase().includes(query)
  )
})

const selectChat = (chat: Chat) => {
  emit('select', chat)
}

const handleSearch = () => {
  emit('search', searchQuery.value)
}

const getChatAvatar = (_chat: Chat) => {
  return 'https://picsum.photos/48/48'
}

const formatChatTime = (time: string) => {
  if (!time) return ''
  const date = new Date(time)
  const now = new Date()
  const diff = now.getTime() - date.getTime()
  
  if (diff < 60000) return '刚刚'
  if (diff < 3600000) return Math.floor(diff / 60000) + '分钟前'
  if (diff < 86400000) return Math.floor(diff / 3600000) + '小时前'
  return date.toLocaleDateString()
}
</script>

<style lang="scss" scoped>
.chat-list {
  flex: 0 0 300px;
  
  .chat-list-card {
    height: 100%;
    display: flex;
    flex-direction: column;
    
    :deep(.el-card__header) {
      padding: 15px 20px;
    }
    
    :deep(.el-card__body) {
      flex: 1;
      padding: 0;
      display: flex;
      flex-direction: column;
    }
  }

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .chat-search {
    padding: 15px 20px 10px;
    border-bottom: 1px solid #eee;
  }

  .chat-list-content {
    flex: 1;
    overflow-y: auto;
    padding: 10px 0;
  }

  .chat-item {
    display: flex;
    align-items: center;
    padding: 12px 20px;
    cursor: pointer;
    transition: background-color 0.2s;
    border-bottom: 1px solid #f5f5f5;

    &:hover {
      background-color: #f5f7fa;
    }

    &.active {
      background-color: #ecf5ff;
    }

    .chat-avatar {
      position: relative;
      margin-right: 12px;

      img {
        width: 48px;
        height: 48px;
        border-radius: 50%;
        object-fit: cover;
      }

      .unread-dot {
        position: absolute;
        top: -5px;
        right: -5px;
        background-color: #f56c6c;
        color: white;
        border-radius: 50%;
        width: 20px;
        height: 20px;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 12px;
        font-weight: bold;
      }
    }

    .chat-info {
      flex: 1;
      min-width: 0;

      .chat-name {
        font-weight: 600;
        margin-bottom: 4px;
        color: #303133;
      }

      .chat-last-message {
        font-size: 13px;
        color: #909399;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
      }

      .chat-time {
        font-size: 12px;
        color: #c0c4cc;
        margin-top: 2px;
      }
    }
  }

  .empty-chat {
    padding: 40px 20px;
    text-align: center;
  }
}
</style>