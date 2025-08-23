<template>
  <div class="student-messages">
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
                <div class="chat-name">{{ chat.name || '未知' }}</div>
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
              <div v-if="message.sender_id === currentUserId" class="sender-info sent-info">
                <span class="sender-name">{{ getSenderName(message) }}</span>
                <img :src="getSenderAvatar(message)" alt="发送人头像" class="sender-avatar" />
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
        <el-form-item label="选择教师">
          <el-select
            v-model="selectedTeacher"
            filterable
            remote
            reserve-keyword
            placeholder="搜索教师姓名或邮箱"
            :remote-method="searchTeachers"
            :loading="searchingTeachers"
            style="width: 100%"
          >
            <el-option
              v-for="teacher in teacherOptions"
              :key="teacher.id"
              :label="teacher.nickname || teacher.username"
              :value="teacher"
            >
              <div class="teacher-option">
                <img :src="teacher.avatar_url || 'https://picsum.photos/48/48'" :alt="teacher.nickname || teacher.username" class="option-avatar" />
                <div>
                  <div>{{ teacher.nickname || teacher.username }}</div>
                  <div class="option-email">{{ teacher.email }}</div>
                </div>
              </div>
            </el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="newChatDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="createPrivateChat" :disabled="!selectedTeacher">开始聊天</el-button>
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
          <img :src="'https://picsum.photos/32/32'" :alt="member.username" class="member-avatar" />
          <span>{{ member.nickname || member.username || '未知' }}</span>
          <el-tag v-if="member?.role === 'admin'" size="small" type="success">管理员</el-tag>
        </div>
      </div>
    </el-dialog>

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
import { useRoute } from 'vue-router'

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
const selectedTeacher = ref<UserInfo | null>(null)
const teacherOptions = ref<UserInfo[]>([])
const searchingTeachers = ref(false)
const membersDialogVisible = ref(false)
const chatSearchQuery = ref('')
const messageListRef = ref<HTMLElement>();
const unreadMessagesCount = ref(0); // 添加未读消息计数

// 文件上传相关
const imageInputRef = ref<HTMLInputElement>();
const fileInputRef = ref<HTMLInputElement>();
const previewFiles = ref<Array<{
  type: 'image' | 'file'
  file: File
  url: string
  name: string
  size: number
}>>([]);

// 预览图片相关状态
const imageDialogVisible = ref(false)
const previewImageUrl = ref('')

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

// 打开新聊天对话框
const openNewChatDialog = () => {
  newChatDialogVisible.value = true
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

// 获取发送人头像
const getSenderAvatar = (message: Message) => {
  // 简化实现，实际项目中应根据消息中的sender_id获取头像
  return message.sender_id === currentUserId.value ? 
    'https://picsum.photos/48/48?random=1' : 
    'https://picsum.photos/48/48?random=' + message.sender_id;
}

// 获取发送人姓名
const getSenderName = (message: Message) => {
  // 简化实现，实际项目中应根据消息中的sender_id获取姓名
  return message.sender_id === currentUserId.value ? '我' : '对方'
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

// 导入文件API
import { fileAPI } from '@/api/file'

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
      if (response && response.data && (response.data as any).file_url) {
        await sendMessage((response.data as any).file_url, previewFile.type === 'image' ? MessageType.IMAGE : MessageType.FILE)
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

// 搜索教师
const searchTeachers = async (query: string) => {
  if (!query.trim()) {
    teacherOptions.value = []
    return
  }
  
  searchingTeachers.value = true
  try {
    const response = await userAPI.getUserList({
      keyword: query,
      page: 1,
      pageSize: 20
    })
    teacherOptions.value = response.data.list
    // 过滤出教师用户
    // const studentResponse = await userAPI.getUserProfile()
    // const studentId = studentResponse.data.id
    // const enrollmentsResponse = await enrollmentAPI.getStudentEnrollments(studentId)
    
    // const teacherIds = new Set(enrollmentsResponse.data.list.map((e: any) => e.teacher_id))
    // teacherOptions.value = teacherOptions.value.filter(user => teacherIds.has(user.id))
  } catch (error) {
    console.error('搜索教师失败:', error)
  } finally {
    searchingTeachers.value = false
  }
}

// 创建私聊
const createPrivateChat = async () => {
  if (!selectedTeacher.value) return
  
  try {
    const response = await messageAPI.createPrivateChat({
      user_id: selectedTeacher.value.id
    })
    
    newChatDialogVisible.value = false
    selectedTeacher.value = null
    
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

// 获取路由信息
const route = useRoute()

// 检查并处理URL参数中的userId
const handleUrlUserId = async () => {
  const userId = route.query.userId
  if (!userId) return
  
  const targetUserId = parseInt(userId as string)
  if (isNaN(targetUserId)) return
  
  try {
    // 获取目标用户信息
    const userResponse = await userAPI.getUserInfo(targetUserId)
    const targetUser = userResponse.data
    
    // 检查是否已存在与该用户的私聊
    const existingChat = chats.value.find(chat => 
      chat.type === 'private' && 
      chat.members && 
      chat.members.some(member => member.id === targetUserId)
    )
    
    if (existingChat) {
      // 如果存在私聊，直接选择
      await selectChat(existingChat)
      ElMessage.success(`已切换到与 ${targetUser.nickname || targetUser.username} 的聊天`)
    } else {
      // 如果不存在私聊，创建新的私聊
      await createChatWithUser(targetUser)
    }
  } catch (error) {
    console.error('处理URL参数userId失败:', error)
    ElMessage.error('无法找到指定用户或创建聊天失败')
  }
}

// 与指定用户创建聊天
const createChatWithUser = async (targetUser: UserInfo) => {
  try {
    const response = await messageAPI.createPrivateChat({
      user_id: targetUser.id
    })
    
    // 刷新聊天列表
    await fetchChats()
    
    // 找到新创建的聊天并选中
    const newChat = chats.value.find(chat => chat.id === response.data.id)
    if (newChat) {
      await selectChat(newChat)
      ElMessage.success(`已创建与 ${targetUser.nickname || targetUser.username} 的聊天`)
    }
  } catch (error) {
    console.error('创建聊天失败:', error)
    ElMessage.error('创建聊天失败')
  }
}

// 初始化
onMounted(async () => {
  await getCurrentUser()
  await fetchChats()
  
  // 处理URL参数中的userId
  await handleUrlUserId()
  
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
const pollTimer = ref<NodeJS.Timeout | null>(null)
</script>

<style lang="scss" scoped>
.student-messages {
  padding: 20px;
  .page-header {
    margin-bottom: 20px;
    h2 {
      font-size: 24px;
      font-weight: bold;
      margin-bottom: 5px;
    }
    .subtitle {
      color: #606266;
    }
  }

  .messages-container {
    display: flex;
    gap: 20px;
    .chat-list {
      width: 300px;
      .chat-list-card {
        height: calc(100vh - 180px);
        display: flex;
        flex-direction: column;
        .card-header {
          display: flex;
          justify-content: space-between;
          align-items: center;
        }
        .chat-search {
          margin-bottom: 15px;
        }
        .chat-list-content {
          flex: 1;
          overflow-y: auto;
          .chat-item {
            padding: 12px 15px;
            border-bottom: 1px solid #f0f0f0;
            cursor: pointer;
            display: flex;
            align-items: center;
            &:hover {
              background-color: #f5f5f5;
            }
            &.active {
              background-color: #f0f9ff;
            }
            .chat-avatar {
              width: 48px;
              height: 48px;
              border-radius: 50%;
              overflow: hidden;
              margin-right: 12px;
              position: relative;
              img {
                width: 100%;
                height: 100%;
                object-fit: cover;
              }
              .unread-dot {
                position: absolute;
                top: -3px;
                right: -3px;
                width: 20px;
                height: 20px;
                background-color: #f56c6c;
                color: white;
                border-radius: 50%;
                display: flex;
                justify-content: center;
                align-items: center;
                font-size: 12px;
              }
            }
            .chat-info {
              flex: 1;
              overflow: hidden;
              .chat-name {
                font-weight: 500;
                margin-bottom: 2px;
                white-space: nowrap;
                overflow: hidden;
                text-overflow: ellipsis;
              }
              .chat-last-message {
                font-size: 12px;
                color: #606266;
                white-space: nowrap;
                overflow: hidden;
                text-overflow: ellipsis;
              }
              .chat-time {
                font-size: 12px;
                color: #909399;
                text-align: right;
              }
            }
          }
          .empty-chat {
            padding: 40px 0;
            text-align: center;
          }
        }
      }
    }

    .message-area {
      flex: 1;
      display: flex;
      flex-direction: column;
      .message-card {
        flex: 1;
        display: flex;
        flex-direction: column;
        min-height: 0;
        .message-header {
          display: flex;
          justify-content: space-between;
          align-items: center;
          .chat-title {
            display: flex;
            align-items: center;
            .title-avatar {
              width: 36px;
              height: 36px;
              border-radius: 50%;
              margin-right: 10px;
            }
          }
          .chat-actions {
            display: flex;
            gap: 10px;
          }
        }
        .message-list {
          flex: 1;
          overflow-y: auto;
          padding: 15px;
          max-height: calc(100vh - 280px);
          .empty-messages {
            padding: 60px 0;
            text-align: center;
          }
          .message-item {
            margin-bottom: 15px;
            display: flex;
            .sender-info {
              display: flex;
              align-items: center;
              margin-bottom: 5px;
              .sender-avatar {
                width: 32px;
                height: 32px;
                border-radius: 50%;
                margin-right: 8px;
              }
              .sender-name {
                font-size: 12px;
                color: #606266;
              }
            }
            .received-info {
              flex-direction: row;
              
            }
            .sent-info {
              flex-direction: row-reverse;
              
              .sender-avatar {
                margin-right: 0;
                margin-left: 8px;
              }
            }
            .message-content {
              max-width: 70%;
              min-width: 100px;
              .message-text {
                padding: 10px 15px;
                border-radius: 8px;
                word-break: break-word;
                line-height: 1.5;
              }
              .message-image {
                img {
                  max-width: 100%;
                  border-radius: 8px;
                  cursor: pointer;
                }
              }
              .message-file {
                .file-card {
                  display: flex;
                  align-items: center;
                  padding: 10px 15px;
                  border-radius: 8px;
                  background-color: #f5f5f5;
                  cursor: pointer;
                  .file-icon {
                    margin-right: 10px;
                    color: #606266;
                  }
                  .file-info {
                    flex: 1;
                    .file-name {
                      font-size: 14px;
                      margin-bottom: 2px;
                    }
                    .file-size {
                      font-size: 12px;
                      color: #909399;
                    }
                  }
                  .download-icon {
                    color: #606266;
                  }
                }
              }
              .message-time {
                font-size: 12px;
                color: #909399;
                text-align: right;
                margin-top: 5px;
              }
            }
            &.sent {
              justify-content: flex-end;
              .message-content {
                .message-text {
                  background-color: #4096ff;
                  color: white;
                }
              }
            }
            &.received {
              justify-content: flex-start;
              .message-content {
                .message-text {
                  background-color: #f5f5f5;
                }
              }
            }
          }
        }
        .message-input-area {
          padding: 15px;
          border-top: 1px solid #f0f0f0;
          .input-toolbar {
            margin-bottom: 10px;
            display: flex;
            gap: 10px;
          }
          .input-content {
            display: flex;
            gap: 10px;
            .el-input {
              flex: 1;
            }
          }
          .file-preview {
            margin-top: 10px;
            display: flex;
            flex-wrap: wrap;
            gap: 10px;
            .preview-item {
              width: 100px;
              height: 100px;
              position: relative;
              border: 1px solid #f0f0f0;
              border-radius: 4px;
              overflow: hidden;
              .preview-image {
                width: 100%;
                height: 100%;
                object-fit: cover;
              }
              .preview-file {
                width: 100%;
                height: 100%;
                display: flex;
                flex-direction: column;
                justify-content: center;
                align-items: center;
                padding: 5px;
                .file-name {
                  font-size: 12px;
                  text-align: center;
                  overflow: hidden;
                  text-overflow: ellipsis;
                  white-space: nowrap;
                  width: 100%;
                }
                .file-size {
                  font-size: 10px;
                  color: #909399;
                }
              }
              .remove-btn {
                position: absolute;
                top: 2px;
                right: 2px;
                width: 20px;
                height: 20px;
                background-color: rgba(0, 0, 0, 0.5);
                color: white;
                border-radius: 50%;
                display: flex;
                justify-content: center;
                align-items: center;
                padding: 0;
              }
            }
          }
        }
      }
    }

    .empty-area {
      flex: 1;
      .el-card {
        height: calc(100vh - 180px);
        display: flex;
        justify-content: center;
        align-items: center;
        .empty-content {
          text-align: center;
          .el-icon {
            margin-bottom: 20px;
          }
          h3 {
            font-size: 18px;
            margin-bottom: 10px;
          }
          p {
            color: #909399;
          }
        }
      }
    }
  }

  // 群组成员对话框样式
  .members-list {
    max-height: 400px;
    overflow-y: auto;
    .member-item {
      display: flex;
      align-items: center;
      padding: 10px 0;
      border-bottom: 1px solid #f0f0f0;
      .member-avatar {
        width: 32px;
        height: 32px;
        border-radius: 50%;
        margin-right: 10px;
      }
    }
  }

  // 教师选择下拉框样式
  .teacher-option {
    display: flex;
    align-items: center;
    .option-avatar {
      width: 36px;
      height: 36px;
      border-radius: 50%;
      margin-right: 10px;
    }
    .option-email {
      font-size: 12px;
      color: #909399;
    }
  }
}

// 响应式调整
@media (max-width: 992px) {
  .messages-container {
    flex-direction: column;
    .chat-list {
      width: 100%;
      .chat-list-card {
        height: 300px;
      }
    }
    .message-area {
      .message-card {
        height: calc(100vh - 500px);
      }
    }
  }
}
</style>