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
            <span class="schedule-value">
              <span v-if="task.schedule?.preferred_times && task.schedule.preferred_times.length > 0">
                <span v-for="(timeSlot, index) in task.schedule.preferred_times" :key="index" class="time-slot-display">
                  {{ timeSlot.day }} {{ Array.isArray(timeSlot.time) ? timeSlot.time.join('-') : timeSlot.time }}
                  <span v-if="index < task.schedule.preferred_times.length - 1">、</span>
                </span>
              </span>
              <span v-else>-</span>
            </span>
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

      <!-- 位置信息 -->
      <el-card v-if="task.location?.latitude && task.location?.longitude" class="detail-section">
        <div class="section-title">
          <el-icon><MapLocation /></el-icon>
          位置信息
        </div>
        <div class="location-info">
          <div class="location-details">
            <div class="location-item">
              <span class="location-label">地址：</span>
              <span class="location-value">{{ task.location.address || '暂无地址信息' }}</span>
            </div>
            <div class="location-item" v-if="task.location.radius">
              <span class="location-label">服务半径：</span>
              <span class="location-value">{{ task.location.radius }} 公里</span>
            </div>
            <div class="location-item">
              <span class="location-label">坐标：</span>
              <span class="location-value">{{ task.location.latitude.toFixed(6) }}, {{ task.location.longitude.toFixed(6) }}</span>
            </div>
          </div>
          <div class="location-map">
            <BaiduMapComponent 
              :task="task" 
              height="400px"
              :showInfoWindow="true"
            />
          </div>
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
        <el-button 
          :class="['cursor-pointer', applicationStatus === 'pending' ? 'is-disabled' : '']"
          v-else-if="applicationStatus === 'pending'"
          @click="viewApplicationDetail"
        >
          <el-icon><Clock /></el-icon>
          等待审核 - 点击跳转申请详情
        </el-button>

        <el-button 
          class="cursor-pointer"
          v-else
          @click="viewApplicationDetail"
        >
          <el-icon><Check /></el-icon>
          {{ applicationStatus === 'approved' ? '已通过' : '已申请' }} - 点击跳转申请详情
        </el-button>
      </el-card>
    </div>

    <!-- 申请记录 -->
    <div v-if="!loading" class="applications-section">
      <h2 class="section-title">申请记录</h2>
      
      <!-- 当前用户申请状态 -->
      <div v-if="isLoggedIn() && myApplications.length > 0" class="my-application-status">
        <h3>您的申请记录</h3>
        <div v-for="app in myApplications" :key="app.id" class="my-application-item">
          <el-card class="status-card">
            <div class="status-header">
              <h4>申请 #{{ app.id }}</h4>
              <span :class="['status-badge', getApplicationStatusClass(app.status)]">
                {{ getApplicationStatusText(app.status) }}
              </span>
            </div>
            <div class="status-details">
              <div class="status-item">
                <el-icon><Message /></el-icon>
                <span class="status-label">申请留言:</span>
                <span class="status-value">{{ app.message }}</span>
              </div>
              <div class="status-item">
                <el-icon><Clock /></el-icon>
                <span class="status-label">申请时间:</span>
                <span class="status-value">{{ formatDate(app.created_at) }}</span>
              </div>
              <div v-if="app.status === 'rejected' && app.reason" class="status-item">
                <el-icon><Warning /></el-icon>
                <span class="status-label">拒绝原因:</span>
                <span class="status-value">{{ app.reason }}</span>
              </div>
            </div>
            <div class="status-actions">
              <el-button type="primary" size="small" @click="viewApplicationDetail(app.id)">
                点击查看
              </el-button>
            </div>
          </el-card>
        </div>
      </div>
      
      <!-- 所有申请记录 -->
      <div class="all-applications">
        <div v-if="applicationLoading" class="loading-container">
          <el-skeleton :loading="applicationLoading" :rows="5" class="loading-skeleton" />
        </div>
        <el-table v-else :data="allApplications" style="width: 100%" :empty-text="'暂无申请记录'">
          <el-table-column prop="applicant_name" label="申请人" width="120" />
          <el-table-column prop="message" label="申请留言" min-width="200" />
          <el-table-column prop="created_at" label="申请时间" width="180" :formatter="formatDate" />
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <span :class="['status-badge', getApplicationStatusClass(scope.row.status)]">
                {{ getApplicationStatusText(scope.row.status) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="reason" label="备注" min-width="150" v-if="task.user?.id === getUserInfo()?.id" />
        </el-table>
      </div>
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
  Calendar,
  Clock,
  Message,
  Warning
} from '@element-plus/icons-vue';
import { taskAPI } from '@/api/task';
import { applicationAPI } from '@/api/application';
import { ContactType } from '@/api/application';
import { isLoggedIn } from '@/utils/auth';
import BaiduMapComponent from '@/components/Common/BaiduMap.vue';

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
const applicationStatus = ref(''); // 新增：存储申请状态
const currentApplicationId = ref(null); // 新增：存储当前申请ID

// 申请记录相关
const allApplications = ref([]);
const myApplications = ref([]);
const applicationLoading = ref(false);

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

// 获取申请状态文本
const getApplicationStatusText = (status) => {
  const statusMap = {
    'pending': '待审核',
    'approved': '已通过',
    'rejected': '已拒绝',
    'withdrawn': '已撤回'
  };
  return statusMap[status] || status;
};

// 获取申请状态样式
const getApplicationStatusClass = (status) => {
  const classMap = {
    'pending': 'status-pending',
    'approved': 'status-approved',
    'rejected': 'status-rejected',
    'withdrawn': 'status-withdrawn'
  };
  return classMap[status] || '';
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

// 查看申请详情
const viewApplicationDetail = (applicationId) => {
  router.push(`/application/${applicationId}`);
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
      await fetchMyApplications();
      checkApplicationStatus();
      console.info('我的申请记录:', myApplications.value);

    }
    
    // 获取所有申请记录
    await fetchAllApplications();
    console.info('所有申请记录:', allApplications.value);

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
    // 使用已获取的我的申请记录来判断申请状态
    if (myApplications.value && myApplications.value.length > 0) {
      const application = myApplications.value[0];
      canApply.value = false;
      applicationStatus.value = application.status;
      currentApplicationId.value = application.id;
    } else {
      canApply.value = true;
      applicationStatus.value = '';
      currentApplicationId.value = null;
    }
  } catch (error) {
    console.error('检查申请状态失败:', error);
  }
};

// 获取当前任务的所有申请记录
const fetchAllApplications = async () => {
  try {
    applicationLoading.value = true;
    const response = await applicationAPI.getTaskApplications(Number(taskId),{
      page: 1,
      pageSize: 100,
    });
    allApplications.value = response.data.list;
  } catch (error) {
    console.error('获取所有申请记录失败:', error);
    ElMessage({
      message: '获取申请记录失败，请稍后重试',
      type: 'error'
    });
  } finally {
    applicationLoading.value = false;
  }
};

// 获取当前用户的申请记录
async function fetchMyApplications() {
  try {
    if (isLoggedIn()) {
      // 直接调用API获取当前用户的申请，API内部会处理用户ID
      const response = await applicationAPI.getMyApplications({
        task_id: Number(taskId),
        page: 1,
        pageSize: 100,
      });
      if (response && response.data && response.data.list.length > 0) {
        myApplications.value = response.data.list;
      } else {
        myApplications.value = [];
      }
    }
  } catch (error) {
    ElMessage.error('获取申请记录失败');
    console.error('获取申请记录失败:', error);
  }
}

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

.location-info {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.location-details {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 15px;
  background-color: #f8f9fa;
  border-radius: 6px;
  border: 1px solid #e4e7ed;
}

.location-item {
  display: flex;
  align-items: center;
  gap: 10px;
}

.location-label {
  font-size: 14px;
  color: #666;
  min-width: 80px;
  font-weight: 500;
}

.location-value {
  font-size: 14px;
  color: #333;
  font-family: 'Courier New', monospace;
}

.location-map {
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  overflow: hidden;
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
  
  /* 申请记录样式 */
  .applications-section {
    margin-bottom: 40px;
    padding: 20px;
    background-color: #fff;
    border-radius: 8px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  }
  
  .my-application-status {
  margin-bottom: 20px;
}

.my-application-status h3 {
  margin-bottom: 15px;
  font-size: 18px;
  color: #333;
}

.my-application-item {
  margin-bottom: 15px;
}
  
  .status-card {
    border-left: 4px solid #409eff;
  }
  
  .status-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 15px;
    padding-bottom: 10px;
    border-bottom: 1px solid #e4e7ed;
  }
  
  .status-header h3 {
    font-size: 18px;
    font-weight: 600;
    color: #333;
    margin: 0;
  }
  
  .status-badge {
    padding: 4px 12px;
    border-radius: 16px;
    font-size: 12px;
    font-weight: 500;
  }
  
  .status-pending {
    background-color: #fff7e6;
    color: #fa8c16;
    border: 1px solid #ffd591;
  }
  
  .status-approved {
    background-color: #f6ffed;
    color: #52c41a;
    border: 1px solid #b7eb8f;
  }
  
  .status-rejected {
    background-color: #fff1f0;
    color: #f5222d;
    border: 1px solid #ffccc7;
  }
  
  .status-withdrawn {
    background-color: #f5f5f5;
    color: #8c8c8c;
    border: 1px solid #d9d9d9;
  }
  
  .status-details {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  
  .status-item {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  
  .status-label {
    font-size: 14px;
    color: #666;
    min-width: 80px;
  }
  
  .status-value {
    font-size: 14px;
    color: #333;
    flex: 1;
  }
  
  .all-applications {
    margin-top: 20px;
  }
  
  .el-table .status-badge {
    display: inline-block;
  }
  
  /* 适配响应式布局 */
  @media (max-width: 768px) {
    .applications-section {
      padding: 15px;
    }
    
    .status-header {
      flex-direction: column;
      align-items: flex-start;
      gap: 10px;
    }
    
    .status-item {
      flex-wrap: wrap;
    }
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
    
    .location-details {
      padding: 10px;
    }
    
    .location-item {
      flex-direction: column;
      align-items: flex-start;
      gap: 5px;
    }
    
    .location-label {
      min-width: unset;
    }
  }
</style>