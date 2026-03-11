<template>
  <div class="task-detail-container">
    <h1>任务详情</h1>
    
    <!-- 任务基本信息 -->
    <el-card class="task-info-card">
      <template #header>
        <div class="task-header">
          <h3>{{ task.title }}</h3>
          <div class="task-actions">
            <el-button type="primary" @click="navigateTo(`/teacher/tasks/create?id=${task.id}`)">
              编辑任务
            </el-button>
            <el-button type="danger" @click="handleDelete">
              删除任务
            </el-button>
          </div>
        </div>
      </template>
      
      <el-row :gutter="20">
        <el-col :span="12">
          <el-descriptions :column="1">
            <el-descriptions-item label="任务类型">{{ task.type }}</el-descriptions-item>
            <el-descriptions-item label="教学方式">{{ task.teach_type }}</el-descriptions-item>
            <el-descriptions-item label="课程类型">{{ task.course_type }}</el-descriptions-item>
            <el-descriptions-item label="学科">{{ task.subject }}</el-descriptions-item>
            <el-descriptions-item label="年级">{{ task.grade }}</el-descriptions-item>
            <el-descriptions-item label="学生人数">{{ task.student_count }}人</el-descriptions-item>
            <el-descriptions-item label="难度">
              <el-tag :type="task.difficulty === 'high' ? 'danger' : task.difficulty === 'medium' ? 'warning' : 'info'">
                {{ task.difficulty }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="奖励">¥{{ task.reward }}</el-descriptions-item>
            <el-descriptions-item label="开始日期">{{ task.start_date }}</el-descriptions-item>
            <el-descriptions-item label="截止日期">{{ task.deadline }}</el-descriptions-item>
            <el-descriptions-item label="课时时长">{{ task.duration }}分钟</el-descriptions-item>
            <el-descriptions-item label="上课频率">{{ task.frequency }}</el-descriptions-item>
            <el-descriptions-item label="状态">
              <el-tag :type="task.status === 'pending' ? 'info' : task.status === 'published' ? 'success' : 'warning'">
                {{ task.status }}
              </el-tag>
            </el-descriptions-item>
          </el-descriptions>
        </el-col>
        <el-col :span="12">
          <el-descriptions :column="1">
            <el-descriptions-item label="任务描述">{{ task.description }}</el-descriptions-item>
            <el-descriptions-item label="任务要求">{{ task.requirements }}</el-descriptions-item>
            <el-descriptions-item label="上课时间">
              <div v-if="task.preferred_times && task.preferred_times.length > 0">
                <div v-for="(time, index) in task.preferred_times" :key="index" class="time-slot">
                  {{ time.day }} {{ time.time ? (time.time[0] + ' - ' + time.time[1]) : '' }}
                </div>
              </div>
              <div v-else>未设置</div>
            </el-descriptions-item>
            <el-descriptions-item label="上课地址">{{ task.address || '未设置' }}</el-descriptions-item>
            <el-descriptions-item label="支付方式">
              <el-tag v-for="(method, index) in task.payment_methods" :key="index" class="payment-method-tag">
                {{ method }}
              </el-tag>
              <div v-if="!task.payment_methods || task.payment_methods.length === 0">未设置</div>
            </el-descriptions-item>
            <el-descriptions-item label="教学目标">{{ task.objectives || '未设置' }}</el-descriptions-item>
            <el-descriptions-item label="教学方法">{{ task.teaching_methods || '未设置' }}</el-descriptions-item>
            <el-descriptions-item label="教学承诺">{{ task.commitments || '未设置' }}</el-descriptions-item>
          </el-descriptions>
        </el-col>
      </el-row>
    </el-card>
    
    <!-- 学生申请列表 -->
    <el-card class="applications-card">
      <template #header>
        <h3>学生申请</h3>
      </template>
      <div class="applications-list">
        <div v-for="application in applications" :key="application.id" class="application-card">
          <div class="application-card-header">
            <div class="student-name">{{ application.studentName }}</div>
            <el-tag :type="application.status === 'pending' ? 'info' : application.status === 'approved' ? 'success' : 'danger'" class="application-status">
              {{ application.status }}
            </el-tag>
          </div>
          <div class="application-info">
            <div class="info-item">
              <span class="info-label">学生邮箱：</span>
              <span class="info-value">{{ application.studentEmail }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">申请日期：</span>
              <span class="info-value">{{ application.applicationDate }}</span>
            </div>
          </div>
          <div class="application-actions" v-if="application.status === 'pending'">
            <el-button type="primary" size="small" @click="approveApplication(application.id.toString())">
              批准
            </el-button>
            <el-button type="danger" size="small" @click="rejectApplication(application.id.toString())">
              拒绝
            </el-button>
          </div>
        </div>
        
        <!-- 空状态 -->
        <el-empty v-if="applications.length === 0" description="暂无申请" />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, onMounted, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { taskAPI } from '../../../api/task'

const router = useRouter()
const route = useRoute()

// 任务数据
const task = reactive({
  id: route.params.id as string,
  title: '',
  type: '',
  difficulty: '',
  reward: 0,
  deadline: '',
  status: '',
  description: '',
  requirements: '',
  teach_type: '',
  course_type: '',
  subject: '',
  grade: '',
  student_count: 0,
  start_date: '',
  duration: 0,
  frequency: '',
  preferred_times: [] as any[],
  address: '',
  payment_methods: [] as string[],
  objectives: '',
  teaching_methods: '',
  commitments: ''
})

// 学生申请数据
const applications = reactive<any[]>([])

// 加载状态
const loading = ref(false)

// 批准申请
const approveApplication = async (applicationId: string) => {
  try {
    await taskAPI.approveApplication(task.id, applicationId)
    ElMessage.success('申请批准成功')
    // 重新加载申请列表
    await loadApplications()
  } catch (error: any) {
    ElMessage.error(error.message || '批准申请失败')
  }
}

// 拒绝申请
const rejectApplication = async (applicationId: string) => {
  try {
    await taskAPI.rejectApplication(task.id, applicationId)
    ElMessage.success('申请拒绝成功')
    // 重新加载申请列表
    await loadApplications()
  } catch (error: any) {
    ElMessage.error(error.message || '拒绝申请失败')
  }
}

// 删除任务
const handleDelete = async () => {
  try {
    await ElMessageBox.confirm('确定要删除这个任务吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await taskAPI.deleteTask(task.id)
    ElMessage.success('任务删除成功')
    router.push('/teacher/tasks')
  } catch (error) {
    // 取消删除
    if (error !== 'cancel') {
      ElMessage.error('删除任务失败')
    }
  }
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}

// 加载任务详情
const loadTaskDetail = async () => {
  try {
    loading.value = true
    const taskData = await taskAPI.getTaskDetail(task.id)
    
    // 填充任务数据
    task.title = taskData.title
    task.type = taskData.task_type
    task.difficulty = taskData.level
    task.reward = taskData.price?.amount || 0
    task.deadline = taskData.schedule?.end_date || ''
    task.status = taskData.status
    task.description = taskData.description
    task.requirements = taskData.requirements
    task.teach_type = taskData.teach_type
    task.course_type = taskData.course_type
    task.subject = taskData.subject
    task.grade = taskData.grade
    task.student_count = taskData.student_count
    task.start_date = taskData.schedule?.start_date || ''
    task.duration = taskData.schedule?.duration || 0
    task.frequency = taskData.schedule?.frequency || ''
    task.preferred_times = taskData.schedule?.preferred_times || []
    task.address = taskData.location?.address || ''
    task.payment_methods = taskData.payment_methods || []
    task.objectives = taskData.objectives || ''
    task.teaching_methods = taskData.teaching_methods || ''
    task.commitments = taskData.commitments || ''
  } catch (error: any) {
    ElMessage.error(error.message || '获取任务详情失败')
    console.error('获取任务详情失败:', error)
  } finally {
    loading.value = false
  }
}

// 加载申请列表
const loadApplications = async () => {
  try {
    const response = await taskAPI.getTaskApplications(task.id, {
      page: 1,
      pageSize: 10
    })
    const appsData = response.list || []
    
    // 清空现有数据
    applications.length = 0
    
    // 添加新数据
    if (Array.isArray(appsData)) {
      appsData.forEach((app: any) => {
        applications.push({
          id: app.id,
          studentName: app.student?.username || '未知学生',
          studentEmail: app.student?.email || '',
          applicationDate: app.created_at || '',
          status: app.status
        })
      })
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取申请列表失败')
    console.error('获取申请列表失败:', error)
  }
}

// 组件挂载时获取任务详情和申请列表
onMounted(async () => {
  await loadTaskDetail()
  await loadApplications()
})
</script>

<style scoped>
.task-detail-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.task-detail-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.task-info-card,
.applications-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.task-header h3 {
  margin: 0;
  color: #303133;
}

.task-actions {
  display: flex;
  gap: 10px;
}

.applications-card h3 {
  margin: 0;
  color: #303133;
}

/* 申请卡片样式 */
.applications-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.application-card {
  background-color: #f9f9f9;
  border-radius: 8px;
  padding: 20px;
  transition: all 0.3s ease;
  border: 1px solid #ebeef5;
}

.application-card:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transform: translateY(-2px);
}

.application-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.student-name {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.application-status {
  font-size: 12px;
}

.application-info {
  margin-bottom: 15px;
}

.info-item {
  margin-bottom: 10px;
}

.info-label {
  font-size: 14px;
  color: #606266;
  margin-right: 10px;
}

.info-value {
  font-size: 14px;
  color: #303133;
}

.application-actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}

.time-slot {
  margin-bottom: 5px;
  font-size: 14px;
  color: #606266;
}

.payment-method-tag {
  margin-right: 8px;
  margin-bottom: 8px;
}

/* 响应式设计 */
@media screen and (max-width: 768px) {
  .task-detail-container {
    padding: 10px;
  }
  
  .task-detail-container h1 {
    font-size: 20px;
    margin-bottom: 20px;
  }
  
  .task-info-card,
  .applications-card {
    margin-bottom: 20px;
  }
  
  .task-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 15px;
  }
  
  .task-actions {
    width: 100%;
    display: flex;
    gap: 10px;
  }
  
  .task-actions .el-button {
    flex: 1;
  }
  
  .el-row {
    flex-direction: column;
  }
  
  .el-col {
    width: 100% !important;
    margin-bottom: 20px;
  }
  
  .el-descriptions {
    width: 100%;
  }
  
  .el-descriptions__label {
    font-size: 14px;
  }
  
  .el-descriptions__content {
    font-size: 14px;
  }
  
  .applications-list {
    grid-template-columns: 1fr;
  }
  
  .application-card {
    padding: 15px;
  }
  
  .application-card-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .student-name {
    font-size: 14px;
  }
  
  .info-item {
    margin-bottom: 8px;
  }
  
  .info-label {
    font-size: 12px;
  }
  
  .info-value {
    font-size: 12px;
  }
  
  .application-actions {
    flex-wrap: wrap;
  }
  
  .application-actions .el-button {
    font-size: 12px;
    padding: 4px 8px;
  }
  
  .time-slot {
    font-size: 12px;
  }
  
  .payment-method-tag {
    font-size: 12px;
    padding: 2px 8px;
  }
}

/* 小屏幕设备（小于 480px） */
@media screen and (max-width: 480px) {
  .task-detail-container {
    padding: 5px;
  }
  
  .task-detail-container h1 {
    font-size: 18px;
    margin-bottom: 15px;
  }
  
  .task-header h3 {
    font-size: 16px;
  }
  
  .task-actions {
    flex-direction: column;
  }
  
  .task-actions .el-button {
    width: 100%;
  }
  
  .el-descriptions__label {
    font-size: 12px;
  }
  
  .el-descriptions__content {
    font-size: 12px;
  }
  
  .application-card {
    padding: 10px;
  }
  
  .student-name {
    font-size: 14px;
  }
  
  .info-item {
    margin-bottom: 6px;
  }
  
  .info-label {
    font-size: 11px;
  }
  
  .info-value {
    font-size: 11px;
  }
  
  .application-actions .el-button {
    font-size: 11px;
    padding: 3px 6px;
  }
  
  .time-slot {
    font-size: 11px;
  }
  
  .payment-method-tag {
    font-size: 11px;
    padding: 1px 6px;
  }
}
</style>