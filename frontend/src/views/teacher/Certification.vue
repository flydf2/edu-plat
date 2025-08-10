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

          <el-form-item label="身份证号" prop="idCard">
            <el-input v-model="certificationForm.idCard" placeholder="请输入身份证号" />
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

          <el-form-item label="毕业院校" prop="school">
            <el-input v-model="certificationForm.school" placeholder="请输入毕业院校" />
          </el-form-item>

          <el-form-item label="专业" prop="major">
            <el-input v-model="certificationForm.major" placeholder="请输入专业" />
          </el-form-item>

          <el-form-item label="毕业时间" prop="graduationDate">
            <el-date-picker
              v-model="certificationForm.graduationDate"
              type="date"
              placeholder="请选择毕业时间"
              value-format="YYYY-MM-DD"
            />
          </el-form-item>

          <el-form-item label="教学科目" prop="subjects">
            <el-select
              v-model="certificationForm.subjects"
              multiple
              placeholder="请选择教学科目"
              collapse-tags
            >
              <el-option label="语文" value="chinese" />
              <el-option label="数学" value="math" />
              <el-option label="英语" value="english" />
              <el-option label="物理" value="physics" />
              <el-option label="化学" value="chemistry" />
              <el-option label="生物" value="biology" />
              <el-option label="历史" value="history" />
              <el-option label="地理" value="geography" />
              <el-option label="政治" value="politics" />
              <el-option label="音乐" value="music" />
              <el-option label="美术" value="art" />
              <el-option label="体育" value="pe" />
              <el-option label="计算机" value="computer" />
            </el-select>
          </el-form-item>

          <el-form-item label="教学经历" prop="teachingExperience">
            <el-input
              v-model="certificationForm.teachingExperience"
              type="textarea"
              placeholder="请描述您的教学经历"
              rows="4"
            />
          </el-form-item>

          <el-form-item label="证书上传" prop="certificateFiles">
            <el-upload
              v-model:file-list="certificateFiles"
              class="upload-demo"
              action="#"
              :on-change="handleFileChange"
              :auto-upload="false"
              multiple
              :limit="3"
              :on-exceed="handleExceed"
              :file-list="certificateFiles"
            >
              <el-button type="primary" icon="Upload">选择文件</el-button>
              <div slot="tip" class="el-upload__tip">
                最多上传3个文件，支持PDF、JPG、PNG格式，单个文件不超过10MB
              </div>
            </el-upload>
          </el-form-item>

          <el-form-item label="个人陈述" prop="personalStatement">
            <el-input
              v-model="certificationForm.personalStatement"
              type="textarea"
              placeholder="请简要介绍您的教学理念和方法"
              rows="4"
            />
          </el-form-item>

          <el-form-item>
            <el-button type="primary" @click="submitCertification">提交认证</el-button>
            <el-button @click="resetCertificationForm">重置</el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElForm } from 'element-plus'
import { useAuthStore } from '@/store/modules/auth'
import { userAPI } from '@/api/user'
import type { TeacherCertificationParams } from '@/api/user'

declare interface CertificationForm {
  realName: string
  idCard: string
  education: string
  school: string
  major: string
  graduationDate: string
  subjects: string[]
  teachingExperience: string
  personalStatement: string
}

declare interface UploadFile {
  name: string
  url: string
  file: File
}

const authStore = useAuthStore()
const certificationFormRef = ref<InstanceType<typeof ElForm>>()
const certificationForm = reactive<CertificationForm>({
  realName: '',
  idCard: '',
  education: '',
  school: '',
  major: '',
  graduationDate: '',
  subjects: [],
  teachingExperience: '',
  personalStatement: ''
})
const certificateFiles = ref<UploadFile[]>([])

// 验证规则
const certificationRules = {
  realName: [{ required: true, message: '请输入真实姓名', trigger: 'blur' }],
  idCard: [
    { required: true, message: '请输入身份证号', trigger: 'blur' },
    { pattern: /^[1-9]\d{5}(19|20)\d{2}(0\d|1[0-2])([0-2]\d|3[0-1])\d{3}(\d|X|x)$/, message: '请输入有效的身份证号', trigger: 'blur' }
  ],
  education: [{ required: true, message: '请选择学历', trigger: 'change' }],
  school: [{ required: true, message: '请输入毕业院校', trigger: 'blur' }],
  major: [{ required: true, message: '请输入专业', trigger: 'blur' }],
  graduationDate: [{ required: true, message: '请选择毕业时间', trigger: 'change' }],
  subjects: [
    { required: true, message: '请选择至少一个教学科目', trigger: 'change' },
    { type: 'array', min: 1, message: '请选择至少一个教学科目', trigger: 'change' }
  ],
  teachingExperience: [{ required: true, message: '请描述您的教学经历', trigger: 'blur' }],
  personalStatement: [{ required: true, message: '请输入个人陈述', trigger: 'blur' }]
}

// 文件上传处理
const handleFileChange = (uploadFile: UploadFile) => {
  // 检查文件类型
  const fileType = uploadFile.file.type
  if (!['application/pdf', 'image/jpeg', 'image/png'].includes(fileType)) {
    ElMessage.error('只支持PDF、JPG、PNG格式的文件')
    return
  }

  // 检查文件大小
  if (uploadFile.file.size > 10 * 1024 * 1024) {
    ElMessage.error('单个文件大小不能超过10MB')
    return
  }

  certificateFiles.value.push(uploadFile)
}

// 处理文件超出限制
const handleExceed = () => {
  ElMessage.error('最多只能上传3个文件')
}

// 提交认证表单
const submitCertification = async () => {
  certificationFormRef.value?.validate(async (valid) => {
    if (valid) {
      try {
        // 准备表单数据
        const formData = new FormData()
        formData.append('real_name', certificationForm.realName)
        formData.append('education', certificationForm.education)
        formData.append('teaching_experience', certificationForm.teachingExperience)
        formData.append('specialty', certificationForm.subjects.join(','))
        formData.append('introduction', certificationForm.personalStatement)

        // 添加文件（假设第一个是身份证正面，第二个是身份证背面，第三个是资格证书）
        if (certificateFiles.value.length >= 1) {
          formData.append('id_card_front', certificateFiles.value[0].file)
        }
        if (certificateFiles.value.length >= 2) {
          formData.append('id_card_back', certificateFiles.value[1].file)
        }
        if (certificateFiles.value.length >= 3) {
          formData.append('qualification_certificate', certificateFiles.value[2].file)
        }

        // 调用API提交认证
        await userAPI.applyTeacherCertification(formData as unknown as TeacherCertificationParams)

        ElMessage.success('认证申请提交成功，请等待审核')
        // 重置表单
        resetCertificationForm()
      } catch (error) {
        ElMessage.error('认证申请提交失败，请稍后重试')
        console.error('Certification submission error:', error)
      }
    }
  })
}

// 重置表单
const resetCertificationForm = () => {
  certificationFormRef.value?.resetFields()
  certificateFiles.value = []
}

// 初始加载
onMounted(() => {
  // 检查用户是否已登录
  if (!authStore.isAuthenticated) {
    ElMessage.warning('请先登录')
    // 这里可以添加路由跳转逻辑
  }
})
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