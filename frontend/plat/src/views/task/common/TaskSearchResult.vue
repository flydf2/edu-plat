<template>
  <div class="task-search-result-container">
    <!-- 页面标题 -->
    <div class="hero-section">
      <div class="header-content">
        <h1 class="page-title">搜索结果</h1>
        <p class="page-subtitle">共找到 {{ totalTasks }} 个任务</p>
        <div v-if="searchKeyword" class="search-keyword">搜索关键词: <strong>{{ searchKeyword }}</strong></div>
      </div>
    </div>

    <!-- 筛选和搜索区域 -->
    <div class="filter-section">
      <div class="filter-row">
        <el-input
          v-model="localSearchKeyword"
          placeholder="搜索任务标题或描述"
          prefix-icon="Search"
          class="search-input"
          @keyup.enter="performSearch"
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
        
        <el-button type="primary" @click="performSearch">搜索</el-button>
        <el-button @click="resetFilters">重置筛选</el-button>
      </div>
    </div>

    <!-- 搜索结果列表 -->
    <div class="tasks-container">
      <div v-if="tasksLoading" class="loading-container">
        <el-loading text="加载中..."></el-loading>
      </div>
      <div v-else-if="tasks.length === 0" class="empty-container">
        <el-empty description="暂无符合条件的任务数据" />
      </div>
      <div v-else class="task-list">
        <el-card v-for="task in tasks" :key="task.id" class="task-card">
          <div class="task-header">
            <!-- 任务类型标签 -->
            <div class="task-type-badge">
              <el-badge :type="task.task_type === 'tutoring_request' ? 'primary' : 'success'" :text="task.task_type === 'tutoring_request' ? '学生任务' : '教师任务'" />
            </div>
            
            <div class="task-title">
              <router-link :to="'/task/' + task.id">{{ task.title }}</router-link>
            </div>
            <div class="task-meta">
              <span class="task-type-tag" :class="task.task_type === 'tutoring_request' ? 'request' : 'offer'">{{ task.task_type === 'tutoring_request' ? '家教需求' : '教学提供' }}</span>
              <span class="task-subject">{{ getSubjectText(task.subject) }}</span>
              <span class="task-grade">{{ getGradeText(task.grade) }}</span>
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

    <!-- 分页 -->
    <div class="pagination-container">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next, jumper"
        :total="totalTasks"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue';
import { Search, MapLocation, Calendar } from '@element-plus/icons-vue';
import { useRouter, useRoute } from 'vue-router';
import { taskServiceAPI } from '@/api/task-service';
import { ElMessage } from 'element-plus';

const router = useRouter();
const route = useRoute();

// 从路由参数获取搜索条件
const searchKeyword = ref(route.query.keyword || '');
const initialTaskType = ref(route.query.taskType || '');
const initialSubject = ref(route.query.subject || '');
const initialGrade = ref(route.query.grade || '');
const initialPriceMin = ref(route.query.priceMin || '');
const initialPriceMax = ref(route.query.priceMax || '');
const initialSortBy = ref(route.query.sortBy || 'created_at_desc');

// 本地搜索条件状态
const localSearchKeyword = ref(searchKeyword.value);
const taskType = ref(initialTaskType.value);
const subject = ref(initialSubject.value);
const grade = ref(initialGrade.value);
const priceMin = ref(initialPriceMin.value);
const priceMax = ref(initialPriceMax.value);
const sortBy = ref(initialSortBy.value);

// 任务数据
const tasks = ref([]);
const currentPage = ref(1);
const pageSize = ref(10);
const totalTasks = ref(0);
const tasksLoading = ref(false);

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
  
  let scheduleText = `${startDate.getFullYear()}-${String(startDate.getMonth() + 1).padStart(2, '0')}-${String(startDate.getDate()).padStart(2, '0')} 至 ${endDate.getFullYear()}-${String(endDate.getMonth() + 1).padStart(2, '0')}-${String(endDate.getDate()).padStart(2, '0')}，${frequencyMap[schedule.frequency] || schedule.frequency}`;
  
  // 添加首选时间信息
  if (schedule.preferred_times && schedule.preferred_times.length > 0) {
    const timeSlots = schedule.preferred_times.map(timeSlot => {
      if (typeof timeSlot === 'string') {
        // 兼容旧格式
        return timeSlot;
      } else {
        // 新格式：{ day: "周六", time: ["14:00", "17:00"] }
        const timeStr = Array.isArray(timeSlot.time) ? timeSlot.time.join('-') : timeSlot.time;
        return `${timeSlot.day} ${timeStr}`;
      }
    });
    scheduleText += `，${timeSlots.join('、')}`;
  }
  
  return scheduleText;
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

// 获取学科文本
const getSubjectText = (subject) => {
  const subjectMap = {
    'chinese': '语文',
    'math': '数学',
    'english': '英语',
    'physics': '物理',
    'chemistry': '化学',
    'biology': '生物',
    'history': '历史',
    'geography': '地理',
    'politics': '政治'
  };
  return subjectMap[subject] || subject;
};

// 获取年级文本
const getGradeText = (grade) => {
  const gradeMap = {
    'primary_school': '小学',
    'middle_school': '初中',
    'high_school': '高中',
    'grade1': '小学一年级',
    'grade2': '小学二年级',
    'grade3': '小学三年级',
    'grade4': '小学四年级',
    'grade5': '小学五年级',
    'grade6': '小学六年级',
    'grade7': '初中一年级',
    'grade8': '初中二年级',
    'grade9': '初中三年级',
    'grade10': '高中一年级',
    'grade11': '高中二年级',
    'grade12': '高中三年级',
    'university': '大学及以上',
    'adult': '成人教育'
  };
  return gradeMap[grade] || grade;
};

// 执行搜索
const performSearch = async () => {
  try {
    currentPage.value = 1;
    await fetchTasks();
  } catch (error) {
    console.error('搜索任务失败:', error);
    ElMessage.error('搜索任务失败，请稍后重试');
  }
};

// 重置筛选
const resetFilters = () => {
  localSearchKeyword.value = '';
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
    tasksLoading.value = true;
    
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
    
    // 构建查询参数
    const queryParams = {
      keyword: localSearchKeyword.value || undefined,
      task_type: taskType.value || undefined,
      subject: subject.value || undefined,
      grade: grade.value || undefined,
      price_min: priceMin.value ? Number(priceMin.value) : undefined,
      price_max: priceMax.value ? Number(priceMax.value) : undefined,
      page: currentPage.value,
      pageSize: pageSize.value,
      sort_by,
      sort_order
    };
    
    const response = await taskServiceAPI.getTaskList(queryParams);
    
    // 确保数据结构正确
    tasks.value = response.data?.list || [];
    totalTasks.value = response.data?.total || 0;
  } catch (error) {
    console.error('获取任务列表失败:', error);
    ElMessage.error('获取任务列表失败，请稍后重试');
  } finally {
    tasksLoading.value = false;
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

// 页面加载时获取数据
onMounted(() => {
  fetchTasks();
});
</script>

<style scoped>
.task-search-result-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

/* 页面标题样式 */
.hero-section {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 40px 20px;
  border-radius: 12px;
  margin-bottom: 30px;
  color: white;
  text-align: center;
  position: relative;
  overflow: hidden;
}

.hero-section::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: radial-gradient(circle at 25% 25%, rgba(255,255,255,0.15) 0%, transparent 50%);
  z-index: 1;
}

.header-content {
  position: relative;
  z-index: 2;
}

.page-title {
  font-size: 36px;
  font-weight: bold;
  margin-bottom: 10px;
  text-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.page-subtitle {
  font-size: 18px;
  color: rgba(255, 255, 255, 0.9);
  margin-bottom: 5px;
}

.search-keyword {
  font-size: 16px;
  color: rgba(255, 255, 255, 0.8);
  font-weight: 500;
}

/* 筛选和搜索区域 */
.filter-section {
  background-color: #f8f9fa;
  padding: 20px;
  border-radius: 8px;
  margin-bottom: 30px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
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

/* 任务列表样式 */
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
  position: relative;
  padding: 20px;
}

.task-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 16px 0 rgba(0, 0, 0, 0.08);
}

/* 任务类型标签 */
.task-type-badge {
  position: absolute;
  top: 15px;
  right: 15px;
  z-index: 10;
}

.task-header {
  margin-bottom: 15px;
  position: relative;
  padding-right: 120px; /* 为右上角标签留出空间 */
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

.empty-container {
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
  
  .task-header {
    padding-right: 0;
  }
  
  .task-type-badge {
    position: relative;
    top: 0;
    right: 0;
    margin-bottom: 10px;
  }
}
</style>