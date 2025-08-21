<template>
  <div class="task-detail-container">
    <!-- 页面标题 -->
    <div class="page-header">
      <h1 class="page-title">任务详情</h1>
      <el-breadcrumb separator="/">
        <el-breadcrumb-item><router-link to="/">首页</router-link></el-breadcrumb-item>
        <el-breadcrumb-item><router-link to="/tasks">任务广场</router-link></el-breadcrumb-item>
        <el-breadcrumb-item>任务详情</el-breadcrumb-item>
      </el-breadcrumb>
      
      <!-- 申请接单流程步骤指示器 -->
      <div class="application-process-steps">
        <el-steps :active="getCurrentProcessStep()" finish-status="success" align-center size="small">
          <el-step title="查看详情" description="了解任务具体要求" />
          <el-step title="评估匹配" description="评估是否适合自己" />
          <el-step title="准备申请" description="准备申请材料和信息" />
          <el-step title="提交申请" description="填写并提交申请" />
          <el-step title="等待回复" description="等待任务发布者审核" />
          <el-step title="确认合作" description="双方确认合作细节" />
          <el-step title="开始工作" description="按约定提供服务" />
        </el-steps>
        <div class="process-description">
          <p>当前阶段：<strong>{{ getCurrentProcessDescription() }}</strong></p>
          <p class="process-tip">{{ getProcessTip() }}</p>
        </div>
      </div>
    </div>

    <!-- 任务基本信息卡片 -->
    <el-card v-if="!loading" class="task-basic-info">
      <div class="task-header">
        <h2 class="task-title">{{ task.title }}</h2>
        <div class="task-meta">
          <span v-if="task.task_type === 'tutoring_request'" class="task-type-tag request">
            <el-icon><User /></el-icon>
            学生任务
          </span>
          <span v-else class="task-type-tag offer">
            <el-icon><UserFilled /></el-icon>
            教师任务
          </span>
          <span class="task-status">{{ getStatusText(task.status) }}</span>
        </div>
      </div>
      
      <div class="task-content">
        <div class="task-main-info">
          <div class="task-price">
            <span class="price-label">价格:</span>
            <span class="price-amount">¥{{ task.price?.amount || 0 }}</span>
            <span class="price-unit">{{ getPriceUnitText(task.price?.unit) }}</span>
          </div>
          
          <div class="task-meta-info">
            <div class="meta-item">
              <el-icon class="meta-icon"><Reading /></el-icon>
              <span class="meta-label">学科:</span>
              <span class="meta-value">{{ getSubjectText(task.subject) }}</span>
            </div>
            <div class="meta-item">
              <el-icon class="meta-icon"><Calendar /></el-icon>
              <span class="meta-label">年级:</span>
              <span class="meta-value">{{ getGradeText(task.grade) }}</span>
            </div>
            <div class="meta-item">
              <el-icon class="meta-icon"><MapLocation /></el-icon>
              <span class="meta-label">地点:</span>
              <span class="meta-value">{{ task.location?.address || '-' }}</span>
            </div>
          </div>
        </div>

        <!-- 任务发布者信息 -->
        <div class="task-publisher">
          <img :src="task.user?.avatar || '/images/default-avatar.png'" alt="用户头像" class="publisher-avatar">
          <div class="publisher-info">
            <div class="publisher-name">{{ task.user?.name || '匿名用户' }}</div>
            <div class="publisher-time">发布于 {{ formatDate(task.created_at) }}</div>
          </div>
          <el-button type="primary" class="contact-btn" @click="contactPublisher">联系发布者</el-button>
        </div>
      </div>
    </el-card>
    
    <!-- 加载状态 -->
    <div v-else class="loading-container">
      <el-skeleton :loading="loading" :rows="10" class="loading-skeleton" />
    </div>

    <!-- 任务详情内容 -->
    <div v-if="!loading" class="task-detail-content">
      <!-- 任务描述 -->
      <el-card class="detail-section">
        <div class="section-title">任务描述</div>
        <div class="task-description">
          {{ task.description || '-' }}
        </div>
      </el-card>

      <!-- 教学安排 -->
      <el-card class="detail-section">
        <div class="section-title">教学安排</div>
        <div class="schedule-details">
          <div class="schedule-item">
            <span class="schedule-label">开始日期:</span>
            <span class="schedule-value">{{ formatDate(task.schedule?.start_date) }}</span>
          </div>
          <div class="schedule-item">
            <span class="schedule-label">结束日期:</span>
            <span class="schedule-value">{{ formatDate(task.schedule?.end_date) }}</span>
          </div>
          <div class="schedule-item">
            <span class="schedule-label">每次时长:</span>
            <span class="schedule-value">{{ task.schedule?.duration || 0 }}分钟</span>
          </div>
          <div class="schedule-item">
            <span class="schedule-label">频率:</span>
            <span class="schedule-value">{{ task.schedule ? getFrequencyText(task.schedule.frequency) : '-' }}</span>
          </div>
          <div class="schedule-item">
            <span class="schedule-label">首选时间:</span>
            <span class="schedule-value">{{ task.schedule?.preferred_times?.join('、') || '-' }}</span>
          </div>
        </div>
      </el-card>

      <!-- 要求和说明 -->
      <el-card class="detail-section">
        <div class="section-title">要求和说明</div>
        <div class="requirements">
          {{ task.requirements || '-' }}
        </div>
      </el-card>

      <!-- 申请信息 -->
      <el-card class="detail-section" :class="task.task_type === 'tutoring_request' ? 'student-task-card' : 'teacher-task-card'">
        <div class="section-title">
          <el-icon v-if="task.task_type === 'tutoring_request'">
            <User />
          </el-icon>
          <el-icon v-else>
            <UserFilled />
          </el-icon>
          {{ task.task_type === 'tutoring_request' ? '学生任务申请' : '教师任务申请' }}
        </div>
        <div class="application-stats">
          <div class="stat-item">
            <span class="stat-number">{{ task.applications_count || 0 }}</span>
            <span class="stat-label">人已申请</span>
          </div>
          <div class="stat-item">
            <span class="stat-number">{{ viewsCount }}</span>
            <span class="stat-label">次查看</span>
          </div>
        </div>
        <el-button 
          :type="task.task_type === 'tutoring_request' ? 'primary' : 'success'"
          class="apply-btn" 
          v-if="canApply" 
          @click="applyForTask"
        >
          <el-icon>
            <Star v-if="task.task_type === 'tutoring_request'" />
            <School v-else />
          </el-icon>
          {{ task.task_type === 'tutoring_request' ? '点我申请上课' : '点我开始教学' }}
        </el-button>
        <el-button disabled v-else>
          <el-icon><Check /></el-icon>
          已申请
        </el-button>
      </el-card>
    </div>

    <!-- 相关推荐 -->
    <div v-if="!relatedLoading" class="related-tasks">
      <div class="section-header">
        <h2 class="section-title">相关任务推荐</h2>
      </div>
      <div class="related-tasks-list">
        <el-card v-if="relatedTasks.length > 0" v-for="relatedTask in relatedTasks" :key="relatedTask.id" class="related-task-card">
          <div class="related-task-content">
            <div class="related-task-title">
              <router-link :to="'/task/' + relatedTask.id">{{ relatedTask.title }}</router-link>
            </div>
            <div class="related-task-meta">
              <span class="related-task-subject">{{ getSubjectText(relatedTask.subject) }}</span>
              <span class="related-task-grade">{{ getGradeText(relatedTask.grade) }}</span>
              <span class="related-task-price">¥{{ relatedTask.price?.amount || 0 }}{{ getPriceUnitText(relatedTask.price?.unit) }}</span>
            </div>
          </div>
        </el-card>
        <div v-else class="no-related-tasks">
          <p>暂无相关任务推荐</p>
        </div>
      </div>
    </div>
    
    <div v-else class="related-loading">
      <el-skeleton :loading="relatedLoading" :rows="3" class="loading-skeleton" />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { ElMessage } from 'element-plus';
import { 
  User, 
  UserFilled, 
  Reading, 
  MapLocation, 
  Star, 
  School, 
  Check,
  Calendar
} from '@element-plus/icons-vue';
import { taskAPI } from '@/api/task';
import { applicationAPI } from '@/api/application';
import { ContactType } from '@/api/application';
import { isLoggedIn } from '@/utils/auth';

const router = useRouter();
const route = useRoute();

// 获取任务ID
const taskId = route.params.id;

// 任务数据
const task = ref({});

// 相关任务
const relatedTasks = ref([]);

// 统计数据
const viewsCount = ref(0);
const canApply = ref(true);

// 加载状态
const loading = ref(true);
const relatedLoading = ref(true);

// 格式化日期
const formatDate = (dateString) => {
  if (!dateString) return '';
  const date = new Date(dateString);
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
};

// 获取状态文本
const getStatusText = (status) => {
  const statusMap = {
    'active': '招募中',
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
    'per_session': '/课时',
    'total': '总计'
  };
  return unitMap[unit] || '';
};

// 获取频率文本
const getFrequencyText = (frequency) => {
  const frequencyMap = {
    'weekly': '每周一次',
    'twice_weekly': '每周两次',
    'three_times_weekly': '每周三次',
    'daily': '每天',
    'flexible': '灵活安排'
  };
  return frequencyMap[frequency] || frequency;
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
    'high_school': '高中'
  };
  return gradeMap[grade] || grade;
};

// 联系发布者
const contactPublisher = async () => {
  try {
    // 验证登录后，查询记录
    if (!isLoggedIn()) {
      ElMessage({
        message: '请先登录',
        type: 'warning'
      });
      return;
    }
      
    // 检查是否存在申请记录
    const applications = await applicationAPI.getMyApplications({
      page: 1,
      pageSize: 1,
      status: 'pending'
    });
    
    if (applications.data.list.length > 0) {
      const applicationId = applications.data.list[0].id;
      
      // 通过申请记录联系发布者
      await applicationAPI.contactApplicant(applicationId, {
        message: '我对您发布的任务很感兴趣，想进一步了解详情',
        contact_type: ContactType.MESSAGE
      });
      
      ElMessage({
        message: '已发送联系请求，请等待对方回复',
        type: 'success'
      });
    } else {
      ElMessage({
        message: '请先申请该任务，然后再联系发布者',
        type: 'warning'
      });
    }
  } catch (error) {
    ElMessage({
      message: '联系失败，请稍后重试',
      type: 'error'
    });
  }
};

// 申请接单
const applyForTask = async () => {
  try {
     if (!isLoggedIn()) {
      ElMessage({
        message: '请先登录',
        type: 'warning'
      });
      return;
    }
    // 检查是否有接单资格
    const eligibility = await applicationAPI.checkEligibility(Number(taskId));
    
    if (!eligibility.data.is_eligible) {
      ElMessage({
        message: eligibility.data.reasons.join('，'),
        type: 'warning'
      });
      return;
    }
    
    // 提交申请
    await applicationAPI.createApplication({
      task_id: Number(taskId),
      message: '我对这个任务很感兴趣，希望能得到机会',
      price_offer: task.value.price?.amount
    });
    
    ElMessage({
      message: '申请成功，请等待发布者回复',
      type: 'success'
    });
    canApply.value = false;
  } catch (error) {
    // 优先显示接口返回的错误信息
    let errorMessage = '申请失败，请稍后重试'
    
    if (error?.response?.message) {
      errorMessage = error.response.message
    } else if (error?.message) {
      errorMessage = error.message
    }
    
    ElMessage({
      message: errorMessage,
      type: 'error'
    });
  }
};

// 页面加载时获取数据
onMounted(async () => {
  try {
    loading.value = true;
    
    // 获取任务详情
    const taskRes = await taskAPI.getTaskDetail(Number(taskId));
    task.value = taskRes.data;
    
    // 获取任务查看次数
    // 注意：这里简化了实现，实际项目中应通过专门的API获取查看次数
    viewsCount.value = Math.floor(Math.random() * 500) + 50;
    
    // 检查用户是否已经申请过该任务
     if (isLoggedIn()) {
      checkApplicationStatus();
    }
  } catch (error) {
    ElMessage({
      message: '获取任务详情失败',
      type: 'error'
    });
  } finally {
    loading.value = false;
  }
  
  try {
    relatedLoading.value = true;
    
    // 获取相关任务
    const relatedRes = await taskAPI.getRecommendedTasks();
    relatedTasks.value = relatedRes.data.slice(0, 3);
  } catch (error) {
    ElMessage({
      message: '获取相关任务失败',
      type: 'error'
    });
  } finally {
    relatedLoading.value = false;
  }
});

// 检查用户是否已经申请过该任务
const checkApplicationStatus = async () => {
  try {
    const myApplications = await applicationAPI.getMyApplications({
      page: 1,
      pageSize: 10,
      status: 'pending'
    });
    
    const hasApplied = myApplications.data.list.some(
      app => app.task_id === Number(taskId)
    );
    
    canApply.value = !hasApplied;
  } catch (error) {
    console.error('检查申请状态失败:', error);
  }
};

// 获取当前流程步骤
const getCurrentProcessStep = () => {
  if (canApply.value) {
    return 0; // 查看详情
  } else {
    return 6; // 已申请
  }
};

// 获取当前流程描述
const getCurrentProcessDescription = () => {
  if (canApply.value) {
    return '查看详情';
  } else {
    return '已申请';
  }
};

// 获取流程提示
const getProcessTip = () => {
  if (canApply.value) {
    return '请先查看任务详情，评估是否符合您的条件，然后准备申请材料。';
  } else {
    return '您已成功申请该任务，请等待任务发布者审核。';
  }
};
</script>

<style scoped>
.task-detail-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  margin-bottom: 30px;
}

.page-title {
  font-size: 28px;
  font-weight: bold;
  margin-bottom: 15px;
  color: #333;
}

.task-basic-info {
  margin-bottom: 30px;
}

.task-header {
  margin-bottom: 20px;
}

.task-title {
  font-size: 24px;
  font-weight: bold;
  color: #333;
  margin-bottom: 10px;
  line-height: 1.4;
}

.task-meta {
  display: flex;
  gap: 10px;
}

.task-type-tag {
  padding: 6px 16px;
  border-radius: 20px;
  font-size: 14px;
  font-weight: 500;
  display: flex;
  align-items: center;
  gap: 6px;
}

.task-type-tag.request {
  background-color: #e6f7ff;
  color: #1890ff;
  border: 1px solid #91d5ff;
}

.task-type-tag.offer {
  background-color: #f6ffed;
  color: #52c41a;
  border: 1px solid #b7eb8f;
}

.task-status {
  font-size: 14px;
  color: #666;
}

.task-content {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 20px;
}

.task-main-info {
  flex: 1;
}

.task-price {
  display: flex;
  align-items: baseline;
  gap: 5px;
  margin-bottom: 20px;
}

.price-label {
  font-size: 16px;
  color: #666;
}

.price-amount {
  font-size: 28px;
  font-weight: bold;
  color: #f56c6c;
}

.price-unit {
  font-size: 16px;
  color: #666;
}

.task-meta-info {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.meta-icon {
  color: #409eff;
  font-size: 18px;
}

.meta-label {
  font-size: 14px;
  color: #666;
  min-width: 50px;
}

.meta-value {
  font-size: 14px;
  color: #333;
}

.task-publisher {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 15px;
  background-color: #f8f9fa;
  border-radius: 8px;
  min-width: 280px;
}

.publisher-avatar {
  width: 48px;
  height: 48px;
  border-radius: 50%;
}

.publisher-info {
  flex: 1;
}

.publisher-name {
  font-size: 16px;
  font-weight: 500;
  color: #333;
  margin-bottom: 4px;
}

.publisher-time {
  font-size: 12px;
  color: #999;
}

.contact-btn {
  min-width: 100px;
}

.task-detail-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
  margin-bottom: 40px;
}

.detail-section {
  padding: 20px;
}

.section-title {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #e4e7ed;
}

.task-description {
  font-size: 14px;
  line-height: 1.8;
  color: #333;
  white-space: pre-wrap;
}

.schedule-details {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.schedule-item {
  display: flex;
  gap: 15px;
}

.schedule-label {
  font-size: 14px;
  color: #666;
  min-width: 100px;
}

.schedule-value {
  font-size: 14px;
  color: #333;
  flex: 1;
}

.requirements {
  font-size: 14px;
  line-height: 1.8;
  color: #333;
  white-space: pre-wrap;
}

.application-stats {
  display: flex;
  gap: 40px;
  margin-bottom: 20px;
}

.stat-item {
  text-align: center;
}

.stat-number {
  display: block;
  font-size: 24px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.apply-btn {
  min-width: 140px;
  display: flex;
  align-items: center;
  gap: 8px;
  justify-content: center;
}

/* 学生任务卡片样式 */
.student-task-card {
  background: linear-gradient(135deg, #e6f7ff 0%, #f0f9ff 100%);
  border: 1px solid #91d5ff;
}

.student-task-card .section-title {
  color: #1890ff;
  display: flex;
  align-items: center;
  gap: 8px;
}

.student-task-card .stat-number {
  color: #1890ff;
}

/* 教师任务卡片样式 */
.teacher-task-card {
  background: linear-gradient(135deg, #f6ffed 0%, #fcffe6 100%);
  border: 1px solid #b7eb8f;
}

.teacher-task-card .section-title {
  color: #52c41a;
  display: flex;
  align-items: center;
  gap: 8px;
}

.teacher-task-card .stat-number {
  color: #52c41a;
}

.application-process-steps {
  margin-top: 20px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
  border: 1px solid #ebeef5;
}

.process-description {
  margin-top: 15px;
  font-size: 14px;
  color: #606266;
}

.process-tip {
  color: #909399;
  font-style: italic;
}

.related-tasks {
  margin-bottom: 30px;
}

.related-tasks-list {
  display: flex;
  gap: 15px;
  flex-wrap: wrap;
}

.related-task-card {
  flex: 1;
  min-width: 250px;
  transition: transform 0.2s, box-shadow 0.2s;
}

.related-task-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 16px 0 rgba(0, 0, 0, 0.08);
}

.related-task-title {
  font-size: 16px;
  font-weight: 500;
  margin-bottom: 10px;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.related-task-title a {
  color: #333;
  text-decoration: none;
}

.related-task-title a:hover {
  color: #409eff;
}

.related-task-meta {
  display: flex;
  gap: 10px;
  font-size: 12px;
  color: #666;
  flex-wrap: wrap;
}

.related-task-price {
    color: #f56c6c;
    font-weight: 500;
  }

  /* 加载状态样式 */
  .loading-container,
  .related-loading {
    padding: 40px 0;
    display: flex;
    justify-content: center;
    align-items: center;
  }
  
  .loading-skeleton {
    width: 100%;
  }
  
  .no-related-tasks {
    text-align: center;
    padding: 60px 20px;
    color: #909399;
    background-color: #fafafa;
    border-radius: 4px;
    width: 100%;
  }

  @media (max-width: 768px) {
    .task-content {
      flex-direction: column;
    }
    
    .task-publisher {
      width: 100%;
      min-width: unset;
    }
    
    .application-stats {
      flex-direction: column;
      gap: 20px;
    }
    
    .related-tasks-list {
      flex-direction: column;
    }
    
    .related-task-card {
      min-width: 100%;
    }
  }
</style>