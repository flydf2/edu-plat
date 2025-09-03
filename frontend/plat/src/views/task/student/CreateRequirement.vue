<template>
  <div class="create-requirement-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>发布家教需求</h1>
        </div>
        <p>填写您的学习需求，我们将为您匹配合适的教师</p>
        
        <!-- 完整流程步骤指示器 -->
        <div class="complete-process-steps">
          <el-steps :active="getCompleteProcessStep()" finish-status="success" align-center size="small">
            <el-step title="填写需求" description="填写学习需求信息" />
            <el-step title="发布需求" description="提交需求等待匹配" />
            <el-step title="教师匹配" description="系统匹配合适教师" />
            <el-step title="教师申请" description="教师查看并申请" />
            <el-step title="选择教师" description="学生选择合适教师" />
            <el-step title="确认合作" description="双方确认合作细节" />
            <el-step title="开始学习" description="按约定时间上课" />
          </el-steps>
          <div class="process-description">
            <p>当前阶段：<strong>{{ getCurrentProcessDescription() }}</strong></p>
          </div>
        </div>
      </div>

      <el-card class="form-card">
        <el-form
          :model="form"
          ref="formRef"
          label-width="120px"
          :rules="rules"
          class="requirement-form"
        >
          <!-- 基本信息 -->
          <el-form-item class="section-title">
            <h2>基本信息</h2>
          </el-form-item>
          
          <el-form-item label="需求标题" prop="title">
            <el-input v-model="form.title" placeholder="请输入家教需求标题（如：高中数学一对一辅导）" maxlength="50" show-word-limit />
          </el-form-item>
          
          <el-form-item label="教学科目" prop="subject">
            <el-select v-model="form.subject" placeholder="请选择教学科目">
              <el-option label="语文" value="chinese"></el-option>
              <el-option label="数学" value="math"></el-option>
              <el-option label="英语" value="english"></el-option>
              <el-option label="物理" value="physics"></el-option>
              <el-option label="化学" value="chemistry"></el-option>
              <el-option label="生物" value="biology"></el-option>
              <el-option label="历史" value="history"></el-option>
              <el-option label="地理" value="geography"></el-option>
              <el-option label="政治" value="politics"></el-option>
              <el-option label="计算机" value="computer"></el-option>
              <el-option label="美术" value="art"></el-option>
              <el-option label="音乐" value="music"></el-option>
              <el-option label="体育" value="sports"></el-option>
              <el-option label="其他" value="other"></el-option>
            </el-select>
          </el-form-item>
          
          <el-form-item label="难度级别" prop="difficulty">
            <el-select v-model="form.difficulty" placeholder="请选择难度级别">
              <el-option label="初级" value="beginner"></el-option>
              <el-option label="中级" value="intermediate"></el-option>
              <el-option label="高级" value="advanced"></el-option>
              <el-option label="专家级" value="expert"></el-option>
            </el-select>
          </el-form-item>
          
          <el-form-item label="学生年级" prop="grade">
            <el-select v-model="form.grade" placeholder="请选择学生年级">
              <el-option label="小学一年级" value="grade_1"></el-option>
              <el-option label="小学二年级" value="grade_2"></el-option>
              <el-option label="小学三年级" value="grade_3"></el-option>
              <el-option label="小学四年级" value="grade_4"></el-option>
              <el-option label="小学五年级" value="grade_5"></el-option>
              <el-option label="小学六年级" value="grade_6"></el-option>
              <el-option label="初中一年级" value="grade_7"></el-option>
              <el-option label="初中二年级" value="grade_8"></el-option>
              <el-option label="初中三年级" value="grade_9"></el-option>
              <el-option label="高中一年级" value="grade_10"></el-option>
              <el-option label="高中二年级" value="grade_11"></el-option>
              <el-option label="高中三年级" value="grade_12"></el-option>
              <el-option label="大学" value="college"></el-option>
              <el-option label="成人教育" value="adult"></el-option>
              <el-option label="其他" value="other"></el-option>
            </el-select>
          </el-form-item>
          
          <!-- 时间与地点 -->
          <el-form-item class="section-title">
            <h2>时间与地点</h2>
          </el-form-item>
          
          <el-form-item label="总课时" prop="totalHours">
            <el-input v-model="form.totalHours" type="number" min="1" max="200" placeholder="请输入总课时数" />
          </el-form-item>
          
          <el-form-item label="每课时时长" prop="lessonDuration">
            <el-select v-model="form.lessonDuration" placeholder="请选择每课时时长">
              <el-option label="45分钟" value="45"></el-option>
              <el-option label="60分钟" value="60"></el-option>
              <el-option label="90分钟" value="90"></el-option>
              <el-option label="120分钟" value="120"></el-option>
            </el-select>
          </el-form-item>
          
          <el-form-item label="预期开始日期" prop="startDate">
            <el-date-picker v-model="form.startDate" type="date" placeholder="请选择开始日期" :disabled-date="disabledPastDates" />
          </el-form-item>
          
          <el-form-item label="教学地点" prop="location">
            <div class="location-input-wrapper">
              <el-input v-model="form.location" placeholder="请输入详细地址（如小区名称、门牌号）" />
              <el-button type="primary" @click="openLocationPicker">选择位置</el-button>
            </div>
            <div v-if="form.locationInfo" class="location-info">
              <p><i class="el-icon-map-location"></i> {{ form.locationInfo.address }}</p>
              <p>距离您的位置约 {{ form.locationInfo.distance }}km</p>
            </div>
          </el-form-item>
          
          <!-- 价格与要求 -->
          <el-form-item class="section-title">
            <h2>价格与要求</h2>
          </el-form-item>
          
          <el-form-item label="预算范围" prop="budgetRange">
            <el-select v-model="form.budgetRange" placeholder="请选择预算范围（每课时）">
              <el-option label="50-100元" value="50-100"></el-option>
              <el-option label="100-150元" value="100-150"></el-option>
              <el-option label="150-200元" value="150-200"></el-option>
              <el-option label="200-300元" value="200-300"></el-option>
              <el-option label="300-500元" value="300-500"></el-option>
              <el-option label="500元以上" value="500+"></el-option>
            </el-select>
          </el-form-item>
          
          <el-form-item label="教师性别偏好" prop="teacherGender">
            <el-select v-model="form.teacherGender" placeholder="请选择教师性别偏好">
              <el-option label="不限" value="any"></el-option>
              <el-option label="男教师" value="male"></el-option>
              <el-option label="女教师" value="female"></el-option>
            </el-select>
          </el-form-item>
          
          <el-form-item label="教师经验要求" prop="teacherExperience">
            <el-select v-model="form.teacherExperience" placeholder="请选择教师经验要求">
              <el-option label="不限" value="any"></el-option>
              <el-option label="应届生" value="fresh_grad"></el-option>
              <el-option label="1-2年" value="1-2"></el-option>
              <el-option label="3-5年" value="3-5"></el-option>
              <el-option label="5年以上" value="5+"></el-option>
            </el-select>
          </el-form-item>
          
          <!-- 详细描述 -->
          <el-form-item class="section-title">
            <h2>详细描述</h2>
          </el-form-item>
          
          <el-form-item label="学习目标" prop="learningGoals">
            <el-input v-model="form.learningGoals" type="textarea" rows="3" placeholder="请描述您的学习目标（如：提高考试成绩、掌握特定知识点等）" maxlength="200" show-word-limit />
          </el-form-item>
          
          <el-form-item label="学习难点" prop="difficulties">
            <el-input v-model="form.difficulties" type="textarea" rows="3" placeholder="请描述您在学习中遇到的困难（如：难以理解的知识点、学习方法问题等）" maxlength="200" show-word-limit />
          </el-form-item>
          
          <el-form-item label="其他要求" prop="additionalRequirements">
            <el-input v-model="form.additionalRequirements" type="textarea" rows="2" placeholder="请描述对教师的其他要求（如：教学风格、证书要求等）" maxlength="200" show-word-limit />
          </el-form-item>
          
          <!-- 联系方式 -->
          <el-form-item class="section-title">
            <h2>联系方式</h2>
          </el-form-item>
          
          <el-form-item label="联系人姓名" prop="contactName">
            <el-input v-model="form.contactName" placeholder="请输入联系人姓名" />
          </el-form-item>
          
          <el-form-item label="联系电话" prop="contactPhone">
            <el-input v-model="form.contactPhone" placeholder="请输入联系电话" />
          </el-form-item>
          
          <!-- 表单操作 -->
          <el-form-item>
            <div class="form-actions">
              <el-button type="primary" @click="handleSubmit" :loading="submitting">发布需求</el-button>
              <el-button @click="handleSaveDraft">保存草稿</el-button>
              <el-button @click="router.back()">取消</el-button>
            </div>
          </el-form-item>
        </el-form>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { requirementAPI } from '@/api/requirement'
import type { Requirement, RequirementStatus, LocationInfo } from '@/api/requirement'
import type { FormInstance, FormRules } from 'element-plus'

const router = useRouter()

// 状态定义
const submitting = ref(false)
const formRef = ref<FormInstance>()

// 表单数据
const form = ref<Partial<Requirement>>({
  title: '',
  subject: '',
  difficulty: 'intermediate',
  grade: '',
  totalHours: 10,
  lessonDuration: 60,
  startDate: '',
  location: '',
  locationInfo: null as LocationInfo | null,
  budgetRange: '100-150',
  teacherGender: 'any',
  teacherExperience: 'any',
  learningGoals: '',
  difficulties: '',
  additionalRequirements: '',
  contactName: '',
  contactPhone: '',
  status: RequirementStatus.ACTIVE
})

// 表单验证规则
const rules = ref<FormRules>({
  title: [
    { required: true, message: '请输入需求标题', trigger: 'blur' },
    { min: 5, max: 50, message: '标题长度在5-50个字符之间', trigger: 'blur' }
  ],
  subject: [
    { required: true, message: '请选择教学科目', trigger: 'change' }
  ],
  grade: [
    { required: true, message: '请选择学生年级', trigger: 'change' }
  ],
  totalHours: [
    { required: true, message: '请输入总课时数', trigger: 'blur' },
    { type: 'number', min: 1, max: 200, message: '课时数在1-200之间', trigger: 'blur' }
  ],
  lessonDuration: [
    { required: true, message: '请选择每课时时长', trigger: 'change' }
  ],
  startDate: [
    { required: true, message: '请选择开始日期', trigger: 'change' }
  ],
  location: [
    { required: true, message: '请输入教学地点', trigger: 'blur' }
  ],
  budgetRange: [
    { required: true, message: '请选择预算范围', trigger: 'change' }
  ],
  learningGoals: [
    { required: true, message: '请描述学习目标', trigger: 'blur' },
    { min: 10, max: 200, message: '学习目标长度在10-200个字符之间', trigger: 'blur' }
  ],
  difficulties: [
    { required: true, message: '请描述学习难点', trigger: 'blur' },
    { min: 10, max: 200, message: '学习难点长度在10-200个字符之间', trigger: 'blur' }
  ],
  contactName: [
    { required: true, message: '请输入联系人姓名', trigger: 'blur' },
    { min: 2, max: 20, message: '姓名长度在2-20个字符之间', trigger: 'blur' }
  ],
  contactPhone: [
    { required: true, message: '请输入联系电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' }
  ]
})

// 禁用过去的日期
const disabledPastDates = (time: Date) => {
  return time.getTime() < Date.now() - 8.64e7 // 禁止选择今天以前的日期
}

// 流程步骤相关方法
const getCompleteProcessStep = () => {
  // 根据表单完成度判断当前步骤
  if (!form.value.title || !form.value.subject || !form.value.grade) {
    return 1; // 基本信息未完成
  }
  
  if (!form.value.totalHours || !form.value.lessonDuration || !form.value.startDate) {
    return 1; // 时间安排未完成
  }
  
  if (!form.value.location || !form.value.budgetRange) {
    return 1; // 地点和预算未完成
  }
  
  if (!form.value.learningGoals || !form.value.difficulties) {
    return 1; // 学习目标未完成
  }
  
  if (!form.value.contactName || !form.value.contactPhone) {
    return 1; // 联系信息未完成
  }
  
  return 2; // 信息填写完成，准备发布
};

const getCurrentProcessDescription = () => {
  const step = getCompleteProcessStep();
  const descriptions = [
    '填写需求',
    '发布需求',
    '教师匹配',
    '教师申请',
    '选择教师',
    '确认合作',
    '开始学习'
  ];
  return descriptions[step - 1] || '准备中';
};

// 打开位置选择器（模拟）
const openLocationPicker = () => {
  ElMessageBox.alert(
    '位置选择器功能正在开发中，请直接输入详细地址。',
    '选择位置',
    {
      confirmButtonText: '确定',
      type: 'info'
    }
  )
}

// 提交表单
const handleSubmit = async () => {
  try {
    // 验证表单
    await formRef.value?.validate()
    
    submitting.value = true
    
    // 提交需求
    const data = {
      ...form.value,
      user_id: 1, // 实际应用中应从用户登录信息中获取
      status: RequirementStatus.ACTIVE
    } as Requirement
    
    await requirementAPI.createRequirement(data)
    
    ElMessage.success('需求发布成功！我们将为您匹配合适的教师。')
    
    // 跳转回需求管理页面
    router.push('/student/requirements')
  } catch (error: any) {
    if (error.name !== 'Error') {
      // 表单验证错误，无需额外处理
    } else {
      ElMessage.error('发布失败：' + (error.message || '未知错误'))
    }
  } finally {
    submitting.value = false
  }
}

// 保存草稿
const handleSaveDraft = async () => {
  try {
    // 保存为草稿
    const data = {
      ...form.value,
      user_id: 1, // 实际应用中应从用户登录信息中获取
      status: RequirementStatus.DRAFT
    } as Requirement
    
    await requirementAPI.saveDraft(data)
    
    ElMessage.success('草稿保存成功')
    
    // 跳转回需求管理页面
    router.push('/student/requirements')
  } catch (error: any) {
    ElMessage.error('保存草稿失败：' + (error.message || '未知错误'))
  }
}

// 组件挂载时的初始化
onMounted(() => {
  // 可以在这里初始化一些数据
})
</script>

<style scoped lang="scss">
.create-requirement-page {
  min-height: 100vh;
  background-color: #f5f7fa;
}

.container {
  max-width: 1000px;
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

.complete-process-steps {
  margin-top: 20px;
  padding: 15px;
  background-color: #f0f9eb;
  border-radius: 4px;
}

.process-description {
  margin-top: 10px;
  text-align: center;
}

.process-description p {
  font-size: 14px;
  color: #606266;
  margin: 0;
}

.process-description strong {
  color: #409eff;
}

.form-card {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

.requirement-form {
  padding: 20px;
  .section-title {
    h2 {
      font-size: 16px;
      font-weight: 600;
      color: #303133;
      margin-bottom: 10px;
      padding-bottom: 5px;
      border-bottom: 2px solid #409eff;
      width: 100%;
    }
  }
  .location-input-wrapper {
    display: flex;
    gap: 10px;
    .el-input {
      flex: 1;
    }
  }
  .location-info {
    margin-top: 10px;
    padding: 10px;
    background-color: #f0f9eb;
    border-radius: 4px;
    p {
      margin: 5px 0;
      color: #606266;
      font-size: 14px;
    }
  }
  .form-actions {
    display: flex;
    gap: 10px;
    justify-content: flex-end;
    margin-top: 20px;
  }
}

@media (max-width: 768px) {
  .container {
    padding: 15px;
  }
  .requirement-form {
    padding: 15px;
    .location-input-wrapper {
      flex-direction: column;
    }
    .form-actions {
      justify-content: center;
      flex-wrap: wrap;
    }
  }
}
</style>