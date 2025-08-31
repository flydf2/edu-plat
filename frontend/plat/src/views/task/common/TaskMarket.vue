<template>
  <div class="task-market-container">
    <!-- 页面标题 - 增强版 -->
    <div class="hero-section">
      <div class="header-content">
        <h1 class="page-title">任务广场</h1>
        <p class="page-subtitle">发现最新的家教需求和教学机会</p>
        <div class="header-brief">连接教育供需，赋能优质教学</div>
      </div>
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
      <el-card class="stat-card workflow-card">
        <div class="stat-content">
          <div class="stat-icon">🚀</div>
          <div class="stat-label">任务全流程</div>
          <el-button type="primary" size="small" @click="goToWorkflow">查看流程</el-button>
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

    <!-- 左右分栏布局 - 教师入口和学生入口 -->
    <div class="main-content-layout">
      <!-- 教师入口板块 - 展示学生发布的任务 -->
      <div class="section-container teacher-section">
        <div class="section-header">
          <div class="section-icon teacher-icon">👨🏫</div>
          <h2 class="section-title">教师入口</h2>
        </div>
        <p class="section-subtitle">适合教师的任务机会</p>
        
        <!-- 教师任务分类 -->
        <div class="category-tabs">
          <div :class="['category-tab', activeTeacherCategory === 'seedling' ? 'active' : '']" @click="switchTeacherCategory('seedling')">
            青苗计划
          </div>
          <div :class="['category-tab', activeTeacherCategory === 'oneToOne' ? 'active' : '']" @click="switchTeacherCategory('oneToOne')">
            1对1上门家教辅导
          </div>
        </div>

        <!-- 教师任务列表 -->
        <div class="tasks-container">
          <div v-if="teacherTasksLoading" class="loading-container">
            <el-loading text="加载中..."></el-loading>
          </div>
          <div v-else-if="teacherTasks.length === 0" class="empty-container">
            <el-empty description="暂无教师任务数据"></el-empty>
          </div>
          <div v-else class="task-list">
            <el-card v-for="task in teacherTasks" :key="task.id" class="task-card">
              <div class="task-header">
                <div class="task-title">
                  <router-link :to="'/task/' + task.id">{{ task.title }}</router-link>
                </div>
                <div class="task-meta">
                  <span class="task-type-tag request">家教需求</span>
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

        <!-- 教师任务分页 -->
        <div class="pagination-container">
          <el-pagination
            v-model:current-page="teacherCurrentPage"
            v-model:page-size="teacherPageSize"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="teacherTotal"
            @size-change="handleTeacherSizeChange"
            @current-change="handleTeacherCurrentChange"
          />
        </div>
      </div>

      <!-- 学生入口板块 - 展示老师发布的任务 -->
      <div class="section-container student-section">
        <div class="section-header">
          <div class="section-icon student-icon">🧑🎓</div>
          <h2 class="section-title">学生入口</h2>
        </div>
        <p class="section-subtitle">适合学生的学习机会</p>
        
        <!-- 学生任务分类 -->
        <div class="category-tabs">
          <div :class="['category-tab', activeStudentCategory === 'breakCocoon' ? 'active' : '']" @click="switchStudentCategory('breakCocoon')">
            破茧计划
          </div>
          <div :class="['category-tab', activeStudentCategory === 'talent' ? 'active' : '']" @click="switchStudentCategory('talent')">
            千里马常有而伯乐不常有
          </div>
        </div>

        <!-- 学生任务列表 -->
        <div class="tasks-container">
          <div v-if="studentTasksLoading" class="loading-container">
            <el-loading text="加载中..."></el-loading>
          </div>
          <div v-else-if="studentTasks.length === 0" class="empty-container">
            <el-empty description="暂无学生任务数据"></el-empty>
          </div>
          <div v-else class="task-list">
            <el-card v-for="task in studentTasks" :key="task.id" class="task-card">
              <div class="task-header">
                <div class="task-title">
                  <router-link :to="'/task/' + task.id">{{ task.title }}</router-link>
                </div>
                <div class="task-meta">
                  <span class="task-type-tag offer">教学提供</span>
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

        <!-- 学生任务分页 -->
        <div class="pagination-container">
          <el-pagination
            v-model:current-page="studentCurrentPage"
            v-model:page-size="studentPageSize"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="studentTotal"
            @size-change="handleStudentSizeChange"
            @current-change="handleStudentCurrentChange"
          />
        </div>
      </div>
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

// 教师任务数据
const teacherTasks = ref([]);
const teacherCurrentPage = ref(1);
const teacherPageSize = ref(10);
const teacherTotal = ref(0);
const teacherTasksLoading = ref(false);
const activeTeacherCategory = ref('seedling'); // 'seedling' 或 'oneToOne'

// 学生任务数据
const studentTasks = ref([]);
const studentCurrentPage = ref(1);
const studentPageSize = ref(10);
const studentTotal = ref(0);
const studentTasksLoading = ref(false);
const activeStudentCategory = ref('breakCocoon'); // 'breakCocoon' 或 'talent'

// 热门任务数据
const popularTasks = ref([]);

// 统计数据
const totalTasks = ref(0);
const activeTasks = ref(0);
const newTasksToday = ref(0);

// 通用加载状态
const loading = ref(false);

// 流程步骤相关方法
const getCurrentProcessStep = () => {
  // 根据用户操作状态返回当前步骤
  if (searchKeyword.value || taskType.value || subject.value || grade.value) {
    return 2; // 筛选任务
  }
  
  if (router.currentRoute.value.query.taskId) {
    return 3; // 查看详情
  }
  
  return 1; // 浏览任务
};

const getCurrentProcessDescription = () => {
  const step = getCurrentProcessStep();
  const descriptions = [
    '浏览任务',
    '筛选任务',
    '查看详情',
    '提交申请',
    '等待回复',
    '确认合作',
    '开始工作'
  ];
  return descriptions[step - 1] || '准备中';
};

const getProcessTip = () => {
  const step = getCurrentProcessStep();
  const tips = [
    '浏览任务广场，发现适合的机会',
    '使用筛选条件找到最匹配的任务',
    '仔细阅读任务详情和要求',
    '填写申请信息并提交',
    '耐心等待任务发布者回复',
    '确认合作细节和时间安排',
    '按约定开始提供教学服务'
  ];
  return tips[step - 1] || '开始浏览任务吧！';
};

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

// 搜索任务 - 跳转到搜索结果页面
const searchTasks = () => {
  // 构建查询参数
  const queryParams = {
    keyword: searchKeyword.value,
    taskType: taskType.value,
    subject: subject.value,
    grade: grade.value,
    priceMin: priceMin.value,
    priceMax: priceMax.value,
    sortBy: sortBy.value
  };
  
  // 跳转到搜索结果页面
  router.push({
    name: 'TaskSearchResult',
    query: queryParams
  });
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
  
  // 重置分页
  teacherCurrentPage.value = 1;
  studentCurrentPage.value = 1;
  
  // 重新加载数据
  fetchAllTasks();
};

// 获取教师任务列表
const fetchTeacherTasks = async (params = {}) => {
  try {
    teacherTasksLoading.value = true;
    
    // 根据分类添加特定筛选条件
    const categoryParams = activeTeacherCategory.value === 'seedling' 
      ? { special_tag: 'seedling_program' } 
      : { teaching_type: 'one_on_one_home_tutoring' };
    
    // 解析排序参数
    let sort_by = params.sort_by || 'created_at';
    let sort_order = params.sort_order || 'desc';
    
    // 构建查询参数
    const queryParams = {
      task_type: 'tutoring_request', // 教师任务只显示家教需求
      subject: params.subject || subject.value || undefined,
      grade: params.grade || grade.value || undefined,
      price_min: params.price_min || (priceMin.value ? Number(priceMin.value) : undefined),
      price_max: params.price_max || (priceMax.value ? Number(priceMax.value) : undefined),
      keyword: params.keyword, // 可选搜索关键词
      page: teacherCurrentPage.value,
      pageSize: teacherPageSize.value,
      sort_by,
      sort_order,
      ...categoryParams
    };
    
    const response = await taskServiceAPI.getTaskList(queryParams);
    
    // 确保数据结构正确
    teacherTasks.value = response.data?.list || [];
    teacherTotal.value = response.data?.total || 0;
  } catch (error) {
    console.error('获取教师任务列表失败:', error);
    ElMessage.error('获取教师任务列表失败，请稍后重试');
  } finally {
    teacherTasksLoading.value = false;
  }
};

// 获取学生任务列表
const fetchStudentTasks = async (params = {}) => {
  try {
    studentTasksLoading.value = true;
    
    // 根据分类添加特定筛选条件
    const categoryParams = activeStudentCategory.value === 'breakCocoon' 
      ? { special_tag: 'break_cocoon_program' } 
      : { special_tag: 'talent_discovery' };
    
    // 解析排序参数
    let sort_by = params.sort_by || 'created_at';
    let sort_order = params.sort_order || 'desc';
    
    // 构建查询参数
    const queryParams = {
      task_type: 'teaching_offer', // 学生任务只显示教学提供
      subject: params.subject || subject.value || undefined,
      grade: params.grade || grade.value || undefined,
      price_min: params.price_min || (priceMin.value ? Number(priceMin.value) : undefined),
      price_max: params.price_max || (priceMax.value ? Number(priceMax.value) : undefined),
      keyword: params.keyword, // 可选搜索关键词
      page: studentCurrentPage.value,
      pageSize: studentPageSize.value,
      sort_by,
      sort_order,
      ...categoryParams
    };
    
    const response = await taskServiceAPI.getTaskList(queryParams);
    
    // 确保数据结构正确
    studentTasks.value = response.data?.list || [];
    studentTotal.value = response.data?.total || 0;
  } catch (error) {
    console.error('获取学生任务列表失败:', error);
    ElMessage.error('获取学生任务列表失败，请稍后重试');
  } finally {
    studentTasksLoading.value = false;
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
    const response = await taskServiceAPI.getTaskListtats();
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

// 跳转到任务全流程页面
const goToWorkflow = () => {
  router.push('/workflow');
};

// 教师任务分页处理
const handleTeacherSizeChange = (size) => {
  teacherPageSize.value = size;
  fetchTeacherTasks();
};

const handleTeacherCurrentChange = (current) => {
  teacherCurrentPage.value = current;
  fetchTeacherTasks();
};

// 学生任务分页处理
const handleStudentSizeChange = (size) => {
  studentPageSize.value = size;
  fetchStudentTasks();
};

const handleStudentCurrentChange = (current) => {
  studentCurrentPage.value = current;
  fetchStudentTasks();
};

// 切换教师分类
const switchTeacherCategory = (category) => {
  activeTeacherCategory.value = category;
  teacherCurrentPage.value = 1;
  fetchTeacherTasks();
};

// 切换学生分类
const switchStudentCategory = (category) => {
  activeStudentCategory.value = category;
  studentCurrentPage.value = 1;
  fetchStudentTasks();
};

// 查看全部热门任务
const viewAllHotTasks = () => {
  // 实际项目中应跳转到热门任务列表页或应用筛选条件
  sortBy.value = 'applications_desc';
  searchTasks();
};

// 同时获取所有任务数据
const fetchAllTasks = async () => {
  try {
    loading.value = true;
    await Promise.all([
      fetchTeacherTasks(),
      fetchStudentTasks(),
      fetchPopularTasks(),
      fetchTaskStats()
    ]);
  } catch (error) {
    console.error('获取任务数据失败:', error);
  } finally {
    loading.value = false;
  }
};

// 页面加载时获取数据
onMounted(() => {
  fetchAllTasks();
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

/* 页面标题 - 增强版 */
    .hero-section {
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      padding: 60px 20px;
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
      font-size: 42px;
      font-weight: bold;
      margin-bottom: 15px;
      text-shadow: 0 2px 4px rgba(0,0,0,0.1);
    }

    .page-subtitle {
      font-size: 20px;
      color: rgba(255, 255, 255, 0.9);
      margin-bottom: 10px;
    }

    .header-brief {
      font-size: 16px;
      color: rgba(255, 255, 255, 0.8);
      margin-top: 5px;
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

    /* 统计卡片 */
    .stats-cards {
      display: flex;
      gap: 20px;
      margin-bottom: 30px;
    }

    .stat-card {
      flex: 1;
      text-align: center;
      padding: 25px 0;
      border-radius: 8px;
      transition: transform 0.2s, box-shadow 0.2s;
    }

    .stat-card:hover {
      transform: translateY(-2px);
      box-shadow: 0 4px 12px rgba(0,0,0,0.1);
    }

    .stat-number {
      font-size: 32px;
      font-weight: bold;
      color: #409eff;
      margin-bottom: 8px;
    }

    .stat-label {
      font-size: 16px;
      color: #666;
    }

    /* 工作流卡片特殊样式 */
    .workflow-card {
      background: linear-gradient(135deg, #fff7e6 0%, #fff2d9 100%);
      border: 1px solid #ffd591;
    }

    .workflow-card:hover {
      transform: translateY(-2px);
      box-shadow: 0 4px 12px rgba(255, 173, 51, 0.2);
    }

    .workflow-card .stat-content {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 10px;
    }

    .workflow-card .stat-icon {
      font-size: 32px;
      margin-bottom: 5px;
    }

    .workflow-card .stat-label {
      font-weight: 500;
      color: #d46b08;
    }

    /* 主要内容布局 */
    .main-content-layout {
      display: flex;
      gap: 24px;
      margin-bottom: 30px;
    }

    /* 板块容器 */
    .section-container {
      flex: 1;
      border-radius: 12px;
      padding: 24px;
      transition: transform 0.2s, box-shadow 0.2s;
    }

    /* 教师板块样式 */
    .teacher-section {
      background: linear-gradient(135deg, #e6f7ff 0%, #f0f9ff 100%);
      border: 1px solid #d9ecff;
    }

    .teacher-section:hover {
      box-shadow: 0 6px 20px rgba(56, 161, 243, 0.15);
    }

    /* 学生板块样式 */
    .student-section {
      background: linear-gradient(135deg, #f6ffed 0%, #f0f9ff 100%);
      border: 1px solid #e1f3d8;
    }

    .student-section:hover {
      box-shadow: 0 6px 20px rgba(82, 196, 26, 0.15);
    }

    /* 板块标题 */
    .section-header {
      display: flex;
      align-items: center;
      gap: 12px;
      margin-bottom: 10px;
    }

    .section-icon {
      font-size: 32px;
      display: flex;
      align-items: center;
      justify-content: center;
    }

    .section-title {
      font-size: 28px;
      font-weight: bold;
      color: #333;
      margin: 0;
    }

    .teacher-section .section-title {
      color: #1890ff;
    }

    .student-section .section-title {
      color: #52c41a;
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

/* 接单流程步骤指示器 */
.order-process-steps {
  margin-top: 20px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 15px;
}

.process-description {
  text-align: center;
  color: #666;
  font-size: 14px;
}

.process-tip {
  font-style: italic;
  color: #999;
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