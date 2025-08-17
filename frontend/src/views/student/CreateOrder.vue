<template>
  <div class="create-order-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>发布家教需求</h1>
        </div>
        <p>填写您的家教需求，我们将为您匹配最合适的教师</p>
      </div>

      <el-card class="order-form-card">
        <el-stepper
          v-model="activeStep"
          :steps="steps"
          class="order-stepper"
          direction="vertical"
        >
          <!-- 第一步：基本信息 -->
          <el-step :title="steps[0].title">
            <template #default>
              <div class="step-content">
                <el-form ref="basicInfoForm" :model="formData" :rules="basicInfoRules" label-width="120px">
                  <el-form-item label="科目" prop="subject">
                    <el-select v-model="formData.subject" placeholder="请选择科目">
                      <el-option v-for="item in subjects" :key="item.value" :label="item.label" :value="item.value" />
                    </el-select>
                  </el-form-item>
                  <el-form-item label="难度级别" prop="difficulty">
                    <el-select v-model="formData.difficulty" placeholder="请选择难度级别">
                      <el-option label="初级" value="beginner" />
                      <el-option label="中级" value="intermediate" />
                      <el-option label="高级" value="advanced" />
                      <el-option label="专家级" value="expert" />
                    </el-select>
                  </el-form-item>
                  <el-form-item label="教学方式" prop="teachingMethod">
                    <el-select v-model="formData.teachingMethod" placeholder="请选择教学方式">
                      <el-option label="线上" value="online" />
                      <el-option label="线下" value="offline" />
                      <el-option label="均可" value="both" />
                    </el-select>
                  </el-form-item>
                  <el-form-item label="预期课时" prop="totalHours">
                    <el-input-number v-model="formData.totalHours" :min="1" :max="100" label="课时数" />
                  </el-form-item>
                  <el-form-item label="课时单价" prop="hourlyRate">
                    <el-input-number v-model="formData.hourlyRate" :min="50" :max="500" :step="10" label="元/小时" />
                  </el-form-item>
                  <el-form-item label="教学目标" prop="teachingGoal">
                    <el-input
                      v-model="formData.teachingGoal"
                      type="textarea"
                      placeholder="请描述您的学习目标，例如：提高成绩、巩固基础等"
                      rows="3"
                    />
                  </el-form-item>
                </el-form>
              </div>
            </template>
          </el-step>

          <!-- 第二步：时间安排 -->
          <el-step :title="steps[1].title">
            <template #default>
              <div class="step-content">
                <el-form ref="scheduleForm" :model="formData" :rules="scheduleRules" label-width="120px">
                  <el-form-item label="开始日期" prop="startDate">
                    <el-date-picker
                      v-model="formData.startDate"
                      type="date"
                      placeholder="选择开始日期"
                      :disabled-date="disabledStartDate"
                    />
                  </el-form-item>
                  <el-form-item label="结束日期" prop="endDate">
                    <el-date-picker
                      v-model="formData.endDate"
                      type="date"
                      placeholder="选择结束日期"
                      :disabled-date="(time) => disabledEndDate(time, formData.startDate)"
                    />
                  </el-form-item>
                  <el-form-item label="可上课时间">
                    <div class="time-slots-container">
                      <div v-for="day in weekDays" :key="day.value" class="day-time-slots">
                        <div class="day-checkbox">
                          <el-checkbox v-model="day.selected" :label="day.label" />
                        </div>
                        <div v-if="day.selected" class="time-slots">
                          <el-time-select
                            v-model="day.startTime"
                            placeholder="开始时间"
                            :picker-options="timePickerOptions"
                          />
                          <span class="time-separator">-</span>
                          <el-time-select
                            v-model="day.endTime"
                            placeholder="结束时间"
                            :picker-options="timePickerOptions"
                          />
                        </div>
                      </div>
                    </div>
                  </el-form-item>
                  <el-form-item label="每周上课频率" prop="weeklyFrequency">
                    <el-select v-model="formData.weeklyFrequency" placeholder="请选择每周上课频率">
                      <el-option label="1次" value="1" />
                      <el-option label="2次" value="2" />
                      <el-option label="3次" value="3" />
                      <el-option label="4次及以上" value="4+" />
                    </el-select>
                  </el-form-item>
                </el-form>
              </div>
            </template>
          </el-step>

          <!-- 第三步：详细要求 -->
          <el-step :title="steps[2].title">
            <template #default>
              <div class="step-content">
                <el-form ref="detailForm" :model="formData" :rules="detailRules" label-width="120px">
                  <el-form-item label="详细要求" prop="detailedRequirements">
                    <el-input
                      v-model="formData.detailedRequirements"
                      type="textarea"
                      placeholder="请详细描述您的教学需求，例如：教材版本、重点内容等"
                      rows="4"
                    />
                  </el-form-item>
                  <el-form-item label="教师性别偏好" prop="teacherGender">
                    <el-select v-model="formData.teacherGender" placeholder="请选择教师性别偏好">
                      <el-option label="不限" value="any" />
                      <el-option label="男" value="male" />
                      <el-option label="女" value="female" />
                    </el-select>
                  </el-form-item>
                  <el-form-item label="教师年龄范围" prop="teacherAgeRange">
                    <el-select v-model="formData.teacherAgeRange" placeholder="请选择教师年龄范围">
                      <el-option label="不限" value="any" />
                      <el-option label="20-30岁" value="20-30" />
                      <el-option label="30-40岁" value="30-40" />
                      <el-option label="40-50岁" value="40-50" />
                      <el-option label="50岁以上" value="50+" />
                    </el-select>
                  </el-form-item>
                  <el-form-item label="教师经验要求" prop="teacherExperience">
                    <el-select v-model="formData.teacherExperience" placeholder="请选择教师经验要求">
                      <el-option label="不限" value="any" />
                      <el-option label="1年以内" value="<1" />
                      <el-option label="1-3年" value="1-3" />
                      <el-option label="3-5年" value="3-5" />
                      <el-option label="5年以上" value=">5" />
                    </el-select>
                  </el-form-item>
                  <el-form-item label="上传学习资料">
                    <el-upload
                      v-model:file-list="fileList"
                      class="upload-demo"
                      action="#"
                      :auto-upload="false"
                      :limit="3"
                      :on-exceed="handleExceed"
                    >
                      <el-button type="primary" :icon="Upload">上传文件</el-button>
                      <template #tip>
                        <div class="el-upload__tip">
                          支持上传PDF、Word、图片等格式文件，最多3个，单个文件不超过10MB
                        </div>
                      </template>
                    </el-upload>
                  </el-form-item>
                </el-form>
              </div>
            </template>
          </el-step>

          <!-- 第四步：确认提交 -->
          <el-step :title="steps[3].title">
            <template #default>
              <div class="step-content confirm-step">
                <div class="order-summary">
                  <h3>订单摘要</h3>
                  <div class="summary-section">
                    <h4>基本信息</h4>
                    <div class="info-item">
                      <span class="info-label">科目：</span>
                      <span class="info-value">{{ formatSubject(formData.subject) }}</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">难度级别：</span>
                      <span class="info-value">{{ formatDifficulty(formData.difficulty) }}</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">教学方式：</span>
                      <span class="info-value">{{ formatTeachingMethod(formData.teachingMethod) }}</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">预期课时：</span>
                      <span class="info-value">{{ formData.totalHours }} 课时</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">课时单价：</span>
                      <span class="info-value">¥{{ formData.hourlyRate }}/小时</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">总预算：</span>
                      <span class="info-value">¥{{ formData.totalHours * formData.hourlyRate }}</span>
                    </div>
                  </div>
                  <div class="summary-section">
                    <h4>时间安排</h4>
                    <div class="info-item">
                      <span class="info-label">开始日期：</span>
                      <span class="info-value">{{ formData.startDate ? formatDate(formData.startDate) : '未设置' }}</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">结束日期：</span>
                      <span class="info-value">{{ formData.endDate ? formatDate(formData.endDate) : '未设置' }}</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">每周上课频率：</span>
                      <span class="info-value">{{ formData.weeklyFrequency }} 次/周</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">可上课时间：</span>
                      <span class="info-value">
                        <div v-for="day in weekDays" :key="day.value" v-if="day.selected">
                          {{ day.label }}: {{ day.startTime }} - {{ day.endTime }}
                        </div>
                      </span>
                    </div>
                  </div>
                  <div class="summary-section">
                    <h4>详细要求</h4>
                    <div class="info-item">
                      <span class="info-label">教学目标：</span>
                      <span class="info-value">{{ formData.teachingGoal }}</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">详细要求：</span>
                      <span class="info-value">{{ formData.detailedRequirements }}</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">教师性别偏好：</span>
                      <span class="info-value">{{ formatGender(formData.teacherGender) }}</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">教师年龄范围：</span>
                      <span class="info-value">{{ formData.teacherAgeRange === 'any' ? '不限' : formData.teacherAgeRange }}</span>
                    </div>
                    <div class="info-item">
                      <span class="info-label">教师经验要求：</span>
                      <span class="info-value">{{ formatExperience(formData.teacherExperience) }}</span>
                    </div>
                    <div class="info-item" v-if="fileList.length > 0">
                      <span class="info-label">上传文件：</span>
                      <span class="info-value">
                        <div v-for="file in fileList" :key="file.uid">{{ file.name }}</div>
                      </span>
                    </div>
                  </div>
                </div>
              </div>
            </template>
          </el-step>
        </el-stepper>

        <div class="step-actions">
          <el-button v-if="activeStep > 0" @click="prevStep">上一步</el-button>
          <el-button v-if="activeStep < steps.length - 1" type="primary" @click="nextStep">下一步</el-button>
          <el-button v-else type="primary" @click="submitOrder" :loading="isSubmitting">提交订单</el-button>
          <el-button type="default" @click="saveAsDraft" style="margin-left: 10px;">保存草稿</el-button>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
// 导入语句修复
import { ref, computed, onMounted, reactive } from 'vue'
import { ElForm, ElFormItem, ElInput, ElSelect, ElOption, ElDatePicker, ElTimePicker, ElSlider, ElCheckboxGroup, ElCheckbox, ElRadioGroup, ElRadio, ElButton, ElMessage, ElMessageBox, ElUpload, ElTag, ElProgress, ElIcon } from 'element-plus'
import type { UploadFile } from 'element-plus'
import { Map, Document, DollarSign, BookOpen } from '@element-plus/icons-vue'
import { format } from 'date-fns'
import { router } from '@/router'
import { orderAPI } from '@/api/order'
import type { OrderStatus } from '@/api/order'
import { requirementAPI } from '@/api/mock/requirement-mock'

// 科目数据
const subjects = [
  { value: 'math', label: '数学' },
  { value: 'physics', label: '物理' },
  { value: 'english', label: '英语' },
  { value: 'chemistry', label: '化学' },
  { value: 'biology', label: '生物' },
  { value: 'history', label: '历史' },
  { value: 'geography', label: '地理' },
  { value: 'politics', label: '政治' },
  { value: 'computer', label: '计算机' },
  { value: 'art', label: '美术' },
  { value: 'music', label: '音乐' },
  { value: 'sports', label: '体育' },
  { value: 'other', label: '其他' }
]

// 星期数据
const weekDays = reactive([
  { value: 'mon', label: '周一', selected: false, startTime: '', endTime: '' },
  { value: 'tue', label: '周二', selected: false, startTime: '', endTime: '' },
  { value: 'wed', label: '周三', selected: false, startTime: '', endTime: '' },
  { value: 'thu', label: '周四', selected: false, startTime: '', endTime: '' },
  { value: 'fri', label: '周五', selected: false, startTime: '', endTime: '' },
  { value: 'sat', label: '周六', selected: false, startTime: '', endTime: '' },
  { value: 'sun', label: '周日', selected: false, startTime: '', endTime: '' }
])

// 步骤数据
const steps = [
  { title: '基本信息' },
  { title: '时间安排' },
  { title: '详细要求' },
  { title: '确认提交' }
]

// 时间选择器配置
const timePickerOptions = {
  start: '08:00',
  end: '22:00',
  step: '00:30'
}

const router = useRouter()

// 表单数据
const formData = reactive({
  subject: '',
  difficulty: '',
  teachingMethod: '',
  totalHours: 10,
  hourlyRate: 100,
  teachingGoal: '',
  startDate: '',
  endDate: '',
  weeklyFrequency: '1',
  detailedRequirements: '',
  teacherGender: 'any',
  teacherAgeRange: 'any',
  teacherExperience: 'any'
})

// 计算总价
const totalPrice = computed(() => {
  return formData.totalHours && formData.hourlyRate ? formData.totalHours * formData.hourlyRate : 0
})

// 文件上传列表
const fileList = ref<UploadFile[]>([])

// 状态定义
const activeStep = ref(0)
const isSubmitting = ref(false)
const isSavingDraft = ref(false)
const basicInfoForm = ref<any>(null)
const scheduleForm = ref<any>(null)
const detailForm = ref<any>(null)

// 表单验证规则
const basicInfoRules = {
  subject: [{ required: true, message: '请选择科目', trigger: 'change' }],
  difficulty: [{ required: true, message: '请选择难度级别', trigger: 'change' }],
  teachingMethod: [{ required: true, message: '请选择教学方式', trigger: 'change' }],
  totalHours: [
    { required: true, message: '请输入预期课时', trigger: 'blur' },
    { type: 'number', min: 1, message: '预期课时至少为1', trigger: 'blur' }
  ],
  hourlyRate: [
    { required: true, message: '请输入课时单价', trigger: 'blur' },
    { type: 'number', min: 50, message: '课时单价至少为50元', trigger: 'blur' }
  ],
  teachingGoal: [{ required: true, message: '请描述教学目标', trigger: 'blur' }]
}

const scheduleRules = {
  startDate: [{ required: true, message: '请选择开始日期', trigger: 'change' }],
  endDate: [{ required: true, message: '请选择结束日期', trigger: 'change' }],
  weeklyFrequency: [{ required: true, message: '请选择每周上课频率', trigger: 'change' }]
}

const detailRules = {
  detailedRequirements: [{ required: true, message: '请输入详细要求', trigger: 'blur' }]
}

// 格式化函数
const formatSubject = (subject: string) => {
  const subjectMap: Record<string, string> = subjects.reduce((map, item) => {
    map[item.value] = item.label
    return map
  }, {} as Record<string, string>)
  return subjectMap[subject] || subject
}

const formatDifficulty = (difficulty: string) => {
  const difficultyMap: Record<string, string> = {
    'beginner': '初级',
    'intermediate': '中级',
    'advanced': '高级',
    'expert': '专家级'
  }
  return difficultyMap[difficulty] || difficulty
}

const formatTeachingMethod = (method: string) => {
  const methodMap: Record<string, string> = {
    'online': '线上',
    'offline': '线下',
    'both': '均可'
  }
  return methodMap[method] || method
}

const formatDate = (date: string) => {
  if (!date) return ''
  const d = new Date(date)
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  }).format(d)
}

const formatGender = (gender: string) => {
  const genderMap: Record<string, string> = {
    'any': '不限',
    'male': '男',
    'female': '女'
  }
  return genderMap[gender] || gender
}

const formatExperience = (experience: string) => {
  const experienceMap: Record<string, string> = {
    'any': '不限',
    '<1': '1年以内',
    '1-3': '1-3年',
    '3-5': '3-5年',
    '>5': '5年以上'
  }
  return experienceMap[experience] || experience
}

// 日期禁用函数
const disabledStartDate = (time: Date) => {
  return time.getTime() < Date.now() - 8.64e7 // 只能选择今天及以后的日期
}

const disabledEndDate = (time: Date, startDate: string) => {
  if (!startDate) return true
  return time.getTime() < new Date(startDate).getTime() // 结束日期不能早于开始日期
}

// 处理文件超出数量
const handleExceed = () => {
  ElMessage.warning('最多只能上传3个文件')
}

// 下一步
const nextStep = () => {
  if (activeStep.value === 0) {
    basicInfoForm.value.validate((valid: boolean) => {
      if (valid) {
        activeStep.value++
      }
    })
  } else if (activeStep.value === 1) {
    // 检查是否至少选择了一天
    const hasSelectedDay = weekDays.some(day => day.selected)
    if (!hasSelectedDay) {
      ElMessage.warning('请至少选择一天可上课时间')
      return
    }

    // 检查选中的天是否都有时间
    const invalidDays = weekDays.filter(day => day.selected && (!day.startTime || !day.endTime))
    if (invalidDays.length > 0) {
      ElMessage.warning('请为选中的日期设置开始和结束时间')
      return
    }

    scheduleForm.value.validate((valid: boolean) => {
      if (valid) {
        activeStep.value++
      }
    })
  } else if (activeStep.value === 2) {
    detailForm.value.validate((valid: boolean) => {
      if (valid) {
        activeStep.value++
      }
    })
  }
}

// 上一步
const prevStep = () => {
  activeStep.value--
}

// 提交订单
const submitOrder = async () => {
  try {
    const confirmResult = await ElMessageBox.confirm(
      '确认提交订单吗？提交后将无法修改。',
      '确认提交',
      {
        confirmButtonText: '确认',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    if (confirmResult === 'confirm') {
      isSubmitting.value = true

      // 准备提交数据，匹配CreateOrderParams接口
      const submitData = {
        course_id: 1, // 暂时使用默认值，实际应根据选择的课程获取
        price: formData.hourlyRate * formData.totalHours,
        quantity: formData.totalHours,
        course_name: `${formatSubject(formData.subject)}${formatDifficulty(formData.difficulty)}家教课程`,
        teacher_name: '待匹配教师', // 暂时使用默认值，实际应根据匹配结果获取
        payment_method: 'wechat', // 默认微信支付，实际应提供支付方式选择
        teacher_id: 0 // 暂时使用默认值，实际应根据匹配结果获取
      }

      try {
        const response = await orderAPI.createOrder(submitData)
        // 修复响应类型问题 - 正确处理API响应
        ElMessage.success('订单提交成功！订单编号：' + (response?.data?.orderId || '未知编号'))
        router.push('/student/order-management')
      } catch (error: any) {
        ElMessage.error('订单提交失败：' + (error.message || '未知错误'))
      } finally {
        isSubmitting.value = false
      }
    }
  } catch (error) {
    // 用户取消操作
  }
}

// 保存草稿
const saveAsDraft = async () => {
  try {
    isSavingDraft.value = true

    // 准备草稿数据
    const draftData = {
      title: `${formatSubject(formData.subject)}${formatDifficulty(formData.difficulty)}家教需求`,
      subject: formData.subject,
      difficulty: formData.difficulty,
      grade: 'grade_12', // 默认值，实际应根据需求选择
      totalHours: formData.totalHours,
      lessonDuration: 60, // 默认值，实际应根据需求选择
      startDate: formData.startDate,
      location: '未指定', // 实际应根据教学方式和用户输入设置
      locationInfo: {},
      budgetRange: `${formData.hourlyRate}-${formData.hourlyRate}`,
      teacherGender: formData.teacherGender,
      teacherExperience: formData.teacherExperience,
      learningGoals: formData.teachingGoal,
      difficulties: formData.detailedRequirements,
      additionalRequirements: `教学方式: ${formatTeachingMethod(formData.teachingMethod)}`,
      contactName: '学生用户', // 实际应从用户信息中获取
      contactPhone: '13800138000', // 实际应从用户信息中获取
      status: 'draft' as const
    }

    try {
      const response = await requirementAPI.saveDraft(draftData)
      ElMessage.success('草稿保存成功！草稿编号：' + response.id)
      router.push('/student/order-management')
    } catch (error: any) {
      ElMessage.error('草稿保存失败：' + (error.message || '未知错误'))
    } finally {
      isSavingDraft.value = false
    }
  } catch (error) {
    ElMessage.error('保存草稿时发生错误')
    isSavingDraft.value = false
  }
}

// 组件挂载时执行
onMounted(() => {
  // 设置默认值
  formData.startDate = new Date().toISOString().split('T')[0]
  formData.endDate = new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0]
})
</script>

<style scoped lang="scss">
.create-order-page {
  min-height: 100vh;
  background-color: #f5f7fa;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
  .header-content {
    h1 {
      font-size: 24px;
      font-weight: 600;
      color: #303133;
      margin: 0;
    }
  }
  p {
    font-size: 14px;
    color: #606266;
  }
}

.order-form-card {
  margin-bottom: 20px;
}

.order-stepper {
  margin-bottom: 30px;
}

.step-content {
  padding: 20px;
  background-color: #f9f9f9;
  border-radius: 8px;
}

// 时间安排样式
.time-slots-container {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 15px;
}

.day-time-slots {
  display: flex;
  align-items: center;
  .day-checkbox {
    flex: 1;
  }
  .time-slots {
    flex: 2;
    display: flex;
    align-items: center;
    .time-separator {
      margin: 0 10px;
      color: #909399;
    }
  }
}

// 步骤操作按钮
.step-actions {
  margin-top: 30px;
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

// 确认步骤样式
.confirm-step {
  .order-summary {
    h3 {
      font-size: 18px;
      font-weight: 600;
      margin-bottom: 20px;
    }
    .summary-section {
      margin-bottom: 20px;
      h4 {
        font-size: 16px;
        font-weight: 500;
        margin-bottom: 10px;
        padding-bottom: 5px;
        border-bottom: 1px solid #eee;
      }
      .info-item {
        margin-bottom: 10px;
        .info-label {
          display: inline-block;
          width: 100px;
          color: #606266;
          font-weight: 500;
        }
        .info-value {
          color: #303133;
        }
      }
    }
  }
}

// 响应式调整
@media (max-width: 768px) {
  .time-slots-container {
    grid-template-columns: 1fr;
  }
  .day-time-slots {
    flex-direction: column;
    align-items: flex-start;
    .time-slots {
      width: 100%;
      margin-top: 5px;
    }
  }
  .confirm-step {
    .summary-section {
      .info-item {
        display: flex;
        flex-direction: column;
        .info-label {
          margin-bottom: 5px;
        }
      }
    }
  }
}
</style>