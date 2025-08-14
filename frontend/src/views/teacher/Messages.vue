<template>
  <div class="teacher-messages">
    <div class="page-header">
      <h2>消息中心</h2>
      <p class="subtitle">查看和管理您的消息</p>
    </div>

    <div class="messages-container">
      <!-- 左侧聊天列表 -->
      <div class="chat-list">
        <el-card class="chat-list-card">
          <template #header>
            <div class="card-header">
              <span>聊天列表</span>
              <el-badge :value="totalUnreadCount" class="unread-badge" :hidden="totalUnreadCount === 0">
                <el-button type="primary" size="small" @click="openNewChatDialog">新建聊天</el-button>
              </el-badge>
            </div>
          </template>
          
          <div class="chat-search">
            <el-input
              v-model="chatSearchQuery"
              placeholder="搜索聊天"
              :prefix-icon="Search"
              clearable
              @input="searchChats"
            />
          </div>

          <div class="chat-list-content">
            <div
              v-for="chat in filteredChats"
              :key="chat.id"
              :class="['chat-item', { active: currentChat?.id === chat.id }]"
              @click="selectChat(chat)"
            >
              <div class="chat-avatar">
                <img :src="getChatAvatar(chat)" :alt="chat.name" />
                <div v-if="chat.unread_count > 0" class="unread-dot">{{ chat.unread_count }}</div>
              </div>
              <div class="chat-info">
                <div class="chat-name">{{ chat.name }}</div>
                <div class="chat-last-message">{{ chat.last_message || '暂无消息' }}</div>
                <div class="chat-time">{{ formatChatTime(chat.last_message_time) }}</div>
              </div>
            </div>
            
            <div v-if="chats.length === 0" class="empty-chat">
              <el-empty description="暂无聊天" />
            </div>
          </div>
        </el-card>
      </div>

      <!-- 右侧消息区域 -->
      <div class="message-area" v-if="currentChat">
        <el-card class="message-card">
          <template #header>
            <div class="message-header">
              <div class="chat-title">
                <img :src="getChatAvatar(currentChat)" :alt="currentChat.name" class="title-avatar" />
                <span>{{ currentChat.name }}</span>
                <el-tag v-if="currentChat.type === 'group'" size="small" type="info">群聊</el-tag>
              </div>
              <div class="chat-actions">
                <el-button v-if="currentChat.type === 'group'" type="text" @click="showChatMembers">成员</el-button>
                <el-button type="text" @click="clearChat">清空</el-button>
              </div>
            </div>
          </template>

          <!-- 消息列表 -->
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
                <div class="message-text">{{ message.content }}</div>
                <div class="message-time">{{ formatMessageTime(message.created_at) }}</div>
              </div>
            </div>
          </div>

          <!-- 发送消息 -->
          <div class="message-input-area">
            <el-input
              v-model="newMessage"
              type="textarea"
              :rows="2"
              placeholder="输入消息..."
              @keyup.enter="sendMessage"
              :disabled="sending"
            />
            <el-button
              type="primary"
              @click="sendMessage"
              :loading="sending"
              :disabled="!newMessage.trim()"
            >
              发送
            </el-button>
          </div>
        </el-card>
      </div>

      <!-- 空状态 -->
      <div v-else class="empty-area">
        <el-card>
          <div class="empty-content">
            <el-icon size="64" color="#C0C4CC"><ChatDotRound /></el-icon>
            <h3>选择一个聊天开始对话</h3>
            <p>或点击"新建聊天"开始新的对话</p>
          </div>
        </el-card>
      </div>
    </div>

    <!-- 新建聊天对话框 -->
    <el-dialog
      v-model="newChatDialogVisible"
      title="新建聊天"
      width="500px"
    >
      <el-form>
        <el-form-item label="选择学生">
          <el-select
            v-model="selectedStudent"
            filterable
            remote
            reserve-keyword
            placeholder="搜索学生姓名或邮箱"
            :remote-method="searchStudents"
            :loading="searchingStudents"
            style="width: 100%"
          >
            <el-option
              v-for="student in studentOptions"
              :key="student.id"
              :label="student.name"
              :value="student"
            >
              <div class="student-option">
                <img :src="student.avatar" :alt="student.name" class="option-avatar" />
                <div>
                  <div>{{ student.name }}</div>
                  <div class="option-email">{{ student.email }}</div>
                </div>
              </div>
            </el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="newChatDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="createPrivateChat" :disabled="!selectedStudent">开始聊天</el-button>
      </template>
    </el-dialog>

    <!-- 群组成员对话框 -->
    <el-dialog
      v-model="membersDialogVisible"
      title="群组成员"
      width="400px"
    >
      <div class="members-list">
        <div v-for="member in currentChat?.members" :key="member.id" class="member-item">
          <img :src="member.avatar || 'https://picsum.photos/32/32'" :alt="member.username" class="member-avatar" />
          <span>{{ member.nickname || member.username }}</span>
          <el-tag v-if="member.role === 'admin'" size="small" type="success">管理员</el-tag>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick } from 'vue'
import { Search, ChatDotRound } from '@element-plus/icons-vue'
import { ElMessage, ElLoading } from 'element-plus'
import { messageAPI, MessageType } from '@/api/message'
import { userAPI } from '@/api/user'
import { enrollmentAPI } from '@/api/enrollment'
import type { Chat, Message } from '@/api/message'
import type { UserInfo } from '@/api/user'

// 响应式数据
const chats = ref<Chat[]>([])
const messages = ref<Message[]>([])
const currentChat = ref<Chat | null>(null)
const currentUserId = ref<number>(0)
const totalUnreadCount = ref(0)
const newMessage = ref('')
const sending = ref(false)
const newChatDialogVisible = ref(false)
const selectedStudent = ref<UserInfo | null>(null)
const studentOptions = ref<UserInfo[]>([])
const searchingStudents = ref(false)
const membersDialogVisible = ref(false)
const chatSearchQuery = ref('')
const messageListRef = ref<HTMLElement>()

// 获取当前用户信息
const getCurrentUser = async () => {
  try {
    const response = await userAPI.getUserProfile()
    currentUserId.value = response.data.id
  } catch (error) {
    console.error('获取用户信息失败:', error)
  }
}

// 获取聊天列表
const fetchChats = async () => {
  try {
    const response = await messageAPI.getUserChats()
    chats.value = response.data.chats
    totalUnreadCount.value = response.data.chats.reduce((sum, chat) => sum + (chat.unread_count || 0), 0)
  } catch (error) {
    console.error('获取聊天列表失败:', error)
  }
}

// 获取消息列表
const fetchMessages = async (chatId: number) => {
  try {
    const response = await messageAPI.getChatMessages(chatId)
    messages.value = response.data
    
    // 滚动到底部
    nextTick(() => {
      if (messageListRef.value) {
        messageListRef.value.scrollTop = messageListRef.value.scrollHeight
      }
    })
  } catch (error) {
    console.error('获取消息失败:', error)
  }
}

// 选择聊天
const selectChat = async (chat: Chat) => {
  currentChat.value = chat
  await fetchMessages(chat.id)
  
  // 标记为已读
  if (chat.unread_count && chat.unread_count > 0) {
    try {
      // 这里可以批量标记已读，简化处理
      totalUnreadCount.value -= chat.unread_count
      chat.unread_count = 0
    } catch (error) {
      console.error('标记已读失败:', error)
    }
  }
}

// 发送消息
const sendMessage = async () => {
  if (!newMessage.value.trim() || !currentChat.value) return
  
  sending.value = true
  try {
    await messageAPI.sendMessage({
      chat_id: currentChat.value.id,
      content: newMessage.value.trim(),
      type: MessageType.TEXT
    })
    
    newMessage.value = ''
    await fetchMessages(currentChat.value.id)
  } catch (error) {
    console.error('发送消息失败:', error)
    ElMessage.error('发送消息失败')
  } finally {
    sending.value = false
  }
}

// 搜索学生
const searchStudents = async (query: string) => {
  if (!query.trim()) {
    studentOptions.value = []
    return
  }
  
  searchingStudents.value = true
  try {
    const response = await userAPI.getUserList({
      query,
      page: 1,
      pageSize: 20
    })
    
    // 过滤出学生用户
    const teacherResponse = await userAPI.getUserProfile()
    const teacherId = teacherResponse.data.id
    const enrollmentsResponse = await enrollmentAPI.getTeacherStudentEnrollments(teacherId, {
      page: 1,
      pageSize: 100
    })
    
    const studentIds = new Set(enrollmentsResponse.data.list.map(e => e.user_id))
    studentOptions.value = response.data.list.filter(user => studentIds.has(user.id))
  } catch (error) {
    console.error('搜索学生失败:', error)
  } finally {
    searchingStudents.value = false
  }
}

// 创建私聊
const createPrivateChat = async () => {
  if (!selectedStudent.value) return
  
  try {
    const response = await messageAPI.createPrivateChat({
      user_id: selectedStudent.value.id
    })
    
    newChatDialogVisible.value = false
    selectedStudent.value = null
    
    // 刷新聊天列表并选中新聊天
    await fetchChats()
    const newChat = chats.value.find(chat => chat.id === response.data.id)
    if (newChat) {
      await selectChat(newChat)
    }
  } catch (error) {
    console.error('创建聊天失败:', error)
    ElMessage.error('创建聊天失败')
  }
}

// 搜索聊天
const searchChats = () => {
  // 简单的客户端搜索
  if (!chatSearchQuery.value.trim()) {
    return
  }
  
  // 实际项目中可以实现服务器端搜索
}

// 获取聊天头像
const getChatAvatar = (chat: Chat) => {
  // 简化处理，实际项目中应该根据聊天类型返回不同头像
  return 'https://picsum.photos/48/48'
}

// 格式化聊天时间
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

// 格式化消息时间
const formatMessageTime = (time: string) => {
  return new Date(time).toLocaleString()
}

// 显示群组成员
const showChatMembers = () => {
  membersDialogVisible.value = true
}

// 清空聊天
const clearChat = async () => {
  if (!currentChat.value) return
  
  try {
    await messageAPI.deleteChatSession(currentChat.value.id)
    ElMessage.success('聊天已清空')
    messages.value = []
  } catch (error) {
    console.error('清空聊天失败:', error)
    ElMessage.error('清空聊天失败')
  }
}

// 过滤聊天
const filteredChats = computed(() => {
  if (!chatSearchQuery.value.trim()) {
    return chats.value
  }
  
  const query = chatSearchQuery.value.toLowerCase()
  return chats.value.filter(chat => 
    chat.name.toLowerCase().includes(query)
  )
})

// 初始化
onMounted(async () => {
  await getCurrentUser()
  await fetchChats()
})
</script>

<style lang="scss" scoped>
.teacher-messages {
  padding: 20px;
  min-height: 100vh;
  background-color: #f5f7fa;
}

.page-header {
  margin-bottom: 30px;

  h2 {
    margin: 0 0 8px 0;
    color: #303133;
    font-size: 24px;
  }

  .subtitle {
    margin: 0;
    color: #909399;
    font-size: 14px;
  }
}

.messages-container {
  display: flex;
  gap: 20px;
  max-width: 1200px;
  margin: 0 auto;
  height: calc(100vh - 140px);
}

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
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  
  span {
    font-weight: 600;
    color: #303133;
  }
}

.chat-search {
  padding: 15px 20px;
  border-bottom: 1px solid #ebeef5;
}

.chat-list-content {
  flex: 1;
  overflow-y: auto;
  
  .chat-item {
    display: flex;
    align-items: center;
    padding: 12px 20px;
    cursor: pointer;
    border-bottom: 1px solid #f5f7fa;
    transition: background-color 0.2s;
    
    &:hover {
      background-color: #f5f7fa;
    }
    
    &.active {
      background-color: #ecf5ff;
      border-left: 3px solid #409eff;
    }
  }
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
    font-size: 12px;
    display: flex;
    align-items: center;
    justify-content: center;
  }
}

.chat-info {
  flex: 1;
  min-width: 0;
  
  .chat-name {
    font-weight: 600;
    color: #303133;
    margin-bottom: 4px;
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
  }
}

.message-area {
  flex: 1;
  
  .message-card {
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
}

.message-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  
  .chat-title {
    display: flex;
    align-items: center;
    gap: 10px;
    
    .title-avatar {
      width: 32px;
      height: 32px;
      border-radius: 50%;
      object-fit: cover;
    }
    
    span {
      font-weight: 600;
      color: #303133;
    }
  }
}

.message-list {
  flex: 1;
  padding: 20px;
  overflow-y: auto;
  background-color: #fafafa;
  
  .message-item {
    margin-bottom: 15px;
    display: flex;
    
    &.sent {
      justify-content: flex-end;
      
      .message-content {
        background-color: #409eff;
        color: white;
        border-radius: 15px 15px 0 15px;
      }
    }
    
    &.received {
      justify-content: flex-start;
      
      .message-content {
        background-color: white;
        color: #303133;
        border-radius: 15px 15px 15px 0;
        border: 1px solid #ebeef5;
      }
    }
  }
}

.message-content {
  max-width: 70%;
  padding: 10px 15px;
  word-wrap: break-word;
  
  .message-text {
    margin-bottom: 5px;
    line-height: 1.4;
  }
  
  .message-time {
    font-size: 11px;
    opacity: 0.7;
  }
}

.message-input-area {
  padding: 20px;
  background-color: white;
  border-top: 1px solid #ebeef5;
  display: flex;
  gap: 10px;
  align-items: flex-end;
  
  .el-textarea {
    flex: 1;
  }
}

.empty-area {
  flex: 1;
  
  .el-card {
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
  }
}

.empty-content {
  text-align: center;
  padding: 60px 20px;
  color: #909399;
  
  h3 {
    margin: 20px 0 10px 0;
    color: #606266;
  }
  
  p {
    margin: 0;
    line-height: 1.6;
  }
}

.empty-chat {
  padding: 40px 20px;
  text-align: center;
}

.student-option {
  display: flex;
  align-items: center;
  gap: 10px;
  
  .option-avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    object-fit: cover;
  }
  
  .option-email {
    font-size: 12px;
    color: #909399;
  }
}

.members-list {
  .member-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 0;
    border-bottom: 1px solid #f5f7fa;
    
    &:last-child {
      border-bottom: none;
    }
    
    .member-avatar {
      width: 32px;
      height: 32px;
      border-radius: 50%;
      object-fit: cover;
    }
  }
}

@media (max-width: 768px) {
  .messages-container {
    flex-direction: column;
    height: auto;
  }
  
  .chat-list {
    flex: none;
    height: 300px;
    margin-bottom: 20px;
  }
  
  .message-area {
    height: 500px;
  }
}
</style>