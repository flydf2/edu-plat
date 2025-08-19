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
    </div>

    <!-- 任务基本信息卡片 -->
    <el-card v-if="!loading" class="task-basic-info">
      <div class="task-header">
        <h2 class="task-title">{{ task.title }}</h2>
        <div class="task-meta">
          <span v-if="task.task_type === 'tutoring_request'" class="task-type-tag request">家教需求</span>
          <span v-else class="task-type-tag offer">教学提供</span>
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
              <el-icon class="meta-icon"><subject /></el-icon>
              <span class="meta-label">学科:</span>
              <span class="meta-value">{{ task.subject || '-' }}</span>
            </div>
            <div class="meta-item">
              <el-icon class="meta-icon"><education /></el-icon>
              <span class="meta-label">年级:</span>
              <span class="meta-value">{{ task.grade || '-' }}</span>
            </div>
            <div class="meta-item">
              <el-icon class="meta-icon"><map-location /></el-icon>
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
      <el-card class="detail-section">
        <div class="section-title">申请信息</div>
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
        <el-button type="primary" class="apply-btn" v-if="canApply" @click="applyForTask">申请接单</el-button>
        <el-button disabled v-else>已申请</el-button>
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
              <span class="related-task-subject">{{ relatedTask.subject || '-' }}</span>
              <span class="related-task-grade">{{ relatedTask.grade || '-' }}</span>
              <span class="related-task-price">¥{{ relatedTask.price?.amount || 0 }}/{{ relatedTask.price?.unit === 'per_hour' ? '小时' : '次' }}</span>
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

// 获取频率文本
const getFrequencyText = (frequency) => {
  const frequencyMap = {
    'weekly': '每周一次',
    'twice_weekly': '每周两次',
    'three_times_weekly': '每周三次',
    'flexible': '灵活安排'
  };
  return frequencyMap[frequency] || frequency;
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
    ElMessage({
      message: '申请失败，请稍后重试',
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
  padding: 4px 12px;
  border-radius: 16px;
  font-size: 14px;
}

.task-type-tag.request {
  background-color: #e6f7ff;
  color: #1890ff;
}

.task-type-tag.offer {
  background-color: #f6ffed;
  color: #52c41a;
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
  min-width: 120px;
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