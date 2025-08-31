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
                <div v-if="chat.unread_count && chat.unread_count > 0" class="unread-dot">{{ chat.unread_count }}</div>
              </div>
              <div class="chat-info">
                <div class="chat-name">{{ chat.name || chat.nickname || chat.username || '未知' }}</div>
                <div class="chat-last-message">{{ chat.last_message || '暂无消息' }}</div>
                <div class="chat-time">{{ chat.last_message_time ? formatChatTime(chat.last_message_time) : '' }}</div>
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
              <div v-if="message.sender_id !== currentUserId" class="sender-info received-info">
                <img :src="getSenderAvatar(message)" alt="发送人头像" class="sender-avatar" />
                <span class="sender-name">{{ getSenderName(message) }}</span>
              </div>
              <div v-else class="sender-info sent-info">
                <span class="sender-name">{{ getSenderName(message) }}</span>
                <img :src="getSenderAvatar(message)" alt="发送人头像" class="sender-avatar" />
              </div>
              <div class="message-content">
                <!-- 文本消息 -->
                <div v-if="message.type === 'text'" class="message-text">{{ message.content || '' }}</div>
                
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

          <!-- 未读消息提示 -->
          <div v-if="unreadMessagesCount > 0" class="unread-message-notification" @click="scrollToBottom">
            您有未读消息 {{ unreadMessagesCount }}
          </div>

          <!-- 发送消息区域 -->
          <div class="message-input-area">
            <div class="input-toolbar">
              <el-button
                type="text"
                :icon="Picture"
                @click="triggerImageUpload"
                :disabled="uploading"
                title="发送图片"
              />
              <el-button
                type="text"
                :icon="Document"
                @click="triggerFileUpload"
                :disabled="uploading"
                title="发送文件"
              />
              <input
                ref="imageInputRef"
                type="file"
                accept="image/*"
                style="display: none"
                @change="handleImageUpload"
              />
              <input
                ref="fileInputRef"
                type="file"
                style="display: none"
                @change="handleFileUpload"
              />
            </div>
            <div class="input-content">
              <el-input
                v-model="newMessage"
                type="textarea"
                :rows="2"
                placeholder="输入消息..."
                @keyup.enter="sendTextMessage"
                :disabled="sending || uploading"
              />
              <el-button
                type="primary"
                @click="sendTextMessage"
                :loading="sending || uploading"
                :disabled="!newMessage.trim() && !previewFiles.length"
              >
                发送
              </el-button>
            </div>
            
            <!-- 文件预览区域 -->
            <div v-if="previewFiles.length > 0" class="file-preview">
              <div
                v-for="(file, index) in previewFiles"
                :key="index"
                class="preview-item"
              >
                <img
                  v-if="file.type === 'image'"
                  :src="file.url"
                  class="preview-image"
                  @click="previewImage(file.url)"
                />
                <div v-else class="preview-file">
                  <el-icon size="24"><Document /></el-icon>
                  <span class="file-name">{{ file.name }}</span>
                  <span class="file-size">{{ formatFileSize(file.size) }}</span>
                </div>
                <el-button
                  type="text"
                  :icon="Close"
                  @click="removePreviewFile(index)"
                  class="remove-btn"
                />
              </div>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 空状态 -->
      <div v-else class="empty-area">
        <el-card>
          <div class="empty-content">
            <el-icon size="64" color="#C0C4CC"><ChatDotRound /></el-icon>
            <h3>选择一个聊天开始对话</h3>

      <!-- 图片预览对话框 -->
      <el-dialog
        v-model="imageDialogVisible"
        title="图片预览"
        width="80%"
        append-to-body
      >
        <el-image
          :src="previewImageUrl"
          :preview-src-list="[previewImageUrl]"
          fit="contain"
          style="width: 100%; height: calc(100vh - 150px)"
        />
      </el-dialog>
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
          :label="student.nickname || student.username"
          :value="student"
        >
          <div class="student-option">
            <img :src="student.avatar_url || student.avatar || 'https://picsum.photos/48/48'" :alt="student.nickname || student.username" class="option-avatar" />
            <div>
              <div>{{ student.nickname || student.username }}</div>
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
  <img :src="member.avatar_url || member.avatar || 'https://picsum.photos/32/32'" :alt="member.username" class="member-avatar" />
  <span>{{ member.nickname || member.username || '未知' }}</span>
  <el-tag v-if="member?.role === 'admin'" size="small" type="success">管理员</el-tag>
</div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick, computed, onUnmounted } from 'vue'
import { Search, ChatDotRound, Picture, Document, Download, Close } from '@element-plus/icons-vue'
import { ElMessage, ElLoading, ElImage, ElDialog } from 'element-plus'
import { messageAPI } from '@/api/message'
import { userAPI } from '@/api/user'
import { enrollmentAPI } from '@/api/enrollment'
import type { Chat, Message } from '@/api/message'
import type { UserInfo } from '@/api/user'

// 定义消息类型枚举
enum MessageType {
  TEXT = 'text',
  IMAGE = 'image',
  FILE = 'file'
}

// 响应式数据
const chats = ref<Chat[]>([])
const messages = ref<Message[]>([])
const currentChat = ref<Chat | null>(null)
const currentUserId = ref<number>(0)
const totalUnreadCount = ref(0)
const newMessage = ref('')
const sending = ref(false)
const uploading = ref(false)
const newChatDialogVisible = ref(false)
const selectedStudent = ref<UserInfo | null>(null)
const studentOptions = ref<UserInfo[]>([])
const searchingStudents = ref(false)
const membersDialogVisible = ref(false)
const chatSearchQuery = ref('')
const unreadMessagesCount = ref(0); // 添加未读消息计数
const messageListRef = ref<HTMLElement>()

// 文件上传相关
const imageInputRef = ref<HTMLInputElement>()
const fileInputRef = ref<HTMLInputElement>()
const previewFiles = ref<Array<{
  type: 'image' | 'file'
  file: File
  url: string
  name: string
  size: number
}>>([])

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
const fetchMessages = async (chatId: number, shouldScroll: boolean = true) => {
  try {
    const response = await messageAPI.getChatMessages(chatId)
    // 按时间升序排序，老消息在前，新消息在后
    const newMessages = response.data.sort((a, b) => 
      new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
    )
    
    // 检查是否有新消息
    if (messages.value.length < newMessages.length) {
      const oldLength = messages.value.length;
      messages.value = newMessages;
      
      // 如果不是主动刷新且有新消息，更新未读计数
      if (!shouldScroll) {
        unreadMessagesCount.value = newMessages.length - oldLength;
      } else {
        unreadMessagesCount.value = 0;
      }
    } else {
      messages.value = newMessages;
    }
    
    // 滚动到底部显示最新消息
    if (shouldScroll) {
      nextTick(() => {
        if (messageListRef.value) {
          messageListRef.value.scrollTop = messageListRef.value.scrollHeight
        }
      })
    }
  } catch (error) {
    console.error('获取消息失败:', error)
  }
}

// 滚动到底部
const scrollToBottom = () => {
  unreadMessagesCount.value = 0;
  nextTick(() => {
    if (messageListRef.value) {
      messageListRef.value.scrollTop = messageListRef.value.scrollHeight
    }
  })
}

// 选择聊天
const selectChat = async (chat: Chat) => {
  currentChat.value = chat
  unreadMessagesCount.value = 0; // 选择聊天后重置未读计数
  await fetchMessages(chat.id)
  
  // 标记为已读
  const unreadCount = chat.unread_count ?? 0;
  if (unreadCount > 0) {
    try {
      // 这里可以批量标记已读，简化处理
      totalUnreadCount.value -= unreadCount
      chat.unread_count = 0
    } catch (error) {
      console.error('标记已读失败:', error)
    }
  }
}

// 发送文本消息
const sendTextMessage = async () => {
  if ((!newMessage.value.trim() && previewFiles.value.length === 0) || !currentChat.value) return
  
  // 如果有预览文件，先上传文件
  if (previewFiles.value.length > 0) {
    await sendFileMessages()
    return
  }
  
  // 发送文本消息
  await sendMessage(newMessage.value, MessageType.TEXT)
}

// 发送消息
const sendMessage = async (content: string, type: MessageType = MessageType.TEXT) => {
  if (!currentChat.value || !content.trim()) return
  
  const originalSending = sending.value
  sending.value = true
  
  try {
    await messageAPI.sendMessage({
      chat_id: currentChat.value.id,
      content: content,
      type: type
    })
    
    newMessage.value = ''
    previewFiles.value = []
    await fetchMessages(currentChat.value.id)
  } catch (error) {
    console.error('发送消息失败:', error)
    ElMessage.error('发送消息失败')
  } finally {
    sending.value = originalSending
  }
}

// 文件上传相关函数
const triggerImageUpload = () => {
  imageInputRef.value?.click()
}

const triggerFileUpload = () => {
  fileInputRef.value?.click()
}

const handleImageUpload = (event: Event) => {
  const target = event.target as HTMLInputElement
  const files = target.files
  if (!files) return
  
  Array.from(files).forEach(file => {
    if (file.type.startsWith('image/')) {
      const url = URL.createObjectURL(file)
      previewFiles.value.push({
        type: 'image',
        file,
        url,
        name: file.name,
        size: file.size
      })
    }
  })
  
  target.value = ''
}

const handleFileUpload = (event: Event) => {
  const target = event.target as HTMLInputElement
  const files = target.files
  if (!files) return
  
  Array.from(files).forEach(file => {
    const url = URL.createObjectURL(file)
    previewFiles.value.push({
      type: 'file',
      file,
      url,
      name: file.name,
      size: file.size
    })
  })
  
  target.value = ''
}

const removePreviewFile = (index: number) => {
  const file = previewFiles.value[index]
  URL.revokeObjectURL(file.url)
  previewFiles.value.splice(index, 1)
}

const sendFileMessages = async () => {
  if (!currentChat.value || !currentChat.value.id || previewFiles.value.length === 0) return
  
  uploading.value = true
  
  try {
    for (const previewFile of previewFiles.value) {
      const formData = new FormData()
      formData.append('file', previewFile.file)
      formData.append('chat_id', currentChat.value.id.toString())
      
      // 调用文件上传API
      const response = await fileAPI.upload(formData)
      if (response && response.data && response.data.file_url) {
        await sendMessage(response.data.file_url, previewFile.type === 'image' ? MessageType.IMAGE : MessageType.FILE)
      } else {
        throw new Error('上传文件后未获取到文件URL')
      }
    }
    
    previewFiles.value = []
    newMessage.value = ''
  } catch (error) {
    console.error('上传文件失败:', error)
    ElMessage.error('上传文件失败')
  } finally {
    uploading.value = false
  }
}

// 导入文件API
import { fileAPI } from '@/api/file'

// 文件上传函数
const uploadFile = async (file: File): Promise<string> => {
  const formData = new FormData()
  formData.append('file', file)
  
  const response = await fileAPI.upload(formData)
  return response.data.file_url
}

// 预览图片相关状态
const imageDialogVisible = ref(false)
const previewImageUrl = ref('')

// 预览图片方法
const previewImage = (url: string) => {
  previewImageUrl.value = url
  imageDialogVisible.value = true
}

// 下载文件
const downloadFile = (url: string) => {
  window.open(url, '_blank')
}

// 获取文件名
const getFileNameFromUrl = (url: string): string => {
  try {
    const decodedUrl = decodeURIComponent(url)
    const filename = decodedUrl.split('/').pop() || '未知文件'
    return filename
  } catch {
    return '未知文件'
  }
}

// 获取文件大小（模拟）
const getFileSizeFromUrl = (url: string): string => {
  // 实际项目中应该从服务器获取文件大小
  return '未知大小'
}

// 格式化文件大小
const formatFileSize = (bytes: number): string => {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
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
      keyword: query,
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
  return chat.avatar_url || chat.avatar || 'https://picsum.photos/48/48'
}

// 获取发送人头像
const getSenderAvatar = (message: Message) => {
  // 实际项目中应该根据消息中的sender_id从用户数据中获取头像
  // 这里简化处理，使用随机头像
  return message.sender_avatar || 'https://picsum.photos/40/40?random=' + message.sender_id
}

// 获取发送人名称
const getSenderName = (message: Message) => {
  // 实际项目中应该根据消息中的sender_id从用户数据中获取名称
  return message.sender_name || message.sender_nickname || '用户' + message.sender_id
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
  
  // 启动轮询获取最新消息
  pollTimer.value = setInterval(() => {
    if (currentChat.value) {
      fetchMessages(currentChat.value.id, false)
    }
  }, 2000)
})

// 组件卸载时清除定时器
onUnmounted(() => {
  if (pollTimer.value) {
    clearInterval(pollTimer.value)
    pollTimer.value = null
  }
})

// 轮询定时器
const pollTimer = ref<number | null>(null)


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
      flex-shrink: 0;
    }
    
    :deep(.el-card__body) {
      flex: 1;
      padding: 0;
      display: flex;
      flex-direction: column;
      min-height: 0; // 修复flex布局问题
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
  
  .chat-actions {
    display: flex;
    gap: 10px;
    
    .el-button {
      font-size: 14px;
    }
  }
}

.message-list {
  flex: 1;
  padding: 20px;
  overflow-y: auto;
  background-color: #fafafa;
  
  // 自定义滚动条样式
  &::-webkit-scrollbar {
    width: 6px;
  }
  
  &::-webkit-scrollbar-track {
    background: #f1f1f1;
  }
  
  &::-webkit-scrollbar-thumb {
    background: #c1c1c1;
    border-radius: 3px;
  }
  
  &::-webkit-scrollbar-thumb:hover {
    background: #a8a8a8;
  }
  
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

/* 发送人信息样式 */
.sender-info {
  display: flex;
  align-items: center;
  margin-bottom: 5px;
  gap: 8px;
  
  .sender-avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    object-fit: cover;
  }
  
  .sender-name {
    font-size: 12px;
    font-weight: 500;
    color: #606266;
  }
}

.received-info {
  justify-content: flex-start;
}

.sent-info {
  justify-content: flex-end;
  
  .sender-name {
    color: #909399;
  }
}

.message-input-area {
  padding: 20px;
  background-color: white;
  border-top: 1px solid #ebeef5;
  display: flex;
  flex-direction: column;
  gap: 10px;
  
  .input-toolbar {
    display: flex;
    gap: 10px;
    padding-bottom: 10px;
    border-bottom: 1px solid #f0f0f0;
    
    .el-button {
      padding: 8px;
      font-size: 16px;
      
      &:hover {
        background-color: #f5f7fa;
      }
    }
  }
  
  .input-content {
    display: flex;
    gap: 10px;
    align-items: flex-end;
    
    .el-textarea {
      flex: 1;
      
      :deep(textarea) {
        resize: none;
        font-family: inherit;
      }
    }
    
    .el-button {
      align-self: flex-end;
      height: 52px;
    }
  }
  
  .file-preview {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    
    .preview-item {
      position: relative;
      border: 1px solid #ebeef5;
      border-radius: 8px;
      overflow: hidden;
      
      .preview-image {
        width: 80px;
        height: 80px;
        object-fit: cover;
        cursor: pointer;
      }
      
      .preview-file {
        display: flex;
        align-items: center;
        gap: 8px;
        padding: 10px;
        min-width: 150px;
        
        .file-name {
          font-size: 12px;
          color: #606266;
          max-width: 100px;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }
        
        .file-size {
          font-size: 11px;
          color: #909399;
        }
      }
      
      .remove-btn {
        position: absolute;
        top: 2px;
        right: 2px;
        padding: 2px;
        background: rgba(0, 0, 0, 0.5);
        color: white;
        border-radius: 50%;
        font-size: 12px;
        
        &:hover {
          background: rgba(0, 0, 0, 0.7);
        }
      }
    }
  }
}

// 消息类型样式
.message-image {
  .chat-image {
    max-width: 200px;
    max-height: 200px;
    border-radius: 8px;
    cursor: pointer;
    object-fit: cover;
  }
}

.message-file {
  .file-card {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px;
    background: white;
    border-radius: 8px;
    border: 1px solid #ebeef5;
    cursor: pointer;
    transition: all 0.2s;
    
    &:hover {
      background: #f5f7fa;
      transform: translateY(-1px);
    }
    
    .file-icon {
      color: #409eff;
    }
    
    .file-info {
      flex: 1;
      
      .file-name {
        font-size: 14px;
        font-weight: 500;
        color: #303133;
        margin-bottom: 4px;
      }
      
      .file-size {
        font-size: 12px;
        color: #909399;
      }
    }
    
    .download-icon {
      color: #909399;
      
      &:hover {
        color: #409eff;
      }
    }
  }
}

// 响应式调整
@media (max-width: 768px) {
  .input-content {
    flex-direction: column;
    align-items: stretch;
    
    .el-button {
      align-self: flex-end;
    }
  }
  
  .file-preview {
    .preview-item {
      .preview-image {
        width: 60px;
        height: 60px;
      }
      
      .preview-file {
        flex-direction: column;
        align-items: flex-start;
        
        .file-name {
          max-width: 80px;
        }
      }
    }
  }
  
  .message-image .chat-image {
    max-width: 150px;
    max-height: 150px;
  }
}

.message-input-area {
  padding: 20px;
  background-color: white;
  border-top: 1px solid #ebeef5;
  display: flex;
  flex-direction: column;
  gap: 10px;
  
  .input-toolbar {
    display: flex;
    gap: 10px;
    padding-bottom: 10px;
    border-bottom: 1px solid #f0f0f0;
    
    .el-button {
      padding: 8px;
      font-size: 16px;
      
      &:hover {
        background-color: #f5f7fa;
      }
    }
  }
  
  .input-content {
    display: flex;
    gap: 10px;
    align-items: flex-end;
    
    .el-textarea {
      flex: 1;
      
      :deep(textarea) {
        resize: none;
        font-family: inherit;
      }
    }
    
    .el-button {
      align-self: flex-end;
      height: 52px;
    }
  }
  
  .file-preview {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    
    .preview-item {
      position: relative;
      border: 1px solid #ebeef5;
      border-radius: 8px;
      overflow: hidden;
      
      .preview-image {
        width: 80px;
        height: 80px;
        object-fit: cover;
        cursor: pointer;
      }
      
      .preview-file {
        display: flex;
        align-items: center;
        gap: 8px;
        padding: 10px;
        min-width: 150px;
        
        .file-name {
          font-size: 12px;
          color: #606266;
          max-width: 100px;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }
        
        .file-size {
          font-size: 11px;
          color: #909399;
        }
      }
      
      .remove-btn {
        position: absolute;
        top: 2px;
        right: 2px;
        padding: 2px;
        background: rgba(0, 0, 0, 0.5);
        color: white;
        border-radius: 50%;
        font-size: 12px;
        
        &:hover {
          background: rgba(0, 0, 0, 0.7);
        }
      }
    }
  }
}
</style>