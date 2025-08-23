<template>
  <div class="notification-detail-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>{{ notice?.title || '通知详情' }}</span>
          <div class="card-header-buttons">
            <el-button
              type="primary"
              size="small"
              @click="goBack"
            >
              返回列表
            </el-button>
          </div>
        </div>
      </template>

      <div v-if="notice" class="notice-detail-content">
        <!-- 通知基本信息 -->
        <div class="notice-meta">
          <span class="notice-type">
            <el-tag :type="getTypeTagType(notice.type)">
              {{ noticeTypeOptions[notice.type as keyof typeof noticeTypeOptions] }}
            </el-tag>
          </span>
          <span class="notice-time">{{ formatDate(notice.created_at) }}</span>
        </div>

        <!-- 通知内容 -->
        <div class="notice-content" v-html="notice.content"></div>

        <!-- 触达信息卡片 -->
        <div class="target-info-card" v-if="notice.target_type && notice.target_id">
          <el-card shadow="hover" class="target-card">
            <template #header>
              <div class="target-card-header">
                <el-icon><Link /></el-icon>
                <span>关联信息</span>
              </div>
            </template>
            
            <div class="target-info-content">
              <!-- 数据类型和ID -->
              <div class="target-meta">
                <el-descriptions :column="2" border size="small">
                  <el-descriptions-item label="数据类型">
                    <el-tag type="warning">{{ notice.target_type }}</el-tag>
                  </el-descriptions-item>
                  <el-descriptions-item label="数据ID">
                    <el-tag type="success">{{ notice.target_id }}</el-tag>
                  </el-descriptions-item>
                  <el-descriptions-item label="发送者ID">
                    <el-tag type="info">{{ notice.user_id }}</el-tag>
                  </el-descriptions-item>
                  <el-descriptions-item label="目标用户ID">
                    <el-tag type="primary">{{ notice.target_user_id || '-' }}</el-tag>
                  </el-descriptions-item>
                </el-descriptions>
              </div>

              <!-- 关联对象详情 -->
              <div class="target-detail" v-if="targetDetail">
                <div class="target-detail-header">
                  <h4>{{ getTargetTypeLabel(notice.target_type) }}详情</h4>
                  <el-button 
                    type="primary" 
                    size="small" 
                    @click="goToTargetDetail"
                    :icon="Link"
                  >
                    查看详情
                  </el-button>
                </div>
                
                <!-- 课程详情 -->
                <div v-if="notice.target_type === 'course' && targetDetail" class="course-detail">
                  <el-row :gutter="20">
                    <el-col :span="8">
                      <div class="course-cover">
                        <el-image 
                          :src="targetDetail.cover_image || '/default-course-cover.jpg'" 
                          fit="cover"
                          class="cover-image"
                        />
                      </div>
                    </el-col>
                    <el-col :span="16">
                      <div class="course-info">
                        <h3 class="course-title">{{ targetDetail.title }}</h3>
                        <p class="course-description">{{ targetDetail.description }}</p>
                        <div class="course-meta">
                          <el-tag size="small" type="success">{{ targetDetail.level }}</el-tag>
                          <el-tag size="small" type="warning">{{ targetDetail.duration }}分钟</el-tag>
                          <el-tag size="small" type="info">¥{{ targetDetail.price }}</el-tag>
                        </div>
                      </div>
                    </el-col>
                  </el-row>
                </div>

                <!-- 教师详情 -->
                <div v-else-if="notice.target_type === 'teacher' && targetDetail" class="teacher-detail">
                  <el-row :gutter="20">
                    <el-col :span="6">
                      <div class="teacher-avatar">
                        <el-avatar 
                          :size="80" 
                          :src="targetDetail.avatar || '/default-avatar.jpg'"
                        />
                      </div>
                    </el-col>
                    <el-col :span="18">
                      <div class="teacher-info">
                        <h3 class="teacher-name">{{ targetDetail.name }}</h3>
                        <p class="teacher-bio">{{ targetDetail.bio || '暂无简介' }}</p>
                        <div class="teacher-meta">
                          <el-tag size="small" type="success">{{ targetDetail.subject }}</el-tag>
                          <el-tag size="small" type="warning">{{ targetDetail.experience }}年经验</el-tag>
                          <el-tag size="small" type="info">评分: {{ targetDetail.rating || '暂无' }}</el-tag>
                        </div>
                      </div>
                    </el-col>
                  </el-row>
                </div>

                <!-- 任务详情 -->
                <div v-else-if="notice.target_type === 'task' && targetDetail" class="task-detail">
                  <el-row :gutter="20">
                    <el-col :span="24">
                      <div class="task-info">
                        <h3 class="task-title">{{ targetDetail.title }}</h3>
                        <p class="task-description">{{ targetDetail.description }}</p>
                        <div class="task-meta">
                          <el-tag size="small" type="success">{{ targetDetail.subject }}</el-tag>
                          <el-tag size="small" type="warning">{{ targetDetail.grade }}</el-tag>
                          <el-tag size="small" type="info">¥{{ targetDetail.price?.amount }}/{{ targetDetail.price?.unit }}</el-tag>
                          <el-tag size="small" :type="getTaskStatusType(targetDetail.status)">
                            {{ getTaskStatusLabel(targetDetail.status) }}
                          </el-tag>
                        </div>
                      </div>
                    </el-col>
                  </el-row>
                </div>

                <!-- 其他类型 -->
                <div v-else class="other-detail">
                  <el-empty description="暂无详细信息" />
                </div>
              </div>

              <!-- 加载状态 -->
              <div v-else-if="loadingTarget" class="target-loading">
                <el-skeleton :rows="3" animated />
              </div>

              <!-- 无数据状态 -->
              <div v-else class="target-empty">
                <el-empty description="未找到关联信息" />
              </div>
            </div>
          </el-card>
        </div>
      </div>

      <div v-else class="empty-state" v-loading="loading">
        <el-empty description="加载中..." />
      </div>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { getNoticeDetail } from '@/api/notice';
import { NoticeType } from '@/types/notice';
import type {
  Notice,
  GetNoticeDetailResponse
} from '@/types/notice';
import { ElMessage } from 'element-plus';
import { Link } from '@element-plus/icons-vue';

// 路由和导航
const route = useRoute();
const router = useRouter();

// 状态管理
const loading = ref(true);
const notice = ref<Notice | null>(null);
const loadingTarget = ref(true);
const targetDetail = ref<any>(null);

// 通知类型选项
const noticeTypeOptions = {
  [NoticeType.SYSTEM]: '系统通知',
  [NoticeType.ACTIVITY]: '活动通知',
  [NoticeType.MESSAGE]: '消息通知',
  [NoticeType.REMINDER]: '提醒通知',
  [NoticeType.WARNING]: '警告通知',
  [NoticeType.OTHER]: '其他通知',
};

// 获取通知详情
const fetchNoticeDetail = async () => {
  const id = route.params.id;
  if (!id) {
    ElMessage.error('通知ID不存在');
    loading.value = false;
    return;
  }

  loading.value = true;
  try {
    const response = await getNoticeDetail(Number(id));
    notice.value = response.data;
    // 获取通知详情后，再获取目标详情
    await fetchTargetDetail();
  } catch (error) {
    ElMessage.error('获取通知详情失败');
    console.error('Failed to fetch notice detail:', error);
  } finally {
    loading.value = false;
  }
};

// 获取目标详情
const fetchTargetDetail = async () => {
  if (!notice.value?.target_type || !notice.value?.target_id) {
    loadingTarget.value = false;
    return;
  }

  loadingTarget.value = true;
  try {
    let response: any = null;

    switch (notice.value.target_type) {
      case 'course':
        // 这里应该调用实际的课程API
        // response = await getCourseDetail(notice.value.target_id);
        break;
      case 'teacher':
        // 这里应该调用实际的教师API
        // response = await getTeacherDetail(notice.value.target_id);
        break;
      case 'task':
        // 这里应该调用实际的任务API
        // response = await getTaskDetail(notice.value.target_id);
        break;
      default:
        loadingTarget.value = false;
        return;
    }

    // 暂时使用模拟数据，实际项目中应该使用真实的API调用
    if (notice.value.target_type === 'course') {
      targetDetail.value = {
        title: '示例课程',
        description: '这是一个示例课程描述',
        cover_image: '/default-course-cover.jpg',
        level: '初级',
        duration: 120,
        price: 99
      };
    } else if (notice.value.target_type === 'teacher') {
      targetDetail.value = {
        name: '张老师',
        bio: '资深数学教师，有10年教学经验',
        avatar: '/default-avatar.jpg',
        subject: '数学',
        experience: 10,
        rating: 4.8
      };
    } else if (notice.value.target_type === 'task') {
      targetDetail.value = {
        title: '数学辅导任务',
        description: '需要一位数学老师进行一对一辅导',
        subject: '数学',
        grade: '高中',
        price: { amount: 200, unit: '小时' },
        status: 'pending'
      };
    }
  } catch (error) {
    ElMessage.error('获取关联信息失败');
    console.error('Failed to fetch target detail:', error);
  } finally {
    loadingTarget.value = false;
  }
};

// 跳转到目标详情页
const goToTargetDetail = () => {
  if (!notice.value?.target_type || !notice.value?.target_id) {
    ElMessage.warning('无法跳转，关联信息不完整');
    return;
  }

  let routePath = '';
  switch (notice.value.target_type) {
    case 'course':
      routePath = `/courses/${notice.value.target_id}`;
      break;
    case 'teacher':
      routePath = `/teachers/${notice.value.target_id}`;
      break;
    case 'task':
      routePath = `/task/${notice.value.target_id}`;
      break;
    default:
      ElMessage.warning('不支持的关联类型');
      return;
  }
  router.push(routePath);
};

// 返回列表页
const goBack = () => {
  router.go(-1);
};

// 根据通知类型获取标签类型
const getTypeTagType = (type: NoticeType) => {
  switch (type) {
    case NoticeType.SYSTEM:
      return 'primary';
    case NoticeType.ACTIVITY:
      return 'success';
    case NoticeType.MESSAGE:
      return 'info';
    case NoticeType.REMINDER:
      return 'warning';
    case NoticeType.WARNING:
      return 'danger';
    default:
      return 'default';
  }
};

// 获取目标类型标签
const getTargetTypeLabel = (type: string) => {
  switch (type) {
    case 'course':
      return '课程';
    case 'teacher':
      return '教师';
    case 'task':
      return '任务';
    default:
      return type;
  }
};

// 获取任务状态类型
const getTaskStatusType = (status: string) => {
  switch (status) {
    case 'pending':
      return 'warning';
    case 'completed':
      return 'success';
    case 'cancelled':
      return 'danger';
    default:
      return 'info';
  }
};

// 获取任务状态标签
const getTaskStatusLabel = (status: string) => {
  switch (status) {
    case 'pending':
      return '待完成';
    case 'completed':
      return '已完成';
    case 'cancelled':
      return '已取消';
    default:
      return status;
  }
};

// 格式化日期
const formatDate = (dateString: string) => {
  const date = new Date(dateString);
  return date.toLocaleString();
};

// 初始化
onMounted(() => {
  fetchNoticeDetail();
});
</script>

<style scoped>
.notification-detail-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.notice-detail-content {
  padding: 20px 0;
}

.notice-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #eee;
}

.notice-type {
  margin-right: 10px;
}

.notice-content {
  line-height: 1.6;
  font-size: 14px;
  color: #333;
}

.target-info-card {
  margin-top: 20px;
  padding: 15px;
  background-color: #f9fafc;
  border-radius: 8px;
}

.target-card {
  margin-top: 10px;
}

.target-card-header {
  display: flex;
  align-items: center;
}

.target-card-header .el-icon {
  margin-right: 8px;
}

.target-info-content {
  margin-top: 15px;
}

.target-meta {
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #eee;
}

.target-detail {
  margin-top: 15px;
}

.target-detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.target-detail-header h4 {
  margin-bottom: 0;
}

.course-detail, .teacher-detail, .task-detail {
  margin-top: 15px;
  padding: 15px;
  background-color: #f9fafc;
  border-radius: 8px;
}

.course-cover {
  width: 100%;
  height: 150px;
  overflow: hidden;
  border-radius: 8px;
  margin-bottom: 15px;
}

.cover-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.course-info {
  display: flex;
  flex-direction: column;
}

.course-title {
  margin-bottom: 8px;
  font-size: 18px;
  font-weight: bold;
  color: #333;
}

.course-description {
  margin-bottom: 15px;
  font-size: 14px;
  color: #666;
  line-height: 1.5;
}

.course-meta {
  display: flex;
  gap: 10px;
}

.teacher-detail .el-row {
  align-items: center;
}

.teacher-avatar {
  text-align: center;
  margin-bottom: 15px;
}

.teacher-info {
  display: flex;
  flex-direction: column;
}

.teacher-name {
  margin-bottom: 8px;
  font-size: 18px;
  font-weight: bold;
  color: #333;
}

.teacher-bio {
  margin-bottom: 15px;
  font-size: 14px;
  color: #666;
  line-height: 1.5;
}

.teacher-meta {
  display: flex;
  gap: 10px;
}

.task-detail .el-row {
  align-items: center;
}

.task-info {
  display: flex;
  flex-direction: column;
}

.task-title {
  margin-bottom: 8px;
  font-size: 18px;
  font-weight: bold;
  color: #333;
}

.task-description {
  margin-bottom: 15px;
  font-size: 14px;
  color: #666;
  line-height: 1.5;
}

.task-meta {
  display: flex;
  gap: 10px;
}

.other-detail {
  margin-top: 15px;
  padding: 15px;
  background-color: #f9fafc;
  border-radius: 8px;
}

.target-loading {
  margin-top: 15px;
  padding: 15px;
  background-color: #f9fafc;
  border-radius: 8px;
}

.target-empty {
  margin-top: 15px;
  padding: 15px;
  background-color: #f9fafc;
  border-radius: 8px;
}

.empty-state {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 300px;
}
</style>