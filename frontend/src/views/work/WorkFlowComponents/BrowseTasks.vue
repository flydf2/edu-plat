<template>
  <div class="tab-content">
    <div class="content-header">
      <h3>📋 任务浏览</h3>
      <p>浏览任务广场，发现适合的教学机会</p>
    </div>
    
    <div class="browse-section">
      <div class="task-categories">
        <h4>任务分类</h4>
        <div class="category-grid">
          <div class="category-card" @click="switchCategory('tutoring')">
            <div class="category-icon">👨‍🏫</div>
            <div class="category-title">家教需求</div>
            <div class="category-desc">学生发布的学习需求</div>
          </div>
          <div class="category-card" @click="switchCategory('teaching')">
            <div class="category-icon">🎓</div>
            <div class="category-title">教学提供</div>
            <div class="category-desc">教师提供的教学服务</div>
          </div>
          <div class="category-card" @click="switchCategory('special')">
            <div class="category-icon">⭐</div>
            <div class="category-title">特色项目</div>
            <div class="category-desc">青苗计划、破茧计划等</div>
          </div>
        </div>
      </div>

      <div class="quick-stats">
        <h4>快速统计</h4>
        <div class="stats-grid">
          <div class="stat-item">
            <div class="stat-number">{{ taskStats.total_tasks || 0 }}</div>
            <div class="stat-label">总任务数</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">{{ taskStats.active_tasks || 0 }}</div>
            <div class="stat-label">活跃任务</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">{{ taskStats.new_tasks_today || 0 }}</div>
            <div class="stat-label">今日新增</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">{{ favoriteTasks.length }}</div>
            <div class="stat-label">收藏任务</div>
          </div>
        </div>
      </div>

      <!-- 收藏任务快速访问 -->
      <div v-if="favoriteTasks.length > 0" class="favorite-tasks">
        <h4>收藏的任务</h4>
        <div class="favorite-list">
          <div v-for="task in favoriteTasks.slice(0, 3)" :key="task.id" class="favorite-item">
            <div class="favorite-content">
              <h5>{{ task.task.title }}</h5>
              <p>{{ task.task.subject }} · {{ task.task.grade }}</p>
              <span class="price">¥{{ task.task.price?.amount }}</span>
            </div>
            <div class="favorite-actions">
              <el-button size="small" @click="selectTask(task.task)">查看</el-button>
              <el-button size="small" type="danger" @click="removeFavorite(task.task_id)">移除</el-button>
            </div>
          </div>
        </div>
      </div>

      <!-- 任务列表 -->
      <div class="task-list-section">
        <div class="section-header">
          <h4>智能推荐任务</h4>
          <div class="section-actions">
            <el-button size="small" @click="refreshTasks" :loading="loading">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
            <el-button size="small" @click="toggleViewMode">
              <el-icon><Grid /></el-icon>
              {{ viewMode === 'grid' ? '列表' : '网格' }}
            </el-button>
            <el-button size="small" @click="showRecommendationSettings">
              <el-icon><Setting /></el-icon>
              推荐设置
            </el-button>
          </div>
        </div>
        
        <!-- 推荐说明 -->
        <div class="recommendation-info">
          <el-alert
            title="智能推荐说明"
            type="info"
            :closable="false"
            show-icon
          >
            <template #default>
              <p>系统根据您的教学经验、学科专长、地理位置等因素，为您推荐最适合的任务。</p>
              <p>推荐算法会持续学习您的偏好，提供更精准的匹配。</p>
            </template>
          </el-alert>
        </div>
        
        <!-- 加载状态 -->
        <div v-if="loading" class="loading-container">
          <el-skeleton :rows="3" animated />
        </div>
        
        <!-- 任务列表 -->
        <div v-else-if="recommendedTasks.length > 0" class="task-list" :class="viewMode">
          <div v-for="task in recommendedTasks" :key="task.id" class="task-item" @click="selectTask(task)">
            <div class="task-header">
              <h5>{{ task.title }}</h5>
              <div class="task-meta">
                <el-tag :type="task.task_type === 'tutoring_request' ? 'primary' : 'success'">
                  {{ task.task_type === 'tutoring_request' ? '家教需求' : '教学提供' }}
                </el-tag>
                <el-tag size="small">{{ task.subject }}</el-tag>
                <el-tag size="small" type="info">{{ task.grade }}</el-tag>
              </div>
              <div class="task-actions">
                <el-button 
                  size="small" 
                  :type="task.is_favorite ? 'danger' : 'default'"
                  @click.stop="toggleFavorite(task)"
                  :loading="favoriteLoading === task.id"
                >
                  <el-icon><Star /></el-icon>
                  {{ task.is_favorite ? '取消收藏' : '收藏' }}
                </el-button>
                <el-button size="small" @click.stop="shareTask(task)">
                  <el-icon><Share /></el-icon>
                  分享
                </el-button>
              </div>
            </div>
            <div class="task-body">
              <p class="task-description">{{ task.description }}</p>
              <div class="task-info">
                <span class="price">¥{{ task.price?.amount }}/{{ task.price?.unit === 'per_hour' ? '小时' : '次' }}</span>
                <span class="location">{{ task.location?.address }}</span>
                <span class="applications">{{ task.applications_count }}人申请</span>
              </div>
              <div class="task-footer">
                <span class="publish-time">发布于 {{ formatDate(task.created_at) }}</span>
                <span class="urgency" v-if="task.urgency === 'high'">
                  <el-tag type="danger" size="small">紧急</el-tag>
                </span>
              </div>
            </div>
          </div>
        </div>
        
        <!-- 空状态 -->
        <div v-else class="empty-state">
          <el-empty description="暂无推荐任务">
            <el-button type="primary" @click="refreshTasks">刷新</el-button>
          </el-empty>
        </div>
        
        <!-- 分页 -->
        <div class="pagination-container" v-if="taskPagination.total > 0">
          <el-pagination
            v-model:current-page="taskPagination.current"
            v-model:page-size="taskPagination.pageSize"
            :page-sizes="[6, 12, 24, 48]"
            :total="taskPagination.total"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handlePageSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Refresh, Grid, Setting, Star, Share } from '@element-plus/icons-vue';
import { taskAPI } from '@/api/task';
import { collectAPI } from '@/api/collect';
import { useUserStore } from '@/store/modules/user';

const props = defineProps({
  taskStats: {
    type: Object,
    default: () => ({})
  },
  favoriteTasks: {
    type: Array,
    default: () => []
  },
  recommendedTasks: {
    type: Array,
    default: () => []
  },
  taskPagination: {
    type: Object,
    default: () => ({
      current: 1,
      pageSize: 6,
      total: 0
    })
  }
});

const emit = defineEmits([
  'switch-category',
  'select-task',
  'remove-favorite',
  'toggle-favorite',
  'share-task',
  'refresh-tasks',
  'toggle-view-mode',
  'show-recommendation-settings',
  'page-size-change',
  'current-change'
]);

const userStore = useUserStore();
const viewMode = ref('grid');
const loading = ref(false);
const favoriteLoading = ref(null);

// 响应式数据
const localTaskStats = ref({});
const localRecommendedTasks = ref([]);
const localFavoriteTasks = ref([]);
const localTaskPagination = ref({
  current: 1,
  pageSize: 6,
  total: 0
});

// 计算属性
const taskStats = computed(() => props.taskStats || localTaskStats.value);
const recommendedTasks = computed(() => props.recommendedTasks || localRecommendedTasks.value);
const favoriteTasks = computed(() => props.favoriteTasks || localFavoriteTasks.value);
const taskPagination = computed(() => props.taskPagination || localTaskPagination.value);

// 初始化数据
onMounted(async () => {
  await Promise.all([
    loadTaskStats(),
    loadRecommendedTasks(),
    loadFavoriteTasks()
  ]);
});

// 监听props变化
watch(() => props.taskStats, (newStats) => {
  if (newStats && Object.keys(newStats).length > 0) {
    localTaskStats.value = newStats;
  }
}, { immediate: true });

watch(() => props.recommendedTasks, (newTasks) => {
  if (newTasks && newTasks.length > 0) {
    localRecommendedTasks.value = newTasks;
  }
}, { immediate: true });

watch(() => props.favoriteTasks, (newFavorites) => {
  if (newFavorites && newFavorites.length > 0) {
    localFavoriteTasks.value = newFavorites;
  }
}, { immediate: true });

// API调用方法
const loadTaskStats = async () => {
  try {
    const response = await taskAPI.getTaskStats();
    localTaskStats.value = response;
  } catch (error) {
    console.error('加载任务统计失败:', error);
    ElMessage.error('加载任务统计失败');
  }
};

const loadRecommendedTasks = async () => {
  try {
    loading.value = true;
    const teacherId = userStore.userInfo?.id;
    if (!teacherId) {
      ElMessage.warning('请先登录');
      return;
    }

    const response = await taskAPI.getRecommendedTasks();
    
    // 处理返回的数据，添加收藏状态
    localRecommendedTasks.value = response.data.list.map(task => ({
      ...task,
      is_favorite: localFavoriteTasks.value.some(fav => fav.content_id === task.id)
    }));
    localTaskPagination.value.total = response.data.total;
  } catch (error) {
    console.error('加载推荐任务失败:', error);
    ElMessage.error('加载推荐任务失败');
  } finally {
    loading.value = false;
  }
};

const loadFavoriteTasks = async () => {
  try {
    const response = await collectAPI.getCollects('task', 1, 10);
    localFavoriteTasks.value = response.data.list;
  } catch (error) {
    console.error('加载收藏任务失败:', error);
    ElMessage.error('加载收藏任务失败');
  }
};

// 事件处理方法
const switchCategory = (category) => {
  emit('switch-category', category);
};

const selectTask = (task) => {
  emit('select-task', task);
};

const removeFavorite = async (taskId) => {
  try {
    await collectAPI.deleteCollect(taskId, 'task');
    ElMessage.success('已移除收藏');
    await loadFavoriteTasks();
    // 更新推荐任务中的收藏状态
    localRecommendedTasks.value = localRecommendedTasks.value.map(task => ({
      ...task,
      is_favorite: task.id === taskId ? false : task.is_favorite
    }));
  } catch (error) {
    console.error('移除收藏失败:', error);
    ElMessage.error('移除收藏失败');
  }
};

const toggleFavorite = async (task) => {
  try {
    favoriteLoading.value = task.id;
    
    if (task.is_favorite) {
      await collectAPI.deleteCollect(task.id, 'task');
      ElMessage.success('已取消收藏');
    } else {
      await collectAPI.createCollect({
        content_id: task.id,
        content_type: 'task'
      });
      ElMessage.success('已添加到收藏');
    }
    
    // 更新本地状态
    task.is_favorite = !task.is_favorite;
    await loadFavoriteTasks();
  } catch (error) {
    console.error('操作收藏失败:', error);
    ElMessage.error('操作收藏失败');
  } finally {
    favoriteLoading.value = null;
  }
};

const shareTask = async (task) => {
  try {
    // 生成任务分享链接
    const shareUrl = `${window.location.origin}/task/${task.id}`;
    
    // 复制链接到剪贴板
    if (navigator.clipboard) {
      await navigator.clipboard.writeText(shareUrl);
      ElMessage.success('链接已复制到剪贴板');
    } else {
      // 降级处理：创建临时输入框
      const tempInput = document.createElement('input');
      tempInput.value = shareUrl;
      document.body.appendChild(tempInput);
      tempInput.select();
      document.execCommand('copy');
      document.body.removeChild(tempInput);
      ElMessage.success('链接已复制到剪贴板');
    }
    
    console.log('分享链接:', shareUrl);
  } catch (error) {
    console.error('生成分享链接失败:', error);
    ElMessage.error('生成分享链接失败');
  }
};

const refreshTasks = async () => {
  await Promise.all([
    loadTaskStats(),
    loadRecommendedTasks(),
    loadFavoriteTasks()
  ]);
  ElMessage.success('数据已刷新');
};

const toggleViewMode = () => {
  viewMode.value = viewMode.value === 'grid' ? 'list' : 'grid';
  emit('toggle-view-mode', viewMode.value);
};

const showRecommendationSettings = () => {
  emit('show-recommendation-settings');
};

const handlePageSizeChange = async (size) => {
  localTaskPagination.value.pageSize = size;
  localTaskPagination.value.current = 1;
  await loadRecommendedTasks();
  emit('page-size-change', size);
};

const handleCurrentChange = async (current) => {
  localTaskPagination.value.current = current;
  await loadRecommendedTasks();
  emit('current-change', current);
};

const formatDate = (date) => {
  if (!date) return '';
  const d = new Date(date);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};
</script>

<style scoped>
.content-header {
  text-align: center;
  margin-bottom: 30px;
}

.content-header h3 {
  font-size: 24px;
  font-weight: bold;
  color: #333;
  margin-bottom: 10px;
}

.content-header p {
  font-size: 16px;
  color: #666;
}

.browse-section {
  display: grid;
  gap: 30px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.section-header h4 {
  margin: 0;
  font-size: 20px;
  font-weight: bold;
  color: #333;
}

.section-actions {
  display: flex;
  gap: 10px;
}

.recommendation-info {
  margin-bottom: 20px;
}

.recommendation-info .el-alert {
  margin-bottom: 0;
}

.recommendation-info p {
  margin: 5px 0;
  font-size: 14px;
  color: #666;
}

.category-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.category-card {
  background: linear-gradient(135deg, #f0f9ff 0%, #e6f7ff 100%);
  border: 1px solid #d9ecff;
  border-radius: 12px;
  padding: 25px;
  text-align: center;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}

.category-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 8px 25px rgba(56, 161, 243, 0.15);
}

.category-icon {
  font-size: 48px;
  margin-bottom: 15px;
}

.category-title {
  font-size: 18px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 10px;
}

.category-desc {
  font-size: 14px;
  color: #666;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 20px;
}

.stat-item {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
}

.stat-number {
  font-size: 28px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.favorite-tasks {
  margin-top: 30px;
}

.favorite-tasks h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

.favorite-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.favorite-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background-color: #fff7e6;
  border: 1px solid #ffd591;
  border-radius: 8px;
  padding: 15px;
}

.favorite-content h5 {
  font-size: 16px;
  font-weight: bold;
  color: #333;
  margin: 0 0 5px 0;
}

.favorite-content p {
  font-size: 14px;
  color: #666;
  margin: 0 0 5px 0;
}

.favorite-content .price {
  font-size: 16px;
  font-weight: bold;
  color: #f56c6c;
}

.favorite-actions {
  display: flex;
  gap: 8px;
}

.task-list-section {
  margin-top: 30px;
}

.task-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.task-list.grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(350px, 1fr));
  gap: 20px;
}

.task-list.list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.pagination-container {
  margin-top: 30px;
  display: flex;
  justify-content: center;
}

.task-item {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 15px;
  border: 1px solid #e9ecef;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}

.task-item:hover {
  transform: translateY(-3px);
  box-shadow: 0 4px 15px rgba(0,0,0,0.08);
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.task-header h5 {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  flex: 1;
  margin-right: 10px;
}

.task-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.task-meta {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.task-body {
  color: #666;
  font-size: 14px;
}

.task-description {
  line-height: 1.5;
  margin-bottom: 10px;
  color: #555;
}

.task-info {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  color: #999;
  margin-top: 10px;
}

.task-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid #f0f0f0;
}

.publish-time {
  font-size: 12px;
  color: #999;
}

.urgency {
  display: flex;
  align-items: center;
}

.task-info .price {
  color: #409eff;
  font-weight: bold;
}

.task-info .location {
  color: #666;
}

.task-info .applications {
  color: #999;
}

.loading-container {
  padding: 20px;
  text-align: center;
}

.empty-state {
  padding: 20px;
  text-align: center;
}

@media (max-width: 768px) {
  .category-grid {
    grid-template-columns: 1fr;
  }
  
  .stats-grid {
    grid-template-columns: 1fr;
  }

  .task-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }

  .task-meta {
    justify-content: flex-start;
  }

  .task-info {
    flex-direction: column;
    gap: 5px;
  }
}
</style>
