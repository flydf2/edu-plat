<template>
  <div class="task-detail-page">
    <div class="container">
      <div class="page-header">
        <h1>教学任务详情</h1>
        <div class="header-actions">
          <el-button @click="goBack">返回列表</el-button>
        </div>
      </div>

      <!-- 加载状态 -->
      <div v-if="loading" class="loading-container">
        <el-loading :fullscreen="false" />
        <p>加载中...</p>
      </div>

      <!-- 错误状态 -->
      <div v-else-if="error" class="error-container">
        <el-alert :message="error" type="error" show-icon />
        <el-button type="primary" @click="fetchTaskDetail">重试</el-button>
      </div>

      <!-- 任务详情内容 -->
      <div v-else class="task-detail-content">
        <!-- 基本信息卡片 -->
        <el-card class="task-basic-info">
          <template #header>
            <span>基本信息</span>
          </template>
          <div class="task-basic-info-content">
            <div class="task-title-section">
              <h2>{{ task.title }}</h2>
              <div class="task-tags">
                <el-tag>{{ formatSubject(task.subject) }}</el-tag>
                <el-tag>{{ task.grade }}</el-tag>
                <el-tag v-if="task.status === 'active'" type="success">招募中</el-tag>
                <el-tag v-else-if="task.status === 'in_progress'" type="primary">进行中</el-tag>
                <el-tag v-else-if="task.status === 'completed'" type="info">已完成</el-tag>
                <el-tag v-else-if="task.status === 'paused'" type="warning">已暂停</el-tag>
                <el-tag v-else type="danger">已取消</el-tag>
              </div>
            </div>
            <div class="task-meta">
              <div class="meta-item">
                <span class="meta-label">单次课时：</span>
                <span class="meta-value">{{ task.schedule?.duration || 0 }} 小时</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">预算：</span>
                <span class="meta-value">{{ task.price?.amount || 0 }}{{ formatPriceUnit(task.price?.unit) }}</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">学科：</span>
                <span class="meta-value">{{ formatSubject(task.subject) }}</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">学生年级：</span>
                <span class="meta-value">{{ formatGrade(task.grade) }}</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">学生人数：</span>
                <span class="meta-value">{{ task.student_count || 0 }} 人</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">发布时间：</span>
                <span class="meta-value">{{ formatDate(task.created_at) }}</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">申请截止：</span>
                <span class="meta-value">{{ task.schedule?.end_date ? formatDate(task.schedule.end_date) : '暂无' }}</span>
              </div>
            </div>
          </div>
        </el-card>

        <!-- 地理位置 -->
        <el-card class="task-location">
          <template #header>
            <span>教学地点</span>
          </template>
          <div class="location-content">
            <div class="location-info">
              <div class="location-icon"><Location /></div>
              <div class="location-details">
                <div class="location-address">{{ task.location?.address || '暂无地址信息' }}</div>
                <div class="location-distance" v-if="task.distance">距离您约 {{ task.distance.toFixed(1) }} 公里</div>
              </div>
            </div>
            <div class="location-map" v-if="task.location?.latitude && task.location?.longitude">
              <!-- 地图组件将在这里渲染 -->
              <div class="map-placeholder">
                <p>地图加载中...</p>
              </div>
            </div>
          </div>
        </el-card>

        <!-- 任务描述 -->
        <el-card class="task-description">
          <template #header>
            <span>任务描述</span>
          </template>
          <div v-html="task.description" class="description-content"></div>
        </el-card>

        <!-- 时间安排 -->
        <el-card class="task-schedule">
          <template #header>
            <span>时间安排</span>
          </template>
          <div class="schedule-content">
            <div class="schedule-item">
              <span class="schedule-label">课程时间：</span>
              <span class="schedule-value">
                {{ task.schedule?.start_date ? formatDate(task.schedule.start_date) : '暂无' }} 至 {{ task.schedule?.end_date ? formatDate(task.schedule.end_date) : '暂无' }}
              </span>
            </div>
            <div class="schedule-item">
              <span class="schedule-label">课时安排：</span>
              <span class="schedule-value">{{ formatScheduleType(task.schedule?.type) }}</span>
            </div>
            <div class="schedule-item" v-if="task.schedule?.preferred_times && task.schedule?.preferred_times.length > 0">
              <span class="schedule-label">每周授课日：</span>
              <span class="schedule-value">
                <span v-for="(timeSlot, index) in task.schedule.preferred_times" :key="index" class="time-slot-display">
                  {{ timeSlot.day }} {{ Array.isArray(timeSlot.time) ? timeSlot.time.join('-') : timeSlot.time }}
                  <span v-if="index < task.schedule.preferred_times.length - 1">、</span>
                </span>
              </span>
            </div>
            <div class="schedule-item">
              <span class="schedule-label">单次课时：</span>
              <span class="schedule-value">{{ task.schedule?.duration || 0 }} 小时</span>
            </div>
            <div class="schedule-item">
              <span class="schedule-label">预计总课时：</span>
              <span class="schedule-value">{{ task.schedule?.total_hours || 0 }} 小时</span>
            </div>
          </div>
        </el-card>

        <!-- 收费标准 -->
        <el-card class="task-price">
          <template #header>
            <span>收费标准</span>
          </template>
          <div class="price-content">
            <div class="price-item">
              <span class="price-label">收费方式：</span>
              <span class="price-value">{{ formatPriceType(task.price?.type) }}</span>
            </div>
            <div class="price-item">
              <span class="price-label">价格：</span>
              <span class="price-value">{{ task.price?.amount || 0 }}{{ formatPriceUnit(task.price?.unit) }}</span>
            </div>
            <div class="price-item" v-if="task.payment_methods && task.payment_methods.length > 0">
              <span class="price-label">支付方式：</span>
              <span class="price-value">{{ task.payment_methods.join('、') }}</span>
            </div>
          </div>
        </el-card>

        <!-- 教学承诺 -->
        <el-card class="task-commitments">
          <template #header>
            <span>教学承诺</span>
          </template>
          <div class="commitments-content">
            <div class="commitment-item">
              <h3>教学目标</h3>
              <p>{{ task.objectives || '暂无信息' }}</p>
            </div>
            <div class="commitment-item">
              <h3>教学方法</h3>
              <p>{{ task.teaching_methods || '暂无信息' }}</p>
            </div>
            <div class="commitment-item">
              <h3>教学承诺</h3>
              <p>{{ task.commitments || '暂无信息' }}</p>
            </div>
          </div>
        </el-card>

        <!-- 相关操作 -->
        <div class="task-actions">
          <el-button type="primary" @click="editTask">编辑任务</el-button>
          <el-button v-if="task.status === 'active'" type="danger" @click="pauseTask">暂停任务</el-button>
          <el-button v-else-if="task.status === 'paused'" type="success" @click="resumeTask">恢复任务</el-button>
          <el-button type="warning" @click="cancelTask">取消任务</el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { Location } from '@element-plus/icons-vue';
import {taskAPI} from '@/api/task';
import  type {ChangeTaskStatusParams} from '@/api/task';

const router = useRouter();
const route = useRoute();
const taskId = Number(route.params.id);

// 状态
const task = ref({});
const loading = ref(false);
const error = ref('');

// 获取任务详情
const fetchTaskDetail = async () => {
  loading.value = true;
  try {
    const response = await taskAPI.getTaskDetail(taskId);
    task.value = response.data;
  } catch (err) {
    error.value = '获取任务详情失败，请重试';
    console.error('Failed to fetch task detail:', err);
  } finally {
    loading.value = false;
  }
};

// 编辑任务
const editTask = () => {
  router.push(`/teacher/tasks/${taskId}/edit`);
};

// 暂停任务
const pauseTask = async (taskId: number) => {
  try {
    var status = {
      status: 'paused',
      reason: '暂停任务'
    } as ChangeTaskStatusParams
    await taskAPI.changeTaskStatus(taskId, status);
    fetchTaskDetail();
  } catch (err) {
    error.value = '暂停任务失败，请重试';
    console.error('Failed to pause task:', err);
  }
};

// 恢复任务
const resumeTask = async (taskId: number) => {
  try {
    var status = {
      status: 'active',
      reason: '恢复任务'
    } as ChangeTaskStatusParams
    await taskAPI.changeTaskStatus(taskId, status);
    fetchTaskDetail();
  } catch (err) {
    error.value = '恢复任务失败，请重试';
    console.error('Failed to resume task:', err);
  }
};

// 取消任务
const cancelTask = async () => {
  try {
    var status = {
      status: 'cancelled',
      reason: '取消任务'
    } as ChangeTaskStatusParams
    await taskAPI.changeTaskStatus(taskId, status);
    fetchTaskDetail();
  } catch (err) {
    error.value = '取消任务失败，请重试';
    console.error('Failed to cancel task:', err);
  }
};

// 返回上一页
const goBack = () => {
  router.push('/teacher/tasks');
};

// 格式化学科
const formatSubject = (subject: string) => {
  const subjectMap = {
    chinese: '语文',
    math: '数学',
    english: '英语',
    physics: '物理',
    chemistry: '化学',
    biology: '生物',
    history: '历史',
    geography: '地理',
    politics: '政治'
  };
  return subjectMap[subject as keyof typeof subjectMap] || subject;
};

// 格式化年级
const formatGrade = (grade: string) => {
  const gradeMap = {
    grade1: '小学一年级',
    grade2: '小学二年级',
    grade3: '小学三年级',
    grade4: '小学四年级',
    grade5: '小学五年级',
    grade6: '小学六年级',
    grade7: '初中一年级',
    grade8: '初中二年级',
    grade9: '初中三年级',
    grade10: '高中一年级',
    grade11: '高中二年级',
    grade12: '高中三年级',
    university: '大学及以上',
    adult: '成人教育'
  };
  return gradeMap[grade as keyof typeof gradeMap] || grade;
};

// 格式化日期
const formatDate = (dateString: string) => {
  if (!dateString) return '';
  const date = new Date(dateString);
  return date.toLocaleDateString('zh-CN');
};

// 格式化价格单位
const formatPriceUnit = (unit: string) => {
  const unitMap = {
    per_hour: '元/小时',
    per_session: '元/次',
    per_course: '元/课程'
  };
  return unitMap[unit as keyof typeof unitMap] || '元';
};

// 格式化价格类型
const formatPriceType = (type: string) => {
  const typeMap = {
    per_hour: '按小时收费',
    per_session: '按次收费',
    per_course: '按课程收费'
  };
  return typeMap[type as keyof typeof typeMap] || type;
};

// 格式化课时安排类型
const formatScheduleType = (type: string) => {
  const typeMap = {
    intensive: '集中授课',
    weekly: '每周固定时间',
    flexible: '灵活安排'
  };
  return typeMap[type as keyof typeof typeMap] || type;
};

// 初始加载
onMounted(() => {
  fetchTaskDetail();
});
</script>

<style scoped>
.task-detail-page {
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.loading-container,
.error-container {
  text-align: center;
  padding: 40px;
}

.task-detail-content {
  max-width: 100%;
}

.task-basic-info,
.task-location,
.task-description,
.task-schedule,
.task-price,
.task-commitments {
  margin-bottom: 20px;
}

.task-title-section {
  margin-bottom: 20px;
}

.task-title-section h2 {
  margin-bottom: 10px;
}

.task-tags {
  display: flex;
  gap: 10px;
}

.task-meta {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 15px;
}

.meta-item {
  display: flex;
}

.meta-label {
  font-weight: bold;
  width: 100px;
}

.location-content {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.location-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.location-icon {
  color: #1890ff;
  font-size: 20px;
}

.location-details {
  flex: 1;
}

.location-map {
  height: 300px;
  border: 1px solid #e6e6e6;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.map-placeholder {
  color: #909399;
}

.description-content {
  line-height: 1.8;
  white-space: pre-wrap;
}

.schedule-content,
.price-content {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.schedule-item,
.price-item {
  display: flex;
  align-items: flex-start;
}

.schedule-label,
.price-label {
  font-weight: bold;
  width: 120px;
}

.commitments-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.commitment-item h3 {
  margin-bottom: 10px;
  font-size: 16px;
}

.task-actions {
  margin-top: 30px;
  display: flex;
  gap: 10px;
}

.time-slot-display {
  display: inline-block;
  margin-right: 5px;
}
</style>