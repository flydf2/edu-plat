<template>
  <div class="messages">
    <h1>消息中心</h1>
    <div class="filter-bar">
      <select v-model="typeFilter" class="filter-select">
        <option value="">全部类型</option>
        <option value="system">系统消息</option>
        <option value="course">课程消息</option>
        <option value="task">任务消息</option>
        <option value="order">订单消息</option>
      </select>
      <select v-model="readFilter" class="filter-select">
        <option value="">全部状态</option>
        <option value="true">已读</option>
        <option value="false">未读</option>
      </select>
      <button class="btn btn-default" @click="markAllAsRead">全部标记已读</button>
    </div>
    <div class="message-list">
      <div v-for="message in filteredMessages" :key="message.id" class="message-item" :class="{ unread: !message.is_read }">
        <div class="message-header">
          <h3 class="message-title">{{ message.title }}</h3>
          <span class="message-time">{{ message.created_at }}</span>
        </div>
        <div class="message-content">
          <p>{{ message.content }}</p>
        </div>
        <div class="message-actions">
          <button v-if="!message.is_read" class="btn btn-sm btn-primary" @click="markAsRead(message.id)">标记已读</button>
          <button class="btn btn-sm btn-default" @click="deleteMessage(message.id)">删除</button>
        </div>
      </div>
    </div>
    <div v-if="filteredMessages.length === 0" class="empty-state">
      <p>暂无消息</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { messageApi } from '../../api/message'

// 数据类型定义
interface Message {
  id: number
  type: string
  title: string
  content: string
  is_read: boolean
  created_at: string
}

const typeFilter = ref('')
const readFilter = ref('')
const loading = ref(false)
const error = ref('')

const messages = ref<Message[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

const filteredMessages = computed(() => {
  return messages.value.filter(message => {
    const typeMatch = !typeFilter.value || message.type === typeFilter.value
    const readMatch = !readFilter.value || message.is_read.toString() === readFilter.value
    return typeMatch && readMatch
  })
})

const markAsRead = async (messageId: number) => {
  try {
    await messageApi.markAsRead(messageId)
    const message = messages.value.find(m => m.id === messageId)
    if (message) {
      message.is_read = true
    }
  } catch (err) {
    console.error('标记消息已读失败:', err)
  }
}

const markAllAsRead = async () => {
  try {
    await messageApi.markAllAsRead()
    messages.value.forEach(message => {
      message.is_read = true
    })
  } catch (err) {
    console.error('标记所有消息已读失败:', err)
  }
}

const deleteMessage = async (messageId: number) => {
  try {
    await messageApi.deleteMessage(messageId)
    const index = messages.value.findIndex(m => m.id === messageId)
    if (index !== -1) {
      messages.value.splice(index, 1)
    }
  } catch (err) {
    console.error('删除消息失败:', err)
  }
}

const fetchMessages = async () => {
  loading.value = true
  error.value = ''
  try {
    const response = await messageApi.getMessageList({
      page: currentPage.value,
      pageSize: pageSize.value,
      type: typeFilter.value || undefined,
      read: readFilter.value ? readFilter.value === 'true' : undefined
    })
    if (response && response.data) {
      messages.value = response.data.list || []
      total.value = response.data.total || 0
    }
  } catch (err) {
    console.error('获取消息列表失败:', err)
    error.value = '获取消息列表失败'
    // 使用备用数据
    messages.value = [
      {
        id: 1,
        type: 'system',
        title: '系统通知',
        content: '欢迎使用学生端系统，祝您学习愉快！',
        read: false,
        createdAt: '2024-12-01 10:00:00'
      },
      {
        id: 2,
        type: 'course',
        title: '课程更新',
        content: '您的课程《人工智能基础》已更新新的章节，请及时学习。',
        read: true,
        createdAt: '2024-11-30 14:30:00'
      },
      {
        id: 3,
        type: 'task',
        title: '任务提醒',
        content: '您的任务《编程作业》即将到期，请及时完成。',
        read: false,
        createdAt: '2024-11-29 09:00:00'
      },
      {
        id: 4,
        type: 'order',
        title: '订单支付成功',
        content: '您的订单 #202412010001 支付成功，感谢您的购买！',
        read: true,
        createdAt: '2024-12-01 10:05:00'
      }
    ]
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchMessages()
})
</script>

<style scoped>
.messages {
  padding: 20px 0;
}

.filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.filter-select {
  padding: 10px 15px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  min-width: 120px;
}

.filter-select:focus {
  outline: none;
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

.btn {
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.btn-sm {
  padding: 4px 12px;
  font-size: 12px;
}

.btn-primary {
  background-color: #409eff;
  color: #fff;
}

.btn-primary:hover {
  background-color: #66b1ff;
}

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
}

.message-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.message-item {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  padding: 16px;
  transition: all 0.3s ease;
  border-left: 4px solid #e4e7ed;
}

.message-item:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.message-item.unread {
  border-left-color: #409eff;
  background-color: #f0f9ff;
}

.message-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 8px;
}

.message-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  margin: 0;
  flex: 1;
  margin-right: 12px;
}

.message-time {
  font-size: 12px;
  color: #909399;
  flex-shrink: 0;
}

.message-content {
  margin-bottom: 12px;
}

.message-content p {
  font-size: 14px;
  color: #606266;
  margin: 0;
  line-height: 1.5;
}

.message-actions {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}

.empty-state {
  padding: 60px 20px;
  text-align: center;
  color: #909399;
  font-size: 14px;
}

@media (max-width: 768px) {
  .filter-bar {
    flex-direction: column;
  }
  
  .filter-select {
    width: 100%;
  }
  
  .message-actions {
    flex-direction: column;
  }
  
  .btn {
    width: 100%;
  }
  
  .message-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
  }
  
  .message-time {
    align-self: flex-end;
  }
}
</style>
