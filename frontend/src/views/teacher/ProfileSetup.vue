<template>
  <div class="teacher-profile-setup">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>教师资料设置</span>
        </div>
      </template>
      
      <el-form
        ref="profileFormRef"
        :model="profileForm"
        :rules="profileRules"
        label-width="120px"
        class="profile-form"
      >
        <!-- 基本信息 -->
        <el-divider content-position="left">基本信息</el-divider>
        <el-form-item label="姓名" prop="real_name">
          <el-input v-model="profileForm.real_name" placeholder="请输入姓名" />
        </el-form-item>
        
        <el-form-item label="头像" prop="avatar_url">
          <div class="avatar-uploader">
            <el-upload
              class="avatar-upload"
              action="/api/v1/users/upload-avatar"
              :show-file-list="false"
              :on-success="handleAvatarSuccess"
              :before-upload="beforeAvatarUpload"
            >
              <img v-if="profileForm.avatar_url" :src="profileForm.avatar_url" class="avatar" />
              <div v-else class="avatar-placeholder">
                <i class="el-icon-plus avatar-upload-icon"></i>
              </div>
            </el-upload>
          </div>
        </el-form-item>

        <el-form-item label="教学科目" prop="subjects">
          <el-select v-model="profileForm.subjects" multiple placeholder="请选择教学科目">
            <el-option
              v-for="subject in subjects"
              :key="subject.id"
              :label="subject.name"
              :value="subject.name"
            />
          </el-select>
        </el-form-item>

        <el-form-item label="教学经验" prop="experience_years">
          <el-input-number
            v-model="profileForm.experience_years"
            :min="0"
            :max="50"
            label="年"
          />
        </el-form-item>

        <el-form-item label="课时费" prop="hourly_rate">
          <el-input-number
            v-model="profileForm.hourly_rate"
            :min="50"
            :max="5000"
            label="元/小时"
          />
        </el-form-item>

        <el-form-item label="自我介绍" prop="introduction">
          <el-input
            v-model="profileForm.introduction"
            type="textarea"
            placeholder="请输入自我介绍"
            :rows="4"
          />
        </el-form-item>

        <!-- 教育背景 -->
        <el-divider content-position="left">教育背景</el-divider>
        <div v-for="(edu, index) in profileForm.education_details" :key="index" class="education-item">
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item :label="index === 0 ? '学位' : ''" :prop="`education_details.${index}.degree`" :rules="[{ required: true, message: '请输入学位', trigger: 'blur' }]">
                <el-input v-model="edu.degree" placeholder="如：学士、硕士、博士" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item :label="index === 0 ? '专业' : ''" :prop="`education_details.${index}.major`" :rules="[{ required: true, message: '请输入专业', trigger: 'blur' }]">
                <el-input v-model="edu.major" placeholder="请输入专业" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item :label="index === 0 ? '学校' : ''" :prop="`education_details.${index}.school`" :rules="[{ required: true, message: '请输入学校', trigger: 'blur' }]">
                <el-input v-model="edu.school" placeholder="请输入学校" />
              </el-form-item>
            </el-col>
            <el-col :span="4">
              <el-form-item :label="index === 0 ? '毕业年份' : ''" :prop="`education_details.${index}.graduation_year`" :rules="[{ required: true, message: '请输入毕业年份', trigger: 'blur' }]">
                <el-input v-model="edu.graduation_year" placeholder="如：2020" />
              </el-form-item>
            </el-col>
            <el-col :span="2">
              <el-button type="danger" icon="el-icon-delete" @click="removeEducation(index)" v-if="profileForm.education_details.length > 1" />
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="GPA">
                <el-input v-model="edu.gpa" placeholder="如：3.8/4.0" />
              </el-form-item>
            </el-col>
            <el-col :span="16">
              <el-form-item label="荣誉">
                <el-input v-model="edu.honors" placeholder="如：优秀毕业生,国家奖学金" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>
        <el-form-item>
          <el-button type="primary" size="small" @click="addEducation">添加教育背景</el-button>
        </el-form-item>

        <!-- 专业认证 -->
        <el-divider content-position="left">专业认证</el-divider>
        <div v-for="(cert, index) in profileForm.certificates" :key="index" class="certificate-item">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item :label="index === 0 ? '证书名称' : ''" :prop="`certificates.${index}.name`" :rules="[{ required: true, message: '请输入证书名称', trigger: 'blur' }]">
                <el-input v-model="cert.name" placeholder="如：教师资格证" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item :label="index === 0 ? '颁发机构' : ''" :prop="`certificates.${index}.issuer`" :rules="[{ required: true, message: '请输入颁发机构', trigger: 'blur' }]">
                <el-input v-model="cert.issuer" placeholder="请输入颁发机构" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item :label="index === 0 ? '颁发日期' : ''" :prop="`certificates.${index}.issue_date`" :rules="[{ required: true, message: '请选择颁发日期', trigger: 'change' }]">
                <el-date-picker v-model="cert.issue_date" type="date" placeholder="选择日期" />
              </el-form-item>
            </el-col>
            <el-col :span="2">
              <el-button type="danger" icon="el-icon-delete" @click="removeCertificate(index)" v-if="profileForm.certificates.length > 0" />
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="到期日期">
                <el-date-picker v-model="cert.expiry_date" type="date" placeholder="选择日期" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="证书编号">
                <el-input v-model="cert.credential_id" placeholder="证书编号" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>
        <el-form-item>
          <el-button type="primary" size="small" @click="addCertificate">添加专业认证</el-button>
        </el-form-item>

        <!-- 获奖荣誉 -->
        <el-divider content-position="left">获奖荣誉</el-divider>
        <div v-for="(award, index) in profileForm.awards" :key="index" class="award-item">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item :label="index === 0 ? '奖项名称' : ''" :prop="`awards.${index}.name`" :rules="[{ required: true, message: '请输入奖项名称', trigger: 'blur' }]">
                <el-input v-model="award.name" placeholder="如：优秀教师奖" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item :label="index === 0 ? '颁发机构' : ''" :prop="`awards.${index}.issuer`" :rules="[{ required: true, message: '请输入颁发机构', trigger: 'blur' }]">
                <el-input v-model="award.issuer" placeholder="请输入颁发机构" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item :label="index === 0 ? '年份' : ''" :prop="`awards.${index}.year`" :rules="[{ required: true, message: '请输入年份', trigger: 'blur' }]">
                <el-input v-model="award.year" placeholder="如：2023" />
              </el-form-item>
            </el-col>
            <el-col :span="2">
              <el-button type="danger" icon="el-icon-delete" @click="removeAward(index)" v-if="profileForm.awards.length > 0" />
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="24">
              <el-form-item label="奖项描述">
                <el-input v-model="award.description" type="textarea" placeholder="奖项描述" :rows="2" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>
        <el-form-item>
          <el-button type="primary" size="small" @click="addAward">添加获奖荣誉</el-button>
        </el-form-item>

        <!-- 教学经历 -->
        <el-divider content-position="left">教学经历</el-divider>
        <div v-for="(exp, index) in profileForm.teaching_experiences" :key="index" class="experience-item">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item :label="index === 0 ? '职位' : ''" :prop="`teaching_experiences.${index}.position`" :rules="[{ required: true, message: '请输入职位', trigger: 'blur' }]">
                <el-input v-model="exp.position" placeholder="如：高级讲师" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item :label="index === 0 ? '机构' : ''" :prop="`teaching_experiences.${index}.institution`" :rules="[{ required: true, message: '请输入机构', trigger: 'blur' }]">
                <el-input v-model="exp.institution" placeholder="请输入机构名称" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item :label="index === 0 ? '工作时长' : ''" :prop="`teaching_experiences.${index}.duration`" :rules="[{ required: true, message: '请输入工作时长', trigger: 'blur' }]">
                <el-input v-model="exp.duration" placeholder="如：2019-2023" />
              </el-form-item>
            </el-col>
            <el-col :span="2">
              <el-button type="danger" icon="el-icon-delete" @click="removeExperience(index)" v-if="profileForm.teaching_experiences.length > 0" />
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="24">
              <el-form-item label="工作描述">
                <el-input v-model="exp.description" type="textarea" placeholder="工作描述" :rows="3" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="24">
              <el-form-item label="主要成就">
                <el-input v-model="exp.achievements" type="textarea" placeholder="主要成就，用逗号分隔" :rows="2" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>
        <el-form-item>
          <el-button type="primary" size="small" @click="addExperience">添加教学经历</el-button>
        </el-form-item>

        <!-- 专业技能 -->
        <el-divider content-position="left">专业技能</el-divider>
        <el-form-item label="专业技能">
          <el-select
            v-model="profileForm.specialties"
            multiple
            filterable
            allow-create
            placeholder="请输入专业技能"
          />
        </el-form-item>

        <!-- 语言能力 -->
        <el-divider content-position="left">语言能力</el-divider>
        <el-form-item label="语言能力">
          <el-select
            v-model="profileForm.languages"
            multiple
            filterable
            allow-create
            placeholder="请输入语言能力"
          />
        </el-form-item>

        <!-- 研究兴趣 -->
        <el-divider content-position="left">研究兴趣</el-divider>
        <el-form-item label="研究兴趣">
          <el-select
            v-model="profileForm.research_interests"
            multiple
            filterable
            allow-create
            placeholder="请输入研究兴趣"
          />
        </el-form-item>

        <!-- 教学理念 -->
        <el-divider content-position="left">教学理念</el-divider>
        <el-form-item label="教学理念">
          <el-input
            v-model="profileForm.teaching_philosophy"
            type="textarea"
            placeholder="请输入教学理念"
            :rows="3"
          />
        </el-form-item>

        <!-- 教学风格 -->
        <el-divider content-position="left">教学风格</el-divider>
        <el-form-item label="教学风格">
          <el-input
            v-model="profileForm.teaching_style"
            type="textarea"
            placeholder="请输入教学风格"
            :rows="3"
          />
        </el-form-item>

        <!-- 学术发表 -->
        <el-divider content-position="left">学术发表</el-divider>
        <el-form-item label="学术发表">
          <el-select
            v-model="profileForm.publications"
            multiple
            filterable
            allow-create
            placeholder="请输入学术发表"
          />
        </el-form-item>

        <!-- 联系信息 -->
        <el-divider content-position="left">联系信息</el-divider>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="所在位置">
              <el-input v-model="profileForm.location" placeholder="如：北京，中国" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="时区">
              <el-input v-model="profileForm.timezone" placeholder="如：GMT+8" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="可授课时间">
              <el-input v-model="profileForm.availability" placeholder="如：周一至周五 9:00-18:00" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="LinkedIn">
              <el-input v-model="profileForm.linkedin" placeholder="LinkedIn个人主页" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="个人网站">
              <el-input v-model="profileForm.website" placeholder="个人网站" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item>
          <el-button type="primary" @click="submitForm">保存所有设置</el-button>
          <el-button @click="resetForm">重置表单</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElForm, ElMessage } from 'element-plus'
import { useAuthStore } from '@/store/modules/auth'
import { userAPI, type TeacherInfo, type UpdateUserInfoParams } from '@/api/user'

const userStore = useAuthStore()
const profileFormRef = ref<InstanceType<typeof ElForm>>()

const subjects = ref([
  { id: 1, name: '数学' },
  { id: 2, name: '物理' },
  { id: 3, name: '化学' },
  { id: 4, name: '英语' },
  { id: 5, name: '语文' },
  { id: 6, name: '编程' }
])

interface EducationDetail {
  degree: string
  major: string
  school: string
  graduation_year: string
  gpa?: string
  honors?: string
}

interface Certificate {
  name: string
  issuer: string
  issue_date: string
  expiry_date?: string
  credential_id?: string
}

interface Award {
  name: string
  issuer: string
  year: string
  description?: string
}

interface TeachingExperience {
  position: string
  institution: string
  duration: string
  description?: string
  achievements?: string
}

interface ExtendedTeacherInfo extends Partial<TeacherInfo> {
  real_name?: string
  avatar_url?: string
  education?: string
  major?: string
  university?: string
  experience_years?: number
  subjects?: string[]
  certificate_urls?: string[]
  introduction?: string
  hourly_rate?: number
  location?: string
  verification_status?: string
  rating?: number
  total_students?: number
  total_hours?: number
  education_details: EducationDetail[]
  certificates: Certificate[]
  awards: Award[]
  teaching_experiences: TeachingExperience[]
  specialties: string[]
  languages: string[]
  research_interests: string[]
  teaching_philosophy?: string
  teaching_style?: string
  publications: string[]
  timezone?: string
  availability?: string
  linkedin?: string
  website?: string
}

const profileForm = reactive<ExtendedTeacherInfo>({
  real_name: '',
  avatar_url: '',
  education: '',
  major: '',
  university: '',
  experience_years: 0,
  subjects: [],
  certificate_urls: [],
  introduction: '',
  hourly_rate: 200,
  education_details: [
    {
      degree: '',
      major: '',
      school: '',
      graduation_year: '',
      gpa: '',
      honors: ''
    }
  ],
  certificates: [],
  awards: [],
  teaching_experiences: [],
  specialties: [],
  languages: [],
  research_interests: [],
  teaching_philosophy: '',
  teaching_style: '',
  publications: [],
  location: '',
  timezone: '',
  availability: '',
  linkedin: '',
  website: ''
})

const profileRules = reactive({
  real_name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  subjects: [{ required: true, message: '请选择教学科目', trigger: 'change' }],
  experience_years: [{ required: true, message: '请输入教学经验', trigger: 'blur' }],
  hourly_rate: [{ required: true, message: '请输入课时费', trigger: 'blur' }]
})

onMounted(async () => {
  try {
    if (userStore.user?.role === 'teacher') {
      const profileData = await userAPI.getTeacherInfo(userStore.user?.id || 0)
      const data = profileData
      
      // 合并基本数据
      Object.assign(profileForm, {
        ...data,
        education_details: data.education_details || [{ degree: '', major: '', school: '', graduation_year: '', gpa: '', honors: '' }],
        certificates: data.certificates || [],
        awards: data.awards || [],
        teaching_experiences: data.teaching_experiences || [],
        specialties: data.specialties || [],
        languages: data.languages || [],
        research_interests: data.research_interests || [],
        publications: data.publications || [],
        teaching_philosophy: data.teaching_philosophy || '',
        teaching_style: data.teaching_style || '',
        location: data.location || '',
        timezone: data.timezone || '',
        availability: data.availability || '',
        linkedin: data.linkedin || '',
        website: data.website || ''
      })
    }
  } catch (error) {
    console.error('Failed to load profile data:', error)
    ElMessage.error('加载资料失败')
  }
})

// 教育背景相关方法
const addEducation = () => {
  profileForm.education_details.push({
    degree: '',
    major: '',
    school: '',
    graduation_year: '',
    gpa: '',
    honors: ''
  })
}

const removeEducation = (index: number) => {
  profileForm.education_details.splice(index, 1)
}

// 专业认证相关方法
const addCertificate = () => {
  profileForm.certificates.push({
    name: '',
    issuer: '',
    issue_date: '',
    expiry_date: '',
    credential_id: ''
  })
}

const removeCertificate = (index: number) => {
  profileForm.certificates.splice(index, 1)
}

// 获奖荣誉相关方法
const addAward = () => {
  profileForm.awards.push({
    name: '',
    issuer: '',
    year: '',
    description: ''
  })
}

const removeAward = (index: number) => {
  profileForm.awards.splice(index, 1)
}

// 教学经历相关方法
const addExperience = () => {
  profileForm.teaching_experiences.push({
    position: '',
    institution: '',
    duration: '',
    description: '',
    achievements: ''
  })
}

const removeExperience = (index: number) => {
  profileForm.teaching_experiences.splice(index, 1)
}

const handleAvatarSuccess = (response: any) => {
  if (response.code === 200) {
    profileForm.avatar_url = response.data.avatar_url
    ElMessage.success('头像上传成功')
  } else {
    ElMessage.error('头像上传失败')
  }
}

const beforeAvatarUpload = (file: File) => {
  const isJPG = file.type === 'image/jpeg' || file.type === 'image/png'
  const isLt2M = file.size / 1024 / 1024 < 2

  if (!isJPG) {
    ElMessage.error('上传头像图片只能是 JPG/PNG 格式!')
  }
  if (!isLt2M) {
    ElMessage.error('上传头像图片大小不能超过 2MB!')
  }
  return isJPG && isLt2M
}

const submitForm = async () => {
  try {
    await profileFormRef.value?.validate()
    
    // 分离用户信息和教师信息
    const userInfo: UpdateUserInfoParams = {
      real_name: profileForm.real_name,
      avatar_url: profileForm.avatar_url
    }
    
    // 更新用户基本信息
    await userAPI.updateUserInfo(userInfo)
    
    // 更新教师特定信息
    const teacherInfo = {
      real_name: profileForm.real_name,
      education: profileForm.education,
      major: profileForm.major,
      university: profileForm.university,
      experience_years: profileForm.experience_years,
      subjects: profileForm.subjects,
      introduction: profileForm.introduction,
      hourly_rate: profileForm.hourly_rate,
      location: profileForm.location,
      certificate_urls: profileForm.certificate_urls,
      education_details: profileForm.education_details,
      certificates: profileForm.certificates,
      awards: profileForm.awards,
      teaching_experiences: profileForm.teaching_experiences,
      specialties: profileForm.specialties,
      languages: profileForm.languages,
      research_interests: profileForm.research_interests,
      teaching_philosophy: profileForm.teaching_philosophy,
      teaching_style: profileForm.teaching_style,
      publications: profileForm.publications,
      timezone: profileForm.timezone,
      availability: profileForm.availability,
      linkedin: profileForm.linkedin,
      website: profileForm.website
    }
    
    await userAPI.updateTeacherInfo(userStore.user?.id || 0, teacherInfo)
    ElMessage.success('资料保存成功')
    
    // 更新用户信息
    await userStore.fetchUserInfo()
  } catch (error: any) {
    if (error.name === 'ValidationError') {
      return
    }
    ElMessage.error('资料保存失败')
    console.error('Failed to save profile:', error)
  }
}

const resetForm = () => {
  profileFormRef.value?.resetFields()
}
</script>

<style scoped lang="scss">
.teacher-profile-setup {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;

  .profile-form {
    margin-top: 20px;
  }

  .avatar-uploader {
    .avatar-upload {
      display: block;
      width: 150px;
      height: 150px;
      border-radius: 50%;
      overflow: hidden;
      
      .avatar {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }
      
      .avatar-placeholder {
        width: 100%;
        height: 100%;
        background: #f5f5f5;
        display: flex;
        align-items: center;
        justify-content: center;
        
        .avatar-upload-icon {
          font-size: 48px;
          color: #8c939d;
        }
      }
    }
  }

  .education-item,
  .certificate-item,
  .award-item,
  .experience-item {
    background: #f9f9f9;
    border-radius: 8px;
    padding: 20px;
    margin-bottom: 15px;
    border-left: 4px solid #409eff;
  }

  .el-divider {
    margin: 40px 0 20px 0;
    
    .el-divider__text {
      font-size: 16px;
      font-weight: bold;
      color: #409eff;
    }
  }

  .el-form-item {
    margin-bottom: 20px;
  }

  :deep(.el-select) {
    width: 100%;
  }

  :deep(.el-date-editor) {
    width: 100%;
  }
}
</style>