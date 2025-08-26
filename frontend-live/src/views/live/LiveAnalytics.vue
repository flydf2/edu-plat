<template>
  <div class="live-analytics">
    <!-- 页面头部 -->
    <div class="analytics-header">
      <div class="header-content">
        <div class="header-info">
          <h1>📊 直播数据分析</h1>
          <p>查看直播间的详细数据统计和分析报告</p>
        </div>
        <div class="header-actions">
          <el-button @click="goBack">
            <el-icon><ArrowLeft /></el-icon>
            返回
          </el-button>
        </div>
      </div>
    </div>

    <!-- 直播间信息 -->
    <div class="room-info-section" v-loading="loading">
      <div v-if="roomInfo" class="room-info-card">
        <div class="room-basic">
          <img 
            :src="roomInfo.cover_image || defaultCover" 
            :alt="roomInfo.title"
            class="room-cover"
          />
          <div class="room-details">
            <h2>{{ roomInfo.title }}</h2>
            <p class="room-id">房间ID: {{ roomInfo.room_id }}</p>
            <p class="room-status">
              状态: 
              <el-tag :type="getStatusType(roomInfo.status)">
                {{ getStatusText(roomInfo.status) }}
              </el-tag>
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- 数据分析内容 -->
    <div class="analytics-content">
      <div class="coming-soon">
        <el-icon class="coming-soon-icon"><DataAnalysis /></el-icon>
        <h3>数据分析功能即将上线</h3>
        <p>我们正在开发强大的数据分析功能，包括：</p>
        <ul class="feature-list">
          <li><el-icon><TrendCharts /></el-icon> 观众数据趋势分析</li>
          <li><el-icon><PieChart /></el-icon> 互动数据统计</li>
          <li><el-icon><DataBoard /></el-icon> 收益数据报表</li>
          <li><el-icon><Timer /></el-icon> 直播时长分析</li>
          <li><el-icon><View /></el-icon> 观看行为分析</li>
        </ul>
        <p class="tip">敬请期待！</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useLiveStore } from '@/store/modules/live'
import { ElMessage } from 'element-plus'
import { 
  ArrowLeft, DataAnalysis, TrendCharts, PieChart, 
  DataBoard, Timer, View 
} from '@element-plus/icons-vue'
import type { LiveRoom } from '@/api/live'

const router = useRouter()
const route = useRoute()
const liveStore = useLiveStore()

// 状态数据
const loading = ref(false)
const roomInfo = ref<LiveRoom | null>(null)

// 获取房间ID
const roomId = computed(() => route.params.roomId as string)

// 默认封面
const defaultCover = '/images/default-live-cover.jpg'

// 获取状态类型
const getStatusType = (status: string) => {
  const typeMap: Record<string, string> = {
    'live': 'success',
    'paused': 'warning',
    'created': 'info',
    'ended': 'danger'
  }
  return typeMap[status] || 'info'
}

// 获取状态文本
const getStatusText = (status: string) => {
  const textMap: Record<string, string> = {
    'live': '直播中',
    'paused': '暂停',
    'created': '待开播',
    'ended': '已结束'
  }
  return textMap[status] || '未知'
}

// 返回上一页
const goBack = () => {
  router.back()
}

// 加载房间信息
const loadRoomInfo = async () => {
  if (!roomId.value) {
    ElMessage.error('房间ID不能为空')
    router.push('/live/manage')
    return
  }

  loading.value = true
  try {
    const room = await liveStore.fetchLiveRoomDetail(roomId.value)
    roomInfo.value = room
  } catch (error: any) {
    ElMessage.error(error.message || '加载房间信息失败')
    router.push('/live/manage')
  } finally {
    loading.value = false
  }
}

// 页面初始化
onMounted(() => {
  loadRoomInfo()
})
</script>

<style lang="scss" scoped>
.live-analytics {
  min-height: calc(100vh - 60px);
  background: #f5f7fa;

  // 页面头部
  .analytics-header {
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

  // 直播间信息部分
  .room-info-section {
    max-width: 1200px;
    margin: 0 auto;
    padding: 20px;

    .room-info-card {
      background: white;
      border-radius: 12px;
      padding: 20px;
      box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);

      .room-basic {
        display: flex;
        gap: 20px;
        align-items: center;

        .room-cover {
          width: 120px;
          height: 68px;
          object-fit: cover;
          border-radius: 8px;
          flex-shrink: 0;
        }

        .room-details {
          flex: 1;

          h2 {
            margin: 0 0 8px;
            font-size: 18px;
            color: #1f2937;
          }

          .room-id {
            margin: 0 0 8px;
            font-size: 14px;
            color: #6b7280;
            font-family: monospace;
          }

          .room-status {
            margin: 0;
            font-size: 14px;
            color: #374151;
            display: flex;
            align-items: center;
            gap: 8px;
          }
        }
      }
    }
  }

  // 分析内容部分
  .analytics-content {
    max-width: 1200px;
    margin: 0 auto;
    padding: 0 20px 40px;

    .coming-soon {
      background: white;
      border-radius: 12px;
      padding: 60px 40px;
      text-align: center;
      box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);

      .coming-soon-icon {
        font-size: 64px;
        color: #3b82f6;
        margin-bottom: 20px;
      }

      h3 {
        font-size: 24px;
        color: #1f2937;
        margin: 0 0 12px;
        font-weight: 600;
      }

      p {
        font-size: 16px;
        color: #6b7280;
        margin: 0 0 24px;
      }

      .feature-list {
        list-style: none;
        padding: 0;
        margin: 0 0 32px;
        display: inline-block;
        text-align: left;

        li {
          display: flex;
          align-items: center;
          gap: 8px;
          padding: 8px 0;
          font-size: 14px;
          color: #374151;

          .el-icon {
            color: #3b82f6;
            font-size: 16px;
          }
        }
      }

      .tip {
        font-size: 14px;
        color: #3b82f6;
        font-weight: 500;
        margin: 0;
      }
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .live-analytics {
    .analytics-header {
      .header-content {
        flex-direction: column;
        gap: 16px;
        text-align: center;
      }
    }

    .room-info-section {
      padding: 16px;

      .room-info-card {
        padding: 16px;

        .room-basic {
          flex-direction: column;
          text-align: center;

          .room-cover {
            width: 160px;
            height: 90px;
          }
        }
      }
    }

    .analytics-content {
      padding: 0 16px 32px;

      .coming-soon {
        padding: 40px 24px;

        h3 {
          font-size: 20px;
        }

        .feature-list {
          text-align: center;
        }
      }
    }
  }
}
</style>