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
      <div class="hot-tasks">
        <div v-for="task in popularTasks" :key="task.id" class="hot-task-card">
          <div class="hot-task-content">
            <div class="hot-task-rank">#{{ task.rank }}</div>
            <div class="hot-task-title">{{ task.title }}</div>
            <div class="hot-task-price">¥{{ task.price.amount }}/{{ task.price.unit === 'per_hour' ? '小时' : '次' }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 任务列表 -->
    <div class="tasks-container">
      <div v-if="tasks.length > 0" class="task-list">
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
                <span>{{ task.location.address }}</span>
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
              <span class="price-amount">¥{{ task.price.amount }}</span>
              <span class="price-unit">{{ getPriceUnitText(task.price.unit) }}</span>
            </div>
            <div class="task-info">
              <span class="applications-count">{{ task.applications_count }}人申请</span>
              <span class="task-time">发布于 {{ formatDate(task.created_at) }}</span>
            </div>
            <el-button type="primary" size="small" class="view-task-btn">查看详情</el-button>
          </div>
        </el-card>
      </div>
      
      <div v-else class="empty-state">
        <el-empty description="暂无任务" />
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
const totalTasks = ref(150);
const activeTasks = ref(45);
const newTasksToday = ref(8);

// 模拟数据初始化
const mockTasks = [
  {
    id: 1,
    user_id: 101,
    task_type: 'tutoring_request',
    title: '高中数学函数与导数一对一辅导',
    description: '需要高中数学辅导，重点是函数和导数部分，希望老师有丰富的教学经验，能够针对高考进行系统辅导。',
    subject: '数学',
    grade: '高二',
    location: {
      address: '北京市朝阳区建国路88号',
      latitude: 39.9042,
      longitude: 116.4074
    },
    schedule: {
      start_date: '2024-01-01',
      end_date: '2024-06-30',
      duration: 120,
      frequency: 'weekly',
      preferred_times: ['周六下午', '周日上午']
    },
    price: {
      amount: 200,
      unit: 'per_hour'
    },
    student_count: 1,
    requirements: '有高中数学教学经验，熟悉高考考点',
    status: 'active',
    applications_count: 12,
    created_at: '2024-01-15T10:30:00Z',
    updated_at: '2024-01-15T10:30:00Z',
    user: {
      id: 101,
      name: '张先生',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=张'
    }
  },
  {
    id: 2,
    user_id: 102,
    task_type: 'teaching_offer',
    title: '英语外教一对一课程',
    description: '英国伦敦大学语言学硕士，5年教学经验，提供专业英语口语和听力训练，适合准备出国留学或提高英语实用能力的学生。',
    subject: '英语',
    grade: '高中',
    location: {
      address: '北京市海淀区中关村大街1号',
      latitude: 39.9847,
      longitude: 116.3055
    },
    schedule: {
      start_date: '2024-01-01',
      end_date: '2024-12-31',
      duration: 60,
      frequency: 'flexible',
      preferred_times: ['周一至周五晚上', '周末全天']
    },
    price: {
      amount: 350,
      unit: 'per_hour'
    },
    student_count: 1,
    requirements: '有一定英语基础，能够进行简单对话',
    status: 'active',
    applications_count: 23,
    created_at: '2024-01-14T14:20:00Z',
    updated_at: '2024-01-14T14:20:00Z',
    user: {
      id: 102,
      name: 'Emma Johnson',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=E'
    }
  },
  {
    id: 3,
    user_id: 103,
    task_type: 'tutoring_request',
    title: '初中物理力学部分补课',
    description: '孩子上初二，物理力学部分学习有困难，希望找一位有耐心的老师进行一对一辅导，帮助孩子建立物理思维。',
    subject: '物理',
    grade: '初二',
    location: {
      address: '上海市浦东新区陆家嘴环路1000号',
      latitude: 31.2304,
      longitude: 121.5090
    },
    schedule: {
      start_date: '2024-01-20',
      end_date: '2024-03-20',
      duration: 90,
      frequency: 'twice_weekly',
      preferred_times: ['周二、周四晚上']
    },
    price: {
      amount: 150,
      unit: 'per_hour'
    },
    student_count: 1,
    requirements: '有初中物理教学经验，善于与孩子沟通',
    status: 'active',
    applications_count: 8,
    created_at: '2024-01-13T09:15:00Z',
    updated_at: '2024-01-13T09:15:00Z',
    user: {
      id: 103,
      name: '李女士',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=李'
    }
  },
  {
    id: 4,
    user_id: 104,
    task_type: 'teaching_offer',
    title: '高考语文作文专项辅导',
    description: '重点高中语文教师，10年教学经验，专注高考语文作文提分，熟悉高考作文评分标准和命题规律，帮助学生快速提高作文水平。',
    subject: '语文',
    grade: '高三',
    location: {
      address: '广州市天河区天河路385号',
      latitude: 23.1300,
      longitude: 113.3317
    },
    schedule: {
      start_date: '2024-01-01',
      end_date: '2024-06-01',
      duration: 120,
      frequency: 'weekly',
      preferred_times: ['周日上午']
    },
    price: {
      amount: 220,
      unit: 'per_hour'
    },
    student_count: 4,
    requirements: '高三学生，有一定语文基础',
    status: 'active',
    applications_count: 16,
    created_at: '2024-01-12T16:45:00Z',
    updated_at: '2024-01-12T16:45:00Z',
    user: {
      id: 104,
      name: '王老师',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=王'
    }
  },
  {
    id: 5,
    user_id: 105,
    task_type: 'tutoring_request',
    title: '小学奥数思维训练',
    description: '孩子小学五年级，对数学有浓厚兴趣，希望学习奥数，培养数学思维能力和解题技巧。',
    subject: '数学',
    grade: '五年级',
    location: {
      address: '深圳市南山区科技园南区',
      latitude: 22.5431,
      longitude: 113.9411
    },
    schedule: {
      start_date: '2024-02-01',
      end_date: '2024-07-01',
      duration: 60,
      frequency: 'weekly',
      preferred_times: ['周六上午']
    },
    price: {
      amount: 180,
      unit: 'per_hour'
    },
    student_count: 1,
    requirements: '有奥数教学经验，能够激发孩子学习兴趣',
    status: 'active',
    applications_count: 9,
    created_at: '2024-01-11T11:20:00Z',
    updated_at: '2024-01-11T11:20:00Z',
    user: {
      id: 105,
      name: '刘先生',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=刘'
    }
  }
];

const mockPopularTasks = [
  { id: 2, title: '英语外教一对一课程', price: { amount: 350, unit: 'per_hour' }, rank: 1 },
  { id: 1, title: '高中数学函数与导数一对一辅导', price: { amount: 200, unit: 'per_hour' }, rank: 2 },
  { id: 4, title: '高考语文作文专项辅导', price: { amount: 220, unit: 'per_hour' }, rank: 3 },
  { id: 3, title: '初中物理力学部分补课', price: { amount: 150, unit: 'per_hour' }, rank: 4 },
  { id: 5, title: '小学奥数思维训练', price: { amount: 180, unit: 'per_hour' }, rank: 5 }
];

// 格式化日期
const formatDate = (dateString) => {
  const date = new Date(dateString);
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
};

// 截断描述
const truncateDescription = (description, maxLength = 100) => {
  if (description.length <= maxLength) {
    return description;
  }
  return description.substring(0, maxLength) + '...';
};

// 格式化日程
const formatSchedule = (schedule) => {
  if (!schedule) return '';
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
const searchTasks = () => {
  // 模拟API请求，实际项目中应调用后端接口
  // 这里简单实现根据关键词筛选
  const filtered = mockTasks.filter(task => {
    let matchesKeyword = !searchKeyword.value || 
      task.title.includes(searchKeyword.value) || 
      task.description.includes(searchKeyword.value);
    
    let matchesType = !taskType.value || task.task_type === taskType.value;
    let matchesSubject = !subject.value || task.subject === subject.value;
    let matchesGrade = !grade.value || task.grade === grade.value;
    let matchesPrice = true;
    
    if (priceMin.value) {
      matchesPrice = matchesPrice && task.price.amount >= Number(priceMin.value);
    }
    if (priceMax.value) {
      matchesPrice = matchesPrice && task.price.amount <= Number(priceMax.value);
    }
    
    return matchesKeyword && matchesType && matchesSubject && matchesGrade && matchesPrice;
  });
  
  // 排序
  if (sortBy.value === 'price_asc') {
    filtered.sort((a, b) => a.price.amount - b.price.amount);
  } else if (sortBy.value === 'price_desc') {
    filtered.sort((a, b) => b.price.amount - a.price.amount);
  } else if (sortBy.value === 'applications_desc') {
    filtered.sort((a, b) => b.applications_count - a.applications_count);
  }
  
  // 分页
  const startIndex = (currentPage.value - 1) * pageSize.value;
  const endIndex = startIndex + pageSize.value;
  tasks.value = filtered.slice(startIndex, endIndex);
  total.value = filtered.length;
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
const fetchTasks = () => {
  // 模拟API请求，实际项目中应调用后端接口
  const startIndex = (currentPage.value - 1) * pageSize.value;
  const endIndex = startIndex + pageSize.value;
  tasks.value = mockTasks.slice(startIndex, endIndex);
  total.value = mockTasks.length;
  popularTasks.value = mockPopularTasks;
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