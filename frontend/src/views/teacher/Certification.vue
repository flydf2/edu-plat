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
          >
              <el-button type="primary" icon="Upload">选择文件</el-button>
              <div slot="tip" class="el-upload__tip">
                最多上传3个文件，支持PDF、JPG、PNG格式，单个文件不超过10MB
              </div>
            </el-upload>
          </el-form-item>

          <el-form-item label="电子邮箱" prop="email">
            <el-input v-model="certificationForm.email" placeholder="请输入电子邮箱" />
          </el-form-item>

          <el-form-item label="教学经验年限" prop="experienceYears">
            <el-input v-model.number="certificationForm.experienceYears" placeholder="请输入教学经验年限" type="number" />
          </el-form-item>

          <el-form-item label="小时费率" prop="hourlyRate">
            <el-input v-model.number="certificationForm.hourlyRate" placeholder="请输入小时费率" type="number" />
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
  <el-button type="success" @click="fillMockData">自动填入模拟数据</el-button>
</el-form-item>
        </el-form>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElForm, type FormItemRule } from 'element-plus'
// RuleType类型定义
type RuleType = 'string' | 'number' | 'boolean' | 'method' | 'regexp' | 'integer' | 'float' | 'array' | 'object' | 'date' | 'url' | 'email' | 'hex' | 'enum' | ((value: any) => boolean)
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
  email: string
  experienceYears: number
  hourlyRate: number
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
  personalStatement: '',
  email: '',
  experienceYears: 0,
  hourlyRate: 0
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
    { type: 'array' as const, min: 1, message: '请选择至少一个教学科目', trigger: 'change' }
  ],
  teachingExperience: [{ required: true, message: '请描述您的教学经历', trigger: 'blur' }],
  personalStatement: [{ required: true, message: '请输入个人陈述', trigger: 'blur' }],
  email: [
    { required: true, message: '请输入电子邮箱', trigger: 'blur' },
    { type: 'email' as const, message: '请输入有效的电子邮箱', trigger: 'blur' }
  ],
  experienceYears: [
    { required: true, message: '请输入教学经验年限', trigger: 'blur' },
    { type: 'number' as const, min: 0, message: '教学经验年限不能为负数', trigger: 'blur' }
  ],
  hourlyRate: [
    { required: true, message: '请输入小时费率', trigger: 'blur' },
    { type: 'number' as const, min: 0, message: '小时费率不能为负数', trigger: 'blur' }
  ]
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

// 自动填充模拟数据
const fillMockData = () => {
  certificationForm.realName = '张教授';
  certificationForm.idCard = '110101198001011234';
  certificationForm.education = 'doctor';
  certificationForm.school = '北京大学';
  certificationForm.major = '计算机科学与技术';
  certificationForm.graduationDate = '2005-06-30';
  certificationForm.subjects = ['computer', 'math'];
  certificationForm.teachingExperience = '拥有10年教学经验，曾在多家知名高校任教，发表多篇学术论文。';
  certificationForm.personalStatement = '我热爱教学，注重培养学生的实践能力和创新思维，擅长将复杂的概念简单化，帮助学生更好地理解和掌握知识。';
  certificationForm.email = 'zhang教授@example.com';
  certificationForm.experienceYears = 10;
  certificationForm.hourlyRate = 200;
  
  // 模拟文件上传
  const mockFile1 = new File([new Blob([''])], 'id_card_front.jpg', { type: 'image/jpeg' });
  const mockFile2 = new File([new Blob([''])], 'id_card_back.jpg', { type: 'image/jpeg' });
  const mockFile3 = new File([new Blob([''])], 'qualification_certificate.pdf', { type: 'application/pdf' });
  
  certificateFiles.value = [
    { name: mockFile1.name, url: 'https://picsum.photos/400/200?random=1', file: mockFile1 },
    { name: mockFile2.name, url: 'https://picsum.photos/400/200?random=2', file: mockFile2 },
    { name: mockFile3.name, url: 'https://picsum.photos/400/200?random=3', file: mockFile3 }
  ];
  
  ElMessage.success('模拟数据已填充');
};

// 表单提交处理
const submitCertification = async () => {
  certificationFormRef.value?.validate(async (valid) => {
    if (valid) {
      try {
        // 准备JSON数据
        const formData = {
          real_name: certificationForm.realName,
          id_card: certificationForm.idCard,
          education: certificationForm.education,
          university: certificationForm.school, // 将school映射为university
          major: certificationForm.major,
          graduation_date: certificationForm.graduationDate,
          teaching_experience: certificationForm.teachingExperience,
          subjects: certificationForm.subjects.join(','),
          introduction: certificationForm.personalStatement,
          email: certificationForm.email,
          experience_years: certificationForm.experienceYears,
          hourly_rate: certificationForm.hourlyRate,
          // 文件URL字符串
          id_card_front_url: certificateFiles.value.length >= 1 ? certificateFiles.value[0].url : '',
          id_card_back_url: certificateFiles.value.length >= 2 ? certificateFiles.value[1].url : '',
          qualification_certificate_url: certificateFiles.value.length >= 3 ? certificateFiles.value[2].url : ''
        }

        // 调用API提交认证
        await userAPI.teacherCertification(formData as unknown as TeacherCertificationParams)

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