<template>
  <div class="manage-live">
    <!-- 页面头部 -->
    <div class="manage-header">
      <div class="header-content">
        <div class="header-info">
          <h1>📊 直播管理</h1>
          <p>管理您的直播间，查看数据统计和设置</p>
        </div>
        <div class="header-actions">
          <el-button type="primary" @click="goToCreate">
            <el-icon><Plus /></el-icon>
            创建直播间
          </el-button>
        </div>
      </div>
    </div>

    <!-- 统计数据 -->
    <div class="stats-section">
      <div class="stats-grid">
        <div class="stat-card">
          <div class="stat-icon live">
            <el-icon><VideoCamera /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ stats.totalRooms }}</div>
            <div class="stat-label">总直播间</div>
          </div>
        </div>
        
        <div class="stat-card">
          <div class="stat-icon viewers">
            <el-icon><View /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ formatNumber(stats.totalViewers) }}</div>
            <div class="stat-label">总观看人数</div>
          </div>
        </div>
        
        <div class="stat-card">
          <div class="stat-icon hours">
            <el-icon><Timer /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ stats.totalHours }}h</div>
            <div class="stat-label">总直播时长</div>
          </div>
        </div>
        
        <div class="stat-card">
          <div class="stat-icon revenue">
            <el-icon><Money /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatNumber(stats.totalRevenue) }}</div>
            <div class="stat-label">总收益</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 直播间管理 -->
    <div class="rooms-section">
      <div class="section-header">
        <h2>我的直播间</h2>
        <div class="section-actions">
          <el-input
            v-model="searchQuery"
            placeholder="搜索直播间"
            style="width: 200px"
            clearable
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          <el-select v-model="filterStatus" placeholder="状态筛选" style="width: 120px">
            <el-option label="全部" value="" />
            <el-option label="直播中" value="live" />
            <el-option label="待开播" value="idle" />
            <el-option label="已结束" value="closed" />
          </el-select>
        </div>
      </div>

      <!-- 直播间列表 -->
      <div class="rooms-list" v-loading="loading">
        <div v-if="filteredRooms.length === 0" class="empty-state">
          <el-icon class="empty-icon"><FolderOpened /></el-icon>
          <p>暂无直播间</p>
          <el-button type="primary" @click="goToCreate">创建第一个直播间</el-button>
        </div>
        
        <div v-else class="rooms-grid">
          <LiveRoomCard 
            v-for="room in filteredRooms" 
            :key="room.room_id"
            :room="room"
            :show-edit-button="true"
            class="room-card-wrapper"
            @start-live="startLive"
            @pause-live="pauseLive"
            @resume-live="resumeLive"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import { useLiveStore } from '@/store/modules/live'
import { liveAPI } from '@/api/live'
import { isDevelopmentMode } from '@/config/app'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus, VideoCamera, View, Timer, Money, Search, FolderOpened,
  Clock, ChatDotSquare, Edit, DataAnalysis, More
} from '@element-plus/icons-vue'
import type { LiveRoom } from '@/api/live'
import LiveRoomCard from '@/components/LiveRoomCard.vue'

const router = useRouter()
const authStore = useAuthStore()
const liveStore = useLiveStore()

// 状态数据
const loading = ref(false)
const searchQuery = ref('')
const filterStatus = ref('')
const myRooms = ref<LiveRoom[]>([])

// 统计数据
const stats = reactive({
  totalRooms: 0,
  totalViewers: 0,
  totalHours: 0,
  totalRevenue: 0
})

// 默认封面
const defaultCover = '/images/default-live-cover.jpg'

// 过滤后的直播间列表
const filteredRooms = computed(() => {
  let rooms = myRooms.value
  
  // 搜索过滤
  if (searchQuery.value) {
    rooms = rooms.filter(room => 
      room.title.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
      room.room_id.toLowerCase().includes(searchQuery.value.toLowerCase())
    )
  }
  
  // 状态过滤
  if (filterStatus.value) {
    rooms = rooms.filter(room => room.status === filterStatus.value)
  }
  
  return rooms
})

// 格式化数字
const formatNumber = (num: number): string => {
  if (num >= 10000) {
    return `${(num / 10000).toFixed(1)}万`
  } else if (num >= 1000) {
    return `${(num / 1000).toFixed(1)}k`
  }
  return num.toString()
}

// 格式化时长
const formatDuration = (minutes: number): string => {
  const hours = Math.floor(minutes / 60)
  const mins = minutes % 60
  if (hours > 0) {
    return `${hours}h${mins}m`
  }
  return `${mins}m`
}

// 获取状态样式类
const getStatusClass = (status: string): string => {
  switch (status) {
    case 'live': return 'status-live'
    case 'paused': return 'status-paused'
    case 'idle': return 'status-idle'
    default: return 'status-closed'
  }
}

// 获取状态文本
const getStatusText = (status: string): string => {
  switch (status) {
    case 'live': return '直播中'
    case 'paused': return '暂停'
    case 'idle': return '待开播'
    default: return '已结束'
  }
}

// 获取分类标签类型
const getCategoryType = (category: string): string => {
  const typeMap: Record<string, string> = {
    '数学': 'primary',
    '语文': 'success',
    '英语': 'warning',
    '物理': 'info',
    '化学': 'danger'
  }
  return typeMap[category] || 'info'
}

// 跳转到创建页面
const goToCreate = () => {
  router.push('/live/create')
}

// 开始直播
const startLive = async (room: LiveRoom) => {
  try {
    await ElMessageBox.confirm(
      `确定要开始直播「${room.title}」吗？`,
      '开始直播',
      {
        confirmButtonText: '开始',
        cancelButtonText: '取消',
        type: 'info'
      }
    )
    
    loading.value = true
    
    // 使用真实API开始直播
    if (!isDevelopmentMode()) {
      await liveAPI.startLive(room.room_id)
    }
    
    // 更新本地状态
    room.status = 'live'
    room.started_at = new Date().toISOString()
    ElMessage.success('直播已开始')
    
    // 跳转到直播间管理
    router.push(`/live/studio/${room.room_id}`)
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '开始直播失败')
    }
  } finally {
    loading.value = false
  }
}

// 暂停直播
const pauseLive = async (room: LiveRoom) => {
  try {
    await ElMessageBox.confirm(
      `确定要暂停直播「${room.title}」吗？`,
      '暂停直播',
      {
        confirmButtonText: '暂停',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    loading.value = true
    
    // 使用真实API暂停直播
    if (!isDevelopmentMode()) {
      await liveAPI.pauseLive(room.room_id)
    }
    
    // 更新本地状态
    room.status = 'paused'
    ElMessage.success('直播已暂停')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '暂停直播失败')
    }
  } finally {
    loading.value = false
  }
}

// 恢复直播
const resumeLive = async (room: LiveRoom) => {
  try {
    await ElMessageBox.confirm(
      `确定要恢复直播「${room.title}」吗？`,
      '恢复直播',
      {
        confirmButtonText: '恢复',
        cancelButtonText: '取消',
        type: 'info'
      }
    )
    
    loading.value = true
    
    // 使用真实API恢复直播（使用开始接口）
    if (!isDevelopmentMode()) {
      await liveAPI.startLive(room.room_id)
    }
    
    // 更新本地状态
    room.status = 'live'
    ElMessage.success('直播已恢复')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '恢复直播失败')
    }
  } finally {
    loading.value = false
  }
}

// 查看直播间
const viewRoom = (room: LiveRoom) => {
  router.push(`/live/room/${room.room_id}`)
}

// 编辑直播间
const editRoom = (room: LiveRoom) => {
  router.push(`/live/edit/${room.room_id}`)
}

// 查看数据分析
const viewAnalytics = (room: LiveRoom) => {
  router.push(`/live/analytics/${room.room_id}`)
}

// 处理菜单命令
const handleMenuCommand = async (command: string, room: LiveRoom) => {
  switch (command) {
    case 'copy':
      await navigator.clipboard.writeText(`${window.location.origin}/live/room/${room.room_id}`)
      ElMessage.success('链接已复制到剪贴板')
      break
    case 'settings':
      router.push(`/live/settings/${room.room_id}`)
      break
    case 'delete':
      try {
        await ElMessageBox.confirm(
          `确定要删除直播间「${room.title}」吗？此操作不可恢复。`,
          '删除直播间',
          {
            confirmButtonText: '删除',
            cancelButtonText: '取消',
            type: 'error'
          }
        )
        
        loading.value = true
        
        // 使用真实API删除
        if (!isDevelopmentMode()) {
          await liveAPI.deleteLiveRoom(room.room_id)
        }
        
        // 更新本地状态
        const index = myRooms.value.findIndex(r => r.room_id === room.room_id)
        if (index > -1) {
          myRooms.value.splice(index, 1)
          stats.totalRooms--
        }
        ElMessage.success('直播间已删除')
      } catch (error: any) {
        if (error !== 'cancel') {
          ElMessage.error(error.message || '删除直播间失败')
        }
      } finally {
        loading.value = false
      }
      break
  }
}

// 加载数据
const loadData = async () => {
  loading.value = true
  try {
    // 使用真实API获取用户的直播间数据
    if (!isDevelopmentMode()) {
      // 生产环境使用真实API
      const response = await liveAPI.getMyRooms({ page: 1, page_size: 50 })
      // 根据API数据结构处理规范，访问路径应为response.data.rooms
      myRooms.value = response.data?.rooms || []
      
      // 获取统计数据（如果有对应的API）
      stats.totalRooms = myRooms.value.length
      stats.totalViewers = myRooms.value.reduce((sum, room) => sum + room.viewer_count, 0)
      stats.totalHours = Math.floor(myRooms.value.reduce((sum, room) => sum + (room.duration || 0), 0) / 60)
      // TODO: 如果有收益统计API，可以在这里调用
      stats.totalRevenue = 0
    } else {
      // 开发环境使用模拟数据
      const mockRooms: LiveRoom[] = [
        {
          id: 1,
          room_id: 'room_001',
          user_id: authStore.user?.id ? (typeof authStore.user.id === 'string' ? parseInt(authStore.user.id) : authStore.user.id) : 1,
          title: '高三数学冲刺班',
          description: '针对高考数学重点难点进行专题讲解',
          cover_image: '',
          category: '数学',
          tags: '高考,数学,冲刺',
          status: 'live',
          stream_key: 'key_001',
          stream_url: 'rtmp://localhost:1935/live/room_001',
          play_url: 'http://localhost:8080/hls/room_001.m3u8',
          hls_play_url: 'http://localhost:8080/hls/room_001.m3u8',
          record_url: '',
          viewer_count: 1250,
          like_count: 89,
          share_count: 23,
          duration: 7200, // 2小时（秒）
          max_viewers: 1500,
          is_recording: true,
          is_public: true,
          started_at: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
          host_name: authStore.user?.username || '张老师',
          host_avatar: '',
          host_id: authStore.user?.id ? authStore.user.id.toString() : '1'
        },
        {
          id: 2,
          room_id: 'room_002',
          user_id: authStore.user?.id ? (typeof authStore.user.id === 'string' ? parseInt(authStore.user.id) : authStore.user.id) : 1,
          title: '初中英语语法精讲',
          description: '系统讲解初中英语核心语法知识点',
          cover_image: '',
          category: '英语',
          tags: '初中,英语,语法',
          status: 'created',
          stream_key: 'key_002',
          stream_url: '',
          play_url: '',
          hls_play_url: '',
          record_url: '',
          viewer_count: 0,
          like_count: 156,
          share_count: 42,
          duration: 0,
          max_viewers: 0,
          is_recording: true,
          is_public: true,
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
          host_name: authStore.user?.username || '张老师',
          host_avatar: '',
          host_id: authStore.user?.id ? authStore.user.id.toString() : '1'
        },
        {
          id: 3,
          room_id: 'room_003',
          user_id: authStore.user?.id ? (typeof authStore.user.id === 'string' ? parseInt(authStore.user.id) : authStore.user.id) : 1,
          title: '小学作文写作技巧',
          description: '帮助小学生提高作文写作能力',
          cover_image: '',
          category: '语文',
          tags: '小学,语文,作文',
          status: 'ended',
          stream_key: 'key_003',
          stream_url: '',
          play_url: '',
          hls_play_url: '',
          record_url: 'http://localhost:8080/records/room_003.mp4',
          viewer_count: 0,
          like_count: 78,
          share_count: 15,
          duration: 5400, // 1.5小时（秒）
          max_viewers: 450,
          is_recording: false,
          is_public: true,
          started_at: new Date(Date.now() - 3 * 60 * 60 * 1000).toISOString(),
          ended_at: new Date(Date.now() - 1.5 * 60 * 60 * 1000).toISOString(),
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
          host_name: authStore.user?.username || '张老师',
          host_avatar: '',
          host_id: authStore.user?.id ? authStore.user.id.toString() : '1'
        }
      ]
      
      myRooms.value = mockRooms
      
      // 计算统计数据
      stats.totalRooms = mockRooms.length
      stats.totalViewers = mockRooms.reduce((sum, room) => sum + room.viewer_count + (room.max_viewers || 0), 0)
      stats.totalHours = Math.floor(mockRooms.reduce((sum, room) => sum + (room.duration || 0), 0) / 3600) // 转换为小时
      stats.totalRevenue = 12580 // 模拟收益数据
    }
    
  } catch (error: any) {
    console.error('加载直播间数据失败:', error)
    ElMessage.error(error.message || '加载数据失败')
  } finally {
    loading.value = false
  }
}

// 页面初始化
onMounted(async () => {
  // 检查权限
  if (!authStore.canCreateLive) {
    ElMessage.error('您没有管理直播间的权限')
    router.push('/live/home')
    return
  }
  
  await loadData()
})
</script>

<style lang="scss" scoped>
.manage-live {
  min-height: calc(100vh - 60px);
  background: #f5f7fa;
  
  // 页面头部
  .manage-header {
    background: white;
    border-bottom: 1px solid #e5e7eb;
    padding: 20px 0;
    
    .header-content {
      max-width: 1200px;
      margin: 0 auto;
      padding: 0 20px;
      display: flex;
      justify-content: space-between;
      align-items: center;
      
      .header-info {
        h1 {
          font-size: 24px;
          color: #1f2937;
          margin: 0 0 4px;
          font-weight: 600;
        }
        
        p {
          color: #6b7280;
          margin: 0;
          font-size: 14px;
        }
      }
    }
  }
  
  // 统计数据部分
  .stats-section {
    max-width: 1200px;
    margin: 0 auto;
    padding: 30px 20px;
    
    .stats-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
      gap: 20px;
      
      .stat-card {
        background: white;
        border-radius: 12px;
        padding: 24px;
        box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
        display: flex;
        align-items: center;
        gap: 16px;
        transition: transform 0.2s;
        
        &:hover {
          transform: translateY(-2px);
          box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
        }
        
        .stat-icon {
          width: 48px;
          height: 48px;
          border-radius: 12px;
          display: flex;
          align-items: center;
          justify-content: center;
          font-size: 24px;
          color: white;
          
          &.live {
            background: linear-gradient(135deg, #ef4444 0%, #dc2626 100%);
          }
          
          &.viewers {
            background: linear-gradient(135deg, #3b82f6 0%, #2563eb 100%);
          }
          
          &.hours {
            background: linear-gradient(135deg, #10b981 0%, #059669 100%);
          }
          
          &.revenue {
            background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%);
          }
        }
        
        .stat-content {
          flex: 1;
          
          .stat-value {
            font-size: 28px;
            font-weight: 700;
            color: #1f2937;
            line-height: 1;
            margin-bottom: 4px;
          }
          
          .stat-label {
            font-size: 14px;
            color: #6b7280;
          }
        }
      }
    }
  }
  
  // 直播间管理部分
  .rooms-section {
    max-width: 1200px;
    margin: 0 auto;
    padding: 0 20px 30px;
    
    .section-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 20px;
      
      h2 {
        font-size: 20px;
        color: #1f2937;
        margin: 0;
        font-weight: 600;
      }
      
      .section-actions {
        display: flex;
        gap: 12px;
        align-items: center;
      }
    }
    
    .rooms-list {
      background: white;
      border-radius: 12px;
      box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
      min-height: 400px;
      
      .empty-state {
        padding: 60px 20px;
        text-align: center;
        
        .empty-icon {
          font-size: 64px;
          color: #d1d5db;
          margin-bottom: 16px;
        }
        
        p {
          color: #6b7280;
          margin-bottom: 20px;
          font-size: 16px;
        }
      }
      
      .rooms-grid {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
        gap: 20px;
        padding: 20px;
        
        .room-card-wrapper {
          transition: all 0.3s ease;
          
          &:hover {
            transform: translateY(-4px);
          }
        }
      }
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .manage-live {
    .manage-header {
      .header-content {
        flex-direction: column;
        gap: 16px;
        text-align: center;
      }
    }
    
    .stats-section {
      padding: 20px;
      
      .stats-grid {
        grid-template-columns: 1fr;
        gap: 16px;
        
        .stat-card {
          padding: 20px;
        }
      }
    }
    
    .rooms-section {
      padding: 0 20px 20px;
      
      .section-header {
        flex-direction: column;
        gap: 16px;
        align-items: stretch;
        
        .section-actions {
          flex-direction: column;
          gap: 8px;
        }
      }
      
      .rooms-list .rooms-grid {
        grid-template-columns: 1fr;
        gap: 16px;
        padding: 16px;
      }
    }
  }
}
</style>