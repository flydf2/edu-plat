<template>
  <div class="create-task-container">
    <h1>{{ isEdit ? '编辑任务' : '创建任务' }}</h1>
    
    <el-card class="ai-input-card">
      <template #header>
        <div class="card-header">
          <span>AI 智能生成</span>
          <el-tooltip content="使用 AI 自动填充表单，提升创建效率" placement="top">
            <el-icon><QuestionFilled /></el-icon>
          </el-tooltip>
        </div>
      </template>
      <el-input
        v-model="aiInput"
        type="textarea"
        :rows="4"
        placeholder="请用自然语言描述您的任务需求，例如：招聘高中数学家教，每周三次，每次2小时，价格200元每小时，地点在北京市海淀区，要求有3年以上教学经验"
        maxlength="5000"
        show-word-limit
      />
      <div class="ai-model-select">
        <span class="model-label">AI 模型：</span>
        <el-select v-model="aiModel" placeholder="请选择 AI 模型" style="width: 200px;">
          <el-option
            v-for="option in aiModelOptions"
            :key="option.value"
            :label="option.label"
            :value="option.value"
          />
        </el-select>
      </div>
      <div class="ai-actions">
        <el-button
          type="primary"
          @click="handleAIGenerate"
          :loading="aiLoading"
          :disabled="!aiInput.trim()"
        >
          <el-icon><MagicStick /></el-icon>
          AI 生成
        </el-button>
        <el-button @click="handleClearAI">清空</el-button>
      </div>
    </el-card>
    
    <el-card class="task-form-card">
      <el-form :model="taskForm" :rules="taskRules" ref="taskFormRef" label-width="120px">
        <el-form-item label="任务名称" prop="title">
          <el-input v-model="taskForm.title" placeholder="请输入任务名称" />
        </el-form-item>
        
        <el-form-item label="任务类型" prop="task_type">
          <el-select v-model="taskForm.task_type" placeholder="请选择任务类型">
            <el-option label="家教请求" value="tutoring_request" />
            <el-option label="教学提供" value="teaching_offer" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="教学方式" prop="teach_type">
          <el-select v-model="taskForm.teach_type" placeholder="请选择教学方式">
            <el-option label="一对一" value="one_on_one" />
            <el-option label="小班" value="small_group" />
            <el-option label="大班" value="large_lecture" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="课程类型" prop="course_type">
          <el-select v-model="taskForm.course_type" placeholder="请选择课程类型">
            <el-option label="学科辅导" value="subject_coaching" />
            <el-option label="考试准备" value="exam_preparation" />
            <el-option label="兴趣发展" value="interest_development" />
            <el-option label="语言学习" value="language_learning" />
            <el-option label="技能培训" value="skill_training" />
            <el-option label="其他" value="other" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="学科" prop="subject">
          <el-input v-model="taskForm.subject" placeholder="请输入学科" />
        </el-form-item>
        
        <el-form-item label="年级" prop="grade">
          <el-input v-model="taskForm.grade" placeholder="请输入年级" />
        </el-form-item>
        
        <el-form-item label="难度" prop="level">
          <el-select v-model="taskForm.level" placeholder="请选择难度">
            <el-option label="简单" value="easy" />
            <el-option label="中等" value="medium" />
            <el-option label="困难" value="high" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="学生人数" prop="student_count">
          <el-input v-model="taskForm.student_count" placeholder="请输入学生人数" type="number" />
        </el-form-item>
        
        <el-form-item label="奖励金额" prop="price_amount">
          <el-input v-model="taskForm.price_amount" placeholder="请输入奖励金额" type="number" />
        </el-form-item>
        
        <el-form-item label="价格单位" prop="price_unit">
          <el-select v-model="taskForm.price_unit" placeholder="请选择价格单位">
            <el-option label="每小时" value="per_hour" />
            <el-option label="每次" value="per_session" />
            <el-option label="总计" value="total" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="开始日期" prop="start_date">
          <el-date-picker
            v-model="taskForm.start_date"
            type="date"
            placeholder="选择开始日期"
            style="width: 100%"
          />
        </el-form-item>
        
        <el-form-item label="截止日期" prop="end_date">
          <el-date-picker
            v-model="taskForm.end_date"
            type="date"
            placeholder="选择截止日期"
            style="width: 100%"
          />
        </el-form-item>
        
        <el-form-item label="课时时长" prop="duration">
          <el-input v-model="taskForm.duration" placeholder="请输入课时时长（分钟）" type="number" />
        </el-form-item>
        
        <el-form-item label="上课频率" prop="frequency">
          <el-select v-model="taskForm.frequency" placeholder="请选择上课频率">
            <el-option label="每周" value="weekly" />
            <el-option label="每两周" value="biweekly" />
            <el-option label="每月" value="monthly" />
            <el-option label="一次性" value="once" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="上课时间" prop="preferred_times">
          <div class="preferred-times-list">
            <div v-for="(timeSlot, index) in preferredTimes" :key="index" class="time-slot-item">
              <el-select v-model="timeSlot.day" placeholder="选择日期" style="width: 120px; margin-right: 10px;">
                <el-option label="周一" value="周一" />
                <el-option label="周二" value="周二" />
                <el-option label="周三" value="周三" />
                <el-option label="周四" value="周四" />
                <el-option label="周五" value="周五" />
                <el-option label="周六" value="周六" />
                <el-option label="周日" value="周日" />
              </el-select>
              <el-time-picker
                v-model="timeSlot.time"
                is-range
                range-separator="至"
                start-placeholder="开始时间"
                end-placeholder="结束时间"
                format="HH:mm"
                value-format="HH:mm"
                style="width: 200px; margin-right: 10px;"
              />
              <el-button 
                type="danger" 
                size="small" 
                @click="removeTimeSlot(index)"
                :disabled="preferredTimes.length <= 1"
              >
                删除
              </el-button>
            </div>
          </div>
          <div class="add-time-slot">
            <el-button type="primary" size="small" @click="addTimeSlot">
              添加时间安排
            </el-button>
          </div>
        </el-form-item>
        
        <el-form-item label="上课地址" prop="address">
          <el-input v-model="taskForm.address" placeholder="请输入上课地址" />
        </el-form-item>
        
        <el-form-item label="任务描述" prop="description">
          <el-input
            v-model="taskForm.description"
            type="textarea"
            rows="4"
            placeholder="请输入任务描述"
          />
        </el-form-item>
        
        <el-form-item label="任务要求" prop="requirements">
          <el-input
            v-model="taskForm.requirements"
            type="textarea"
            rows="4"
            placeholder="请输入任务要求"
          />
        </el-form-item>
        
        <el-form-item label="支付方式" prop="payment_methods">
          <el-checkbox-group v-model="taskForm.payment_methods">
            <el-checkbox label="微信支付" />
            <el-checkbox label="支付宝" />
            <el-checkbox label="银行卡" />
          </el-checkbox-group>
        </el-form-item>
        
        <el-form-item label="教学目标" prop="objectives">
          <el-input
            v-model="taskForm.objectives"
            type="textarea"
            rows="3"
            placeholder="请描述您希望达成的教学目标"
          />
        </el-form-item>
        
        <el-form-item label="教学方法" prop="teaching_methods">
          <el-input
            v-model="taskForm.teaching_methods"
            type="textarea"
            rows="3"
            placeholder="请描述您将采用的教学方法"
          />
        </el-form-item>
        
        <el-form-item label="教学承诺" prop="commitments">
          <el-input
            v-model="taskForm.commitments"
            type="textarea"
            rows="3"
            placeholder="请描述您的教学承诺"
          />
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="handleSubmit" :loading="loading">
            {{ isEdit ? '更新任务' : '创建任务' }}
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
import { QuestionFilled, MagicStick } from '@element-plus/icons-vue'
import { taskAPI, type AITaskData } from '../../../api/task'

const router = useRouter()
const route = useRoute()
const taskFormRef = ref()
const loading = ref(false)

// AI 相关状态
const aiInput = ref('')
const aiLoading = ref(false)
const aiModel = ref('llama3.2:latest')

// AI 模型选项
const aiModelOptions = [
  { label: 'Qwen 3.5 0.8B', value: 'qwen3.5:0.8b' },
  { label: 'Qwen 3.5 2B', value: 'qwen3.5:2b' },
  { label: 'LFM 2.5 Thinking', value: 'lfm2.5-thinking:latest' },
  { label: 'Hituzip Gemma 3 Tools 4B', value: 'Hituzip/gemma3-tools:4b' },
  { label: 'Gemma 3 Latest', value: 'gemma3:latest' },
  { label: 'Llama 3.2 Latest', value: 'llama3.2:latest' }
]

// 检查是否是编辑模式
const isEdit = computed(() => !!route.query.id)

// 任务表单类型定义
interface TaskFormData {
  title: string
  task_type: string
  teach_type: string
  course_type: string
  subject: string
  grade: string
  level: string
  student_count: number
  price_amount: number
  price_unit: string
  start_date: string
  end_date: string
  duration: number
  frequency: string
  address: string
  description: string
  requirements: string
  payment_methods: string[]
  objectives: string
  teaching_methods: string
  commitments: string
}

// 任务表单
const taskForm = reactive<TaskFormData>({
  title: '',
  task_type: 'teaching_offer',
  teach_type: 'one_on_one',
  course_type: 'skill_training',
  subject: '',
  grade: '',
  level: 'medium',
  student_count: 1,
  price_amount: 0,
  price_unit: 'per_hour',
  start_date: '',
  end_date: '',
  duration: 60,
  frequency: 'weekly',
  address: '',
  description: '',
  requirements: '',
  payment_methods: [] as string[],
  objectives: '',
  teaching_methods: '',
  commitments: ''
})

// 上课时间数组
const preferredTimes = ref([{ day: '周六', time: ['14:00', '17:00'] }])

// 添加时间槽
const addTimeSlot = () => {
  preferredTimes.value.push({ day: '周六', time: ['14:00', '17:00'] })
}

// 删除时间槽
const removeTimeSlot = (index: number) => {
  if (preferredTimes.value.length > 1) {
    preferredTimes.value.splice(index, 1)
  }
}

// 表单验证规则
const taskRules = {
  title: [
    { required: true, message: '请输入任务名称', trigger: 'blur' },
    { min: 2, max: 100, message: '任务名称长度在2-100之间', trigger: 'blur' }
  ],
  task_type: [
    { required: true, message: '请选择任务类型', trigger: 'change' }
  ],
  teach_type: [
    { required: true, message: '请选择教学方式', trigger: 'change' }
  ],
  course_type: [
    { required: true, message: '请选择课程类型', trigger: 'change' }
  ],
  subject: [
    { required: true, message: '请输入学科', trigger: 'blur' }
  ],
  grade: [
    { required: true, message: '请输入年级', trigger: 'blur' }
  ],
  level: [
    { required: true, message: '请选择难度', trigger: 'change' }
  ],
  student_count: [
    { required: true, message: '请输入学生人数', trigger: 'blur' },
    { type: 'number', min: 1, message: '学生人数必须大于0', trigger: 'blur' }
  ],
  price_amount: [
    { required: true, message: '请输入奖励金额', trigger: 'blur' },
    { type: 'number', min: 1, message: '奖励金额必须大于0', trigger: 'blur' }
  ],
  price_unit: [
    { required: true, message: '请选择价格单位', trigger: 'change' }
  ],
  start_date: [
    { required: true, message: '请选择开始日期', trigger: 'change' }
  ],
  end_date: [
    { required: true, message: '请选择截止日期', trigger: 'change' }
  ],
  duration: [
    { required: true, message: '请输入课时时长', trigger: 'blur' },
    { type: 'number', min: 1, message: '课时时长必须大于0', trigger: 'blur' }
  ],
  frequency: [
    { required: true, message: '请选择上课频率', trigger: 'change' }
  ],
  address: [
    { required: true, message: '请输入上课地址', trigger: 'blur' }
  ],
  description: [
    { required: true, message: '请输入任务描述', trigger: 'blur' },
    { min: 10, message: '任务描述至少10个字符', trigger: 'blur' }
  ],
  requirements: [
    { required: true, message: '请输入任务要求', trigger: 'blur' },
    { min: 5, message: '任务要求至少5个字符', trigger: 'blur' }
  ],
  payment_methods: [
    { required: true, message: '请选择支付方式', trigger: 'change' }
  ],
  objectives: [
    { required: true, message: '请描述教学目标', trigger: 'blur' }
  ],
  teaching_methods: [
    { required: true, message: '请描述教学方法', trigger: 'blur' }
  ],
  commitments: [
    { required: true, message: '请描述教学承诺', trigger: 'blur' }
  ]
}

// AI 数据映射函数
const mapAIToForm = (aiData: AITaskData) => {
  const fieldMapping: Record<string, string> = {
    'taskName': 'title',
    'taskType': 'task_type',
    'teachingMethod': 'teach_type',
    'courseType': 'course_type',
    'subject': 'subject',
    'grade': 'grade',
    'difficulty': 'level',
    'studentCount': 'student_count',
    'rewardAmount': 'price_amount',
    'priceUnit': 'price_unit',
    'startDate': 'start_date',
    'endDate': 'end_date',
    'classDuration': 'duration',
    'classFrequency': 'frequency',
    'classAddress': 'address',
    'taskDescription': 'description',
    'taskRequirements': 'requirements',
    'paymentMethod': 'payment_methods',
    'teachingGoal': 'objectives',
    'teachingApproach': 'teaching_methods',
    'teachingPromise': 'commitments'
  }

  const mappedData: any = {}

  Object.keys(aiData).forEach(key => {
    const formField = fieldMapping[key]
    if (formField && aiData[key]) {
      let value = aiData[key]

      if (formField === 'task_type') {
        if (value.includes('家教') || value.includes('辅导') || value.includes('teaching')) {
          value = 'teaching_offer'
        } else {
          value = 'tutoring_request'
        }
      } else if (formField === 'teach_type') {
        if (value.includes('一对一') || value.includes('one-on-one')) {
          value = 'one_on_one'
        } else if (value.includes('小班') || value.includes('small group')) {
          value = 'small_group'
        } else {
          value = 'large_lecture'
        }
      } else if (formField === 'course_type') {
        const courseTypeMap: Record<string, string> = {
          '学科辅导': 'subject_coaching',
          '考试准备': 'exam_preparation',
          '兴趣发展': 'interest_development',
          '语言学习': 'language_learning',
          '技能培训': 'skill_training',
          'subject coaching': 'subject_coaching',
          'exam preparation': 'exam_preparation',
          'interest development': 'interest_development',
          'language learning': 'language_learning',
          'skill training': 'skill_training'
        }
        value = courseTypeMap[value] || 'other'
      } else if (formField === 'level') {
        const levelMap: Record<string, string> = {
          '简单': 'easy',
          '中等': 'medium',
          '困难': 'high',
          'easy': 'easy',
          'medium': 'medium',
          'high': 'high',
          'simple': 'easy',
          'difficult': 'high'
        }
        value = levelMap[value] || 'medium'
      } else if (formField === 'price_unit') {
        if (value.includes('小时') || value.includes('时') || value.includes('hour')) {
          value = 'per_hour'
        } else if (value.includes('次') || value.includes('session')) {
          value = 'per_session'
        } else {
          value = 'total'
        }
      } else if (formField === 'frequency') {
        if (value.includes('每周') || value.includes('weekly')) {
          value = 'weekly'
        } else if (value.includes('每两周') || value.includes('双周') || value.includes('biweekly')) {
          value = 'biweekly'
        } else if (value.includes('每月') || value.includes('monthly')) {
          value = 'monthly'
        } else {
          value = 'once'
        }
      } else if (formField === 'payment_methods') {
        if (typeof value === 'string') {
          value = value.split(/[，,]/).map((item: string) => item.trim()).filter((item: string) => item)
        } else if (Array.isArray(value)) {
          value = value.map((item: string) => item.trim()).filter((item: string) => item)
        }
      } else if (formField === 'student_count' || formField === 'price_amount' || formField === 'duration') {
        value = Number(value) || 0
      }

      mappedData[formField] = value
    }
  })

  return mappedData
}

// AI 生成处理函数
const handleAIGenerate = async () => {
  if (!aiInput.value.trim()) {
    ElMessage.warning('请输入任务描述')
    return
  }

  aiLoading.value = true
  try {
    const response = await taskAPI.taskToJson(aiInput.value, aiModel.value)
    
    if (response.code === 200 && response.data) {
      const mappedData = mapAIToForm(response.data)
      
      Object.keys(mappedData).forEach(key => {
        if (mappedData[key] !== undefined && mappedData[key] !== null && mappedData[key] !== '') {
          (taskForm as any)[key] = mappedData[key]
        }
      })

      ElMessage.success('AI 生成成功，请检查并完善表单信息')
      aiInput.value = ''
    } else {
      ElMessage.error(response.message || 'AI 解析失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || 'AI 解析失败，请稍后重试')
    console.error('AI 生成失败:', error)
  } finally {
    aiLoading.value = false
  }
}

// 清空 AI 输入
const handleClearAI = () => {
  aiInput.value = ''
}

// 提交表单
const handleSubmit = async () => {
  if (!taskFormRef.value) return
  await taskFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      loading.value = true
      try {
        // 构建任务数据
        const formatDateWithTime = (dateStr: string) => {
          if (!dateStr) return dateStr
          return new Date(dateStr).toISOString()
        }

        const taskData: any = {
          title: taskForm.title,
          task_type: taskForm.task_type,
          teach_type: taskForm.teach_type,
          course_type: taskForm.course_type,
          subject: taskForm.subject,
          grade: taskForm.grade,
          level: taskForm.level,
          description: taskForm.description,
          requirements: taskForm.requirements,
          payment_methods: taskForm.payment_methods,
          objectives: taskForm.objectives,
          teaching_methods: taskForm.teaching_methods,
          commitments: taskForm.commitments,
          location: {
            address: taskForm.address,
            latitude: 39.9042, // 默认北京坐标
            longitude: 116.4074, // 默认北京坐标
            radius: 5000 // 默认半径5公里
          },
          location_type: 'address', // 地址类型
          schedule_type: 'fixed', // 固定时间
          frequency: taskForm.frequency,
          duration: taskForm.duration,
          total_hours: Math.max(1, Math.ceil((new Date(taskForm.end_date).getTime() - new Date(taskForm.start_date).getTime()) / (1000 * 60 * 60 * 24) / 7) * (taskForm.duration / 60)),
          available_time: {
            start_date: formatDateWithTime(taskForm.start_date),
            end_date: formatDateWithTime(taskForm.end_date)
          },
          price_type: 'fixed', // 固定价格
          price: {
            amount: taskForm.price_amount,
            unit: taskForm.price_unit
          },
          student_count: taskForm.student_count,
          schedule: {
            start_date: formatDateWithTime(taskForm.start_date),
            end_date: formatDateWithTime(taskForm.end_date),
            duration: taskForm.duration,
            frequency: taskForm.frequency,
            preferred_times: preferredTimes.value
          }
        }

        if (isEdit.value) {
          // 编辑任务
          await taskAPI.updateTask(route.query.id as string, taskData)
          ElMessage.success('任务更新成功')
        } else {
          // 创建任务
          await taskAPI.createTask(taskData)
          ElMessage.success('任务创建成功')
        }
        router.push('/teacher/tasks')
      } catch (error: any) {
        ElMessage.error(error.message || (isEdit.value ? '任务更新失败' : '任务创建失败'))
        console.error('任务操作失败:', error)
      } finally {
        loading.value = false
      }
    }
  })
}

// 取消
const handleCancel = () => {
  router.push('/teacher/tasks')
}

// 组件挂载时，如果是编辑模式，获取任务详情
onMounted(async () => {
  if (isEdit.value) {
    try {
      const taskId = route.query.id as string
      const taskData: any = await taskAPI.getTaskDetail(taskId)
      
      // 填充表单数据
      taskForm.title = taskData.title || ''
      taskForm.task_type = taskData.task_type || 'teaching_offer'
      taskForm.teach_type = taskData.teach_type || 'one_on_one'
      taskForm.course_type = taskData.course_type || 'skill_training'
      taskForm.subject = taskData.subject || ''
      taskForm.grade = taskData.grade || ''
      taskForm.level = taskData.level || 'medium'
      taskForm.student_count = taskData.student_count || 1
      taskForm.price_amount = taskData.price?.amount || 0
      taskForm.price_unit = taskData.price?.unit || 'per_hour'
      taskForm.start_date = taskData.schedule?.start_date || ''
      taskForm.end_date = taskData.schedule?.end_date || ''
      taskForm.duration = taskData.schedule?.duration || 60
      taskForm.frequency = taskData.schedule?.frequency || 'weekly'
      taskForm.address = taskData.location?.address || ''
      taskForm.description = taskData.description || ''
      taskForm.requirements = taskData.requirements || ''
      taskForm.payment_methods = taskData.payment_methods || []
      taskForm.objectives = taskData.objectives || ''
      taskForm.teaching_methods = taskData.teaching_methods || ''
      taskForm.commitments = taskData.commitments || ''
      
      // 处理preferred_times
      if (taskData.schedule?.preferred_times) {
        if (Array.isArray(taskData.schedule.preferred_times)) {
          if (typeof taskData.schedule.preferred_times[0] === 'string') {
            // 如果是旧格式的字符串数组，转换为新格式
            preferredTimes.value = taskData.schedule.preferred_times.map((time: string) => ({
              day: time.split(' ')[0] || '周六',
              time: time.includes('-') ? time.split(' ')[1]?.split('-') || ['14:00', '17:00'] : ['14:00', '17:00']
            }))
          } else {
            // 如果已经是新格式，直接使用
            preferredTimes.value = taskData.schedule.preferred_times
          }
        } else {
          preferredTimes.value = [{ day: '周六', time: ['14:00', '17:00'] }]
        }
      }
    } catch (error: any) {
      ElMessage.error(error.message || '获取任务详情失败')
      console.error('获取任务详情失败:', error)
    }
  } else {
    // 设置默认日期
    const today = new Date()
    const nextMonth = new Date()
    nextMonth.setMonth(nextMonth.getMonth() + 1)
    
    taskForm.start_date = today.toISOString().split('T')[0] || ''
    taskForm.end_date = nextMonth.toISOString().split('T')[0] || ''
  }
})
</script>

<style scoped>
.create-task-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.create-task-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.task-form-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

/* AI 输入区域样式 */
.ai-input-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  border: 1px solid #e4e7ed;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  color: #303133;
}

.ai-model-select {
  margin-top: 12px;
  display: flex;
  align-items: center;
  gap: 10px;
}

.model-label {
  font-size: 14px;
  color: #606266;
  font-weight: 500;
}

.ai-actions {
  margin-top: 12px;
  display: flex;
  gap: 10px;
}

.ai-actions .el-button {
  display: flex;
  align-items: center;
  gap: 6px;
}

/* 时间槽样式 */
.time-slot-item {
  display: flex;
  align-items: center;
  margin-bottom: 10px;
}

.add-time-slot {
  margin-top: 10px;
}

/* 支付方式样式 */
.el-checkbox-group {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

/* 响应式设计 */
@media screen and (max-width: 768px) {
  .create-task-container {
    padding: 10px;
  }
  
  .create-task-container h1 {
    font-size: 20px;
    margin-bottom: 20px;
  }
  
  .el-form {
    label-width: 80px !important;
  }
  
  .el-form-item {
    margin-bottom: 15px;
  }
  
  .el-input, .el-select, .el-date-picker, .el-time-picker {
    width: 100% !important;
  }
  
  /* AI 输入区域响应式调整 */
  .ai-input-card {
    margin-bottom: 15px;
  }
  
  .card-header {
    font-size: 14px;
  }
  
  .ai-actions {
    flex-direction: column;
    gap: 8px;
  }
  
  .ai-actions .el-button {
    width: 100%;
    justify-content: center;
  }
  
  /* 时间槽响应式调整 */
  .time-slot-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .time-slot-item .el-select,
  .time-slot-item .el-time-picker {
    width: 100% !important;
    margin-right: 0 !important;
  }
  
  .time-slot-item .el-button {
    align-self: flex-start;
  }
  
  /* 支付方式响应式调整 */
  .el-checkbox-group {
    flex-direction: column;
    gap: 5px;
  }
  
  /* 文本域响应式调整 */
  .el-textarea {
    width: 100% !important;
  }
  
  /* 按钮响应式调整 */
  .el-form-item:last-child {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  
  .el-form-item:last-child .el-button {
    width: 100%;
  }
}

/* 小屏幕设备（小于 480px） */
@media screen and (max-width: 480px) {
  .create-task-container {
    padding: 5px;
  }
  
  .create-task-container h1 {
    font-size: 18px;
    margin-bottom: 15px;
  }
  
  .el-form {
    label-width: 70px !important;
  }
  
  .el-form-item__label {
    font-size: 12px;
  }
  
  .el-input__inner,
  .el-select__input {
    font-size: 12px;
  }
  
  .el-textarea__inner {
    font-size: 12px;
    min-height: 80px !important;
  }
  
  .time-slot-item .el-button {
    font-size: 12px;
    padding: 4px 8px;
  }
  
  .add-time-slot .el-button {
    font-size: 12px;
  }
  
  .el-form-item:last-child .el-button {
    font-size: 14px;
    padding: 8px 16px;
  }
}
</style>