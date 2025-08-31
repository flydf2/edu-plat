<template>
  <div class="live-home">
    <div class="welcome-banner">
      <div class="banner-content">
        <h1>🎥 欢迎来到家教直播平台</h1>
        <p>高质量的在线教育直播服务</p>
        
        <div class="quick-actions">
          <router-link v-if="!authStore.isAuthenticated" to="/auth/login" class="action-btn primary">
            <el-icon><User /></el-icon>
            立即登录
          </router-link>
          <router-link v-if="authStore.canCreateLive" to="/live/create" class="action-btn success">
            <el-icon><Plus /></el-icon>
            创建直播
          </router-link>
          <button class="action-btn info" @click="exploreFeatures">
            <el-icon><Search /></el-icon>
            探索功能
          </button>
        </div>
      </div>
    </div>
    
    <div class="features-section">
      <div class="container">
        <h2>✨ 平台特色</h2>
        <div class="features-grid">
          <div class="feature-card">
            <el-icon class="feature-icon"><VideoCamera /></el-icon>
            <h3>高清直播</h3>
            <p>支持1080P高清直播，流畅观看体验</p>
          </div>
          
          <div class="feature-card">
            <el-icon class="feature-icon"><ChatDotSquare /></el-icon>
            <h3>实时互动</h3>
            <p>文字聊天、问答互动，打造沉浸式学习</p>
          </div>
          
          <div class="feature-card">
            <el-icon class="feature-icon"><Monitor /></el-icon>
            <h3>多端观看</h3>
            <p>支持PC、手机、平板多设备同步观看</p>
          </div>
          
          <div class="feature-card">
            <el-icon class="feature-icon"><FolderOpened /></el-icon>
            <h3>回放录制</h3>
            <p>自动录制回放，随时回顾学习内容</p>
          </div>
        </div>
      </div>
    </div>
    
    <div class="stats-section">
      <div class="container">
        <div class="stats-grid">
          <div class="stat-item">
            <div class="stat-number">1000+</div>
            <div class="stat-label">注册教师</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">10000+</div>
            <div class="stat-label">学生用户</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">50000+</div>
            <div class="stat-label">直播时长</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">99.9%</div>
            <div class="stat-label">稳定运行</div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 搜索和筛选部分 -->
    <div class="search-section">
      <div class="container">
        <div class="search-filters">
          <!-- 搜索框 -->
          <div class="search-box">
            <el-input
              v-model="searchKeyword"
              placeholder="搜索直播间、主播或内容..."
              size="large"
              clearable
              @keyup.enter="handleSearch"
              @clear="handleClearSearch"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
              <template #append>
                <el-button @click="handleSearch" type="primary">搜索</el-button>
              </template>
            </el-input>
          </div>
          
          <!-- 筛选选项 -->
          <div class="filter-options">
            <el-select
              v-model="selectedCategory"
              placeholder="选择分类"
              clearable
              @change="handleCategoryChange"
              style="width: 150px"
            >
              <el-option
                v-for="category in liveStore.categories"
                :key="category.value"
                :label="category.label"
                :value="category.value"
              >
                <span>{{ category.label }}</span>
                <span style="float: right; color: #8492a6; font-size: 13px">
                  {{ category.count }}
                </span>
              </el-option>
            </el-select>
            
            <el-select
              v-model="selectedStatus"
              placeholder="选择状态"
              @change="handleStatusChange"
              style="width: 120px"
            >
              <el-option label="全部" value="" />
              <el-option label="正在直播" value="live" />
              <el-option label="预约中" value="created" />
              <el-option label="已结束" value="ended" />
            </el-select>
            
            <el-select
              v-model="sortOption"
              placeholder="排序方式"
              @change="handleSortChange"
              style="width: 140px"
            >
              <el-option label="观看人数" value="viewer_count" />
              <el-option label="创建时间" value="created_at" />
              <el-option label="开播时间" value="started_at" />
            </el-select>
            
            <el-button @click="handleRefresh" :icon="Refresh">
              刷新
            </el-button>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 直播间列表部分 -->
    <div class="rooms-section">
      <div class="container">
        <div class="section-header">
          <div>
            <h2>{{ getSectionTitle() }}</h2>
            <div class="section-subtitle" v-if="liveStore.liveRooms.length > 0">
              共找到 {{ liveStore.pagination.total }} 个直播间
            </div>
          </div>
          
          <div class="section-meta" v-if="hasAppliedFilters">
            <span>已应用筛选条件:</span>
            <span v-if="searchKeyword" class="search-keyword">"{{ searchKeyword }}"</span>
            <span v-if="selectedCategory" class="filter-tag">
              分类: {{ liveStore.categories.find(c => c.value === selectedCategory)?.label }}
            </span>
            <span v-if="selectedStatus" class="filter-tag">
              状态: {{ selectedStatus === 'live' ? '正在直播' : selectedStatus === 'created' ? '预约中' : '已结束' }}
            </span>
          </div>
        </div>
        
        <!-- 加载状态 -->
        <div v-if="liveStore.loading.list" class="loading-state">
          <el-skeleton :rows="6" animated />
        </div>
        
        <!-- 直播间网格 -->
        <div v-else-if="liveStore.liveRooms.length > 0" class="rooms-grid">
          <LiveRoomCard
            v-for="room in liveStore.liveRooms"
            :key="room.room_id"
            :room="room"
          />
        </div>
        
        <!-- 空状态 -->
        <div v-else class="empty-state">
          <el-empty description="暂无直播间">
            <template #image>
              <el-icon size="80" color="#ddd"><VideoCamera /></el-icon>
            </template>
            <template #description>
              <span v-if="searchKeyword">没有找到与 "{{ searchKeyword }}" 相关的直播间</span>
              <span v-else-if="selectedCategory">该分类下暂无直播间</span>
              <span v-else>暂无正在进行的直播</span>
            </template>
            <el-button type="primary" @click="handleClearSearch" v-if="searchKeyword || selectedCategory">
              清除筛选条件
            </el-button>
          </el-empty>
        </div>
        
        <!-- 加载更多 -->
        <div v-if="liveStore.pagination.hasMore && liveStore.liveRooms.length > 0" class="load-more">
          <el-button
            @click="handleLoadMore"
            :loading="liveStore.loading.list"
            size="large"
            class="load-more-btn"
          >
            <el-icon><ArrowDown /></el-icon>
            加载更多
          </el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import { useLiveStore } from '@/store/modules/live'
import { liveAPI } from '@/api/live'
import { isDevelopmentMode } from '@/config/app'
import { ElMessage } from 'element-plus'
import LiveRoomCard from '@/components/LiveRoomCard.vue'
import { 
  User, Plus, Search, VideoCamera, ChatDotSquare, 
  Monitor, FolderOpened, Refresh, ArrowDown
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const liveStore = useLiveStore()

// 搜索和筛选状态
const searchKeyword = ref('')
const selectedCategory = ref('')
const selectedStatus = ref('live')
const sortOption = ref('viewer_count')

// 计算属性
const hasAppliedFilters = computed(() => {
  return selectedCategory.value || selectedStatus.value !== 'live' || sortOption.value !== 'viewer_count'
})

// 获取章节标题
const getSectionTitle = () => {
  if (searchKeyword.value) return '🔍 搜索结果'
  if (selectedCategory.value) {
    const category = liveStore.categories.find(c => c.value === selectedCategory.value)
    return `📂 ${category?.label || '分类'} 直播间`
  }
  if (selectedStatus.value === 'live') return '📺 正在直播'
  return '📝 全部直播间'
}

// 处理搜索
const handleSearch = async () => {
  if (!searchKeyword.value.trim()) {
    await loadDefaultRooms()
    return
  }
  
  try {
    await liveStore.searchLiveRooms(searchKeyword.value.trim())
  } catch (error: any) {
    ElMessage.error(error.message || '搜索失败')
  }
}

// 其他处理函数
const handleClearSearch = async () => {
  searchKeyword.value = ''
  selectedCategory.value = ''
  selectedStatus.value = 'live'
  sortOption.value = 'viewer_count'
  await loadDefaultRooms()
}

// 探索功能
const exploreFeatures = () => {
  // 滚动到功能介绍部分
  const featuresSection = document.querySelector('.features-section')
  if (featuresSection) {
    featuresSection.scrollIntoView({ behavior: 'smooth' })
  }
}

const handleCategoryChange = async () => {
  await loadRooms()
}

const handleStatusChange = async () => {
  await loadRooms()
}

const handleSortChange = async () => {
  await loadRooms()
}

const handleRefresh = async () => {
  await loadRooms()
  ElMessage.success('刷新成功')
}

const handleLoadMore = async () => {
  try {
    await liveStore.loadMoreRooms()
  } catch (error: any) {
    ElMessage.error(error.message || '加载失败')
  }
}

// 加载数据
const loadRooms = async () => {
  try {
    if (searchKeyword.value.trim()) {
      await liveStore.searchLiveRooms(searchKeyword.value.trim())
    } else {
      await liveStore.fetchLiveRooms({
        category: selectedCategory.value,
        status: selectedStatus.value,
        sort_by: sortOption.value,
        sort_order: 'desc'
      })
    }
  } catch (error: any) {
    ElMessage.error(error.message || '加载失败')
  }
}

const loadDefaultRooms = async () => {
  try {
    console.log('加载默认直播间...')
    await liveStore.fetchLiveRooms({
      status: 'live',
      sort_by: 'viewer_count',
      sort_order: 'desc'
    })
    console.log('直播间数据加载完成:', liveStore.liveRooms.length, '个直播间')
  } catch (error: any) {
    console.error('加载直播间失败:', error)
    ElMessage.error(error.message || '加载失败')
  }
}

// 监听路由查询参数
watch(
  () => route.query,
  (newQuery) => {
    if (newQuery.search && typeof newQuery.search === 'string') {
      searchKeyword.value = newQuery.search
      handleSearch()
    }
  },
  { immediate: true }
)

// 组件挂载时初始化
onMounted(async () => {
  try {
    console.log('开始获取分类数据...')
    await liveStore.fetchCategories()
    console.log('分类数据获取完成:', liveStore.categories)
  } catch (error) {
    console.error('获取分类失败:', error)
  }
  
  if (!route.query.search) {
    console.log('开始加载默认直播间...')
    await loadDefaultRooms()
  }
})
</script>

<style lang="scss" scoped>
.live-home {
  min-height: calc(100vh - 120px);
}

.welcome-banner {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 60px 20px;
  text-align: center;

  .banner-content {
    max-width: 800px;
    margin: 0 auto;

    h1 {
      font-size: 42px;
      margin-bottom: 16px;
      font-weight: 700;
    }

    p {
      font-size: 18px;
      margin-bottom: 32px;
      opacity: 0.9;
    }

    .quick-actions {
      display: flex;
      gap: 16px;
      justify-content: center;
      flex-wrap: wrap;

      .action-btn {
        display: inline-flex;
        align-items: center;
        gap: 6px;
        padding: 10px 20px;
        border-radius: 8px;
        text-decoration: none;
        font-size: 14px;
        font-weight: 500;
        border: none;
        cursor: pointer;
        transition: all 0.3s;

        &.primary {
          background: #409eff;
          color: white;
          &:hover { background: #66b1ff; }
        }

        &.success {
          background: #67c23a;
          color: white;
          &:hover { background: #85ce61; }
        }

        &.info {
          background: rgba(255, 255, 255, 0.2);
          color: white;
          border: 1px solid rgba(255, 255, 255, 0.3);
          &:hover { background: rgba(255, 255, 255, 0.3); }
        }
      }
    }
  }
}

.search-section {
  background: white;
  padding: 30px 20px;
  border-bottom: 1px solid #e5e7eb;

  .container {
    max-width: 1200px;
    margin: 0 auto;

    .search-filters {
      display: flex;
      flex-direction: column;
      gap: 20px;
      align-items: center;

      .search-box {
        width: 100%;
        max-width: 600px;
      }

      .filter-options {
        display: flex;
        gap: 12px;
        flex-wrap: wrap;
        align-items: center;
        justify-content: center;
      }
    }
  }
}

.stats-section {
  padding: 40px 20px;
  background: #f8fafc;

  .container {
    max-width: 1200px;
    margin: 0 auto;

    .stats-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
      gap: 30px;
      text-align: center;

      .stat-item {
        .stat-number {
          font-size: 32px;
          font-weight: 700;
          color: #667eea;
          margin-bottom: 8px;
        }

        .stat-label {
          color: #6b7280;
          font-size: 14px;
        }
      }
    }
  }
}

.popular-section,
.rooms-section {
  padding: 40px 20px;
  background: #f8fafc;

  .container {
    max-width: 1200px;
    margin: 0 auto;

    .section-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 30px;
      flex-wrap: wrap;
      gap: 16px;

      h2 {
        font-size: 28px;
        color: #1f2937;
        margin: 0;
      }

      .section-subtitle {
        color: #6b7280;
        font-size: 14px;
      }

      .section-meta {
        display: flex;
        align-items: center;
        gap: 12px;
        color: #6b7280;
        font-size: 14px;

        .search-keyword {
          background: #e0e7ff;
          color: #3730a3;
          padding: 4px 8px;
          border-radius: 4px;
          font-weight: 500;
        }
        
        .filter-tag {
          background: #f3f4f6;
          color: #374151;
          padding: 4px 8px;
          border-radius: 4px;
          font-weight: 500;
          font-size: 12px;
        }
      }
    }

    .rooms-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
      gap: 24px;
      margin-bottom: 40px;
    }

    .loading-state {
      padding: 40px;
    }

    .empty-state {
      padding: 60px 20px;
      text-align: center;
    }

    .load-more {
      text-align: center;
      padding: 20px;

      .load-more-btn {
        min-width: 200px;
      }
    }
  }
}

.features-section {
  padding: 60px 20px;
  background: white;

  .container {
    max-width: 1200px;
    margin: 0 auto;

    h2 {
      text-align: center;
      font-size: 32px;
      margin-bottom: 50px;
      color: #1f2937;
    }

    .features-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
      gap: 30px;

      .feature-card {
        background: #f8fafc;
        padding: 32px 24px;
        border-radius: 12px;
        text-align: center;
        transition: all 0.3s;
        border: 1px solid #e5e7eb;

        &:hover {
          transform: translateY(-4px);
          box-shadow: 0 8px 25px rgba(0,0,0,0.1);
        }

        .feature-icon {
          font-size: 40px;
          color: #667eea;
          margin-bottom: 16px;
        }

        h3 {
          font-size: 18px;
          margin-bottom: 12px;
          color: #1f2937;
        }

        p {
          color: #6b7280;
          line-height: 1.6;
          font-size: 14px;
        }
      }
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .welcome-banner {
    padding: 40px 20px;

    .banner-content {
      h1 { font-size: 28px; }
      p { font-size: 16px; }
      .quick-actions {
        flex-direction: column;
        align-items: center;
        .action-btn {
          width: 200px;
          justify-content: center;
        }
      }
    }
  }

  .search-section {
    .search-filters {
      .filter-options {
        justify-content: flex-start;
      }
    }
  }

  .popular-section,
  .rooms-section {
    padding: 30px 15px;
    
    .container {
      .section-header {
        flex-direction: column;
        align-items: flex-start;
        gap: 8px;
        
        h2 { font-size: 24px; }
      }
      
      .rooms-grid {
        grid-template-columns: 1fr;
        gap: 16px;
      }
    }
  }

  .features-section {
    padding: 40px 20px;
    .container h2 {
      font-size: 24px;
      margin-bottom: 30px;
    }
  }
}
</style>