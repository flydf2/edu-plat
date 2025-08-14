<template>
  <div class="message-list" ref="messageListRef">
    <div v-if="messages.length === 0" class="empty-messages">
      <el-empty description="暂无消息，开始聊天吧" />
    </div>
    
    <div
      v-for="message in messages"
      :key="message.id"
      :class="['message-item', message.sender_id === currentUserId ? 'sent' : 'received']"
    >
      <div class="message-content">
        <!-- 文本消息 -->
        <div v-if="message.type === 'text'" class="message-text">{{ message.content }}</div>
        
        <!-- 图片消息 -->
        <div v-else-if="message.type === 'image'" class="message-image">
          <img
            :src="message.content"
            alt="图片消息"
            @click="previewImage(message.content)"
            class="chat-image"
          />
        </div>
        
        <!-- 文件消息 -->
        <div v-else-if="message.type === 'file'" class="message-file">
          <div class="file-card" @click="downloadFile(message.content)">
            <el-icon size="32" class="file-icon"><Document /></el-icon>
            <div class="file-info">
              <div class="file-name">{{ getFileNameFromUrl(message.content) }}</div>
              <div class="file-size">{{ getFileSizeFromUrl(message.content) }}</div>
            </div>
            <el-icon size="20" class="download-icon"><Download /></el-icon>
          </div>
        </div>
        
        <div class="message-time">{{ formatMessageTime(message.created_at) }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick, watch } from 'vue'
import { Document, Download } from '@element-plus/icons-vue'
import { ElImage } from 'element-plus'
import type { Message } from '@/api/message'

interface Props {
  messages: Message[]
  currentUserId: number
}

const props = defineProps<Props>()
const messageListRef = ref<HTMLElement>()

// 滚动到底部
const scrollToBottom = () => {
  nextTick(() => {
    if (messageListRef.value) {
      messageListRef.value.scrollTop = messageListRef.value.scrollHeight
    }
  })
}

// 监听消息变化，自动滚动到底部
watch(() => props.messages, () => {
  scrollToBottom()
}, { deep: true })

onMounted(() => {
  scrollToBottom()
})

const previewImage = (url: string) => {
  ElImage({
    src: url,
    previewSrcList: [url],
    zIndex: 2000
  })
}

const downloadFile = (url: string) => {
  window.open(url, '_blank')
}

const getFileNameFromUrl = (url: string): string => {
  try {
    const decodedUrl = decodeURIComponent(url)
    const filename = decodedUrl.split('/').pop() || '未知文件'
    return filename
  } catch {
    return '未知文件'
  }
}

const getFileSizeFromUrl = (url: string): string => {
  return '未知大小'
}

const formatMessageTime = (time: string) => {
  return new Date(time).toLocaleString()
}
</script>

<style lang="scss" scoped>
.message-list {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
  background-color: #f9fafc;

  .empty-messages {
    text-align: center;
    padding: 60px 0;
  }

  .message-item {
    margin-bottom: 16px;
    display: flex;

    &.sent {
      justify-content: flex-end;

      .message-content {
        background-color: #409eff;
        color: white;
      }
    }

    &.received {
      justify-content: flex-start;

      .message-content {
        background-color: white;
        color: #303133;
        border: 1px solid #e4e7ed;
      }
    }

    .message-content {
      max-width: 70%;
      padding: 12px 16px;
      border-radius: 8px;
      position: relative;

      .message-text {
        word-break: break-word;
        line-height: 1.5;
      }

      .message-image {
        .chat-image {
          max-width: 200px;
          max-height: 200px;
          border-radius: 4px;
          cursor: pointer;
          transition: transform 0.2s;

          &:hover {
            transform: scale(1.05);
          }
        }
      }

      .message-file {
        .file-card {
          display: flex;
          align-items: center;
          gap: 12px;
          padding: 8px;
          cursor: pointer;
          transition: background-color 0.2s;

          &:hover {
            background-color: rgba(0, 0, 0, 0.05);
          }

          .file-icon {
            color: #409eff;
          }

          .file-info {
            flex: 1;

            .file-name {
              font-size: 14px;
              font-weight: 500;
              margin-bottom: 2px;
            }

            .file-size {
              font-size: 12px;
              color: #909399;
            }
          }

          .download-icon {
            color: #409eff;
          }
        }
      }

      .message-time {
        font-size: 12px;
        color: #909399;
        margin-top: 4px;
        text-align: right;
      }
    }
  }
}
</style>