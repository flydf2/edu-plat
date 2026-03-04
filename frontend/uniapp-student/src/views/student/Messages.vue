<template>
  <div class="messages">
    <h1>消息中心</h1>
    
    <!-- 平台通知 -->
    <div class="notifications-tab">
      <div class="filter-bar">
        <div class="filter-tags">
          <span class="filter-label">通知类型：</span>
          <div class="tag-group">
            <span 
              :class="['filter-tag', { active: typeFilter === '' }]"
              @click="typeFilter = ''"
            >
              全部
            </span>
            <span 
              :class="['filter-tag', { active: typeFilter === 'system' }]"
              @click="typeFilter = 'system'"
            >
              系统
            </span>
            <span 
              :class="['filter-tag', { active: typeFilter === 'course' }]"
              @click="typeFilter = 'course'"
            >
              课程
            </span>
            <span 
              :class="['filter-tag', { active: typeFilter === 'task' }]"
              @click="typeFilter = 'task'"
            >
              任务
            </span>
            <span 
              :class="['filter-tag', { active: typeFilter === 'order' }]"
              @click="typeFilter = 'order'"
            >
              订单
            </span>
          </div>
        </div>
        <div class="filter-tags">
          <span class="filter-label">阅读状态：</span>
          <div class="tag-group">
            <span 
              :class="['filter-tag', { active: readFilter === '' }]"
              @click="readFilter = ''"
            >
              全部
            </span>
            <span 
              :class="['filter-tag', { active: readFilter === 'true' }]"
              @click="readFilter = 'true'"
            >
              已读
            </span>
            <span 
              :class="['filter-tag', { active: readFilter === 'false' }]"
              @click="readFilter = 'false'"
            >
              未读
            </span>
          </div>
        </div>
        <div class="filter-actions">
          <button class="btn btn-default" @click="markAllAsRead">全部标记已读</button>
          <button v-if="selectedMessages.length > 0" class="btn btn-danger" @click="batchDeleteMessages">批量删除</button>
        </div>
      </div>
      <div class="message-list">
        <div v-for="message in filteredMessages" :key="message.id" class="message-item" :class="{ unread: !message.is_read, selected: selectedMessages.includes(message.id) }">
          <div class="message-checkbox">
            <input type="checkbox" v-model="selectedMessages" :value="message.id">
          </div>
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
        <div class="empty-icon">📧</div>
        <h3>暂无消息</h3>
        <p>未找到符合条件的消息</p>
        <button class="btn btn-primary" @click="resetSearch">重置搜索</button>
      </div>
      
      <!-- 分页 -->
      <div v-if="!loading && !error && total > 0" class="pagination">
        <button 
          class="page-btn" 
          :disabled="currentPage === 1" 
          @click="changePage(currentPage - 1)"
        >
          上一页
        </button>
        
        <!-- 页码列表 -->
        <div class="page-numbers">
          <button 
            v-for="page in pageNumbers" 
            :key="page"
            class="page-number-btn"
            :class="{ active: page === currentPage }"
            @click="changePage(page)"
          >
            {{ page }}
          </button>
        </div>
        
        <button 
          class="page-btn" 
          :disabled="currentPage === totalPages" 
          @click="changePage(currentPage + 1)"
        >
          下一页
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { messageApi } from '../../api/message'
import type { Message } from '../../api/message'
import { ElMessage } from 'element-plus'

// 平台通知相关状态
const typeFilter = ref('')
const readFilter = ref('')
const loading = ref(false)
const error = ref('')
const selectedMessages = ref<number[]>([])
const messages = ref<Message[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 计算属性 - 分页
const totalPages = computed(() => {
  return Math.ceil(total.value / pageSize.value)
})

// 生成页码列表
const pageNumbers = computed(() => {
  const pages = []
  const total = totalPages.value
  const current = currentPage.value
  
  let start = Math.max(1, current - 2)
  let end = Math.min(total, start + 4)
  
  if (end - start < 4) {
    start = Math.max(1, end - 4)
  }
  
  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  
  return pages
})

// 过滤通知消息
const filteredMessages = computed(() => {
  return messages.value.filter(message => {
    const typeMatch = !typeFilter.value || message.type === typeFilter.value
    const readMatch = !readFilter.value || message.is_read.toString() === readFilter.value
    return typeMatch && readMatch
  })
})

// 平台通知相关方法
const markAsRead = async (messageId: number) => {
  loading.value = true
  try {
    await messageApi.markAsRead(messageId)
    const message = messages.value.find(m => m.id === messageId)
    if (message) {
      message.is_read = true
    }
  } catch (err) {
    console.error('标记消息已读失败:', err)
    ElMessage.error('标记消息已读失败，请稍后重试')
  } finally {
    loading.value = false
  }
}

const markAllAsRead = async () => {
  loading.value = true
  try {
    await messageApi.markAllAsRead()
    messages.value.forEach(message => {
      message.is_read = true
    })
    ElMessage.success('所有消息已标记为已读')
  } catch (err) {
    console.error('标记所有消息已读失败:', err)
    ElMessage.error('标记所有消息已读失败，请稍后重试')
  } finally {
    loading.value = false
  }
}

const deleteMessage = async (messageId: number) => {
  loading.value = true
  try {
    await messageApi.deleteMessage(messageId)
    const index = messages.value.findIndex(m => m.id === messageId)
    if (index !== -1) {
      messages.value.splice(index, 1)
    }
    // 从选中列表中移除
    const selectedIndex = selectedMessages.value.indexOf(messageId)
    if (selectedIndex !== -1) {
      selectedMessages.value.splice(selectedIndex, 1)
    }
    ElMessage.success('消息已删除')
  } catch (err) {
    console.error('删除消息失败:', err)
    ElMessage.error('删除消息失败，请稍后重试')
  } finally {
    loading.value = false
  }
}

const batchDeleteMessages = async () => {
  if (selectedMessages.value.length === 0) return
  
  loading.value = true
  try {
    await messageApi.batchDeleteMessages(selectedMessages.value)
    // 从列表中移除删除的消息
    messages.value = messages.value.filter(message => !selectedMessages.value.includes(message.id))
    // 清空选中列表
    selectedMessages.value = []
    ElMessage.success('选中消息已删除')
  } catch (err) {
    console.error('批量删除消息失败:', err)
    ElMessage.error('批量删除消息失败，请稍后重试')
  } finally {
    loading.value = false
  }
}

const resetSearch = () => {
  typeFilter.value = ''
  readFilter.value = ''
  currentPage.value = 1
  selectedMessages.value = []
  fetchMessages()
}

const changePage = (page: number) => {
  currentPage.value = page
  selectedMessages.value = []
  fetchMessages()
}

const fetchMessages = async () => {
  loading.value = true
  error.value = ''
  try {
    const response = await messageApi.getMessageList({
      page: currentPage.value,
      pageSize: pageSize.value,
      type: typeFilter.value || undefined,
      is_read: readFilter.value ? readFilter.value === 'true' : undefined
    })
    if (response && response.data) {
      messages.value = response.data.list || []
      total.value = response.data.total || 0
    }
  } catch (err) {
    console.error('获取消息列表失败:', err)
    error.value = '获取消息列表失败，请稍后重试'
    ElMessage.error('获取消息列表失败，请稍后重试')
    // 使用备用数据
    messages.value = [
      {
        id: 1,
        type: 'system',
        title: '系统通知',
        content: '欢迎使用学生端系统，祝您学习愉快！',
        is_read: false,
        created_at: '2024-12-01 10:00:00'
      },
      {
        id: 2,
        type: 'course',
        title: '课程更新',
        content: '您的课程《人工智能基础》已更新新的章节，请及时学习。',
        is_read: true,
        created_at: '2024-11-30 14:30:00'
      },
      {
        id: 3,
        type: 'task',
        title: '任务提醒',
        content: '您的任务《编程作业》即将到期，请及时完成。',
        is_read: false,
        created_at: '2024-11-29 09:00:00'
      },
      {
        id: 4,
        type: 'order',
        title: '订单支付成功',
        content: '您的订单 #202412010001 支付成功，感谢您的购买！',
        is_read: true,
        created_at: '2024-12-01 10:05:00'
      }
    ]
    total.value = messages.value.length
  } finally {
    loading.value = false
  }
}

// 初始化
onMounted(() => {
  fetchMessages()
})
</script>

<style scoped>
.messages {
  padding: 20px 0;
}

/* 标签页样式 */
.tab-bar {
  display: flex;
  gap: 2px;
  margin-bottom: 20px;
  border-bottom: 1px solid #e4e7ed;
}

.tab-btn {
  padding: 10px 20px;
  background-color: #f5f7fa;
  border: 1px solid #e4e7ed;
  border-bottom: none;
  border-radius: 4px 4px 0 0;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.tab-btn:hover {
  background-color: #ecf5ff;
  color: #409eff;
}

.tab-btn.active {
  background-color: #fff;
  color: #409eff;
  border-color: #409eff;
  border-bottom-color: #fff;
}

/* 平台通知样式 */
.notifications-tab {
  /* 保持原有样式 */
}

.filter-bar {
  display: flex;
  gap: 16px;
  margin-bottom: 20px;
  flex-wrap: wrap;
  align-items: center;
}

.filter-tags {
  display: flex;
  align-items: center;
  gap: 8px;
}

.filter-label {
  font-size: 14px;
  font-weight: 500;
  color: #606266;
  white-space: nowrap;
}

.tag-group {
  display: flex;
  gap: 6px;
}

.filter-tag {
  padding: 6px 12px;
  border: 1px solid #dcdfe6;
  border-radius: 16px;
  font-size: 14px;
  color: #606266;
  cursor: pointer;
  transition: all 0.3s ease;
  white-space: nowrap;
}

.filter-tag:hover {
  border-color: #409eff;
  color: #409eff;
}

.filter-tag.active {
  background-color: #409eff;
  color: #fff;
  border-color: #409eff;
}

.filter-actions {
  display: flex;
  gap: 10px;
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

.btn-danger {
  background-color: #f56c6c;
  color: #fff;
  border: none;
}

.btn-danger:hover {
  background-color: #f78989;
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
  position: relative;
  display: flex;
  flex-direction: column;
}

.message-item:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.message-item.unread {
  border-left-color: #409eff;
  background-color: #f0f9ff;
}

.message-item.selected {
  background-color: #ecf5ff;
  border-left-color: #66b1ff;
}

.message-checkbox {
  position: absolute;
  top: 16px;
  left: 16px;
  transform: scale(1.2);
  margin-right: 12px;
}

.message-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 8px;
  padding-left: 30px;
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

.empty-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 15px;
  margin-top: 30px;
  padding-top: 20px;
  border-top: 1px solid #ebeef5;
}

.page-btn {
  padding: 6px 12px;
  background-color: #fff;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.page-btn:hover:not(:disabled) {
  border-color: #409eff;
  color: #409eff;
}

.page-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.page-numbers {
  display: flex;
  gap: 8px;
}

.page-number-btn {
  padding: 6px 12px;
  background-color: #fff;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.page-number-btn:hover {
  border-color: #409eff;
  color: #409eff;
}

.page-number-btn.active {
  background-color: #409eff;
  color: #fff;
  border-color: #409eff;
}

.page-number-btn.active:hover {
  background-color: #66b1ff;
  border-color: #66b1ff;
}

/* 响应式调整 */
@media (max-width: 768px) {
  .filter-bar {
    flex-direction: column;
    align-items: flex-start;
  }
  
  .message-actions {
    flex-direction: column;
    width: 100%;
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
  
  .page-numbers {
    flex-wrap: wrap;
    justify-content: center;
  }
  
  .page-number-btn {
    flex: 1;
    min-width: 30px;
  }
}
</style>
