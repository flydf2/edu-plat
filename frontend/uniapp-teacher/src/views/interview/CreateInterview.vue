<template>
  <div class="create-interview-container">
    <h1>{{ isEdit ? '编辑面试' : '安排面试' }}</h1>
    
    <el-card class="interview-form-card">
      <el-form :model="interviewForm" :rules="interviewRules" ref="interviewFormRef" label-width="120px">
        <el-form-item label="学生姓名" prop="studentName">
          <el-input v-model="interviewForm.studentName" placeholder="请输入学生姓名" />
        </el-form-item>
        
        <el-form-item label="学生邮箱" prop="studentEmail">
          <el-input v-model="interviewForm.studentEmail" placeholder="请输入学生邮箱" type="email" />
        </el-form-item>
        
        <el-form-item label="学生电话" prop="studentPhone">
          <el-input v-model="interviewForm.studentPhone" placeholder="请输入学生电话" />
        </el-form-item>
        
        <el-form-item label="任务名称" prop="taskTitle">
          <el-input v-model="interviewForm.taskTitle" placeholder="请输入任务名称" />
        </el-form-item>
        
        <el-form-item label="面试时间" prop="interviewTime">
          <el-date-picker
            v-model="interviewForm.interviewTime"
            type="datetime"
            placeholder="选择面试时间"
            style="width: 100%"
          />
        </el-form-item>
        
        <el-form-item label="面试地点" prop="interviewLocation">
          <el-input v-model="interviewForm.interviewLocation" placeholder="请输入面试地点" />
        </el-form-item>
        
        <el-form-item label="面试方式" prop="interviewMethod">
          <el-select v-model="interviewForm.interviewMethod" placeholder="请选择面试方式">
            <el-option label="视频面试" value="视频面试" />
            <el-option label="电话面试" value="电话面试" />
            <el-option label="现场面试" value="现场面试" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="备注" prop="remark">
          <el-input
            v-model="interviewForm.remark"
            type="textarea"
            rows="4"
            placeholder="请输入备注"
          />
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="handleSubmit" :loading="loading">
            {{ isEdit ? '更新面试' : '安排面试' }}
          </el-button>
          <el-button @click="handleCancel">取消</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { interviewApi } from '../../api/interview'

const router = useRouter()
const route = useRoute()
const interviewFormRef = ref()
const loading = ref(false)

// 检查是否是编辑模式
const isEdit = computed(() => !!route.query.id)

// 面试表单
const interviewForm = reactive({
  studentName: '',
  studentEmail: '',
  studentPhone: '',
  taskTitle: '',
  interviewTime: '',
  interviewLocation: '',
  interviewMethod: '',
  remark: ''
})

// 表单验证规则
const interviewRules = {
  studentName: [
    { required: true, message: '请输入学生姓名', trigger: 'blur' },
    { min: 2, max: 50, message: '学生姓名长度在2-50之间', trigger: 'blur' }
  ],
  studentEmail: [
    { required: true, message: '请输入学生邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ],
  studentPhone: [
    { required: true, message: '请输入学生电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' }
  ],
  taskTitle: [
    { required: true, message: '请输入任务名称', trigger: 'blur' },
    { min: 2, max: 100, message: '任务名称长度在2-100之间', trigger: 'blur' }
  ],
  interviewTime: [
    { required: true, message: '请选择面试时间', trigger: 'change' }
  ],
  interviewLocation: [
    { required: true, message: '请输入面试地点', trigger: 'blur' }
  ],
  interviewMethod: [
    { required: true, message: '请选择面试方式', trigger: 'change' }
  ]
}

// 提交表单
const handleSubmit = async () => {
  if (!interviewFormRef.value) return
  await interviewFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      loading.value = true
      try {
        if (isEdit.value) {
          // 编辑面试 - 只更新时间
          await interviewApi.updateInterviewSchedule(route.query.id as string, {
            scheduled_at: interviewForm.interviewTime
          })
          ElMessage.success('面试更新成功')
        } else {
          // 安排面试
          await interviewApi.createInterview({
            task_id: 1, // 实际项目中应该从任务列表中选择
            application_id: 1, // 实际项目中应该从申请列表中选择
            scheduled_at: interviewForm.interviewTime,
            duration: 30, // 默认30分钟
            type: 'online', // 默认在线面试
            location: interviewForm.interviewLocation,
            notes: interviewForm.remark
          })
          ElMessage.success('面试安排成功')
        }
        router.push('/teacher/interviews')
      } catch (error: any) {
        ElMessage.error(error.message || (isEdit.value ? '面试更新失败' : '面试安排失败'))
      } finally {
        loading.value = false
      }
    }
  })
}

// 取消
const handleCancel = () => {
  router.push('/teacher/interviews')
}

// 加载面试详情
const loadInterviewDetail = async () => {
  if (!isEdit.value) return
  
  loading.value = true
  try {
    const interviewData = await interviewApi.getInterviewDetail(route.query.id as string)
    console.log('面试数据:', interviewData)
    
    // 填充表单数据
    interviewForm.studentName = '' // 实际项目中应该从 interviewee_id 获取学生信息
    interviewForm.studentEmail = '' // 实际项目中应该从 interviewee_id 获取学生信息
    interviewForm.studentPhone = '' // 实际项目中应该从 interviewee_id 获取学生信息
    interviewForm.taskTitle = interviewData.task?.title || ''
    interviewForm.interviewTime = interviewData.scheduled_at
    interviewForm.interviewLocation = interviewData.location || ''
    interviewForm.interviewMethod = interviewData.type || ''
    interviewForm.remark = interviewData.notes || ''
  } catch (error: any) {
    ElMessage.error(error.message || '获取面试详情失败')
  } finally {
    loading.value = false
  }
}

// 组件挂载时，如果是编辑模式，获取面试详情
onMounted(async () => {
  if (isEdit.value) {
    await loadInterviewDetail()
  }
})
</script>

<style scoped>
.create-interview-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.create-interview-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.interview-form-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}
</style>