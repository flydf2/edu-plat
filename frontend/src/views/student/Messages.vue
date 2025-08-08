<template>
  <div class="student-messages">
    <!-- 头部 -->
    <div class="messages-header">
      <h2>消息中心</h2>
      <p class="subtitle">查看您的所有消息和通知</p>
    </div>

    <!-- 消息筛选和操作 -->
    <div class="message-controls">
      <div class="filter-tabs">
        <el-tabs v-model="activeTab" @tab-change="handleTabChange">
          <el-tab-pane label="全部消息" name="all" />
          <el-tab-pane label="系统通知" name="system" />
          <el-tab-pane label="课程消息" name="course" />
          <el-tab-pane label="订单消息" name="order" />
        </el-tabs>
      </div>
      
      <div class="message-actions">
        <el-button @click="markAllAsRead" :disabled="!hasUnreadMessages">
          标记全部已读
        </el-button>
        <el-button @click="deleteSelected" :disabled="selectedMessages.length === 0">
          删除选中
        </el-button>
      </div>
    </div>

    <!-- 消息列表 -->
    <div class="message-list">
      <el-card v-if="filteredMessages.length === 0" class="empty-state">
        <div class="empty-content">
          <el-icon size="64" color="#C0C4CC"><Message /></el-icon>
          <p>暂无消息</p>
        </div>
      </el-card>
      
      <div v-else class="message-items">
        <div
          v-for="message in filteredMessages"
          :key="message.id"
          class="message-item"
          :class="{ 'unread': !message.isRead, 'selected': selectedMessages.includes(message.id) }"
          @click="toggleMessage(message.id)"
        >
          <div class="message-checkbox">
            <el-checkbox 
              :model-value="selectedMessages.includes(message.id)"
              @change="(checked) => toggleSelection(message.id, checked)"
              @click.stop
            />
          </div>
          
          <div class="message-icon">
            <el-icon :color="getMessageIconColor(message.type)">
              <component :is="getMessageIcon(message.type)" />
            </el-icon>
          </div>
          
          <div class="message-content">
            <div class="message-header">
              <h4>{{ message.title }}</h4>
              <div class="message-meta">
                <el-tag :type="getMessageTagType(message.type)" size="small">
                  {{ getMessageTypeText(message.type) }}
                </el-tag>
                <span class="message-time">{{ formatTime(message.createdAt) }}</span>
              </div>
            </div>
            
            <p class="message-summary">{{ message.content }}</p>
            
            <div class="message-actions-inline" v-if="message.isExpanded">
              <div class="full-content" v-html="message.fullContent"></div>
              <div class="action-buttons">
                <el-button 
                  v-if="message.actionUrl" 
                  size="small" 
                  type="primary"
                  @click.stop="handleAction(message)"
                >
                  {{ message.actionText || '查看详情' }}
                </el-button>
                <el-button 
                  size="small" 
                  @click.stop="markAsRead(message.id)"
                  v-if="!message.isRead"
                >
                  标记已读
                </el-button>
                <el-button 
                  size="small" 
                  type="danger" 
                  @click.stop="deleteMessage(message.id)"
                >
                  删除
                </el-button>
              </div>
            </div>
          </div>
          
          <div class="message-status">
            <el-badge v-if="!message.isRead" is-dot type="primary" />
          </div>
        </div>
      </div>
    </div>

    <!-- 分页 -->
    <div class="pagination-container" v-if="filteredMessages.length > 0">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :page-sizes="[10, 20, 50]"
        :total="totalMessages"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Bell, Reading, ShoppingCart, Warning, Info } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

export default {
  name: 'StudentMessages',
  components: {
    Message,
    Bell,
    Reading,
    ShoppingCart,
    Warning,
    Info
  },
  setup() {
    const router = useRouter()
    const activeTab = ref('all')
    const selectedMessages = ref([])
    const currentPage = ref(1)
    const pageSize = ref(20)
    
    // 模拟消息数据
    const messages = ref([
      {
        id: 1,
        type: 'system',
        title: '系统维护通知',
        content: '系统将于今晚22:00-24:00进行维护，期间可能无法正常使用...',
        fullContent: '系统将于今晚22:00-24:00进行维护，期间可能无法正常使用。维护内容包括数据库优化、功能升级等。给您带来的不便，敬请谅解。',
        isRead: false,
        createdAt: '2024-01-15 14:30:00',
        actionUrl: null,
        actionText: null,
        isExpanded: false
      },
      {
        id: 2,
        type: 'course',
        title: '新课程上线通知',
        content: '您关注的李老师发布了新课程《高等数学进阶》...',
        fullContent: '您关注的李老师发布了新课程《高等数学进阶》，课程包含微积分、线性代数等内容，适合高三学生学习。',
        isRead: true,
        createdAt: '2024-01-14 10:15:00',
        actionUrl: '/student/courses/123',
        actionText: '查看课程',
        isExpanded: false
      },
      {
        id: 3,
        type: 'order',
        title: '订单支付成功',
        content: '您的订单 #2024011501 支付成功，可以开始学习了...',
        fullContent: '您的订单 #2024011501 支付成功，金额：¥299.00。课程《物理力学基础》已开通，您可以立即开始学习。',
        isRead: false,
        createdAt: '2024-01-13 16:45:00',
        actionUrl: '/student/orders/2024011501',
        actionText: '查看订单',
        isExpanded: false
      }
    ])
    
    // 计算属性
    const filteredMessages = computed(() => {
      let filtered = messages.value
      if (activeTab.value !== 'all') {
        filtered = messages.value.filter(msg => msg.type === activeTab.value)
      }
      
      // 分页处理
      const start = (currentPage.value - 1) * pageSize.value
      const end = start + pageSize.value
      return filtered.slice(start, end)
    })
    
    const totalMessages = computed(() => {
      if (activeTab.value === 'all') return messages.value.length
      return messages.value.filter(msg => msg.type === activeTab.value).length
    })
    
    const hasUnreadMessages = computed(() => {
      return messages.value.some(msg => !msg.isRead)
    })
    
    // 方法
    const getMessageIcon = (type) => {
      const iconMap = {
        system: Bell,
        course: Reading,
        order: ShoppingCart,
        warning: Warning,
        info: Info
      }
      return iconMap[type] || Info
    }
    
    const getMessageIconColor = (type) => {
      const colorMap = {
        system: '#409EFF',
        course: '#67C23A',
        order: '#E6A23C',
        warning: '#F56C6C',
        info: '#909399'
      }
      return colorMap[type] || '#909399'
    }
    
    const getMessageTagType = (type) => {
      const tagMap = {
        system: 'info',
        course: 'success',
        order: 'warning',
        warning: 'danger'
      }
      return tagMap[type] || 'info'
    }
    
    const getMessageTypeText = (type) => {
      const textMap = {
        system: '系统通知',
        course: '课程消息',
        order: '订单消息',
        warning: '警告消息'
      }
      return textMap[type] || '未知类型'
    }
    
    const formatTime = (timeStr) => {
      const date = new Date(timeStr)
      const now = new Date()
      const diff = now.getTime() - date.getTime()
      
      if (diff < 60000) return '刚刚'
      if (diff < 3600000) return `${Math.floor(diff / 60000)}分钟前`
      if (diff < 86400000) return `${Math.floor(diff / 3600000)}小时前`
      if (diff < 604800000) return `${Math.floor(diff / 86400000)}天前`
      
      return date.toLocaleDateString()
    }
    
    const toggleMessage = (messageId) => {
      const message = messages.value.find(msg => msg.id === messageId)
      if (message) {
        message.isExpanded = !message.isExpanded
      }
    }
    
    const toggleSelection = (messageId, checked) => {
      if (checked) {
        if (!selectedMessages.value.includes(messageId)) {
          selectedMessages.value.push(messageId)
        }
      } else {
        const index = selectedMessages.value.indexOf(messageId)
        if (index > -1) {
          selectedMessages.value.splice(index, 1)
        }
      }
    }
    
    const markAsRead = (messageId) => {
      const message = messages.value.find(msg => msg.id === messageId)
      if (message) {
        message.isRead = true
        ElMessage.success('已标记为已读')
      }
    }
    
    const markAllAsRead = () => {
      messages.value.forEach(msg => {
        msg.isRead = true
      })
      ElMessage.success('所有消息已标记为已读')
    }
    
    const deleteMessage = (messageId) => {
      const index = messages.value.findIndex(msg => msg.id === messageId)
      if (index > -1) {
        messages.value.splice(index, 1)
        ElMessage.success('消息已删除')
      }
    }
    
    const deleteSelected = () => {
      if (selectedMessages.value.length === 0) return
      
      selectedMessages.value.forEach(messageId => {
        const index = messages.value.findIndex(msg => msg.id === messageId)
        if (index > -1) {
          messages.value.splice(index, 1)
        }
      })
      
      selectedMessages.value = []
      ElMessage.success(`已删除 ${selectedMessages.value.length} 条消息`)
    }
    
    const handleAction = (message) => {
      if (message.actionUrl) {
        router.push(message.actionUrl)
      }
    }
    
    const handleTabChange = (tabName) => {
      currentPage.value = 1
    }
    
    const handleSizeChange = (newSize) => {
      pageSize.value = newSize
      currentPage.value = 1
    }
    
    const handleCurrentChange = (newPage) => {
      currentPage.value = newPage
    }
    
    return {
      activeTab,
      selectedMessages,
      currentPage,
      pageSize,
      messages,
      filteredMessages,
      totalMessages,
      hasUnreadMessages,
      getMessageIcon,
      getMessageIconColor,
      getMessageTagType,
      getMessageTypeText,
      formatTime,
      toggleMessage,
      toggleSelection,
      markAsRead,
      markAllAsRead,
      deleteMessage,
      deleteSelected,
      handleAction,
      handleTabChange,
      handleSizeChange,
      handleCurrentChange
    }
  }
}
</script>

<style scoped>
.student-messages {
  padding: 20px;
}

.messages-header {
  margin-bottom: 30px;
}

.messages-header h2 {
  margin: 0 0 8px 0;
  color: #303133;
  font-size: 24px;
}

.subtitle {
  margin: 0;
  color: #909399;
  font-size: 14px;
}

.message-controls {
  margin-bottom: 20px;
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
}

.filter-tabs {
  flex: 1;
}

.message-actions {
  display: flex;
  gap: 10px;
}

.empty-state {
  text-align: center;
  padding: 40px;
}

.empty-content p {
  margin: 16px 0 0 0;
  color: #909399;
  font-size: 14px;
}

.message-items {
  space-y: 10px;
}

.message-item {
  display: flex;
  align-items: flex-start;
  padding: 20px;
  background: white;
  border: 1px solid #EBEEF5;
  border-radius: 8px;
  margin-bottom: 10px;
  cursor: pointer;
  transition: all 0.3s;
}

.message-item:hover {
  border-color: #409EFF;
  box-shadow: 0 4px 8px rgba(64, 158, 255, 0.1);
}

.message-item.unread {
  border-left: 4px solid #409EFF;
  background: #F8FEFF;
}

.message-item.selected {
  background: #F0F9FF;
  border-color: #409EFF;
}

.message-checkbox {
  margin-right: 15px;
  display: flex;
  align-items: center;
}

.message-icon {
  margin-right: 15px;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: #F5F7FA;
}

.message-content {
  flex: 1;
}

.message-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 8px;
}

.message-header h4 {
  margin: 0;
  color: #303133;
  font-size: 16px;
  font-weight: 600;
}

.message-meta {
  display: flex;
  align-items: center;
  gap: 10px;
}

.message-time {
  color: #909399;
  font-size: 12px;
}

.message-summary {
  margin: 0 0 10px 0;
  color: #606266;
  font-size: 14px;
  line-height: 1.5;
}

.message-actions-inline {
  margin-top: 15px;
  padding-top: 15px;
  border-top: 1px solid #EBEEF5;
}

.full-content {
  margin-bottom: 15px;
  color: #606266;
  font-size: 14px;
  line-height: 1.6;
}

.action-buttons {
  display: flex;
  gap: 10px;
}

.message-status {
  margin-left: 15px;
  display: flex;
  align-items: center;
}

.pagination-container {
  margin-top: 30px;
  display: flex;
  justify-content: center;
}

@media (max-width: 768px) {
  .message-controls {
    flex-direction: column;
    gap: 15px;
  }
  
  .message-item {
    flex-direction: column;
    text-align: left;
  }
  
  .message-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
  
  .action-buttons {
    flex-wrap: wrap;
  }
}
</style> 