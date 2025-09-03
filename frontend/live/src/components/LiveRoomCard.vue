<template>
  <div class="live-room-card" @click="handleCardClick">
    <!-- 封面图片和状态 -->
    <div class="card-cover">
      <img 
        :src="room.cover_image || defaultCover" 
        :alt="room.title"
        class="cover-image"
        @error="handleImageError"
      />
      
      <!-- 直播状态标签 -->
      <div class="status-badge" :class="statusClass">
        <el-icon><VideoCamera /></el-icon>
        <span>{{ statusText }}</span>
      </div>
      
      <!-- 观看人数 -->
      <div class="viewer-count">
        <el-icon><View /></el-icon>
        <span>{{ formatViewerCount(room.viewer_count) }}</span>
      </div>
      
      <!-- 直播时长（仅直播中显示） -->
      <div v-if="room.status === 'live' && room.started_at" class="live-duration">
        {{ formatDuration(room.started_at) }}
      </div>
    </div>
    
    <!-- 直播间信息 -->
    <div class="card-content">
      <h3 class="room-title" :title="room.title">{{ room.title }}</h3>
      
      <div class="room-meta">
        <!-- 主播信息 -->
        <div class="host-info">
          <el-avatar :src="room.host_avatar" :size="24" class="host-avatar">
            <el-icon><UserFilled /></el-icon>
          </el-avatar>
          <span class="host-name">{{ room.host_name }}</span>
        </div>
        
        <!-- 分类标签 -->
        <el-tag type="info" size="small" class="category-tag">
          {{ room.category }}
        </el-tag>
      </div>
      
      <!-- 标签 -->
      <div v-if="room.tags && room.tags.length" class="room-tags">
        <el-tag 
          v-for="tag in room.tags.split(',').slice(0, 3)" 
          :key="tag" 
          size="small" 
          class="tag-item"
        >
          {{ tag.trim() }}
        </el-tag>
        <span v-if="room.tags.split(',').length > 3" class="more-tags">
          +{{ room.tags.split(',').length - 3 }}
        </span>
      </div>
      
      <!-- 互动数据 -->
      <div class="room-stats">
        <div class="stat-item">
          <el-icon><ChatDotSquare /></el-icon>
          <span>{{ formatCount(room.like_count) }}</span>
        </div>
        <div class="stat-item">
          <el-icon><Share /></el-icon>
          <span>{{ formatCount(room.share_count) }}</span>
        </div>
        <div v-if="room.is_recording" class="stat-item recording">
          <el-icon><VideoPlay /></el-icon>
          <span>录制中</span>
        </div>
      </div>
    </div>
    
    <!-- 悬浮操作按钮 -->
    <div class="card-actions">
      <!-- 房间所有者的直播控制按钮 -->
      <template v-if="isOwner">
        <!-- 开始直播按钮 -->
        <el-button 
          v-if="room.status === 'created'" 
          type="success" 
          size="small"
          @click.stop="handleStartLive"
        >
          <el-icon><VideoCamera /></el-icon>
          开始直播
        </el-button>
        
        <!-- 暂停直播按钮 -->
        <el-button 
          v-if="room.status === 'live'" 
          type="warning" 
          size="small"
          @click.stop="handlePauseLive"
        >
          <el-icon><VideoPause /></el-icon>
          暂停
        </el-button>
        
        <!-- 恢复直播按钮 -->
        <el-button 
          v-if="room.status === 'paused'" 
          type="success" 
          size="small"
          @click.stop="handleResumeLive"
        >
          <el-icon><VideoPlay /></el-icon>
          恢复
        </el-button>
        
        <!-- 进入工作台按钮 -->
        <el-button 
          v-if="room.status === 'live' || room.status === 'paused'" 
          type="primary" 
          size="small"
          @click.stop="handleStudio"
        >
          <el-icon><Monitor /></el-icon>
          工作台
        </el-button>
        
        <!-- 编辑按钮 -->
        <el-button 
          v-if="showEditButton" 
          type="info" 
          size="small"
          @click.stop="handleEdit"
          class="edit-btn"
        >
          <el-icon><Edit /></el-icon>
          编辑
        </el-button>
      </template>
      
      <!-- 非房间所有者的观看按钮 -->
      <template v-else>
        <el-button 
          v-if="room.status === 'live'" 
          type="primary" 
          size="small"
          @click.stop="handleWatch"
        >
          <el-icon><VideoPlay /></el-icon>
          观看
        </el-button>
        <el-button 
          v-else-if="room.status !== 'ended'" 
          type="info" 
          size="small" 
          disabled
        >
          {{ room.status === 'created' ? '待开播' : '已暂停' }}
        </el-button>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import type { LiveRoom } from '@/api/live'
import { 
  VideoCamera, View, UserFilled, ChatDotSquare, 
  Share, VideoPlay, Edit, VideoPause, Monitor
} from '@element-plus/icons-vue'

interface Props {
  room: LiveRoom
  showEditButton?: boolean
}

interface Emits {
  (e: 'startLive', room: LiveRoom): void
  (e: 'pauseLive', room: LiveRoom): void
  (e: 'resumeLive', room: LiveRoom): void
}

const props = withDefaults(defineProps<Props>(), {
  showEditButton: false
})
const emit = defineEmits<Emits>()
const router = useRouter()
const authStore = useAuthStore()

// 检查是否为房间所有者
const isOwner = computed(() => {
  if (!authStore.user) return false
  
  const currentUserId = authStore.user.id
  const roomUserId = props.room.user_id
  
  // 类型转换以确保正确比較
  const normalizedCurrentUserId = typeof currentUserId === 'string' ? parseInt(currentUserId) : currentUserId
  const normalizedRoomUserId = typeof roomUserId === 'string' ? parseInt(roomUserId) : roomUserId
  
  return normalizedRoomUserId === normalizedCurrentUserId
})

// 可以编辑（房间所有者且showEditButton为true）
const canEdit = computed(() => {
  return props.showEditButton && isOwner.value
})

// 默认封面图
const defaultCover = '/images/default-live-cover.jpg'

// 状态样式类
const statusClass = computed(() => {
  switch (props.room.status) {
    case 'live':
      return 'status-live'
    case 'paused':
      return 'status-paused'
    case 'created':
      return 'status-idle'
    default:
      return 'status-closed'
  }
})

// 状态文本
const statusText = computed(() => {
  switch (props.room.status) {
    case 'live':
      return '直播中'
    case 'paused':
      return '暂停'
    case 'created':
      return '待开播'
    default:
      return '已结束'
  }
})

// 格式化观看人数
const formatViewerCount = (count: number): string => {
  if (count >= 10000) {
    return `${(count / 10000).toFixed(1)}万`
  } else if (count >= 1000) {
    return `${(count / 1000).toFixed(1)}k`
  }
  return count.toString()
}

// 格式化数量
const formatCount = (count: number): string => {
  if (count >= 1000) {
    return `${(count / 1000).toFixed(1)}k`
  }
  return count.toString()
}

// 格式化直播时长
const formatDuration = (startedAt: string): string => {
  const start = new Date(startedAt)
  const now = new Date()
  const diff = Math.floor((now.getTime() - start.getTime()) / 1000)
  
  const hours = Math.floor(diff / 3600)
  const minutes = Math.floor((diff % 3600) / 60)
  
  if (hours > 0) {
    return `${hours}:${minutes.toString().padStart(2, '0')}:${(diff % 60).toString().padStart(2, '0')}`
  } else {
    return `${minutes}:${(diff % 60).toString().padStart(2, '0')}`
  }
}

// 处理图片加载错误
const handleImageError = (event: Event) => {
  const target = event.target as HTMLImageElement
  target.src = defaultCover
}

// 处理卡片点击
const handleCardClick = () => {
  if (props.room.status === 'live') {
    handleWatch()
  }
}

// 编辑直播间
const handleEdit = () => {
  router.push(`/live/edit/${props.room.room_id}`)
}

// 观看直播
const handleWatch = () => {
  router.push(`/live/room/${props.room.room_id}`)
}

// 开始直播
const handleStartLive = () => {
  emit('startLive', props.room)
}

// 暂停直播
const handlePauseLive = () => {
  emit('pauseLive', props.room)
}

// 恢复直播
const handleResumeLive = () => {
  emit('resumeLive', props.room)
}

// 进入直播工作台
const handleStudio = () => {
  router.push(`/live/studio/${props.room.room_id}`)
}
</script>

<style lang="scss" scoped>
.live-room-card {
  background: white;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
  transition: all 0.3s ease;
  cursor: pointer;
  position: relative;

  &:hover {
    transform: translateY(-4px);
    box-shadow: 0 8px 25px rgba(0,0,0,0.15);

    .card-actions {
      opacity: 1;
      transform: translateY(0);
    }
  }

  .card-cover {
    position: relative;
    width: 100%;
    height: 180px;
    overflow: hidden;

    .cover-image {
      width: 100%;
      height: 100%;
      object-fit: cover;
      transition: transform 0.3s ease;
    }

    &:hover .cover-image {
      transform: scale(1.05);
    }

    .status-badge {
      position: absolute;
      top: 8px;
      left: 8px;
      padding: 4px 8px;
      border-radius: 12px;
      font-size: 12px;
      font-weight: 500;
      display: flex;
      align-items: center;
      gap: 4px;
      backdrop-filter: blur(10px);

      &.status-live {
        background: rgba(239, 68, 68, 0.9);
        color: white;
      }

      &.status-paused {
        background: rgba(245, 158, 11, 0.9);
        color: white;
      }

      &.status-idle {
        background: rgba(107, 114, 128, 0.9);
        color: white;
      }

      &.status-closed {
        background: rgba(75, 85, 99, 0.9);
        color: white;
      }
    }

    .viewer-count {
      position: absolute;
      top: 8px;
      right: 8px;
      padding: 4px 8px;
      background: rgba(0, 0, 0, 0.7);
      color: white;
      border-radius: 12px;
      font-size: 12px;
      display: flex;
      align-items: center;
      gap: 4px;
    }

    .live-duration {
      position: absolute;
      bottom: 8px;
      left: 8px;
      padding: 4px 8px;
      background: rgba(239, 68, 68, 0.9);
      color: white;
      border-radius: 8px;
      font-size: 12px;
      font-weight: 500;
      font-family: monospace;
    }
  }

  .card-content {
    padding: 16px;

    .room-title {
      font-size: 16px;
      font-weight: 600;
      color: #1f2937;
      margin: 0 0 12px;
      line-height: 1.4;
      display: -webkit-box;
      -webkit-box-orient: vertical;
      -webkit-line-clamp: 2;
      overflow: hidden;
    }

    .room-meta {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-bottom: 12px;

      .host-info {
        display: flex;
        align-items: center;
        gap: 8px;
        flex: 1;

        .host-name {
          font-size: 14px;
          color: #6b7280;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }
      }

      .category-tag {
        flex-shrink: 0;
      }
    }

    .room-tags {
      display: flex;
      align-items: center;
      gap: 6px;
      margin-bottom: 12px;
      flex-wrap: wrap;

      .tag-item {
        font-size: 11px;
        height: 20px;
      }

      .more-tags {
        font-size: 12px;
        color: #9ca3af;
      }
    }

    .room-stats {
      display: flex;
      align-items: center;
      gap: 16px;

      .stat-item {
        display: flex;
        align-items: center;
        gap: 4px;
        font-size: 12px;
        color: #6b7280;

        &.recording {
          color: #ef4444;
        }

        .el-icon {
          font-size: 14px;
        }
      }
    }
  }

  .card-actions {
    position: absolute;
    bottom: 16px;
    right: 16px;
    opacity: 0;
    transform: translateY(10px);
    transition: all 0.3s ease;
    display: flex;
    gap: 8px;

    .edit-btn {
      min-width: auto;
      padding: 6px 12px;
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .live-room-card {
    .card-cover {
      height: 120px;
    }

    .card-content {
      padding: 12px;

      .room-title {
        font-size: 14px;
        -webkit-line-clamp: 1;
      }
    }
  }
}
</style>