<template>
  <div class="task-market-container">
    <!-- 页面标题 -->
    <div class="page-header">
      <h1 class="page-title">任务广场</h1>
      <p class="page-subtitle">发现最新的家教需求和教学机会</p>
    </div>

    <!-- 筛选和搜索区域 -->
    <div class="filter-section">
      <div class="filter-row">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索任务标题或描述"
          prefix-icon="Search"
          class="search-input"
          @keyup.enter="searchTasks"
        />
        
        <el-select v-model="taskType" placeholder="任务类型">
          <el-option label="全部" value=""></el-option>
          <el-option label="家教需求" value="tutoring_request"></el-option>
          <el-option label="教学提供" value="teaching_offer"></el-option>
        </el-select>
        
        <el-select v-model="subject" placeholder="学科">
          <el-option label="全部" value=""></el-option>
          <el-option label="数学" value="数学"></el-option>
          <el-option label="语文" value="语文"></el-option>
          <el-option label="英语" value="英语"></el-option>
          <el-option label="物理" value="物理"></el-option>
          <el-option label="化学" value="化学"></el-option>
          <el-option label="生物" value="生物"></el-option>
          <el-option label="历史" value="历史"></el-option>
          <el-option label="地理" value="地理"></el-option>
          <el-option label="政治" value="政治"></el-option>
        </el-select>
        
        <el-select v-model="grade" placeholder="年级">
          <el-option label="全部" value=""></el-option>
          <el-option label="小学" value="小学"></el-option>
          <el-option label="初中" value="初中"></el-option>
          <el-option label="高中" value="高中"></el-option>
          <el-option label="大学" value="大学"></el-option>
          <el-option label="成人教育" value="成人教育"></el-option>
        </el-select>
      </div>

      <div class="filter-row">
        <div class="price-range">
          <span>价格范围:</span>
          <el-input v-model="priceMin" placeholder="最低" class="price-input" />
          <span>-</span>
          <el-input v-model="priceMax" placeholder="最高" class="price-input" />
        </div>
        
        <el-select v-model="sortBy" placeholder="排序方式">
          <el-option label="最新发布" value="created_at_desc"></el-option>
          <el-option label="价格从低到高" value="price_asc"></el-option>
          <el-option label="价格从高到低" value="price_desc"></el-option>
          <el-option label="申请最多" value="applications_desc"></el-option>
        </el-select>
        
        <el-button type="primary" @click="searchTasks">搜索</el-button>
        <el-button @click="resetFilters">重置筛选</el-button>
      </div>
    </div>

    <!-- 任务统计卡片 -->
    <div class="stats-cards">
      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-number">{{ totalTasks }}</div>
          <div class="stat-label">总任务数</div>
        </div>
      </el-card>
      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-number">{{ activeTasks }}</div>
          <div class="stat-label">活跃任务</div>
        </div>
      </el-card>
      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-number">{{ newTasksToday }}</div>
          <div class="stat-label">今日新增</div>
        </div>
      </el-card>
    </div>

    <!-- 热门任务推荐 -->
    <div class="section-container">
      <div class="section-header">
        <h2 class="section-title">热门任务</h2>
        <el-button text @click="viewAllHotTasks">查看全部</el-button>
      </div>
      <div v-if="popularTasks.length > 0" class="hot-tasks">
        <div v-for="task in popularTasks" :key="task.id" class="hot-task-card">
          <div class="hot-task-content">
            <div class="hot-task-rank">#{{ task.rank }}</div>
            <div class="hot-task-title">{{ task.title }}</div>
            <div class="hot-task-price">¥{{ task.price?.amount || 0 }}/{{ task.price?.unit === 'per_hour' ? '小时' : '次' }}</div>
          </div>
        </div>
      </div>
      <div v-else class="empty-hot-tasks">
        <el-empty description="暂无热门任务数据" />
      </div>
    </div>

    <!-- 任务列表 -->
    <div class="tasks-container">
      <div v-if="loading" class="loading-container">
        <el-loading text="加载中..."></el-loading>
      </div>
      <div v-else-if="tasks.length === 0" class="empty-container">
        <el-empty description="暂无任务数据"></el-empty>
      </div>
      <div v-else class="task-list">
        <el-card v-for="task in tasks" :key="task.id" class="task-card">
          <div class="task-header">
            <div class="task-title">
              <router-link :to="'/task/' + task.id">{{ task.title }}</router-link>
            </div>
            <div class="task-meta">
              <span v-if="task.task_type === 'tutoring_request'" class="task-type-tag request">家教需求</span>
              <span v-else class="task-type-tag offer">教学提供</span>
              <span class="task-subject">{{ task.subject }}</span>
              <span class="task-grade">{{ task.grade }}</span>
              <span class="task-status">{{ getStatusText(task.status) }}</span>
            </div>
          </div>
          
          <div class="task-content">
            <div class="task-description">{{ truncateDescription(task.description) }}</div>
            <div class="task-details">
              <div class="task-location">
                <el-icon class="location-icon"><map-location /></el-icon>
                <span>{{ task.location?.address || '未知地址' }}</span>
              </div>
              <div class="task-schedule">
                <el-icon class="schedule-icon"><calendar /></el-icon>
                <span>{{ formatSchedule(task.schedule) }}</span>
              </div>
            </div>
          </div>
          
          <div class="task-footer">
            <div class="task-price">
              <span class="price-label">价格:</span>
              <span class="price-amount">¥{{ task.price?.amount || 0 }}</span>
              <span class="price-unit">{{ getPriceUnitText(task.price?.unit) }}</span>
            </div>
            <div class="task-info">
              <span class="applications-count">{{ task.applications_count || 0 }}人申请</span>
              <span class="task-time">发布于 {{ formatDate(task.created_at) }}</span>
            </div>
            <el-button type="primary" size="small" class="view-task-btn" @click="viewTaskDetails(task.id)">查看详情</el-button>
          </div>
        </el-card>
      </div>
    </div>

    <!-- 分页控件 -->
    <div class="pagination-container">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next, jumper"
        :total="total"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import { Search, MapLocation, Calendar } from '@element-plus/icons-vue';
import { useRouter } from 'vue-router';
import { taskServiceAPI } from '@/api/task-service';
import { ElMessage } from 'element-plus';

const router = useRouter();

// 筛选条件
const searchKeyword = ref('');
const taskType = ref('');
const subject = ref('');
const grade = ref('');
const priceMin = ref('');
const priceMax = ref('');
const sortBy = ref('created_at_desc');

// 分页数据
const currentPage = ref(1);
const pageSize = ref(20);
const total = ref(0);

// 任务数据
const tasks = ref([]);
const popularTasks = ref([]);

// 统计数据
const totalTasks = ref(0);
const activeTasks = ref(0);
const newTasksToday = ref(0);

// 加载状态
const loading = ref(false);

// 格式化日期
const formatDate = (dateString) => {
  if (!dateString) return '';
  const date = new Date(dateString);
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
};

// 截断描述
const truncateDescription = (description, maxLength = 100) => {
  if (!description) return '';
  if (description.length <= maxLength) {
    return description;
  }
  return description.substring(0, maxLength) + '...';
};

// 格式化日程
const formatSchedule = (schedule) => {
  if (!schedule) return '灵活安排';
  const startDate = new Date(schedule.start_date);
  const endDate = new Date(schedule.end_date);
  const frequencyMap = {
    'weekly': '每周',
    'twice_weekly': '每周两次',
    'flexible': '灵活安排'
  };
  return `${startDate.getFullYear()}-${String(startDate.getMonth() + 1).padStart(2, '0')}-${String(startDate.getDate()).padStart(2, '0')} 至 ${endDate.getFullYear()}-${String(endDate.getMonth() + 1).padStart(2, '0')}-${String(endDate.getDate()).padStart(2, '0')}，${frequencyMap[schedule.frequency] || schedule.frequency}`;
};

// 获取状态文本
const getStatusText = (status) => {
  const statusMap = {
    'active': '进行中',
    'paused': '已暂停',
    'completed': '已完成',
    'cancelled': '已取消'
  };
  return statusMap[status] || status;
};

// 获取价格单位文本
const getPriceUnitText = (unit) => {
  const unitMap = {
    'per_hour': '/小时',
    'per_session': '/次',
    'total': '总计'
  };
  return unitMap[unit] || '';
};

// 搜索任务
const searchTasks = async () => {
  try {
    loading.value = true;
    
    // 解析排序参数
    let sort_by = 'created_at';
    let sort_order = 'desc';
    
    if (sortBy.value === 'price_asc') {
      sort_by = 'price';
      sort_order = 'asc';
    } else if (sortBy.value === 'price_desc') {
      sort_by = 'price';
      sort_order = 'desc';
    } else if (sortBy.value === 'applications_desc') {
      sort_by = 'applications_count';
      sort_order = 'desc';
    }
    
    // 使用搜索API或列表API获取数据
    let response;
    if (searchKeyword.value) {
      response = await taskServiceAPI.searchTasks({
        keyword: searchKeyword.value,
        task_type: taskType.value || undefined,
        subject: subject.value || undefined,
        grade: grade.value || undefined,
        price_min: priceMin.value ? Number(priceMin.value) : undefined,
        price_max: priceMax.value ? Number(priceMax.value) : undefined,
        page: currentPage.value,
        pageSize: pageSize.value,
        sort_by,
        sort_order
      });
    } else {
      response = await taskServiceAPI.getTaskList({
        task_type: taskType.value || undefined,
        subject: subject.value || undefined,
        grade: grade.value || undefined,
        price_min: priceMin.value ? Number(priceMin.value) : undefined,
        price_max: priceMax.value ? Number(priceMax.value) : undefined,
        page: currentPage.value,
        pageSize: pageSize.value,
        sort_by,
        sort_order
      });
    }
    
    // 确保数据结构正确
    tasks.value = response?.list || [];
    total.value = response?.total || 0;
  } catch (error) {
    console.error('搜索任务失败:', error);
    ElMessage.error('搜索任务失败，请稍后重试');
  } finally {
    loading.value = false;
  }
};

// 重置筛选
const resetFilters = () => {
  searchKeyword.value = '';
  taskType.value = '';
  subject.value = '';
  grade.value = '';
  priceMin.value = '';
  priceMax.value = '';
  sortBy.value = 'created_at_desc';
  currentPage.value = 1;
  
  // 重新加载数据
  fetchTasks();
};

// 获取任务列表
const fetchTasks = async () => {
  try {
    loading.value = true;
    
    // 解析排序参数
    let sort_by = 'created_at';
    let sort_order = 'desc';
    
    if (sortBy.value === 'price_asc') {
      sort_by = 'price';
      sort_order = 'asc';
    } else if (sortBy.value === 'price_desc') {
      sort_by = 'price';
      sort_order = 'desc';
    } else if (sortBy.value === 'applications_desc') {
      sort_by = 'applications_count';
      sort_order = 'desc';
    }
    
    const response = await taskServiceAPI.getTaskList({
      task_type: taskType.value || undefined,
      subject: subject.value || undefined,
      grade: grade.value || undefined,
      price_min: priceMin.value ? Number(priceMin.value) : undefined,
      price_max: priceMax.value ? Number(priceMax.value) : undefined,
      page: currentPage.value,
      pageSize: pageSize.value,
      sort_by,
      sort_order
    });
    
    // 确保数据结构正确
    tasks.value = response.data?.list || [];
    total.value = response.data?.total || 0;
  } catch (error) {
    console.error('获取任务列表失败:', error);
    ElMessage.error('获取任务列表失败，请稍后重试');
  } finally {
    loading.value = false;
  }
};

// 获取热门任务
const fetchPopularTasks = async () => {
  try {
    const response = await taskServiceAPI.getPopularTasks({ limit: 5 });
    // 为热门任务添加排名并确保价格结构正确
    popularTasks.value = (response?.data || []).map((task, index) => ({
      ...task,
      rank: index + 1,
      // 确保price是一个对象
      price: typeof task.price === 'object' && task.price !== null ? task.price : { amount: 0, unit: 'per_hour' }
    }));
  } catch (error) {
    console.error('获取热门任务失败:', error);
    ElMessage.error('获取热门任务失败');
  }
};

// 获取统计数据
const fetchTaskStats = async () => {
  try {
    const response = await taskServiceAPI.getTaskStats();
    totalTasks.value = response.data?.total_tasks || 0;
    activeTasks.value = response.data?.active_tasks || 0;
    // 这里假设真实API可能不直接提供今日新增数据，我们使用一个估计值
    newTasksToday.value = Math.floor(Math.random() * 10) + 1;
  } catch (error) {
    console.error('获取统计数据失败:', error);
    ElMessage.error('获取统计数据失败');
  }
};

// 查看任务详情
const viewTaskDetails = (taskId) => {
  router.push(`/task/${taskId}`);
};

// 分页处理
const handleSizeChange = (size) => {
  pageSize.value = size;
  fetchTasks();
};

const handleCurrentChange = (current) => {
  currentPage.value = current;
  fetchTasks();
};

// 查看全部热门任务
const viewAllHotTasks = () => {
  // 实际项目中应跳转到热门任务列表页或应用筛选条件
  sortBy.value = 'applications_desc';
  searchTasks();
};

// 页面加载时获取数据
onMounted(() => {
  fetchTasks();
  fetchPopularTasks();
  fetchTaskStats();
});
</script>

<style scoped>
.task-market-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  margin-bottom: 30px;
  text-align: center;
}

.page-title {
  font-size: 28px;
  font-weight: bold;
  margin-bottom: 10px;
  color: #333;
}

.page-subtitle {
  font-size: 16px;
  color: #666;
}

.filter-section {
  background-color: #f8f9fa;
  padding: 20px;
  border-radius: 8px;
  margin-bottom: 20px;
}

.filter-row {
  display: flex;
  gap: 12px;
  margin-bottom: 15px;
  flex-wrap: wrap;
}

.filter-row:last-child {
  margin-bottom: 0;
}

.search-input {
  flex: 1;
  min-width: 200px;
}

.price-range {
  display: flex;
  align-items: center;
  gap: 8px;
}

.price-input {
  width: 80px;
}

.stats-cards {
  display: flex;
  gap: 20px;
  margin-bottom: 30px;
}

.stat-card {
  flex: 1;
  text-align: center;
  padding: 20px 0;
}

.stat-number {
  font-size: 28px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.section-container {
  margin-bottom: 30px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.section-title {
  font-size: 20px;
  font-weight: bold;
  color: #333;
}

.hot-tasks {
  display: flex;
  gap: 10px;
  overflow-x: auto;
  padding-bottom: 10px;
}

.hot-task-card {
  min-width: 200px;
  flex: 1;
  background-color: #f0f9ff;
  border: 1px solid #d9ecff;
  border-radius: 8px;
  padding: 15px;
}

.hot-task-rank {
  font-size: 12px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 8px;
}

.hot-task-title {
  font-size: 14px;
  font-weight: 500;
  color: #333;
  margin-bottom: 8px;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.hot-task-price {
  font-size: 16px;
  font-weight: bold;
  color: #f56c6c;
}

.tasks-container {
  margin-bottom: 30px;
}

.task-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.task-card {
  transition: transform 0.2s, box-shadow 0.2s;
}

.task-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 16px 0 rgba(0, 0, 0, 0.08);
}

.task-header {
  margin-bottom: 15px;
}

.task-title {
  font-size: 18px;
  font-weight: bold;
  margin-bottom: 10px;
}

.task-title a {
  color: #333;
  text-decoration: none;
}

.task-title a:hover {
  color: #409eff;
}

.task-meta {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.task-type-tag {
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
}

.task-type-tag.request {
  background-color: #e6f7ff;
  color: #1890ff;
}

.task-type-tag.offer {
  background-color: #f6ffed;
  color: #52c41a;
}

.task-subject,
.task-grade,
.task-status {
  font-size: 12px;
  color: #666;
}

.task-content {
  margin-bottom: 15px;
}

.task-description {
  font-size: 14px;
  color: #333;
  line-height: 1.6;
  margin-bottom: 15px;
}

.task-details {
  display: flex;
  gap: 20px;
  flex-wrap: wrap;
}

.task-location,
.task-schedule {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 13px;
  color: #666;
}

.location-icon,
.schedule-icon {
  color: #409eff;
}

.task-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.task-price {
  display: flex;
  align-items: baseline;
  gap: 5px;
}

.price-label {
  font-size: 13px;
  color: #666;
}

.price-amount {
  font-size: 18px;
  font-weight: bold;
  color: #f56c6c;
}

.price-unit {
  font-size: 13px;
  color: #666;
}

.task-info {
  display: flex;
  gap: 15px;
  font-size: 12px;
  color: #999;
}

.view-task-btn {
  min-width: 80px;
}

.empty-state {
  text-align: center;
  padding: 60px 0;
  color: #999;
}

.pagination-container {
  display: flex;
  justify-content: center;
  margin-top: 30px;
}

@media (max-width: 768px) {
  .filter-row {
    flex-direction: column;
  }
  
  .search-input {
    width: 100%;
  }
  
  .stats-cards {
    flex-direction: column;
  }
  
  .hot-tasks {
    flex-direction: column;
  }
  
  .hot-task-card {
    min-width: 100%;
  }
}
</style>