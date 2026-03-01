<template>
  <div class="task-detail">
    <div v-if="loading" class="loading-state">
      <p>加载中...</p>
    </div>
    <div v-else-if="error" class="error-state">
      <p>{{ error }}</p>
      <button class="btn btn-primary" @click="fetchTaskDetail">重新加载</button>
    </div>
    <div v-else>
      <div class="task-header">
        <h1 class="task-title">{{ task.title }}</h1>
        <div class="task-meta">
          <span class="task-status" :class="task.status">{{ getStatusText(task.status) }}</span>
          <span class="task-deadline">截止时间：{{ task.schedule.end_date }}</span>
        </div>
      </div>
      <div class="task-content">
        <div class="task-info">
          <div class="info-item">
            <span class="label">任务类型：</span>
            <span class="value">{{ getTaskTypeText(task.task_type) }}</span>
          </div>
          <div class="info-item">
            <span class="label">授课类型：</span>
            <span class="value">{{ getTeachTypeText(task.teach_type) }}</span>
          </div>
          <div class="info-item">
            <span class="label">课程类型：</span>
            <span class="value">{{ getCourseTypeText(task.course_type) }}</span>
          </div>
          <div class="info-item">
            <span class="label">任务价格：</span>
            <span class="value price">¥{{ task.price.amount }}/{{ getPriceUnitText(task.price.unit) }}</span>
          </div>
          <div class="info-item">
            <span class="label">学科：</span>
            <span class="value">{{ task.subject }}</span>
          </div>
          <div class="info-item">
            <span class="label">年级：</span>
            <span class="value">{{ task.grade }}</span>
          </div>
          <div class="info-item">
            <span class="label">难度：</span>
            <span class="value">{{ task.level }}</span>
          </div>
          <div class="info-item">
            <span class="label">发布用户：</span>
            <div class="teacher-info">
              <img :src="task.user?.avatar_url || 'https://via.placeholder.com/40'" alt="用户头像" class="teacher-avatar">
              <span class="teacher-name">{{ task.user?.username || '未知用户' }}</span>
            </div>
          </div>
          <div class="info-item">
            <span class="label">发布时间：</span>
            <span class="value">{{ task.created_at }}</span>
          </div>
          <div class="info-item">
            <span class="label">地点：</span>
            <span class="value">{{ task.location.address }}</span>
          </div>
          <div class="info-item">
            <span class="label">开始时间：</span>
            <span class="value">{{ task.schedule.start_date }}</span>
          </div>
          <div class="info-item">
            <span class="label">课时时长：</span>
            <span class="value">{{ task.schedule.duration }}分钟</span>
          </div>
        </div>
        <div class="task-description">
          <h2>任务描述</h2>
          <p>{{ task.description }}</p>
        </div>
        <div class="task-objectives">
          <h2>教学目标</h2>
          <p>{{ task.objectives }}</p>
        </div>
        <div class="task-methods">
          <h2>教学方法</h2>
          <p>{{ task.teaching_methods }}</p>
        </div>
        <div class="task-commitments">
          <h2>时间承诺</h2>
          <p>{{ task.commitments }}</p>
        </div>
        <div class="task-requirements">
          <h2>任务要求</h2>
          <p>{{ task.requirements }}</p>
        </div>
        <div class="task-submission" v-if="task.status === 'active'">
          <h2>任务申请</h2>
          <form @submit.prevent="applyTask">
            <div class="form-item">
              <label for="application-content" class="form-label">申请理由</label>
              <textarea 
                id="application-content" 
                v-model="application.content" 
                class="form-textarea" 
                placeholder="请输入申请理由"
                rows="5"
                required
              ></textarea>
            </div>
            <div class="form-actions">
              <button type="submit" class="btn btn-primary" :disabled="loading">
                {{ loading ? '申请中...' : '申请任务' }}
              </button>
            </div>
          </form>
        </div>
      </div>
      <div class="task-actions">
        <button v-if="task.status === 'active'" class="btn btn-primary" @click="applyTask">申请任务</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { taskApi, TaskStatus, TaskType, TeachType, CourseType, PriceUnit } from '../../api/task'
import type { Task } from '../../api/task'

const route = useRoute()
const loading = ref(false)
const error = ref('')
const application = ref({
  content: ''
})

// 任务数据
const task = ref<Task>({
  id: 0,
  user_id: 0,
  task_type: 'tutoring_request',
  teach_type: 'one_on_one',
  course_type: 'subject_coaching',
  title: '',
  description: '',
  subject: '',
  grade: '',
  level: '',
  objectives: '',
  teaching_methods: '',
  commitments: '',
  location: {
    address: '',
    latitude: 0,
    longitude: 0
  },
  schedule: {
    start_date: '',
    end_date: '',
    duration: 0,
    frequency: '',
    preferred_times: []
  },
  price: {
    amount: 0,
    unit: 'per_hour'
  },
  student_count: 0,
  requirements: '',
  status: 'active',
  applications_count: 0,
  created_at: '',
  updated_at: '',
  user: {
    id: 0,
    username: '',
    role: ''
  }
})

// 获取任务状态文本
const getStatusText = (status: TaskStatus) => {
  const statusMap: Record<TaskStatus, string> = {
    [TaskStatus.ACTIVE]: '活跃',
    [TaskStatus.PAUSED]: '暂停',
    [TaskStatus.COMPLETED]: '已完成',
    [TaskStatus.CANCELLED]: '已取消'
  }
  return statusMap[status] || status
}

// 获取任务类型文本
const getTaskTypeText = (taskType: TaskType) => {
  const taskTypeMap: Record<TaskType, string> = {
    [TaskType.TUTORING_REQUEST]: ' tutoring_request',
    [TaskType.TEACHING_OFFER]: ' teaching_offer'
  }
  return taskTypeMap[taskType] || taskType
}

// 获取授课类型文本
const getTeachTypeText = (teachType: TeachType) => {
  const teachTypeMap: Record<TeachType, string> = {
    [TeachType.ONE_ON_ONE]: '一对一',
    [TeachType.SMALL_GROUP]: '小组',
    [TeachType.LARGE_LECTURE]: '大课'
  }
  return teachTypeMap[teachType] || teachType
}

// 获取课程类型文本
const getCourseTypeText = (courseType: CourseType) => {
  const courseTypeMap: Record<CourseType, string> = {
    [CourseType.SUBJECT_COACHING]: '学科辅导',
    [CourseType.EXAM_PREPARATION]: '考试准备',
    [CourseType.INTEREST_DEVELOPMENT]: '兴趣发展',
    [CourseType.LANGUAGE_LEARNING]: '语言学习',
    [CourseType.SKILL_TRAINING]: '技能培训',
    [CourseType.OTHER]: '其他'
  }
  return courseTypeMap[courseType] || courseType
}

// 获取价格单位文本
const getPriceUnitText = (priceUnit: PriceUnit) => {
  const priceUnitMap: Record<PriceUnit, string> = {
    [PriceUnit.PER_HOUR]: '小时',
    [PriceUnit.PER_SESSION]: '课时',
    [PriceUnit.TOTAL]: '总计'
  }
  return priceUnitMap[priceUnit] || priceUnit
}

// 获取任务详情
const fetchTaskDetail = async () => {
  loading.value = true
  error.value = ''
  try {
    const taskId = Number(route.params.id)
    if (!taskId) {
      throw new Error('任务ID无效')
    }
    const response = await taskApi.getTaskDetail(taskId)
    if (response && response.data) {
      task.value = response.data
    }
  } catch (err) {
    console.error('获取任务详情失败:', err)
    error.value = '获取任务详情失败'
    // 使用备用数据
    task.value = {
      id: 1,
      user_id: 1,
      task_type: 'tutoring_request',
      teach_type: 'one_on_one',
      course_type: 'subject_coaching',
      title: '编程作业辅导',
      description: '完成第三章的编程练习，包括数组和对象的操作。要求：1. 实现数组的增删改查功能；2. 实现对象的属性操作；3. 编写测试用例验证功能正确性。',
      subject: '计算机',
      grade: '高中',
      level: '中级',
      objectives: '掌握编程基础',
      teaching_methods: '一对一辅导',
      commitments: '每周2次',
      location: {
        address: '北京市海淀区',
        latitude: 39.9042,
        longitude: 116.4074
      },
      schedule: {
        start_date: new Date().toISOString(),
        end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
        duration: 60,
        frequency: 'weekly',
        preferred_times: ['周六下午', '周日上午']
      },
      price: {
        amount: 100,
        unit: 'per_hour'
      },
      student_count: 1,
      requirements: '有编程基础，能够独立完成作业',
      status: 'active',
      applications_count: 0,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      user: {
        id: 1,
        username: 'teacher_123',
        role: 'teacher'
      }
    }
  } finally {
    loading.value = false
  }
}

// 申请任务
const applyTask = async () => {
  try {
    loading.value = true
    // 实际项目中这里会调用 API 申请任务
    console.log('申请任务:', task.value.id, application.value)
    // 模拟申请成功
    task.value.status = 'paused'
  } catch (error) {
    console.error('申请任务失败:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchTaskDetail()
})
</script>

<style scoped>
.task-detail {
  background-color: #f5f5f5;
  min-height: 100vh;
  padding: 20px;
}

.task-header {
  background-color: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  margin-bottom: 20px;
}

.task-title {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 12px;
}

.task-meta {
  display: flex;
  gap: 16px;
  align-items: center;
}

.task-status {
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 500;
}

.task-status.pending {
  background-color: #fdf6ec;
  color: #e6a23c;
}

.task-status.in_progress {
  background-color: #ecf5ff;
  color: #409eff;
}

.task-status.completed {
  background-color: #f0f9eb;
  color: #67c23a;
}

.task-deadline {
  font-size: 14px;
  color: #606266;
}

.task-content {
  background-color: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  margin-bottom: 20px;
}

.task-info {
  margin-bottom: 24px;
  padding-bottom: 24px;
  border-bottom: 1px solid #ebeef5;
}

.info-item {
  display: flex;
  margin-bottom: 12px;
  align-items: flex-start;
}

.label {
  width: 100px;
  color: #909399;
  font-size: 14px;
  flex-shrink: 0;
}

.value {
  color: #303133;
  font-size: 14px;
  flex: 1;
}

.value.price {
  color: #f56c6c;
  font-weight: 500;
  font-size: 16px;
}

.teacher-info {
  display: flex;
  align-items: center;
  flex: 1;
}

.teacher-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  margin-right: 8px;
}

.teacher-name {
  color: #303133;
  font-size: 14px;
}

.task-description,
.task-objectives,
.task-methods,
.task-commitments,
.task-requirements,
.task-submission {
  margin-bottom: 24px;
}

.task-description h2,
.task-objectives h2,
.task-methods h2,
.task-commitments h2,
.task-requirements h2,
.task-submission h2 {
  font-size: 18px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 12px;
}

.task-description p,
.task-objectives p,
.task-methods p,
.task-commitments p,
.task-requirements p {
  font-size: 14px;
  color: #606266;
  line-height: 1.5;
}

.loading-state,
.error-state {
  padding: 60px 20px;
  text-align: center;
  font-size: 14px;
}

.loading-state {
  color: #606266;
}

.error-state {
  color: #f56c6c;
}

.form-item {
  margin-bottom: 16px;
}

.form-label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #606266;
  font-size: 14px;
}

.form-textarea {
  width: 100%;
  padding: 12px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  resize: vertical;
  font-family: inherit;
}

.form-textarea:focus {
  outline: none;
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

.file-upload {
  margin-bottom: 12px;
}

.file-upload input[type="file"] {
  margin-bottom: 12px;
}

.file-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.file-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.file-name {
  font-size: 14px;
  color: #606266;
  flex: 1;
}

.file-remove {
  background: none;
  border: none;
  font-size: 18px;
  color: #f56c6c;
  cursor: pointer;
  padding: 0;
  width: 20px;
  height: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.form-actions {
  margin-top: 20px;
}

.task-actions {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}

.btn {
  padding: 10px 20px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.btn-primary {
  background-color: #409eff;
  color: #fff;
}

.btn-primary:hover {
  background-color: #66b1ff;
}

.btn-primary:disabled {
  background-color: #c6e2ff;
  cursor: not-allowed;
}

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
}

@media (max-width: 768px) {
  .task-detail {
    padding: 12px;
  }
  
  .task-header,
  .task-content {
    padding: 16px;
  }
  
  .task-title {
    font-size: 20px;
  }
  
  .task-meta {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
  
  .info-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
  }
  
  .label {
    width: auto;
  }
  
  .task-actions {
    flex-direction: column;
  }
  
  .btn {
    width: 100%;
  }
}
</style>
