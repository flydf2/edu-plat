<template>
  <div class="live-chat">
    <!-- 聊天头部 -->
    <div class="chat-header">
      <div class="chat-title">
        <el-icon><ChatDotSquare /></el-icon>
        <span>聊天室 ({{ onlineCount }})</span>
      </div>
      <div class="chat-actions">
        <el-button 
          size="small" 
          :type="settingsVisible ? 'primary' : ''" 
          @click="toggleSettings"
        >
          <el-icon><Setting /></el-icon>
        </el-button>
      </div>
    </div>

    <!-- 聊天设置面板 -->
    <div v-if="settingsVisible" class="chat-settings">
      <div class="setting-item">
        <el-checkbox v-model="settings.showTimestamp">显示时间戳</el-checkbox>
      </div>
      <div class="setting-item">
        <el-checkbox v-model="settings.enableSound">消息提示音</el-checkbox>
      </div>
      <div class="setting-item">
        <el-checkbox v-model="settings.autoScroll">自动滚动</el-checkbox>
      </div>
    </div>

    <!-- 聊天消息区域 -->
    <div 
      ref="chatContainer" 
      class="chat-messages" 
      @scroll="handleScroll"
    >
      <div 
        v-for="message in messages" 
        :key="message.id"
        class="message-item"
        :class="getMessageClass(message)"
      >
        <!-- 系统消息 -->
        <div v-if="message.type === 'system'" class="system-message">
          <el-icon><InfoFilled /></el-icon>
          <span>{{ message.content }}</span>
        </div>

        <!-- 用户消息 -->
        <div v-else class="user-message">
          <div class="message-avatar">
            <el-avatar :src="message.user_avatar" :size="32">
              <el-icon><UserFilled /></el-icon>
            </el-avatar>
          </div>
          <div class="message-content">
            <div class="message-header">
              <span class="username" :class="getUsernameClass(message)">
                {{ message.username }}
              </span>
              <span v-if="message.user_role === 'teacher'" class="role-badge teacher">
                <el-icon><Star /></el-icon>
                教师
              </span>
              <span v-else-if="message.user_role === 'admin'" class="role-badge admin">
                <el-icon><Key /></el-icon>
                管理员
              </span>
              <span v-if="settings.showTimestamp" class="timestamp">
                {{ formatTime(message.created_at) }}
              </span>
            </div>
            <div class="message-text">
              <template v-if="message.type === 'text'">
                {{ message.content }}
              </template>
              <template v-else-if="message.type === 'emoji'">
                <span class="emoji-message">{{ message.content }}</span>
              </template>
              <template v-else-if="message.type === 'gift'">
                <div class="gift-message">
                  <el-icon><Present /></el-icon>
                  <span>赠送了 {{ message.gift_name }}</span>
                </div>
              </template>
            </div>
          </div>
          
          <!-- 消息操作 -->
          <div class="message-actions">
            <el-button 
              size="small" 
              text 
              @click="likeMessage(message)"
              :class="{ 'is-liked': message.is_liked }"
            >
              <el-icon><StarFilled /></el-icon>
              <span v-if="message.like_count > 0">{{ message.like_count }}</span>
            </el-button>
            <el-dropdown @command="(cmd: string) => handleMessageAction(cmd, message)">
              <el-button size="small" text>
                <el-icon><More /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="reply">回复</el-dropdown-item>
                  <el-dropdown-item command="copy">复制</el-dropdown-item>
                  <el-dropdown-item v-if="canDeleteMessage(message)" command="delete" divided>
                    删除
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </div>
      </div>

      <!-- 加载更多 -->
      <div v-if="hasMoreMessages" class="load-more">
        <el-button size="small" @click="loadMoreMessages" :loading="loadingMore">
          加载更多
        </el-button>
      </div>
    </div>

    <!-- 输入区域 -->
    <div class="chat-input">
      <!-- 回复提示 -->
      <div v-if="replyTo" class="reply-preview">
        <div class="reply-info">
          <span>回复 @{{ replyTo.username }}:</span>
          <span class="reply-content">{{ replyTo.content }}</span>
        </div>
        <el-button size="small" text @click="cancelReply">
          <el-icon><Close /></el-icon>
        </el-button>
      </div>

      <!-- 输入框 -->
      <div class="input-container">
        <el-input
          ref="inputRef"
          v-model="inputMessage"
          type="textarea"
          :rows="2"
          :maxlength="500"
          placeholder="说点什么..."
          :disabled="!authStore.isAuthenticated || inputDisabled"
          @keydown="handleKeydown"
          @input="handleInput"
        />
        <div class="input-actions">
          <!-- 表情按钮 -->
          <el-popover placement="top" :width="300" trigger="click">
            <template #reference>
              <el-button size="small" text>
                <el-icon><CirclePlus /></el-icon>
              </el-button>
            </template>
            <div class="emoji-panel">
              <div 
                v-for="emoji in emojiList" 
                :key="emoji"
                class="emoji-item"
                @click="insertEmoji(emoji)"
              >
                {{ emoji }}
              </div>
            </div>
          </el-popover>

          <!-- 礼物按钮 -->
          <el-button 
            v-if="enableGifts" 
            size="small" 
            text 
            @click="showGiftPanel"
          >
            <el-icon><Present /></el-icon>
          </el-button>

          <!-- 发送按钮 -->
          <el-button 
            type="primary" 
            size="small" 
            @click="sendMessage"
            :disabled="!canSend"
            :loading="sending"
          >
            发送
          </el-button>
        </div>
      </div>

      <!-- 字数统计 -->
      <div class="input-footer">
        <span class="char-count">{{ inputMessage.length }}/500</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { useAuthStore } from '@/store/modules/auth'
import { chatAPI, type LiveChat as LiveChatMessage } from '@/api/live'
import { ElMessage } from 'element-plus'
import { isDevelopmentMode } from '@/config/app'
import {
  ChatDotSquare, Setting, InfoFilled, UserFilled, Star, Key,
  Present, StarFilled, More, Close, CirclePlus
} from '@element-plus/icons-vue'

// Props
interface Props {
  roomId: string
  enableGifts?: boolean
  maxMessages?: number
}

const props = withDefaults(defineProps<Props>(), {
  enableGifts: true,
  maxMessages: 200
})

// Emits
const emit = defineEmits<{
  messageCount: [count: number]
  userJoin: [user: any]
  userLeave: [user: any]
}>()

const authStore = useAuthStore()

// 引用
const chatContainer = ref()
const inputRef = ref()

// 状态数据
const messages = ref<ChatMessage[]>([])
const inputMessage = ref('')
const sending = ref(false)
const loadingMore = ref(false)
const hasMoreMessages = ref(true)
const onlineCount = ref(0)
const settingsVisible = ref(false)
const inputDisabled = ref(false)
const replyTo = ref<ChatMessage | null>(null)

// 设置
const settings = reactive({
  showTimestamp: true,
  enableSound: true,
  autoScroll: true
})

// 表情列表
const emojiList = [
  '😀', '😃', '😄', '😁', '😅', '😂', '🤣', '😊', '😇', '🙂',
  '😉', '😌', '😍', '🥰', '😘', '😗', '😙', '😚', '😋', '😛',
  '😝', '😜', '🤪', '🤨', '🧐', '🤓', '😎', '🤩', '🥳', '😏',
  '👍', '👎', '👌', '🤝', '👏', '🙌', '🎉', '🎊', '❤️', '💕'
]

// 聊天消息接口
interface ChatMessage {
  id: string
  type: 'text' | 'emoji' | 'gift' | 'system'
  content: string
  username: string
  user_id: string
  user_avatar: string
  user_role: 'student' | 'teacher' | 'admin'
  created_at: string
  like_count: number
  is_liked: boolean
  reply_to?: string
  gift_name?: string
}

// 计算属性
const canSend = computed(() => {
  return inputMessage.value.trim().length > 0 && 
         !sending.value && 
         authStore.isAuthenticated &&
         !inputDisabled.value
})

// 获取消息样式类
const getMessageClass = (message: ChatMessage) => {
  return {
    'own-message': message.user_id === authStore.user?.id,
    'system-msg': message.type === 'system',
    'gift-msg': message.type === 'gift'
  }
}

// 获取用户名样式类
const getUsernameClass = (message: ChatMessage) => {
  return {
    'teacher-name': message.user_role === 'teacher',
    'admin-name': message.user_role === 'admin',
    'own-name': message.user_id === authStore.user?.id
  }
}

// 格式化时间
const formatTime = (timestamp: string) => {
  const date = new Date(timestamp)
  return date.toLocaleTimeString('zh-CN', { 
    hour: '2-digit', 
    minute: '2-digit' 
  })
}

// 切换设置面板
const toggleSettings = () => {
  settingsVisible.value = !settingsVisible.value
}

// 处理滚动
const handleScroll = () => {
  if (!settings.autoScroll) return
  
  const container = chatContainer.value
  if (container.scrollTop === 0 && hasMoreMessages.value) {
    loadMoreMessages()
  }
}

// 加载更多消息
const loadMoreMessages = async () => {
  if (loadingMore.value) return
  
  loadingMore.value = true
  try {
    // 模拟加载历史消息
    await new Promise(resolve => setTimeout(resolve, 500))
    
    const moreMessages: ChatMessage[] = [
      {
        id: `msg_${Date.now()}_1`,
        type: 'text',
        content: '这是历史消息1',
        username: '学生A',
        user_id: 'user_1',
        user_avatar: '',
        user_role: 'student',
        created_at: new Date(Date.now() - 10 * 60 * 1000).toISOString(),
        like_count: 0,
        is_liked: false
      },
      {
        id: `msg_${Date.now()}_2`,
        type: 'text',
        content: '这是历史消息2',
        username: '学生B',
        user_id: 'user_2',
        user_avatar: '',
        user_role: 'student',
        created_at: new Date(Date.now() - 15 * 60 * 1000).toISOString(),
        like_count: 2,
        is_liked: false
      }
    ]
    
    messages.value.unshift(...moreMessages)
    
    // 模拟没有更多消息
    if (messages.value.length > 50) {
      hasMoreMessages.value = false
    }
  } catch (error) {
    ElMessage.error('加载历史消息失败')
  } finally {
    loadingMore.value = false
  }
}

// 发送消息
const sendMessage = async () => {
  if (!canSend.value) return
  
  const content = inputMessage.value.trim()
  sending.value = true
  
  try {
    const newMessage: ChatMessage = {
      id: `msg_${Date.now()}_${Math.random()}`,
      type: 'text',
      content,
      username: authStore.user?.username || '匿名用户',
      user_id: String(authStore.user?.id || ''),
      user_avatar: authStore.user?.avatar || '',
      user_role: (authStore.user?.role as 'student' | 'teacher' | 'admin') || 'student',
      created_at: new Date().toISOString(),
      like_count: 0,
      is_liked: false,
      reply_to: replyTo.value?.id
    }
    
    // 添加到消息列表
    messages.value.push(newMessage)
    
    // 清空输入
    inputMessage.value = ''
    replyTo.value = null
    
    // 滚动到底部
    await nextTick()
    scrollToBottom()
    
    // 播放提示音
    if (settings.enableSound) {
      playNotificationSound()
    }
    
    // 更新消息计数
    emit('messageCount', messages.value.length)
    
  } catch (error) {
    ElMessage.error('发送失败，请重试')
  } finally {
    sending.value = false
  }
}

// 键盘事件处理
const handleKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Enter' && !event.shiftKey) {
    event.preventDefault()
    sendMessage()
  }
}

// 输入事件处理
const handleInput = () => {
  // 可以在这里添加打字状态通知
}

// 插入表情
const insertEmoji = (emoji: string) => {
  inputMessage.value += emoji
  inputRef.value?.focus()
}

// 显示礼物面板
const showGiftPanel = () => {
  ElMessage.info('礼物功能开发中')
}

// 点赞消息
const likeMessage = (message: ChatMessage) => {
  if (message.is_liked) {
    message.like_count--
    message.is_liked = false
  } else {
    message.like_count++
    message.is_liked = true
  }
}

// 处理消息操作
const handleMessageAction = async (command: string, message: ChatMessage) => {
  switch (command) {
    case 'reply':
      replyTo.value = message
      inputRef.value?.focus()
      break
    case 'copy':
      try {
        await navigator.clipboard.writeText(message.content)
        ElMessage.success('已复制到剪贴板')
      } catch {
        ElMessage.error('复制失败')
      }
      break
    case 'delete':
      if (canDeleteMessage(message)) {
        const index = messages.value.findIndex(m => m.id === message.id)
        if (index > -1) {
          messages.value.splice(index, 1)
          ElMessage.success('消息已删除')
        }
      }
      break
  }
}

// 检查是否可以删除消息
const canDeleteMessage = (message: ChatMessage) => {
  const user = authStore.user
  if (!user) return false
  
  // 自己的消息或管理员/教师可以删除
  return message.user_id === user.id || 
         user.role === 'admin' || 
         user.role === 'teacher'
}

// 取消回复
const cancelReply = () => {
  replyTo.value = null
}

// 滚动到底部
const scrollToBottom = () => {
  if (settings.autoScroll) {
    nextTick(() => {
      const container = chatContainer.value
      if (container) {
        container.scrollTop = container.scrollHeight
      }
    })
  }
}

// 播放提示音
const playNotificationSound = () => {
  try {
    const audio = new Audio('/sounds/message.mp3')
    audio.volume = 0.3
    audio.play().catch(() => {
      // 忽略播放失败
    })
  } catch {
    // 忽略音频创建失败
  }
}

// 模拟接收消息
const simulateReceiveMessage = () => {
  const mockMessages = [
    '这节课讲得很清楚！',
    '有个问题想请教老师',
    '👍 赞一个',
    '什么时候有下一节课？',
    '笔记记好了'
  ]
  
  const mockUsers = [
    { id: 'user_1', name: '学生A', avatar: '', role: 'student' },
    { id: 'user_2', name: '学生B', avatar: '', role: 'student' },
    { id: 'user_3', name: '学生C', avatar: '', role: 'student' }
  ]
  
  setInterval(() => {
    if (Math.random() > 0.7) { // 30% 概率收到消息
      const user = mockUsers[Math.floor(Math.random() * mockUsers.length)]
      const content = mockMessages[Math.floor(Math.random() * mockMessages.length)]
      
      const message: ChatMessage = {
        id: `msg_${Date.now()}_${Math.random()}`,
        type: 'text',
        content,
        username: user.name,
        user_id: user.id,
        user_avatar: user.avatar,
        user_role: user.role as any,
        created_at: new Date().toISOString(),
        like_count: 0,
        is_liked: false
      }
      
      messages.value.push(message)
      
      // 限制消息数量
      if (messages.value.length > props.maxMessages) {
        messages.value.shift()
      }
      
      scrollToBottom()
      
      if (settings.enableSound) {
        playNotificationSound()
      }
    }
  }, 5000)
}

// 监听设置变化
watch(() => settings.autoScroll, (newVal) => {
  if (newVal) {
    scrollToBottom()
  }
})

// 页面初始化
onMounted(() => {
  // 加载初始消息
  messages.value = [
    {
      id: 'welcome',
      type: 'system',
      content: '欢迎来到直播间！请遵守聊天规则，文明发言。',
      username: 'system',
      user_id: 'system',
      user_avatar: '',
      user_role: 'admin',
      created_at: new Date().toISOString(),
      like_count: 0,
      is_liked: false
    }
  ]
  
  onlineCount.value = Math.floor(Math.random() * 100) + 20
  
  scrollToBottom()
  
  // 开启消息模拟（开发环境）
  if (isDevelopmentMode()) {
    simulateReceiveMessage()
  }
})

// 清理
onUnmounted(() => {
  // 清理WebSocket连接等
})
</script>

<style lang="scss" scoped>
.live-chat {
  height: 100%;
  display: flex;
  flex-direction: column;
  background: white;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  overflow: hidden;

  .chat-header {
    padding: 12px 16px;
    border-bottom: 1px solid #e5e7eb;
    background: #f9fafb;
    display: flex;
    justify-content: space-between;
    align-items: center;

    .chat-title {
      display: flex;
      align-items: center;
      gap: 8px;
      font-weight: 600;
      color: #1f2937;

      .el-icon {
        color: #3b82f6;
      }
    }
  }

  .chat-settings {
    padding: 12px 16px;
    border-bottom: 1px solid #e5e7eb;
    background: #f3f4f6;
    font-size: 14px;

    .setting-item {
      margin-bottom: 8px;

      &:last-child {
        margin-bottom: 0;
      }
    }
  }

  .chat-messages {
    flex: 1;
    overflow-y: auto;
    padding: 12px;
    background: #fafafa;

    .load-more {
      text-align: center;
      padding: 8px 0;
    }

    .message-item {
      margin-bottom: 12px;

      &:last-child {
        margin-bottom: 0;
      }

      .system-message {
        text-align: center;
        padding: 6px 12px;
        background: rgba(59, 130, 246, 0.1);
        border-radius: 16px;
        font-size: 12px;
        color: #3b82f6;
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 4px;
        margin: 8px auto;
        max-width: fit-content;
      }

      .user-message {
        display: flex;
        gap: 8px;
        align-items: flex-start;

        .message-avatar {
          flex-shrink: 0;
        }

        .message-content {
          flex: 1;
          min-width: 0;

          .message-header {
            display: flex;
            align-items: center;
            gap: 6px;
            margin-bottom: 4px;
            flex-wrap: wrap;

            .username {
              font-size: 13px;
              font-weight: 600;
              color: #374151;

              &.teacher-name {
                color: #f59e0b;
              }

              &.admin-name {
                color: #ef4444;
              }

              &.own-name {
                color: #3b82f6;
              }
            }

            .role-badge {
              display: flex;
              align-items: center;
              gap: 2px;
              padding: 2px 6px;
              border-radius: 10px;
              font-size: 10px;
              font-weight: 500;

              &.teacher {
                background: #fef3c7;
                color: #d97706;
              }

              &.admin {
                background: #fee2e2;
                color: #dc2626;
              }
            }

            .timestamp {
              font-size: 11px;
              color: #9ca3af;
            }
          }

          .message-text {
            background: white;
            padding: 8px 12px;
            border-radius: 12px;
            font-size: 14px;
            line-height: 1.4;
            word-wrap: break-word;
            border: 1px solid #e5e7eb;

            .emoji-message {
              font-size: 18px;
            }

            .gift-message {
              display: flex;
              align-items: center;
              gap: 6px;
              color: #f59e0b;
              font-weight: 500;
            }
          }
        }

        .message-actions {
          opacity: 0;
          transition: opacity 0.2s;
          display: flex;
          flex-direction: column;
          gap: 4px;

          .el-button.is-liked {
            color: #ef4444;
          }
        }

        &:hover .message-actions {
          opacity: 1;
        }
      }

      &.own-message .user-message {
        flex-direction: row-reverse;

        .message-content .message-text {
          background: #dbeafe;
          border-color: #93c5fd;
        }
      }
    }
  }

  .chat-input {
    border-top: 1px solid #e5e7eb;
    background: white;

    .reply-preview {
      padding: 8px 16px;
      background: #f3f4f6;
      border-bottom: 1px solid #e5e7eb;
      display: flex;
      justify-content: space-between;
      align-items: center;

      .reply-info {
        font-size: 12px;
        color: #6b7280;

        .reply-content {
          color: #374151;
          font-weight: 500;
        }
      }
    }

    .input-container {
      padding: 12px 16px;

      .el-textarea {
        margin-bottom: 8px;
      }

      .input-actions {
        display: flex;
        justify-content: space-between;
        align-items: center;

        .emoji-panel {
          display: grid;
          grid-template-columns: repeat(10, 1fr);
          gap: 8px;
          max-height: 200px;
          overflow-y: auto;

          .emoji-item {
            width: 24px;
            height: 24px;
            display: flex;
            align-items: center;
            justify-content: center;
            cursor: pointer;
            border-radius: 4px;
            font-size: 16px;

            &:hover {
              background: #f3f4f6;
            }
          }
        }
      }
    }

    .input-footer {
      padding: 0 16px 8px;
      text-align: right;

      .char-count {
        font-size: 11px;
        color: #9ca3af;
      }
    }
  }
}

// 滚动条样式
.chat-messages::-webkit-scrollbar {
  width: 4px;
}

.chat-messages::-webkit-scrollbar-track {
  background: #f1f1f1;
}

.chat-messages::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 2px;
}

.chat-messages::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}
</style>