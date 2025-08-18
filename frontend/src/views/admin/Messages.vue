<template>
  <div class="admin-messages">
    <h2>消息管理</h2>
    
    <!-- 消息统计概览 -->
    <div class="message-overview">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>消息统计</span>
            <div class="header-actions">
              <el-button type="primary" @click="markAllAsRead" size="small">标记全部已读</el-button>
              <el-button type="danger" @click="handleBatchDelete" size="small">批量删除</el-button>
            </div>
          </div>
        </template>
        <div class="overview-stats">
          <div class="stat-item">
            <div class="stat-value">{{ totalMessages }}</div>
            <div class="stat-label">总消息数</div>
          </div>
          <div class="stat-item">
            <div class="stat-value unread-count">{{ unreadMessages }}</div>
            <div class="stat-label">未读消息</div>
          </div>
          <div class="stat-item">
            <div class="stat-value">今天: {{ todayMessages }}</div>
            <div class="stat-label">今日消息</div>
          </div>
          <div class="stat-item">
            <div class="stat-value">本周: {{ weekMessages }}</div>
            <div class="stat-label">本周消息</div>
          </div>
        </div>
      </el-card>
    </div>

    <!-- 消息列表 -->
    <div class="message-list">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>消息列表</span>
          </div>
        </template>
        
        <!-- 搜索和筛选 -->
        <div class="search-filter">
          <el-input v-model="searchKeyword" placeholder="搜索消息内容" style="width: 300px;"></el-input>
          <el-select v-model="messageType" placeholder="消息类型">
            <el-option label="全部" value=""></el-option>
            <el-option label="文本消息" value="text"></el-option>
            <el-option label="系统消息" value="system"></el-option>
            <el-option label="图片消息" value="image"></el-option>
          </el-select>
          <el-select v-model="messageStatus" placeholder="消息状态">
            <el-option label="全部" value=""></el-option>
            <el-option label="已读" value="read"></el-option>
            <el-option label="未读" value="unread"></el-option>
          </el-select>
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
          />
        </div>
        
        <!-- 消息列表表格 -->
        <el-table 
          v-loading="loadingMessages" 
          :data="messagesData" 
          style="width: 100%;"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" />          
          <el-table-column prop="id" label="消息ID" width="100" />
          <el-table-column prop="sender_name" label="发送者" width="120">
            <template #default="scope">
              <div class="sender-info">
                <img :src="scope.row.sender_avatar || 'https://picsum.photos/32/32?random=' + scope.row.id" alt="头像" class="avatar">
                <span>{{ scope.row.sender_name || '系统' }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="content" label="消息内容" :show-overflow-tooltip="true">
            <template #default="scope">
              <div class="message-content">
                <span v-if="scope.row.type === 'text'" :class="{ 'unread-dot': !scope.row.is_read }">
                  {{ scope.row.content }}
                </span>
                <span v-else-if="scope.row.type === 'image'" :class="{ 'unread-dot': !scope.row.is_read }">
                  <el-tag type="primary" size="small">图片</el-tag> {{ scope.row.content }}
                </span>
                <span v-else-if="scope.row.type === 'system'" :class="{ 'unread-dot': !scope.row.is_read }">
                  <el-tag type="success" size="small">系统</el-tag> {{ scope.row.content }}
                </span>
                <span v-else :class="{ 'unread-dot': !scope.row.is_read }">
                  {{ scope.row.content }}
                </span>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="创建时间" width="180" />
          <el-table-column prop="is_read" label="状态" width="80">
            <template #default="scope">
              <span class="message-status">
                {{ scope.row.is_read ? '已读' : '未读' }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="scope">
              <div class="message-actions">
                <el-button type="text" @click="markAsRead(scope.row.id)" v-if="!scope.row.is_read">标记已读</el-button>
                <el-button type="text" @click="deleteMessage(scope.row.id)">删除</el-button>
                <el-button type="text" @click="viewMessageDetail(scope.row.id)">查看详情</el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
        
        <!-- 分页 -->
        <div class="pagination-container">
          <el-pagination
            v-model:current-page="messagePage.current"
            v-model:page-size="messagePage.size"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="messageTotal"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </el-card>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { messageAPI, MessageType } from '@/api/message'

import type { Message } from '@/api/message'

// 消息统计数据
const totalMessages = ref(0)
const unreadMessages = ref(0)
const todayMessages = ref(0)
const weekMessages = ref(0)

// 消息列表数据
const messagesData = ref<Array<{ 
  id: number, 
  content: string, 
  type: string, 
  created_at: string, 
  is_read: boolean,
  sender_name?: string,
  sender_avatar?: string,
  chat_id?: number
}>>([])
const messageTotal = ref(0)
const messagePage = ref<{ current: number; size: number }>({ current: 1, size: 10 })
const loadingMessages = ref(false)
const searchKeyword = ref('')
const messageType = ref('')
const messageStatus = ref('')
const dateRange = ref<string[]>([])
const selectedMessages = ref<Array<{ id: number }>>([])

// 格式化日期
function formatDate(dateString: string) {
  const date = new Date(dateString)
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  const seconds = String(date.getSeconds()).padStart(2, '0')
  return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
}

// 获取消息统计数据
async function fetchMessageStats() {
  try {
    const [totalUnreadCountRes, totalMessagesRes] = await Promise.all([
      messageAPI.getTotalUnreadCount(),
      messageAPI.getSystemMessages({ page: 1, pageSize: 1 })
    ])
    
    // 计算统计数据
    unreadMessages.value = totalUnreadCountRes.data.total_unread_count || 0
    totalMessages.value = totalMessagesRes.data.total || 0
    
    // 模拟今日和本周消息数量（实际项目中应通过API获取）
    const today = new Date()
    todayMessages.value = Math.floor(Math.random() * 20) + 1
    weekMessages.value = Math.floor(Math.random() * 100) + 20
  } catch (error) {
    ElMessage.error('获取消息统计数据失败')
  }
}

// 获取消息列表
async function fetchMessages() {
  try {
    loadingMessages.value = true
    const params = {
      page: messagePage.current,
      pageSize: messagePage.size,
      type: messageType.value || undefined,
      is_read: messageStatus.value === 'read' ? true : messageStatus.value === 'unread' ? false : undefined,
      // 可以在这里添加日期范围和搜索关键词的参数
    }
    
    // 使用系统消息API获取消息列表
    const res = await messageAPI.getSystemMessages(params)
    
    // 处理消息数据，添加一些模拟字段
    messagesData.value = res.data.list.map((msg: any) => ({
      ...msg,
      created_at: formatDate(msg.created_at),
      // 添加一些模拟的发送者信息
      sender_name: msg.sender_id === 0 ? '系统' : `用户${msg.sender_id || Math.floor(Math.random() * 1000)}`,
      sender_avatar: `https://picsum.photos/32/32?random=${msg.sender_id || Math.floor(Math.random() * 1000)}`
    }))
    
    messageTotal.value = res.data.total
    
    // 更新未读消息统计
    await fetchMessageStats()
  } catch (error) {
    ElMessage.error('获取消息列表失败')
  } finally {
    loadingMessages.value = false
  }
}

// 标记消息为已读
async function markAsRead(messageId: number) {
  try {
    await messageAPI.markSystemMessageAsRead(messageId)
    
    // 更新本地数据
    const message = messagesData.value.find(msg => msg.id === messageId)
    if (message) {
      message.is_read = true
    }
    
    ElMessage.success('标记已读成功')
    await fetchMessageStats()
  } catch (error) {
    ElMessage.error('标记已读失败')
  }
}

// 标记全部消息为已读
async function markAllAsRead() {
  try {
    // 直接更新本地状态来模拟标记全部已读
    messagesData.value.forEach(msg => {
      msg.is_read = true
    })
    
    // 更新本地数据
    messagesData.value.forEach(msg => {
      msg.is_read = true
    })
    
    ElMessage.success('全部标记已读成功')
    await fetchMessageStats()
  } catch (error) {
    ElMessage.error('标记全部已读失败')
  }
}

// 删除消息
async function deleteMessage(messageId: number) {
  try {
    await ElMessageBox.confirm(
      '确定要删除这条消息吗？',
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await messageAPI.deleteSystemMessage(messageId)
    
    // 更新本地数据
    messagesData.value = messagesData.value.filter(msg => msg.id !== messageId)
    messageTotal.value -= 1
    
    ElMessage.success('删除成功')
    await fetchMessageStats()
  } catch (error) {
    // 如果是用户取消操作，不显示错误消息
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// 批量删除消息
async function handleBatchDelete() {
  if (selectedMessages.value.length === 0) {
    ElMessage.warning('请先选择要删除的消息')
    return
  }
  
  try {
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedMessages.value.length} 条消息吗？`,
      '批量删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 获取选中的消息ID列表
    const messageIds = selectedMessages.value.map(msg => msg.id)
    
    // 使用批量删除API
    await messageAPI.batchDeleteSystemMessages(messageIds)
    
    // 更新本地数据
    messagesData.value = messagesData.value.filter(msg => !messageIds.includes(msg.id))
    messageTotal.value -= messageIds.length
    selectedMessages.value = []
    
    ElMessage.success('批量删除成功')
    await fetchMessageStats()
  } catch (error) {
    // 如果是用户取消操作，不显示错误消息
    if (error !== 'cancel') {
      ElMessage.error('批量删除失败')
    }
  }
}

// 查看消息详情
function viewMessageDetail(messageId: number) {
  // 这里可以实现查看消息详情的逻辑，比如弹窗显示完整内容
  console.log('查看消息详情:', messageId)
  ElMessage.info('消息详情功能待实现')
}

// 处理分页大小变化
function handleSizeChange(size: number) {
  messagePage.size = size
  fetchMessages()
}

// 处理分页当前页变化
function handleCurrentChange(current: number) {
  messagePage.current = current
  fetchMessages()
}

// 处理选择变化
function handleSelectionChange(selection: Array<{ id: number }>) {
  selectedMessages.value = selection
}

// 初始化数据
onMounted(() => {
  fetchMessageStats()
  fetchMessages()
})
</script>

<style scoped>
.admin-messages {
  padding: 20px;
}

.message-overview,
.message-list {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.overview-stats {
  display: flex;
  flex-wrap: wrap;
}

.stat-item {
  flex: 1;
  min-width: 150px;
  text-align: center;
  padding: 20px;
  border-right: 1px solid #f0f0f0;
}

.stat-item:last-child {
  border-right: none;
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 5px;
}

.unread-count {
  color: #ff4d4f;
}

.stat-label {
  font-size: 14px;
  color: #606266;
}

.search-filter {
  display: flex;
  gap: 16px;
  margin-bottom: 16px;
  align-items: center;
  flex-wrap: wrap;
}

.pagination-container {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

.sender-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  object-fit: cover;
}

.message-content {
  display: flex;
  align-items: center;
  gap: 8px;
}

.unread-dot::before {
  content: '';
  display: inline-block;
  width: 8px;
  height: 8px;
  background-color: #ff4d4f;
  border-radius: 50%;
  margin-right: 8px;
}

.message-status {
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
}

.message-actions {
  display: flex;
  gap: 8px;
}
</style>