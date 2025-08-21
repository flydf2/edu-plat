<template>
  <div class="create-task-page">
    <div class="container">
      <div class="page-header">
        <h1>发布教学任务</h1>
        <p>分步骤填写教学任务信息</p>
      </div>

      <div class="task-form-container">
        <!-- 加载状态 -->
        <div v-if="loading" class="loading-container">
          <el-loading :fullscreen="false" />
          <p>加载中...</p>
        </div>

        <!-- 错误提示 -->
        <div v-if="errorMessage" class="error-message">
          <el-alert :message="errorMessage" type="error" show-icon closable @close="errorMessage = ''" />
        </div>

        <el-card class="task-card">
          <template #header>
            <div class="card-header">
              <span>教学任务发布</span>
            </div>
          </template>

          <!-- 步骤导航 -->
          <el-steps :active="activeStep" class="mb-6">
            <el-step title="学科与内容" />
            <el-step title="时间安排" />
            <el-step title="服务范围" />
            <el-step title="收费标准" />
            <el-step title="教学承诺" />
          </el-steps>

          <!-- 步骤内容 -->
          <div v-if="activeStep === 0" class="step-content">
            <el-form
              :model="taskForm"
              ref="taskFormRef"
              :rules="step1Rules"
              label-width="120px"
              class="task-form"
              :disabled="loading"
            >
              <el-form-item label="任务标题" prop="title">
                <el-input v-model="taskForm.title" placeholder="请输入任务标题" />
              </el-form-item>

              <el-form-item label="课程类型" prop="task_type">
    <el-select v-model="taskForm.task_type" placeholder="请选择课程类型">
      <el-option v-for="type in courseTypes" :key="type.value" :label="type.label" :value="type.value"></el-option>
    </el-select>
  </el-form-item>

              <el-form-item label="教学科目" prop="subject">
                <el-select v-model="taskForm.subject" placeholder="请选择教学科目">
                  <el-option v-for="subject in subjects" :key="subject.value" :label="subject.label" :value="subject.value"></el-option>
                </el-select>
              </el-form-item>

              <el-form-item label="教学难度" prop="level">
                <el-select v-model="taskForm.level" placeholder="请选择教学难度">
                  <el-option label="初级" value="beginner"></el-option>
                  <el-option label="中级" value="intermediate"></el-option>
                  <el-option label="高级" value="advanced"></el-option>
                </el-select>
              </el-form-item>

              <el-form-item label="任务描述" prop="description">
                <el-input
                  v-model="taskForm.description"
                  type="textarea"
                  placeholder="请详细描述教学内容、目标、学生要求等信息"
                  rows="5"
                />
              </el-form-item>
            </el-form>
          </div>

          <div v-else-if="activeStep === 1" class="step-content">
            <el-form
              :model="taskForm"
              ref="taskFormRef"
              :rules="step2Rules"
              label-width="120px"
              class="task-form"
              :disabled="loading"
            >
              <el-form-item label="可授课时间" prop="available_time">
                <el-date-picker
                  v-model="taskForm.available_time"
                  type="daterange"
                  range-separator="至"
                  start-placeholder="开始日期"
                  end-placeholder="结束日期"
                  :picker-options="pickerOptions"
                />
              </el-form-item>

              <el-form-item label="授课时间段" prop="time_slots">
                <el-checkbox-group v-model="taskForm.time_slots">
                  <div class="time-slots-grid">
                    <el-checkbox v-for="slot in timeSlots" :key="slot" :label="slot"></el-checkbox>
                  </div>
                </el-checkbox-group>
              </el-form-item>

              <el-form-item label="每节课时长(分钟)" prop="duration">
                <el-input
                  v-model="taskForm.duration"
                  type="number"
                  placeholder="请输入每节课时长"
                  min="30"
                />
                <span slot="suffix" class="el-input__suffix">分钟</span>
              </el-form-item>

              <el-form-item label="上课频率" prop="frequency">
                <el-select v-model="taskForm.frequency" placeholder="请选择上课频率">
                  <el-option value="once" label="一次性"></el-option>
                  <el-option value="weekly" label="每周"></el-option>
                  <el-option value="biweekly" label="每两周"></el-option>
                  <el-option value="monthly" label="每月"></el-option>
                </el-select>
              </el-form-item>
            </el-form>
          </div>

          <div v-else-if="activeStep === 2" class="step-content">
            <el-form
              :model="taskForm"
              ref="taskFormRef"
              :rules="step3Rules"
              label-width="120px"
              class="task-form"
              :disabled="loading"
            >
              <el-form-item label="教学方式" prop="teaching_method">
                <el-select v-model="taskForm.teaching_method" placeholder="请选择教学方式" @change="handleTeachingMethodChange">
                  <el-option label="线下教学" value="offline"></el-option>
                  <el-option label="线上教学" value="online"></el-option>
                  <el-option label="线上+线下" value="both"></el-option>
                </el-select>
              </el-form-item>

              <el-form-item label="教学区域" prop="location_address" v-if="taskForm.teaching_method !== 'online'">
                <el-input v-model="taskForm.location_address" placeholder="请输入教学区域地址" />
                <div class="location-hint">
                  <el-button type="text" @click="showMap" size="small">选择地图位置</el-button>
                </div>
              </el-form-item>

              <el-form-item label="服务半径(公里)" prop="radius" v-if="taskForm.teaching_method !== 'online'">
                <el-slider v-model="taskForm.radius" :min="1" :max="20" :step="0.5" show-input />
              </el-form-item>
            </el-form>
          </div>

          <div v-else-if="activeStep === 3" class="step-content">
            <el-form
              :model="taskForm"
              ref="taskFormRef"
              :rules="step4Rules"
              label-width="120px"
              class="task-form"
              :disabled="loading"
            >
              <el-form-item label="学生人数" prop="student_count">
                <el-input
                  v-model="taskForm.student_count"
                  type="number"
                  placeholder="请输入学生人数"
                  min="1"
                />
              </el-form-item>

              <el-form-item label="每小时收费" prop="hourly_price">
                <el-input
                  v-model="taskForm.hourly_price"
                  type="number"
                  placeholder="请输入每小时费用"
                  min="50"
                />
                <span slot="suffix" class="el-input__suffix">元</span>
              </el-form-item>

              <el-form-item label="收费单位" prop="price_unit">
                <el-select v-model="taskForm.price_unit" placeholder="请选择收费单位">
                  <el-option value="per_hour" label="每小时"></el-option>
                  <el-option value="per_session" label="每节课"></el-option>
                  <el-option value="total" label="总价"></el-option>
                </el-select>
              </el-form-item>
            </el-form>
          </div>

          <div v-else-if="activeStep === 4" class="step-content">
            <el-form
              :model="taskForm"
              ref="taskFormRef"
              :rules="step5Rules"
              label-width="120px"
              class="task-form"
              :disabled="loading"
            >
              <el-form-item label="教学效果承诺" prop="requirements">
                <el-input
                  v-model="taskForm.requirements"
                  type="textarea"
                  placeholder="请描述你能提供的教学效果和承诺"
                  rows="4"
                />
              </el-form-item>

              <el-form-item label="教学风格" prop="teaching_style">
                <el-input v-model="taskForm.teaching_style" placeholder="请简要描述你的教学风格" />
              </el-form-item>

              <el-form-item label="任务状态" prop="status">
                <el-radio-group v-model="taskForm.status">
                  <el-radio label="active">立即发布</el-radio>
                  <el-radio label="draft">保存为草稿</el-radio>
                </el-radio-group>
              </el-form-item>

              <el-form-item label="上传教学大纲">
                <el-upload
                  class="upload-demo"
                  action="#"
                  :on-preview="handlePreview"
                  :on-remove="handleRemove"
                  :before-remove="beforeRemove"
                  multiple
                  :limit="3"
                  :on-exceed="handleExceed"
                  :file-list="fileList"
                 >
                   <el-button type="primary" :icon="ElUpload">点击上传</el-button>
                  <template #tip>
                    <div class="el-upload__tip">
                      支持上传PDF、Word文档，最多3个文件
                    </div>
                  </template>
                </el-upload>
              </el-form-item>
            </el-form>
          </div>

          <!-- 步骤导航按钮 -->
          <div class="step-buttons mt-6 flex justify-between">
            <el-button v-if="activeStep > 0" @click="prevStep" :disabled="loading">上一步</el-button>
            <div v-else></div>
            <div>
              <el-button v-if="activeStep < 4" @click="saveDraft" :disabled="loading">保存草稿</el-button>
              <el-button v-if="activeStep < 4" type="primary" @click="nextStep" :disabled="loading">下一步</el-button>
              <el-button v-else type="primary" @click="submitTask" :disabled="loading">发布任务</el-button>
            </div>
          </div>
        </el-card>
      </div>
    </div>

    <!-- 地图选择对话框 -->
    <el-dialog
      v-model="mapDialogVisible"
      title="选择教学位置"
      width="800px"
      :close-on-click-modal="false"
    >
      <div class="map-container" style="height: 400px;">
        <!-- 实际项目中这里应该集成地图组件 -->
        <div class="map-placeholder">
          <p>地图组件将在此处加载</p>
          <p>当前选择位置：{{ taskForm.location_address }}</p>
          <el-button type="primary" size="small" @click="confirmMapSelection">确认位置</el-button>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { ElForm, ElFormItem, ElInput, ElSelect, ElOption, ElDatePicker, ElCheckboxGroup, ElCheckbox, ElSlider, ElRadioGroup, ElRadio, ElUpload, ElButton, ElAlert, ElDialog, ElSteps, ElStep, ElMessage, ElMessageBox } from 'element-plus'
import { taskAPI, type CreateTaskParams } from '@/api/task'
import type { TaskType, PriceUnit } from '@/api/task'

interface TaskForm {
  title: string;
  task_type: string;
  subject: string;
  level: string;
  description: string;
  available_time: any[];
  time_slots: string[];
  duration: number;
  frequency: string;
  teaching_method: string;
  location_address: string;
  location_latitude: number;
  location_longitude: number;
  radius: number;
  student_count: number;
  hourly_price: number;
  price_unit: string;
  requirements: string;
  teaching_style: string;
  status: string;
}

const router = useRouter()
const taskFormRef = ref<any>(null)
const loading = ref(false)
const errorMessage = ref('')
const mapDialogVisible = ref(false)
const activeStep = ref(0)
const fileList = ref<any[]>([])

// 日期选择器配置
const pickerOptions = {
  disabledDate: (time: Date) => {
    return time.getTime() < Date.now() - 8.64e7 // 不能选择过去的日期
  }
}

// 课程类型选项
const courseTypes = [
  { label: '学科辅导', value: 'subject_coaching' },
  { label: '考试备考', value: 'exam_preparation' },
  { label: '兴趣培养', value: 'interest_development' },
  { label: '语言学习', value: 'language_learning' },
  { label: '技能培训', value: 'skill_training' },
  { label: '其他', value: 'other' }
]

// 科目选项
const subjects = [
  { label: '语文', value: 'chinese' },
  { label: '数学', value: 'math' },
  { label: '英语', value: 'english' },
  { label: '物理', value: 'physics' },
  { label: '化学', value: 'chemistry' },
  { label: '生物', value: 'biology' },
  { label: '历史', value: 'history' },
  { label: '地理', value: 'geography' },
  { label: '政治', value: 'politics' },
  { label: '计算机', value: 'computer' },
  { label: '美术', value: 'art' },
  { label: '音乐', value: 'music' },
  { label: '体育', value: 'sports' },
  { label: '其他', value: 'other' }
]

// 时间段选项
const timeSlots = [
  '周一上午', '周一下午', '周一晚上',
  '周二上午', '周二下午', '周二晚上',
  '周三上午', '周三下午', '周三晚上',
  '周四上午', '周四下午', '周四晚上',
  '周五上午', '周五下午', '周五晚上',
  '周六上午', '周六下午', '周六晚上',
  '周日上午', '周日下午', '周日晚上'
]

// 初始化任务表单
const taskForm = reactive<TaskForm>({
  title: '',
  task_type: '',
  subject: '',
  level: 'beginner',
  description: '',
  available_time: [],
  time_slots: [],
  duration: 60,
  frequency: 'weekly',
  teaching_method: 'offline',
  location_address: '',
  location_latitude: 0,
  location_longitude: 0,
  radius: 5,
  student_count: 1,
  hourly_price: 0,
  price_unit: 'per_hour',
  requirements: '',
  teaching_style: '',
  status: 'active'
})

// 表单验证规则 - 分步定义
const step1Rules = {
  title: [
    { required: true, message: '请输入任务标题', trigger: 'blur' },
    { min: 5, max: 50, message: '标题长度在5-50个字符之间', trigger: 'blur' }
  ],
  task_type: [
    { required: true, message: '请选择课程类型', trigger: 'change' }
  ],
  subject: [
    { required: true, message: '请选择教学科目', trigger: 'change' }
  ],
  description: [
    { required: true, message: '请输入任务描述', trigger: 'blur' },
    { min: 20, max: 500, message: '描述长度在20-500个字符之间', trigger: 'blur' }
  ]
}

const step2Rules = {
  available_time: [
    { required: true, message: '请选择可授课时间', trigger: 'change' }
  ],
  time_slots: [
    {
      required: true, 
      message: '请至少选择一个时间段', 
      trigger: 'change',
      type: 'array',
      min: 1
    }
  ],
  duration: [
    { required: true, message: '请输入每节课时长', trigger: 'blur' },
    { type: 'number', min: 30, message: '每节课至少30分钟', trigger: 'blur' }
  ],
  frequency: [
    { required: true, message: '请选择上课频率', trigger: 'change' }
  ]
}

const step3Rules = {
  teaching_method: [
    { required: true, message: '请选择教学方式', trigger: 'change' }
  ],
  location_address: [
    {
      required: taskForm.teaching_method !== 'online', 
      message: '请输入教学区域地址', 
      trigger: 'blur'
    }
  ],
  radius: [
    {
      required: taskForm.teaching_method !== 'online', 
      message: '请设置服务半径', 
      trigger: 'blur'
    },
    {
      type: 'number', 
      min: 1, 
      max: 20, 
      message: '服务半径在1-20公里之间', 
      trigger: 'blur'
    }
  ]
}

const step4Rules = {
  student_count: [
    { required: true, message: '请输入学生人数', trigger: 'blur' },
    { type: 'number', min: 1, message: '学生人数至少1人', trigger: 'blur' }
  ],
  hourly_price: [
    { required: true, message: '请输入每小时费用', trigger: 'blur' },
    { type: 'number', min: 50, message: '费用不能低于50元', trigger: 'blur' }
  ],
  price_unit: [
    { required: true, message: '请选择收费单位', trigger: 'change' }
  ]
}

const step5Rules = {
  requirements: [
    { required: true, message: '请描述教学效果承诺', trigger: 'blur' },
    { min: 20, max: 500, message: '描述长度在20-500个字符之间', trigger: 'blur' }
  ],
  teaching_style: [
    { required: true, message: '请描述教学风格', trigger: 'blur' },
    { min: 5, max: 100, message: '教学风格描述在5-100个字符之间', trigger: 'blur' }
  ],
  status: [
    { required: true, message: '请选择任务状态', trigger: 'change' }
  ]
}

// 步骤导航
const nextStep = async () => {
  try {
    await taskFormRef.value.validate()
    activeStep.value++
  } catch (error) {
    // 表单验证失败，不进行下一步
  }
}

const prevStep = () => {
  activeStep.value--
}

// 保存草稿
const saveDraft = async () => {
  try {
    loading.value = true
    errorMessage.value = ''

    // 基础验证，确保必填字段不为空
    if (!taskForm.title || !taskForm.task_type || !taskForm.subject) {
      ElMessage.warning('请至少填写任务标题、类型和科目')
      activeStep.value = 0
      return
    }

    const draftData: CreateTaskParams = {
      title: taskForm.title,
      task_type: taskForm.task_type,
      subject: taskForm.subject,
      level: taskForm.level,
      description: taskForm.description,
      available_time: taskForm.available_time || [],
      time_slots: taskForm.time_slots || [],
      duration: taskForm.duration || 60,
      frequency: taskForm.frequency || 'weekly',
      teaching_method: taskForm.teaching_method,
      location_address: taskForm.location_address,
      location_latitude: taskForm.location_latitude || 0,
      location_longitude: taskForm.location_longitude || 0,
      radius: taskForm.radius || 5,
      student_count: taskForm.student_count || 1,
      hourly_price: taskForm.hourly_price || 0,
      price_unit: taskForm.price_unit || 'per_hour',
      requirements: taskForm.requirements,
      teaching_style: taskForm.teaching_style,
      status: 'draft'
    }

    await taskAPI.createTask(draftData)
    ElMessage.success('草稿保存成功')
    router.push('/teacher/tasks')
  } catch (error: any) {
    console.error('保存草稿失败:', error)
    errorMessage.value = error.response?.data?.message || '保存草稿失败，请稍后重试'
    ElMessage.error(errorMessage.value)
  } finally {
    loading.value = false
  }
}

// 提交任务
const submitTask = async () => {
  try {
    loading.value = true
    errorMessage.value = ''

    // 完整验证所有步骤
    for (let i = 0; i <= 4; i++) {
      activeStep.value = i
      await nextTick()
      try {
        await taskFormRef.value.validate()
      } catch (error) {
        ElMessage.error(`请完善第${i + 1}步的必填信息`)
        return
      }
    }

    const taskData: CreateTaskParams = {
      title: taskForm.title.trim(),
      task_type: taskForm.task_type,
      subject: taskForm.subject,
      level: taskForm.level,
      description: taskForm.description.trim(),
      available_time: taskForm.available_time || [],
      time_slots: taskForm.time_slots || [],
      duration: taskForm.duration || 60,
      frequency: taskForm.frequency || 'weekly',
      teaching_method: taskForm.teaching_method,
      location_address: taskForm.location_address?.trim() || '',
      location_latitude: taskForm.location_latitude || 0,
      location_longitude: taskForm.location_longitude || 0,
      radius: taskForm.radius || (taskForm.teaching_method === 'offline' ? 5 : 0),
      student_count: Math.max(1, taskForm.student_count || 1),
      hourly_price: Math.max(0, taskForm.hourly_price || 0),
      price_unit: taskForm.price_unit || 'per_hour',
      requirements: taskForm.requirements?.trim(),
      teaching_style: taskForm.teaching_style?.trim(),
      status: 'active'
    }

    // 线下教学时的额外验证
    if (taskForm.teaching_method === 'offline') {
      if (!taskData.location_address) {
        ElMessage.warning('请选择线下教学地点')
        activeStep.value = 2
        return
      }
      if (taskData.radius <= 0) {
        ElMessage.warning('请设置合理的教学半径')
        activeStep.value = 2
        return
      }
    }

    // 价格验证
    if (taskData.hourly_price <= 0) {
      ElMessage.warning('请设置合理的收费标准')
      activeStep.value = 3
      return
    }

    await taskAPI.createTask(taskData)
    ElMessage.success('任务发布成功！')
    router.push('/teacher/tasks')
  } catch (error: any) {
    console.error('发布任务失败:', error)
    
    if (error.response?.data?.errors) {
      const errors = error.response.data.errors
      const errorMessages = Object.values(errors).flat().join('\n')
      errorMessage.value = errorMessages
      ElMessage.error('请检查表单信息')
    } else if (error.response?.data?.message) {
      errorMessage.value = error.response.data.message
      ElMessage.error(errorMessage.value)
    } else {
      errorMessage.value = '发布任务失败，请稍后重试'
      ElMessage.error(errorMessage.value)
    }
  } finally {
    loading.value = false
  }
}

// 上传文件处理
const handleRemove = (file: any, fileList: any[]) => {
  console.log(file, fileList)
}

const handlePreview = (file: any) => {
  console.log(file)
}

const handleExceed = (files: any[], fileList: any[]) => {
  ElMessage.warning(`当前限制选择 3 个文件，本次选择了 ${files.length} 个文件，共 ${files.length + fileList.length} 个文件`)
}

const beforeRemove = async (file: any, fileList: any[]) => {
  try {
    await ElMessageBox.confirm(`确定移除 ${file.name}？`)
    return true
  } catch {
    return false
  }
}

// 显示地图选择对话框
const showMap = () => {
  mapDialogVisible.value = true
  nextTick(() => {
    // 初始化地图组件
    console.log('地图对话框已打开')
  })
}

// 确认地图选择
const confirmMapSelection = () => {
  if (!taskForm.location_address?.trim()) {
    ElMessage.warning('请输入有效的教学地址')
    return
  }
  
  // 模拟获取经纬度（实际项目中应该从地图组件获取）
  if (taskForm.location_address.includes('北京')) {
    taskForm.location_latitude = 39.9042
    taskForm.location_longitude = 116.4074
  } else if (taskForm.location_address.includes('上海')) {
    taskForm.location_latitude = 31.2304
    taskForm.location_longitude = 121.4737
  } else {
    // 默认坐标
    taskForm.location_latitude = 39.9042
    taskForm.location_longitude = 116.4074
  }
  
  ElMessage.success('位置选择成功')
  mapDialogVisible.value = false
}

// 监听教学方式变化
const handleTeachingMethodChange = (method: string) => {
  if (method === 'online') {
    // 在线教学时清空地址信息
    taskForm.location_address = ''
    taskForm.location_latitude = 0
    taskForm.location_longitude = 0
    taskForm.radius = 0
  } else {
    // 线下教学时设置默认值
    taskForm.radius = 5
  }
}

// 重置表单
const resetForm = () => {
  Object.assign(taskForm, {
    title: '',
    task_type: '',
    subject: '',
    level: '',
    description: '',
    available_time: [],
    time_slots: [],
    duration: 60,
    frequency: 'weekly',
    teaching_method: 'offline',
    location_address: '',
    location_latitude: 0,
    location_longitude: 0,
    radius: 5,
    student_count: 1,
    hourly_price: 100,
    price_unit: 'per_hour',
    requirements: '',
    teaching_style: ''
  })
  activeStep.value = 0
  errorMessage.value = ''
  
  nextTick(() => {
    taskFormRef.value?.clearValidate()
  })
}

// 组件挂载时执行
onMounted(() => {
  // 初始化默认值
  taskForm.duration = 60
  taskForm.frequency = 'weekly'
  taskForm.price_unit = 'per_hour'
  taskForm.hourly_price = 100
})
</script>

<style scoped lang="scss">
.create-task-page {
  min-height: 100vh;
  background-color: #f5f7fa;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  margin-bottom: 30px;
  h1 {
    font-size: 24px;
    font-weight: 600;
    color: #303133;
    margin-bottom: 10px;
  }
  p {
    font-size: 14px;
    color: #606266;
  }
}

.task-form-container {
  margin-top: 20px;
}

.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px;
  background-color: white;
  border-radius: 8px;
  p {
    margin-top: 10px;
    color: #909399;
  }
}

.error-message {
  margin-bottom: 20px;
}

.task-card {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.step-content {
  padding: 20px 0;
}

.step-buttons {
  margin-top: 30px;
  display: flex;
  justify-content: space-between;
}

.task-form {
  margin-top: 20px;
}

.location-hint {
  margin-top: 5px;
  font-size: 12px;
}

.time-slots-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 10px;
  margin-top: 10px;
}

.map-container {
  position: relative;
  overflow: hidden;
  border-radius: 4px;
}

.map-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  background-color: #f5f7fa;
  p {
    margin-bottom: 10px;
    color: #606266;
  }
}

.upload-demo {
  margin-top: 10px;
}

.flex {
  display: flex;
}

.justify-between {
  justify-content: space-between;
}
</style>