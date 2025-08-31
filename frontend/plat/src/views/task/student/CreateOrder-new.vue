<template>
  <div class="create-order-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-title">
        <h1>发布家教需求</h1>
        <p>请填写以下信息，我们将为您匹配最合适的家教老师</p>
      </div>
    </div>

    <!-- 步骤导航 -->
    <div class="steps-container">
      <div class="step-bar">
        <div class="step-track"></div>
        <div class="step-items">
          <div class="step-item" :class="{ 'active': currentStep === 0, 'completed': currentStep > 0 }">
            <div class="step-number">{{ currentStep > 0 ? '✓' : '1' }}</div>
            <div class="step-text">基本信息</div>
          </div>
          <div class="step-item" :class="{ 'active': currentStep === 1, 'completed': currentStep > 1 }">
            <div class="step-number">{{ currentStep > 1 ? '✓' : '2' }}</div>
            <div class="step-text">时间安排</div>
          </div>
          <div class="step-item" :class="{ 'active': currentStep === 2, 'completed': currentStep > 2 }">
            <div class="step-number">{{ currentStep > 2 ? '✓' : '3' }}</div>
            <div class="step-text">详细要求</div>
          </div>
          <div class="step-item" :class="{ 'active': currentStep === 3, 'completed': currentStep > 3 }">
            <div class="step-number">{{ currentStep > 3 ? '✓' : '4' }}</div>
            <div class="step-text">确认提交</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 表单内容 -->
    <el-form ref="formRef" :model="formData" :rules="formRules" class="order-form">
      <!-- 第一步：基本信息 -->
      <div v-if="currentStep === 0" class="step-content">
        <div class="form-section">
          <h2>基本信息</h2>
          <p>请填写家教需求的基本信息，包括科目、难度等</p>
        </div>

        <div class="form-row">
          <el-form-item label="辅导科目" prop="subject" class="form-item">
            <el-select v-model="formData.subject" placeholder="请选择辅导科目">
              <el-option v-for="item in subjectOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>

          <el-form-item label="难度级别" prop="grade" class="form-item">
            <el-select v-model="formData.grade" placeholder="请选择难度级别">
              <el-option v-for="item in gradeOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>
        </div>

        <div class="form-row">
          <el-form-item label="教学方式" prop="teachingMethod" class="form-item">
            <el-select v-model="formData.teachingMethod" placeholder="请选择教学方式" multiple collapse-tags>
              <el-option v-for="item in teachingMethodOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>

          <el-form-item label="预算范围" prop="budget" class="form-item">
            <el-select v-model="formData.budget" placeholder="请选择预算范围">
              <el-option v-for="item in budgetOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>
        </div>

        <el-form-item label="辅导目的" prop="purpose" class="form-item-full">
          <el-input v-model="formData.purpose" type="textarea" :rows="3" placeholder="请简要描述辅导目的，如：提高成绩、查漏补缺、兴趣培养等" />
        </el-form-item>
      </div>

      <!-- 第二步：时间安排 -->
      <div v-if="currentStep === 1" class="step-content">
        <div class="form-section">
          <h2>时间安排</h2>
          <p>请选择您期望的辅导时间安排</p>
        </div>

        <div class="form-row">
          <el-form-item label="开始日期" prop="startDate" class="form-item">
            <el-date-picker v-model="formData.startDate" type="date" placeholder="选择开始日期" :disabled-date="disabledDate" />
          </el-form-item>

          <el-form-item label="预计时长" prop="duration" class="form-item">
            <el-select v-model="formData.duration" placeholder="请选择预计辅导时长">
              <el-option v-for="item in durationOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>
        </div>

        <el-form-item label="每周次数" prop="frequency" class="form-item-full">
          <el-select v-model="formData.frequency" placeholder="请选择每周辅导次数">
            <el-option v-for="item in frequencyOptions" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>

        <el-form-item label="首选时间" prop="preferredTime" class="form-item-full">
          <div class="time-selection">
            <span class="week-label">选择星期：</span>
            <div class="week-options">
              <el-checkbox v-model="formData.selectedWeekdays" v-for="day in weekDays" :label="day.value" :key="day.value">
                {{ day.label }}
              </el-checkbox>
            </div>
          </div>

          <div class="time-selection">
            <span class="time-label">选择时间段：</span>
            <div class="time-options">
              <el-checkbox v-model="formData.selectedTimeSlots" v-for="slot in timeSlots" :label="slot.value" :key="slot.value">
                {{ slot.label }}
              </el-checkbox>
            </div>
          </div>
        </el-form-item>
      </div>

      <!-- 第三步：详细要求 -->
      <div v-if="currentStep === 2" class="step-content">
        <div class="form-section">
          <h2>详细要求</h2>
          <p>请详细描述对家教老师的要求和其他注意事项</p>
        </div>

        <div class="form-row">
          <el-form-item label="老师性别" prop="teacherGender" class="form-item">
            <el-radio-group v-model="formData.teacherGender">
              <el-radio :label="''">不限</el-radio>
              <el-radio :label="'male'">男</el-radio>
              <el-radio :label="'female'">女</el-radio>
            </el-radio-group>
          </el-form-item>

          <el-form-item label="老师经验" prop="teacherExperience" class="form-item">
            <el-select v-model="formData.teacherExperience" placeholder="请选择老师经验要求">
              <el-option v-for="item in experienceOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>
        </div>

        <div class="form-row">
          <el-form-item label="学历要求" prop="teacherEducation" class="form-item">
            <el-select v-model="formData.teacherEducation" placeholder="请选择老师学历要求">
              <el-option v-for="item in educationOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>

          <el-form-item label="老师类型" prop="teacherType" class="form-item">
            <el-select v-model="formData.teacherType" placeholder="请选择老师类型">
              <el-option v-for="item in teacherTypeOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>
        </div>

        <el-form-item label="详细要求描述" prop="requirements" class="form-item-full">
          <el-input v-model="formData.requirements" type="textarea" :rows="4" placeholder="请详细描述对老师的要求，如：教学风格、沟通能力、擅长领域等" />
        </el-form-item>

        <el-form-item label="上传相关资料" prop="attachments" class="form-item-full">
          <el-upload
            class="upload-demo"
            drag
            action="#"
            :before-upload="beforeUpload"
            :on-success="handleUploadSuccess"
            :auto-upload="false"
            multiple
          >
            <i class="el-icon-upload"></i>
            <div class="el-upload__text">
              将文件拖到此处，或<span class="el-upload__text--highlight">点击上传</span>
            </div>
            <div class="el-upload__tip" slot="tip">
              支持jpg/png/pdf/doc/docx格式，单个文件不超过5MB
            </div>
          </el-upload>
          <div v-if="formData.uploadedFiles.length > 0" class="uploaded-files">
            <h4>已上传文件：</h4>
            <div v-for="(file, index) in formData.uploadedFiles" :key="index" class="file-item">
              <span class="file-name">{{ file.name }}</span>
              <el-button type="text" size="small" @click="removeFile(index)">删除</el-button>
            </div>
          </div>
        </el-form-item>
      </div>

      <!-- 第四步：确认提交 -->
      <div v-if="currentStep === 3" class="step-content">
        <div class="form-section">
          <h2>确认信息</h2>
          <p>请确认以下信息无误后提交</p>
        </div>

        <div class="order-summary">
          <div class="summary-row">
            <span class="summary-label">辅导科目：</span>
            <span class="summary-value">{{ getOptionLabel(subjectOptions, formData.subject) }}</span>
          </div>
          <div class="summary-row">
            <span class="summary-label">难度级别：</span>
            <span class="summary-value">{{ getOptionLabel(gradeOptions, formData.grade) }}</span>
          </div>
          <div class="summary-row">
            <span class="summary-label">教学方式：</span>
            <span class="summary-value">
              <template v-if="formData.teachingMethod && formData.teachingMethod.length > 0">
                {{ formData.teachingMethod.map(method => getOptionLabel(teachingMethodOptions, method)).join('、') }}
              </template>
              <template v-else>未选择</template>
            </span>
          </div>
          <div class="summary-row">
            <span class="summary-label">预算范围：</span>
            <span class="summary-value">{{ getOptionLabel(budgetOptions, formData.budget) }}</span>
          </div>
          <div class="summary-row">
            <span class="summary-label">辅导目的：</span>
            <span class="summary-value">{{ formData.purpose || '未填写' }}</span>
          </div>
          <div class="summary-row">
            <span class="summary-label">开始日期：</span>
            <span class="summary-value">{{ formData.startDate ? formatDate(formData.startDate) : '未选择' }}</span>
          </div>
          <div class="summary-row">
            <span class="summary-label">预计时长：</span>
            <span class="summary-value">{{ getOptionLabel(durationOptions, formData.duration) }}</span>
          </div>
          <div class="summary-row">
            <span class="summary-label">每周次数：</span>
            <span class="summary-value">{{ getOptionLabel(frequencyOptions, formData.frequency) }}</span>
          </div>
          <div class="summary-row">
            <span class="summary-label">首选时间：</span>
            <span class="summary-value">
              <template v-if="formData.selectedWeekdays && formData.selectedWeekdays.length > 0">
                {{ formData.selectedWeekdays.map(day => getWeekdayLabel(day)).join('、') }}，
              </template>
              <template v-if="formData.selectedTimeSlots && formData.selectedTimeSlots.length > 0">
                {{ formData.selectedTimeSlots.map(slot => getTimeSlotLabel(slot)).join('、') }}
              </template>
              <template v-else>未选择</template>
            </span>
          </div>
          <div class="summary-row">
            <span class="summary-label">老师要求：</span>
            <span class="summary-value">
              <template v-if="formData.teacherGender !== ''">
                {{ formData.teacherGender === 'male' ? '男老师' : '女老师' }}
              </template>
              <template v-else>不限性别</template>
              ，
              {{ getOptionLabel(experienceOptions, formData.teacherExperience) }}
              ，
              {{ getOptionLabel(educationOptions, formData.teacherEducation) }}
              ，
              {{ getOptionLabel(teacherTypeOptions, formData.teacherType) }}
            </span>
          </div>
          <div class="summary-row">
            <span class="summary-label">详细要求：</span>
            <span class="summary-value">
              <div v-if="formData.requirements" class="requirements-text">{{ formData.requirements }}</div>
              <span v-else>未填写</span>
            </span>
          </div>
          <div class="summary-row" v-if="formData.uploadedFiles.length > 0">
            <span class="summary-label">已上传文件：</span>
            <span class="summary-value">
              <div class="uploaded-files-summary">
                {{ formData.uploadedFiles.map(file => file.name).join('、') }}
              </div>
            </span>
          </div>
        </div>

        <el-form-item label="联系方式" prop="contactInfo" class="form-item-full">
          <el-input v-model="formData.contactInfo" placeholder="请留下您的联系方式（手机号或微信）" />
        </el-form-item>

        <el-form-item prop="agreement" class="form-item-full agreement-item">
          <el-checkbox v-model="formData.agreement">
            我已阅读并同意<a href="#" class="agreement-link">《服务条款》</a>和<a href="#" class="agreement-link">《隐私政策》</a>
          </el-checkbox>
        </el-form-item>
      </div>
    </el-form>

    <!-- 操作按钮 -->
    <div class="form-actions">
      <el-button v-if="currentStep > 0" @click="prevStep" class="prev-button">上一步</el-button>
      <div class="action-right">
        <el-button v-if="currentStep < 3" @click="saveDraft" class="draft-button">保存草稿</el-button>
        <el-button v-if="currentStep < 3" type="primary" @click="nextStep" class="next-button">下一步</el-button>
        <el-button v-if="currentStep === 3" type="primary" @click="submitOrder" :loading="isSubmitting" class="submit-button">提交需求</el-button>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { orderAPI } from '@/api/mock/order-mock'
import { transactionAPIMock } from '@/api/mock/transaction-mock'

// 状态定义
const currentStep = ref(0)
const isSubmitting = ref(false)
const formRef = ref<any>(null)

// 表单数据
const formData = reactive({
  // 基本信息
  subject: '',
  grade: '',
  teachingMethod: [] as string[],
  budget: '',
  purpose: '',
  
  // 时间安排
  startDate: '',
  duration: '',
  frequency: '',
  selectedWeekdays: [] as string[],
  selectedTimeSlots: [] as string[],
  
  // 详细要求
  teacherGender: '',
  teacherExperience: '',
  teacherEducation: '',
  teacherType: '',
  requirements: '',
  uploadedFiles: [] as Array<{name: string, url: string}>,
  
  // 确认提交
  contactInfo: '',
  agreement: false
})

// 选项数据
const subjectOptions = [
  { value: 'math', label: '数学' },
  { value: 'chinese', label: '语文' },
  { value: 'english', label: '英语' },
  { value: 'physics', label: '物理' },
  { value: 'chemistry', label: '化学' },
  { value: 'biology', label: '生物' },
  { value: 'history', label: '历史' },
  { value: 'geography', label: '地理' },
  { value: 'politics', label: '政治' },
  { value: 'programming', label: '编程' },
  { value: 'art', label: '艺术' },
  { value: 'music', label: '音乐' },
  { value: 'sports', label: '体育' }
]

const gradeOptions = [
  { value: 'primary1', label: '小学一年级' },
  { value: 'primary2', label: '小学二年级' },
  { value: 'primary3', label: '小学三年级' },
  { value: 'primary4', label: '小学四年级' },
  { value: 'primary5', label: '小学五年级' },
  { value: 'primary6', label: '小学六年级' },
  { value: 'junior1', label: '初中一年级' },
  { value: 'junior2', label: '初中二年级' },
  { value: 'junior3', label: '初中三年级' },
  { value: 'senior1', label: '高中一年级' },
  { value: 'senior2', label: '高中二年级' },
  { value: 'senior3', label: '高中三年级' },
  { value: 'college', label: '大学' },
  { value: 'adult', label: '成人' },
  { value: 'other', label: '其他' }
]

const teachingMethodOptions = [
  { value: 'online', label: '在线辅导' },
  { value: 'offline', label: '面对面辅导' },
  { value: 'home', label: '上门辅导' },
  { value: 'other', label: '其他方式' }
]

const budgetOptions = [
  { value: '0-100', label: '0-100元/小时' },
  { value: '100-200', label: '100-200元/小时' },
  { value: '200-300', label: '200-300元/小时' },
  { value: '300-500', label: '300-500元/小时' },
  { value: '500+', label: '500元/小时以上' }
]

const durationOptions = [
  { value: '1', label: '1个月以内' },
  { value: '3', label: '1-3个月' },
  { value: '6', label: '3-6个月' },
  { value: '12', label: '6-12个月' },
  { value: 'more', label: '1年以上' }
]

const frequencyOptions = [
  { value: '1', label: '每周1次' },
  { value: '2', label: '每周2次' },
  { value: '3', label: '每周3次' },
  { value: '4', label: '每周4次' },
  { value: '5+', label: '每周5次以上' },
  { value: 'flexible', label: '灵活安排' }
]

const weekDays = [
  { value: 'monday', label: '周一' },
  { value: 'tuesday', label: '周二' },
  { value: 'wednesday', label: '周三' },
  { value: 'thursday', label: '周四' },
  { value: 'friday', label: '周五' },
  { value: 'saturday', label: '周六' },
  { value: 'sunday', label: '周日' }
]

const timeSlots = [
  { value: 'morning', label: '上午（8:00-12:00）' },
  { value: 'afternoon', label: '下午（13:00-17:00）' },
  { value: 'evening', label: '晚上（18:00-21:00）' },
  { value: 'night', label: '夜间（21:00以后）' }
]

const experienceOptions = [
  { value: 'any', label: '不限' },
  { value: '1-2', label: '1-2年' },
  { value: '3-5', label: '3-5年' },
  { value: '5+', label: '5年以上' }
]

const educationOptions = [
  { value: 'any', label: '不限' },
  { value: 'college', label: '本科及以上' },
  { value: 'master', label: '硕士及以上' },
  { value: 'phd', label: '博士及以上' }
]

const teacherTypeOptions = [
  { value: 'any', label: '不限' },
  { value: 'professional', label: '专业教师' },
  { value: 'tutor', label: '家教老师' },
  { value: 'student', label: '大学生' },
  { value: 'graduate', label: '研究生' }
]

// 表单验证规则
const formRules = {
  // 第一步：基本信息
  subject: [{ required: true, message: '请选择辅导科目', trigger: 'change' }],
  grade: [{ required: true, message: '请选择难度级别', trigger: 'change' }],
  teachingMethod: [{ required: true, message: '请选择教学方式', trigger: 'change' }],
  budget: [{ required: true, message: '请选择预算范围', trigger: 'change' }],
  
  // 第二步：时间安排
  startDate: [{ required: true, message: '请选择开始日期', trigger: 'change' }],
  duration: [{ required: true, message: '请选择预计时长', trigger: 'change' }],
  frequency: [{ required: true, message: '请选择每周次数', trigger: 'change' }],
  
  // 第三步：详细要求
  teacherExperience: [{ required: true, message: '请选择老师经验要求', trigger: 'change' }],
  teacherEducation: [{ required: true, message: '请选择老师学历要求', trigger: 'change' }],
  teacherType: [{ required: true, message: '请选择老师类型', trigger: 'change' }],
  
  // 第四步：确认提交
  contactInfo: [{ required: true, message: '请留下您的联系方式', trigger: 'blur' }],
  agreement: [{ required: true, validator: (rule: any, value: any, callback: any) => {
    if (!value) {
      callback(new Error('请阅读并同意服务条款和隐私政策'))
    } else {
      callback()
    }
  }, trigger: 'change' }]
}

// 辅助函数
const disabledDate = (time: Date) => {
  return time.getTime() < Date.now() - 8.64e7 // 只能选择今天及以后的日期
}

const formatDate = (date: Date | string) => {
  if (!date) return ''
  const d = new Date(date)
  const year = d.getFullYear()
  const month = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

const getOptionLabel = (options: Array<{value: string, label: string}>, value: string) => {
  if (!value) return '未选择'
  const option = options.find(opt => opt.value === value)
  return option ? option.label : value
}

const getWeekdayLabel = (value: string) => {
  const day = weekDays.find(d => d.value === value)
  return day ? day.label : value
}

const getTimeSlotLabel = (value: string) => {
  const slot = timeSlots.find(s => s.value === value)
  return slot ? slot.label : value
}

// 文件上传处理
const beforeUpload = (file: File) => {
  const isLt5M = file.size / 1024 / 1024 < 5
  if (!isLt5M) {
    ElMessage.error('文件大小不能超过5MB')
    return false
  }
  const isValidType = /\.(jpg|jpeg|png|pdf|doc|docx)$/i.test(file.name)
  if (!isValidType) {
    ElMessage.error('只支持jpg/png/pdf/doc/docx格式的文件')
    return false
  }
  return true
}

const handleUploadSuccess = (response: any, file: File) => {
  formData.uploadedFiles.push({
    name: file.name,
    url: URL.createObjectURL(file)
  })
  ElMessage.success('文件上传成功')
}

const removeFile = (index: number) => {
  formData.uploadedFiles.splice(index, 1)
  ElMessage.success('文件已删除')
}

// 步骤导航
const nextStep = () => {
  const isStepValid = formRef.value?.validateField(getStepFields(currentStep.value))
  if (typeof isStepValid === 'undefined' || isStepValid === true) {
    currentStep.value++
    // 滚动到页面顶部
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

const prevStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
    // 滚动到页面顶部
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

// 获取当前步骤需要验证的字段
const getStepFields = (step: number) => {
  switch (step) {
    case 0:
      return ['subject', 'grade', 'teachingMethod', 'budget']
    case 1:
      return ['startDate', 'duration', 'frequency']
    case 2:
      return ['teacherExperience', 'teacherEducation', 'teacherType']
    case 3:
      return ['contactInfo', 'agreement']
    default:
      return []
  }
}

// 保存草稿
const saveDraft = () => {
  // 在实际项目中，这里应该调用API保存草稿
  ElMessage.success('草稿已保存')
}

// 提交订单
const submitOrder = async () => {
  try {
    isSubmitting.value = true
    
    // 验证表单
    const isValid = await formRef.value?.validate()
    if (!isValid) {
      isSubmitting.value = false
      return
    }
    
    // 构建订单数据
    const orderData = {
      course_id: 1, // 这里简化处理，实际项目中应该根据选择的科目等信息确定
      price: parseFloat(formData.budget.split('-')[0] || '0'),
      quantity: parseInt(formData.duration) || 1,
      course_name: getOptionLabel(subjectOptions, formData.subject),
      teacher_name: '', // 实际项目中应该由系统匹配后填写
      payment_method: 'wechat',
      teacher_id: 0 // 实际项目中应该由系统匹配后填写
    }
    
    // 调用模拟API创建订单
    const result = await orderAPI.createOrder(orderData)
    
    // 模拟创建交易
    await transactionAPIMock.createTransaction({
      task_id: 1,
      teacher_id: 1,
      student_id: 2,
      interview_required: false,
      schedule: {
        start_time: new Date(formData.startDate).toISOString(),
        end_time: new Date(new Date(formData.startDate).getTime() + 2 * 60 * 60 * 1000).toISOString(),
        location: {
          address: '用户指定位置',
          latitude: 39.9042,
          longitude: 116.4074
        }
      },
      price: {
        amount: parseFloat(formData.budget.split('-')[0] || '0')
      }
    })
    
    ElMessage.success('订单提交成功！我们将尽快为您匹配合适的老师')
    
    // 重置表单，回到第一步
    formRef.value?.resetFields()
    formData.uploadedFiles = []
    currentStep.value = 0
    
  } catch (error) {
    console.error('提交订单失败:', error)
    ElMessage.error('订单提交失败，请稍后重试')
  } finally {
    isSubmitting.value = false
  }
}
</script>

<style scoped lang="scss">
.create-order-container {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
}

.page-header {
  margin-bottom: 30px;
  .header-title {
    text-align: center;
    h1 {
      font-size: 24px;
      font-weight: bold;
      margin-bottom: 10px;
    }
    p {
      color: #666;
      font-size: 14px;
    }
  }
}

.steps-container {
  margin-bottom: 40px;
  .step-bar {
    position: relative;
    .step-track {
      position: absolute;
      top: 20px;
      left: 0;
      right: 0;
      height: 2px;
      background-color: #e0e0e0;
      z-index: 1;
    }
    .step-items {
      display: flex;
      justify-content: space-between;
      position: relative;
      z-index: 2;
      .step-item {
        display: flex;
        flex-direction: column;
        align-items: center;
        width: 25%;
        .step-number {
          width: 40px;
          height: 40px;
          border-radius: 50%;
          background-color: #e0e0e0;
          color: #fff;
          display: flex;
          align-items: center;
          justify-content: center;
          font-weight: bold;
          margin-bottom: 10px;
          transition: all 0.3s;
        }
        .step-text {
          font-size: 14px;
          color: #666;
        }
        &.active {
          .step-number {
            background-color: #409eff;
          }
          .step-text {
            color: #409eff;
            font-weight: bold;
          }
        }
        &.completed {
          .step-number {
            background-color: #67c23a;
          }
          .step-text {
            color: #67c23a;
          }
        }
      }
    }
  }
}

.order-form {
  background-color: #fff;
  border-radius: 8px;
  padding: 30px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  .step-content {
    .form-section {
      margin-bottom: 30px;
      h2 {
        font-size: 18px;
        font-weight: bold;
        margin-bottom: 10px;
      }
      p {
        color: #666;
        font-size: 14px;
      }
    }
    .form-row {
      display: flex;
      margin-bottom: 20px;
      .form-item {
        flex: 1;
        margin-right: 20px;
        &:last-child {
          margin-right: 0;
        }
      }
    }
    .form-item-full {
      margin-bottom: 20px;
    }
    .time-selection {
      margin-bottom: 15px;
      .week-label,
      .time-label {
        display: block;
        margin-bottom: 10px;
        font-weight: bold;
      }
      .week-options,
      .time-options {
        display: flex;
        flex-wrap: wrap;
        .el-checkbox {
          margin-right: 20px;
          margin-bottom: 10px;
        }
      }
    }
    .uploaded-files {
      margin-top: 15px;
      h4 {
        font-size: 14px;
        margin-bottom: 10px;
      }
      .file-item {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 8px 12px;
        background-color: #f5f5f5;
        border-radius: 4px;
        margin-bottom: 8px;
        .file-name {
          flex: 1;
        }
      }
    }
    .order-summary {
      background-color: #f5f5f5;
      border-radius: 8px;
      padding: 20px;
      margin-bottom: 30px;
      .summary-row {
        display: flex;
        margin-bottom: 15px;
        &:last-child {
          margin-bottom: 0;
        }
        .summary-label {
          width: 120px;
          font-weight: bold;
          color: #666;
        }
        .summary-value {
          flex: 1;
          color: #333;
          .requirements-text {
            white-space: pre-wrap;
            word-break: break-all;
          }
          .uploaded-files-summary {
            word-break: break-all;
          }
        }
      }
    }
    .agreement-item {
      .agreement-link {
        color: #409eff;
        text-decoration: none;
      }
    }
  }
}

.form-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 30px;
  .action-right {
    display: flex;
    .draft-button {
      margin-right: 10px;
    }
  }
  .prev-button,
  .next-button,
  .submit-button {
    padding: 10px 20px;
  }
}

// 响应式设计
@media (max-width: 768px) {
  .create-order-container {
    padding: 10px;
  }
  .order-form {
    padding: 20px;
  }
  .form-row {
    flex-direction: column;
    .form-item {
      margin-right: 0 !important;
      margin-bottom: 15px;
    }
  }
  .step-items {
    .step-item {
      .step-text {
        font-size: 12px;
      }
    }
  }
  .order-summary {
    .summary-row {
      flex-direction: column;
      .summary-label {
        width: 100%;
        margin-bottom: 5px;
      }
    }
  }
  .form-actions {
    flex-direction: column;
    align-items: stretch;
    .prev-button,
    .action-right {
      width: 100%;
      margin-bottom: 10px;
      .draft-button,
      .next-button,
      .submit-button {
        width: 100%;
      }
    }
  }
}
</style>