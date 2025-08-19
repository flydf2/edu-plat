<template>
  <div class="certification-page">
    <div class="container">
      <div class="page-header">
        <h1>教师认证</h1>
        <p>提交您的资质证明，成为认证教师</p>
      </div>

      <el-card class="certification-card">
        <template #header>
          <div class="card-header">
            <span>认证信息提交</span>
          </div>
        </template>

        <el-form
          :model="certificationForm"
          ref="certificationFormRef"
          :rules="certificationRules"
          label-width="120px"
          class="certification-form"
        >
          <el-form-item label="真实姓名" prop="realName">
            <el-input v-model="certificationForm.realName" placeholder="请输入真实姓名" />
          </el-form-item>

          <el-form-item label="学历" prop="education">
            <el-select v-model="certificationForm.education" placeholder="请选择学历">
              <el-option label="高中及以下" value="highSchool" />
              <el-option label="大专" value="college" />
              <el-option label="本科" value="bachelor" />
              <el-option label="硕士" value="master" />
              <el-option label="博士及以上" value="doctor" />
            </el-select>
          </el-form-item>

          <el-form-item label="学校" prop="school">
            <el-input v-model="certificationForm.school" placeholder="请输入学校" />
          </el-form-item>

          <el-form-item label="毕业院校" prop="university">
            <el-input v-model="certificationForm.university" placeholder="请输入毕业院校" />
          </el-form-item>

          <el-form-item label="专业" prop="major">
            <el-input v-model="certificationForm.major" placeholder="请输入专业" />
          </el-form-item>

          <el-form-item label="教学科目" prop="subjects">
            <el-select v-model="certificationForm.subjects" multiple placeholder="请选择教学科目">
              <el-option v-for="subject in subjects" :key="subject.id" :label="subject.name" :value="subject.name" />
            </el-select>
          </el-form-item>

          <el-form-item label="证书上传" prop="certificateFiles">
            <el-upload
              class="upload-demo"
              :file-list="certificateFiles"
              action="/api/v1/upload"
              multiple
              :on-success="handleUploadSuccess"
              :before-upload="beforeUpload"
            >
              <el-button type="primary">点击上传</el-button>
              <div slot="tip" class="el-upload__tip">
                支持上传教师资格证、学历证书等证明文件，最多上传3个文件
              </div>
            </el-upload>
          </el-form-item>

          <el-form-item label="教学经验年限" prop="experienceYears">
            <el-input-number
              v-model="certificationForm.experienceYears"
              :min="0"
              :max="50"
              label="年"
            />
          </el-form-item>

          <el-form-item label="小时费率" prop="hourlyRate">
            <el-input-number
              v-model="certificationForm.hourlyRate"
              :min="50"
              :max="5000"
              label="元/小时"
            />
          </el-form-item>

          <el-form-item label="电子邮箱" prop="email">
            <el-input v-model="certificationForm.email" placeholder="请输入电子邮箱" />
          </el-form-item>

          <el-form-item label="个人陈述" prop="personalStatement">
            <el-input
              v-model="certificationForm.personalStatement"
              type="textarea"
              placeholder="请简要介绍您的教学理念、方法和专长"
              :rows="4"
            />
          </el-form-item>

          <el-form-item>
            <el-button type="primary" @click="submitCertification">提交认证</el-button>
            <el-button @click="resetCertificationForm">重置表单</el-button>
            <el-button type="info" @click="fillMockData">自动填充</el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { ElForm, ElMessage, ElUpload } from 'element-plus'
import { userAPI, type TeacherCertificationParams } from '@/api/user'
import type { UploadFile } from 'element-plus'

const certificationFormRef = ref<InstanceType<typeof ElForm>>()
const certificateFiles = ref<UploadFile[]>([])

// 教学科目列表
const subjects = ref([
  { id: 1, name: '数学' },
  { id: 2, name: '物理' },
  { id: 3, name: '化学' },
  { id: 4, name: '英语' },
  { id: 5, name: '语文' },
  { id: 6, name: '编程' },
  { id: 7, name: '历史' },
  { id: 8, name: '地理' },
  { id: 9, name: '生物' },
  { id: 10, name: '政治' },
])

// 表单数据
const certificationForm = reactive<{
  realName: string
  education: string
  school: string
  university: string
  major: string
  email: string
  subjects: string[]
  experienceYears: number
  hourlyRate: number
  personalStatement: string
}>({
  realName: '',
  education: '',
  school: '',
  university: '',
  major: '',
  email: '',
  subjects: [],
  experienceYears: 0,
  hourlyRate: 200,
  personalStatement: '',
})

// 表单规则
const certificationRules = reactive<{
  realName: any[]
  education: any[]
  school: any[]
  university: any[]
  email: any[]
  major: any[]
  subjects: any[]
  experienceYears: any[]
  hourlyRate: any[]
  personalStatement: any[]
}>({
  realName: [{ required: true, message: '请输入真实姓名', trigger: 'blur' }],
  education: [{ required: true, message: '请选择学历', trigger: 'change' }],
  school: [{ required: true, message: '请输入学校', trigger: 'blur' }],
  university: [{ required: true, message: '毕业院校不能为空', trigger: 'blur' }],
  email: [{ required: true, message: '电子邮箱不能为空', trigger: 'blur' },
          { type: 'email', message: '请输入有效的电子邮箱地址', trigger: 'blur' }],
  major: [{ required: true, message: '请输入专业', trigger: 'blur' }],
  subjects: [
    { required: true, message: '请选择教学科目', trigger: 'change' },
    { type: 'array' as const, min: 1, message: '至少选择1个教学科目', trigger: 'change' },
  ],
  experienceYears: [{ required: true, message: '请输入教学经验年限', trigger: 'blur' }],
  hourlyRate: [{ required: true, message: '请输入小时费率', trigger: 'blur' }],
  personalStatement: [
    { required: true, message: '请输入个人陈述', trigger: 'blur' },
    { min: 50, max: 500, message: '个人陈述长度在50-500字符之间', trigger: 'blur' },
  ],
})

// 文件上传前检查
const beforeUpload = (file: File) => {
  const fileTypes = ['image/jpeg', 'image/png', 'application/pdf', 'application/msword', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document']
  if (!fileTypes.includes(file.type)) {
    ElMessage.error('只支持上传JPG、PNG、PDF、DOC、DOCX格式的文件')
    return false
  }
  if (file.size > 10 * 1024 * 1024) {
    ElMessage.error('文件大小不能超过10MB')
    return false
  }
  if (certificateFiles.value.length >= 3) {
    ElMessage.error('最多只能上传3个文件')
    return false
  }
  return true
}

// 文件上传成功处理
const handleUploadSuccess = (response: any, file: UploadFile) => {
  if (response.code === 200) {
    ElMessage.success('文件上传成功')
    // 将文件URL保存到文件列表
    file.url = response.data.url
  } else {
    ElMessage.error('文件上传失败')
  }
}

// 提交认证
const submitCertification = async () => {
  try {
    // 验证表单
    await certificationFormRef.value?.validate()

    // 构建提交数据
    const formData = {
      real_name: certificationForm.realName,
      education: certificationForm.education,
      school: certificationForm.school,
      university: certificationForm.university,
      major: certificationForm.major,
      email: certificationForm.email,
      subjects: certificationForm.subjects,
      experience_years: certificationForm.experienceYears,
      hourly_rate: certificationForm.hourlyRate,
      personal_statement: certificationForm.personalStatement,
      // 文件URL字符串
      certificate_urls: certificateFiles.value.map(file => file.url || '').filter(Boolean),
      // 缺失的属性，设置默认值
      teaching_experience: '',
      specialty: certificationForm.subjects.length > 0 ? certificationForm.subjects[0] : '',
      introduction: certificationForm.personalStatement,
      id_card_front: certificateFiles.value.length >= 1 ? certificateFiles.value[0].url || '' : '',
      id_card_back: certificateFiles.value.length >= 2 ? certificateFiles.value[1].url || '' : '',
      qualification_certificate: certificateFiles.value.length >= 3 ? certificateFiles.value[2].url || '' : ''
    }

    // 调用API提交认证
    await userAPI.teacherCertification(formData as TeacherCertificationParams)

    ElMessage.success('认证申请提交成功，请等待审核')
    // 重置表单
    resetCertificationForm()
  } catch (error) {
    ElMessage.error('认证申请提交失败，请稍后重试')
    console.error('Certification submission error:', error)
  }
}

// 重置表单
const resetCertificationForm = () => {
  certificationFormRef.value?.resetFields()
  certificateFiles.value = []
}

// 自动填充模拟数据
const fillMockData = () => {
  // 填充基本信息
  certificationForm.realName = '张三'
  certificationForm.education = 'bachelor'
  certificationForm.school = '北京大学'
  certificationForm.university = '北京大学'
  certificationForm.major = '数学与应用数学'
  certificationForm.email = 'zhangsan@example.com'
  certificationForm.subjects = ['数学', '物理']
  certificationForm.experienceYears = 5 as number
  certificationForm.hourlyRate = 300 as number
  certificationForm.personalStatement = '我拥有5年高中数学教学经验，擅长引导学生建立数学思维，激发学习兴趣。教学风格严谨而不失活泼，注重理论与实践结合，帮助学生在理解的基础上掌握知识。曾获校级优秀教师称号，所带班级学生成绩优异。'

  // 模拟文件上传
  certificateFiles.value = [
    {
      name: '教师资格证.jpg',
      url: 'https://example.com/certificate1.jpg',
      status: 'success',
      uid: 1
    },
    {
      name: '身份证正面.jpg',
      url: 'https://example.com/idcard1.jpg',
      status: 'success',
      uid: 2
    },
    {
      name: '学历证书.pdf',
      url: 'https://example.com/degree.jpg',
      status: 'success',
      uid: 3
    }
  ]

  ElMessage.success('表单已自动填充模拟数据')
}
</script>

<style lang="scss" scoped>
.certification-page {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.page-header {
  margin-bottom: 30px;

  h1 {
    font-size: 2rem;
    color: #303133;
    margin-bottom: 10px;
  }

  p {
    font-size: 1.1rem;
    color: #606266;
  }
}

.certification-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.certification-form {
  margin-top: 20px;
}

.el-upload__tip {
  color: #606266;
  font-size: 0.9rem;
}
</style>