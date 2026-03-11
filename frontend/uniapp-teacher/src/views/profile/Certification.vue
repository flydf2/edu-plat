<template>
  <div class="certification-container">
    <h1>教师认证</h1>
    
    <el-card class="certification-card">
      <div v-if="!isCertified" class="certification-form">
        <el-form :model="certificationForm" :rules="rules" ref="certificationFormRef" label-width="120px">
          <el-form-item label="真实姓名" prop="realName">
            <el-input v-model="certificationForm.realName" placeholder="请输入真实姓名" />
          </el-form-item>
          
          <el-form-item label="身份证号" prop="idNumber">
            <el-input v-model="certificationForm.idNumber" placeholder="请输入身份证号" />
          </el-form-item>
          
          <el-form-item label="学历" prop="education">
            <el-select v-model="certificationForm.education" placeholder="请选择学历">
              <el-option label="高中及以下" value="highSchool" />
              <el-option label="大专" value="college" />
              <el-option label="本科" value="bachelor" />
              <el-option label="硕士" value="master" />
              <el-option label="博士" value="phd" />
            </el-select>
          </el-form-item>
          
          <el-form-item label="专业" prop="major">
            <el-input v-model="certificationForm.major" placeholder="请输入专业" />
          </el-form-item>
          
          <el-form-item label="工作单位" prop="company">
            <el-input v-model="certificationForm.company" placeholder="请输入工作单位" />
          </el-form-item>
          
          <el-form-item label="职位" prop="position">
            <el-input v-model="certificationForm.position" placeholder="请输入职位" />
          </el-form-item>
          
          <el-form-item label="教学经历" prop="teachingExperience">
            <el-input
              v-model="certificationForm.teachingExperience"
              type="textarea"
              :rows="4"
              placeholder="请输入教学经历"
            />
          </el-form-item>
          
          <el-form-item label="身份证照片">
            <el-upload
              class="upload-demo"
              action="#"
              :on-preview="handlePreview"
              :on-remove="handleRemove"
              :file-list="idCardFiles"
              :auto-upload="false"
              list-type="picture"
            >
              <el-button type="primary">点击上传</el-button>
              <template #tip>
                <div class="el-upload__tip">
                  请上传身份证正反面照片，支持jpg/png格式
                </div>
              </template>
            </el-upload>
          </el-form-item>
          
          <el-form-item label="学历证明">
            <el-upload
              class="upload-demo"
              action="#"
              :on-preview="handlePreview"
              :on-remove="handleRemove"
              :file-list="educationFiles"
              :auto-upload="false"
              list-type="picture"
            >
              <el-button type="primary">点击上传</el-button>
              <template #tip>
                <div class="el-upload__tip">
                  请上传学历证明照片，支持jpg/png格式
                </div>
              </template>
            </el-upload>
          </el-form-item>
          
          <el-form-item label="其他证明材料">
            <el-upload
              class="upload-demo"
              action="#"
              :on-preview="handlePreview"
              :on-remove="handleRemove"
              :file-list="otherFiles"
              :auto-upload="false"
              list-type="picture"
            >
              <el-button type="primary">点击上传</el-button>
              <template #tip>
                <div class="el-upload__tip">
                  请上传其他证明材料，如教师资格证、工作证明等，支持jpg/png格式
                </div>
              </template>
            </el-upload>
          </el-form-item>
          
          <el-form-item>
            <el-button type="primary" @click="handleSubmit">提交认证</el-button>
          </el-form-item>
        </el-form>
      </div>
      
      <div v-else class="certification-success">
        <el-result
          icon="success"
          title="认证成功"
          sub-title="您已成功完成教师认证，现在可以开始发布课程了"
        >
          <template #extra>
            <el-button type="primary" @click="navigateTo('/teacher/courses')">发布课程</el-button>
            <el-button @click="navigateTo('/teacher/profile')">返回个人资料</el-button>
          </template>
        </el-result>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { userAPI } from '../../api/user'
import { ElMessage } from 'element-plus'

const router = useRouter()
const certificationFormRef = ref()

// 是否已认证
const isCertified = ref(false)
const loading = ref(false)

// 认证表单数据
const certificationForm = reactive({
  realName: '',
  idNumber: '',
  education: '',
  major: '',
  company: '',
  position: '',
  teachingExperience: ''
})

// 表单验证规则
const rules = {
  realName: [
    { required: true, message: '请输入真实姓名', trigger: 'blur' }
  ],
  idNumber: [
    { required: true, message: '请输入身份证号', trigger: 'blur' },
    { pattern: /^[1-9]\d{5}(18|19|20)\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])\d{3}[\dXx]$/, message: '请输入正确的身份证号', trigger: 'blur' }
  ],
  education: [
    { required: true, message: '请选择学历', trigger: 'change' }
  ],
  major: [
    { required: true, message: '请输入专业', trigger: 'blur' }
  ],
  company: [
    { required: true, message: '请输入工作单位', trigger: 'blur' }
  ],
  position: [
    { required: true, message: '请输入职位', trigger: 'blur' }
  ],
  teachingExperience: [
    { required: true, message: '请输入教学经历', trigger: 'blur' },
    { min: 50, message: '教学经历至少50个字符', trigger: 'blur' }
  ]
}

// 文件上传列表
const idCardFiles = ref<any[]>([])
const educationFiles = ref<any[]>([])
const otherFiles = ref<any[]>([])

// 检查认证状态
const checkCertificationStatus = async () => {
  try {
    const response = await userAPI.getUserProfile()
    const userInfo = response.data
    isCertified.value = (userInfo as any).is_certified || false
  } catch (error) {
    console.error('检查认证状态失败:', error)
  }
}

// 处理文件预览
const handlePreview = (file: any) => {
  console.log(file)
}

// 处理文件移除
const handleRemove = (file: any, fileList: any[]) => {
  console.log(file, fileList)
}

// 提交认证表单
const handleSubmit = async () => {
  if (!certificationFormRef.value) return
  await certificationFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      loading.value = true
      try {
        // 构建认证数据
        const certificationData = {
          real_name: certificationForm.realName,
          id_number: certificationForm.idNumber,
          education: certificationForm.education,
          major: certificationForm.major,
          company: certificationForm.company,
          position: certificationForm.position,
          teaching_experience: certificationForm.teachingExperience
        }
        
        // 实际项目中这里会调用认证API
        // await userAPI.submitCertification(certificationData)
        
        // 模拟认证成功
        console.log('Certification form submitted:', certificationData)
        ElMessage.success('认证提交成功，等待审核')
        isCertified.value = true
      } catch (error: any) {
        ElMessage.error(error.message || '认证提交失败')
      } finally {
        loading.value = false
      }
    }
  })
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}

// 组件挂载时检查认证状态
onMounted(() => {
  checkCertificationStatus()
})
</script>

<style scoped>
.certification-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.certification-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.certification-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.upload-demo {
  margin-top: 10px;
}

.certification-success {
  padding: 40px 0;
}
</style>