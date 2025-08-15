<template>
  <div class="teacher-profile">
    <div class="profile-header">
      <div class="avatar-container">
        <el-upload
          class="avatar-uploader"
          action="#"
          :show-file-list="false"
          :on-change="handleAvatarChange"
          :auto-upload="false"
        >
          <img v-if="teacherInfo.avatar_url" :src="teacherInfo.avatar_url" class="avatar" />
        <el-icon v-else class="avatar-uploader-icon"><User /></el-icon>
        </el-upload>
      </div>
      <div class="teacher-info">
        <h1 class="teacher-name">{{ teacherInfo.real_name }}</h1>
        <p class="teacher-title">{{ teacherInfo.education }} · {{ teacherInfo.major }}</p>
        <p class="teacher-bio">{{ teacherInfo.bio }}</p>
        <div class="stats">
          <div class="stat-item">
              <div class="stat-value">{{ teacherInfo.courses_count || 12 }}</div>
              <div class="stat-label">课程</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ teacherInfo.students_count || 1200 }}</div>
              <div class="stat-label">学生</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ teacherInfo.avg_rating || 4.9 }}</div>
              <div class="stat-label">评分</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ teacherInfo.teaching_years || 10 }}年</div>
              <div class="stat-label">教学经验</div>
            </div>
        </div>
      </div>
    </div>

    <div class="profile-content">
      <el-tabs v-model="activeTab" type="border-card">
        <el-tab-pane label="基本信息" name="basic">
          <el-form
            :model="teacherInfo"
            ref="basicInfoFormRef"
            :rules="basicInfoRules"
            label-width="120px"
            class="basic-info-form"
          >
            <el-form-item label="姓名" prop="real_name">
              <el-input v-model="teacherInfo.real_name" placeholder="请输入姓名" />
            </el-form-item>
            <el-form-item label="学历" prop="education">
              <el-input v-model="teacherInfo.education" placeholder="请输入学历" />
            </el-form-item>
            <el-form-item label="专业" prop="major">
              <el-input v-model="teacherInfo.major" placeholder="请输入专业" />
            </el-form-item>
            <el-form-item label="个人简介" prop="bio">
              <el-input
                v-model="teacherInfo.bio"
                type="textarea"
                placeholder="请输入个人简介"
                rows="4"
              />
            </el-form-item>
            <el-form-item label="邮箱" prop="email">
              <el-input v-model="teacherInfo.email" placeholder="请输入邮箱" />
            </el-form-item>
            <el-form-item label="电话" prop="phone">
              <el-input v-model="teacherInfo.phone" placeholder="请输入电话" />
            </el-form-item>
            <el-form-item label="教学领域" prop="subjects">
              <el-select
                v-model="teacherInfo.subjects"
                multiple
                placeholder="请选择教学领域"
                style="width: 100%"
              >
                <el-option label="编程" value="programming" />
                <el-option label="数学" value="math" />
                <el-option label="英语" value="english" />
                <el-option label="物理" value="physics" />
                <el-option label="化学" value="chemistry" />
              </el-select>
            </el-form-item>
            <el-form-item label="教学经验" prop="experience_years">
              <el-input-number v-model="teacherInfo.experience_years" :min="0" :max="50" />
            </el-form-item>
            <el-form-item label="教育背景" prop="education">
              <el-input
                v-model="teacherInfo.education"
                type="textarea"
                placeholder="请输入教育背景"
                rows="3"
              />
            </el-form-item>
            <el-form-item label="工作经历" prop="work_experience">
              <el-input
                v-model="teacherInfo.experience"
                type="textarea"
                placeholder="请输入工作经历"
                rows="3"
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="submitBasicInfo">保存修改</el-button>
              <el-button type="success" @click="fillMockData">自动填入模拟数据</el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="修改密码" name="password">
          <el-form
            :model="passwordForm"
            ref="passwordFormRef"
            :rules="passwordRules"
            label-width="120px"
            class="password-form"
          >
            <el-form-item label="原密码" prop="oldPassword">
              <el-input
                v-model="passwordForm.oldPassword"
                type="password"
                placeholder="请输入原密码"
              />
            </el-form-item>
            <el-form-item label="新密码" prop="newPassword">
              <el-input
                v-model="passwordForm.newPassword"
                type="password"
                placeholder="请输入新密码"
              />
            </el-form-item>
            <el-form-item label="确认新密码" prop="confirmPassword">
              <el-input
                v-model="passwordForm.confirmPassword"
                type="password"
                placeholder="请确认新密码"
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="submitPasswordChange">修改密码</el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="教学统计" name="stats">
          <div class="stats-container">
            <div class="stats-card">
              <h3>课程统计</h3>
              <el-table :data="courseStatsData" border>
                <el-table-column prop="courseName" label="课程名称" width="200" />
                <el-table-column prop="students" label="学生数" width="100" />
                <el-table-column prop="completionRate" label="完成率" width="100">
                  <template #default="scope">
                    {{ scope.row.completionRate }}%
                  </template>
                </el-table-column>
                <el-table-column prop="rating" label="评分" width="100" />
              </el-table>
            </div>

            <div class="chart-container">
              <h3>学生增长趋势</h3>
              <div class="chart-placeholder">
                <p>学生增长趋势图表</p>
              </div>
            </div>
          </div>
        </el-tab-pane>

        <el-tab-pane label="教育背景" name="education">
          <div class="education-section">
            <div v-for="(edu, index) in teacherInfo.educationDetails" :key="index" class="education-card">
              <div class="education-header">
                <h3>{{ edu.degree }} - {{ edu.major }}</h3>
                <span class="school">{{ edu.school }}</span>
                <span class="year">{{ edu.graduationYear }}</span>
              </div>
              <div class="education-details">
                <p v-if="edu.gpa"><strong>GPA:</strong> {{ edu.gpa }}</p>
                <div v-if="edu.honors && edu.honors.length">
                  <strong>荣誉:</strong>
                  <el-tag v-for="honor in edu.honors" :key="honor" type="success" size="small">
                    {{ honor }}
                  </el-tag>
                </div>
              </div>
            </div>
          </div>
        </el-tab-pane>

        <el-tab-pane label="专业认证" name="certificates">
          <div class="certificates-section">
            <div v-for="(cert, index) in teacherInfo.certificates" :key="index" class="certificate-card">
              <div class="certificate-header">
                <h3>{{ cert.name }}</h3>
                <el-tag v-if="cert.expiryDate && new Date(cert.expiryDate) < new Date()" type="danger" size="small">
                  已过期
                </el-tag>
                <el-tag v-else-if="cert.expiryDate" type="success" size="small">
                  有效
                </el-tag>
              </div>
              <div class="certificate-details">
                <p><strong>颁发机构:</strong> {{ cert.issuer }}</p>
                <p><strong>颁发日期:</strong> {{ cert.issueDate }}</p>
                <p v-if="cert.expiryDate"><strong>到期日期:</strong> {{ cert.expiryDate }}</p>
                <p v-if="cert.credentialId"><strong>证书编号:</strong> {{ cert.credentialId }}</p>
              </div>
            </div>
          </div>
        </el-tab-pane>

        <el-tab-pane label="获奖荣誉" name="awards">
          <div class="awards-section">
            <div v-for="(award, index) in teacherInfo.awards" :key="index" class="award-card">
              <div class="award-header">
                <h3>{{ award.name }}</h3>
                <span class="year">{{ award.year }}</span>
              </div>
              <div class="award-details">
                <p><strong>颁发机构:</strong> {{ award.issuer }}</p>
                <p v-if="award.description">{{ award.description }}</p>
              </div>
            </div>
          </div>
        </el-tab-pane>

        <el-tab-pane label="教学经历" name="experience">
          <div class="experience-section">
            <div v-for="(exp, index) in teacherInfo.teachingHistory" :key="index" class="experience-card">
            <div class="experience-header">
              <h3>{{ exp.position }}</h3>
              <span class="institution">{{ exp.institution }}</span>
              <span class="duration">{{ exp.duration }}</span>
            </div>
            <div class="experience-details">
              <p>{{ exp.description }}</p>
              <div v-if="exp.achievements && exp.achievements.length">
                <strong>主要成就:</strong>
                <ul>
                  <li v-for="achievement in exp.achievements" :key="achievement">{{ achievement }}</li>
                </ul>
              </div>
            </div>
          </div>
          </div>
        </el-tab-pane>

        <el-tab-pane label="专业档案" name="professional">
          <div class="professional-section">
            <el-row :gutter="20">
              <el-col :span="12">
                <div class="info-card">
                  <h3>专业技能</h3>
                  <el-tag v-for="skill in teacherInfo.skills" :key="skill" type="primary">
                {{ skill }}
              </el-tag>
                </div>
              </el-col>
              <el-col :span="12">
                <div class="info-card">
                  <h3>语言能力</h3>
                  <div v-for="language in teacherInfo.languages" :key="language" class="language-item">
                    {{ language }}
                  </div>
                </div>
              </el-col>
            </el-row>
            
            <div class="info-card">
              <h3>研究兴趣</h3>
              <el-tag v-for="interest in teacherInfo.research_interests" :key="interest" type="info">
                {{ interest }}
              </el-tag>
            </div>

            <div class="info-card">
              <h3>教学理念</h3>
              <p>{{ teacherInfo.teaching_philosophy }}</p>
            </div>

            <div class="info-card">
              <h3>教学风格</h3>
              <p>{{ teacherInfo.teaching_style }}</p>
            </div>

            <div class="info-card">
              <h3>学术发表</h3>
              <ul>
                <li v-for="publication in teacherInfo.publications" :key="publication">{{ publication }}</li>
              </ul>
            </div>

            <div class="info-card">
              <h3>联系信息</h3>
              <p><strong>位置:</strong> {{ teacherInfo.location }}</p>
              <p><strong>时区:</strong> {{ teacherInfo.timezone }}</p>
              <p><strong>可授课时间:</strong> {{ teacherInfo.availability }}</p>
              <p v-if="teacherInfo.linkedin"><strong>LinkedIn:</strong> <a :href="teacherInfo.linkedin" target="_blank">{{ teacherInfo.linkedin }}</a></p>
              <p v-if="teacherInfo.website"><strong>个人网站:</strong> <a :href="teacherInfo.website" target="_blank">{{ teacherInfo.website }}</a></p>
            </div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElForm, ElUpload } from 'element-plus'
import { User, Upload } from '@element-plus/icons-vue'

declare interface Education {
  degree: string
  school: string
  major: string
  graduationYear: string
  gpa?: string
  honors?: string[]
}

declare interface Certificate {
  name: string
  issuer: string
  issueDate: string
  expiryDate?: string
  credentialId?: string
  imageUrl?: string
}

declare interface Award {
  name: string
  issuer: string
  year: string
  description?: string
}

declare interface TeachingExperience {
  position: string
  institution: string
  duration: string
  description: string
  achievements?: string[]
}

declare interface TeacherInfo {
  real_name: string
  avatar_url: string
  email: string
  phone: string
  location: string
  bio: string
  education: string
  major: string
  university: string
  experience_years: number
  hourly_rate: number
  subjects: string[]
  // 新增丰富信息
  educationDetails: Education[]
  certificates: Certificate[]
  awards: Award[]
  teachingHistory: TeachingExperience[]
  skills: string[]
  languages: string[]
  research_interests: string[]
  publications: any[]
  linkedin?: string
  website?: string
  wechat?: string
  certificate_urls: string[]
  teaching_philosophy: string
  teaching_style: string
}

declare interface PasswordForm {
  oldPassword: string
  newPassword: string
  confirmPassword: string
}

declare interface CourseStats {
  courseName: string
  students: number
  completionRate: number
  rating: number
}

// 使用Element Plus的UploadFile类型
import type { UploadFile } from 'element-plus'
import { userAPI } from '@/api/user'
import { useUserStore } from '@/store/modules/user'

const userStore = useUserStore()
const activeTab = ref('basic')
const fileList = ref<UploadFile[]>([])
const basicInfoFormRef = ref<InstanceType<typeof ElForm>>()
const passwordFormRef = ref<InstanceType<typeof ElForm>>()

// 教师信息
const teacherInfo = reactive<TeacherInfo>({
  real_name: '张三',
  avatar_url: 'https://picsum.photos/120/120?random=1',
  email: 'teacher@example.com',
  phone: '13800138000',
  location: '北京，中国',
  bio: '10年教学经验，专注于编程和数学教育，致力于培养学生的逻辑思维和创新能力。',
  education: '硕士',
  major: '计算机科学与技术',
  university: '北京大学',
  experience_years: 10,
  hourly_rate: 200,
  subjects: ['编程', '数学', '数据科学', '人工智能'],
  // 新增丰富信息
  educationDetails: [
    {
      degree: '硕士',
      school: '北京大学',
      major: '计算机科学与技术',
      graduationYear: '2018',
      gpa: '3.8/4.0',
      honors: ['优秀毕业生', '国家奖学金', 'ACM竞赛金牌']
    },
    {
      degree: '学士',
      school: '清华大学',
      major: '软件工程',
      graduationYear: '2016',
      gpa: '3.9/4.0',
      honors: ['校级三好学生', '数学建模竞赛一等奖']
    }
  ],
  certificates: [
    {
      name: '教师资格证',
      issuer: '教育部',
      issueDate: '2019-03-15',
      expiryDate: undefined,
      credentialId: 'T2019001234'
    },
    {
      name: 'PMP项目管理认证',
      issuer: 'PMI',
      issueDate: '2020-06-20',
      expiryDate: '2023-06-20',
      credentialId: 'PMP1234567'
    },
    {
      name: 'AWS认证解决方案架构师',
      issuer: 'Amazon Web Services',
      issueDate: '2021-09-10',
      expiryDate: '2024-09-10',
      credentialId: 'AWS-ASA-2021-12345'
    }
  ],
  awards: [
    {
      name: '优秀教师奖',
      issuer: '某教育机构',
      year: '2022',
      description: '表彰在教学质量和学生满意度方面的卓越表现'
    },
    {
      name: '最佳课程设计奖',
      issuer: '在线教育峰会',
      year: '2021',
      description: '《Python数据分析》课程被评为年度最佳在线课程'
    },
    {
      name: '技术创新奖',
      issuer: '科技公司',
      year: '2019',
      description: '在AI教育应用方面的突出贡献'
    }
  ],
  teachingHistory: [
    {
      position: '高级讲师',
      institution: '某知名在线教育平台',
      duration: '2019年至今',
      description: '负责编程和数学课程的设计与教学，累计培养学生超过1000人',
      achievements: ['课程满意度达95%', '学生就业率提升30%', '开发5门精品课程']
    },
    {
      position: '软件工程师/兼职讲师',
      institution: '某科技公司',
      duration: '2016-2019年',
      description: '负责核心产品开发，同时为内部员工提供技术培训',
      achievements: ['技术分享50+场', '培训新员工200+人', '获得技术专家认证']
    }
  ],
  skills: ['算法设计', '数据结构', '机器学习', 'Web开发', '移动应用开发'],
  languages: ['中文（母语）', '英语（流利）', '日语（基础）'],
  research_interests: ['人工智能教育应用', '在线教育技术', '学习行为分析', '个性化学习系统'],
  publications: [
    '《现代编程教学方法论》2023年教育科学出版社',
    '《AI驱动的个性化学习系统研究》2022年计算机教育期刊',
    '《在线编程教育最佳实践》2021年教育技术前沿'
  ],
  linkedin: 'https://linkedin.com/in/zhangsan-teacher',
  website: 'https://teachers-zhangsan.com',
  wechat: 'teacher_wechat',
  certificate_urls: [],
  teaching_philosophy: '每个学生都有独特的学习路径，教师的责任是发现并引导他们找到最适合自己的学习方式',
  teaching_style: '互动式教学，注重实践，通过项目驱动学习'
})

// 密码表单
const passwordForm = reactive<PasswordForm>({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
})

// 课程统计数据
const courseStatsData = ref<CourseStats[]>([
  { courseName: 'JavaScript基础', students: 30, completionRate: 85, rating: 4.7 },
  { courseName: 'React实战', students: 25, completionRate: 78, rating: 4.9 },
  { courseName: '算法与数据结构', students: 40, completionRate: 65, rating: 4.6 },
  { courseName: 'Python入门', students: 25, completionRate: 90, rating: 4.8 }
])

// 基本信息验证规则
const basicInfoRules = {
  real_name: [
    { required: true, message: '请输入姓名', trigger: 'blur' },
    { min: 2, max: 20, message: '长度在 2 到 20 个字符', trigger: 'blur' }
  ],
  education: [{ required: true, message: '请输入学历', trigger: 'blur' }],
  major: [{ required: true, message: '请输入专业', trigger: 'blur' }],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入有效的邮箱地址', trigger: 'blur' }
  ],
  phone: [
    { required: true, message: '请输入电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入有效的手机号码', trigger: 'blur' }
  ],
  bio: [
    { required: true, message: '请输入个人简介', trigger: 'blur' },
    { min: 10, max: 500, message: '长度在 10 到 500 个字符', trigger: 'blur' }
  ],
  subjects: [{ required: true, message: '请选择教学领域', trigger: 'change' }],
  experience_years: [
    { required: true, message: '请输入教学经验', trigger: 'blur' },
    { type: 'number', min: 0, max: 50, message: '请输入0-50之间的数字', trigger: 'blur' }
  ],
  hourly_rate: [
    { required: true, message: '请输入课时费', trigger: 'blur' },
    { type: 'number', min: 0, message: '课时费必须大于0', trigger: 'blur' }
  ]
} as const

// 密码验证规则
const passwordRules = {
  oldPassword: [{ required: true, message: '请输入原密码', trigger: 'blur' }],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请确认新密码', trigger: 'blur' },
    {
      validator: (rule: any, value: string, callback: any) => {
        if (value !== passwordForm.newPassword) {
          callback(new Error('两次输入的密码不一致'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

// 处理头像上传
const handleAvatarChange = (file: UploadFile) => {
  teacherInfo.avatar_url = URL.createObjectURL(file.raw as File)
  ElMessage.success('头像上传成功')
}

// 获取教师信息
const getTeacherInfo = async () => {
  try {
    const response = await userAPI.getTeacherInfo(userStore.user?.id || 0)
    Object.assign(teacherInfo, response)
  } catch (error) {
    ElMessage.error('获取教师信息失败')
  }
}

// 自动填充模拟数据
const fillMockData = () => {
  Object.assign(teacherInfo, {
    real_name: '李教授',
    education: '博士',
    major: '人工智能',
    bio: '15年教学经验，专注于人工智能和机器学习领域，发表学术论文50余篇，培养研究生100余名。',
    email: 'prof.li@example.com',
    phone: '13900139000',
    subjects: ['编程', '数学', '人工智能', '机器学习'],
    experience_years: 15,
    educationDetails: [
      {
        degree: '博士',
        school: '清华大学',
        major: '计算机科学与技术',
        graduationYear: '2010',
        gpa: '3.9/4.0',
        honors: ['优秀博士论文', '学术创新奖']
      },
      {
        degree: '硕士',
        school: '浙江大学',
        major: '软件工程',
        graduationYear: '2007',
        gpa: '3.8/4.0',
        honors: ['校级优秀毕业生']
      }
    ],
    certificates: [
      {
        name: '教师资格证',
        issuer: '教育部',
        issueDate: '2011-05-15',
        expiryDate: null,
        credentialId: 'T2011001234'
      },
      {
        name: 'AI认证专家',
        issuer: '中国人工智能学会',
        issueDate: '2020-10-20',
        expiryDate: '2025-10-20',
        credentialId: 'AI202012345'
      }
    ]
  });
  ElMessage.success('模拟数据已填充');
};

// 提交基本信息
const submitBasicInfo = async () => {
  try {
    const valid = await basicInfoFormRef.value?.validate()
    if (valid) {
      await userAPI.updateTeacherInfo(userStore.user?.id || 0, teacherInfo)
      ElMessage.success('基本信息保存成功')
    }
  } catch (error) {
    ElMessage.error('表单验证失败，请检查填写内容')
  }
}

// 提交密码修改
const submitPasswordChange = async () => {
  try {
    const valid = await passwordFormRef.value?.validate()
    if (valid) {
      await userAPI.updatePassword({
        oldPassword: passwordForm.oldPassword,
        newPassword: passwordForm.newPassword
      })
      ElMessage.success('密码修改成功')
      passwordForm.oldPassword = ''
      passwordForm.newPassword = ''
      passwordForm.confirmPassword = ''
    }
  } catch (error) {
    ElMessage.error('表单验证失败')
  }
}

onMounted(() => {
  getTeacherInfo()
})
</script>

<style scoped>
.teacher-profile {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.profile-header {
  display: flex;
  align-items: center;
  margin-bottom: 30px;
  padding: 20px;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.avatar-container {
  margin-right: 30px;
}

.avatar-uploader .el-upload {
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
}

.avatar-uploader .el-upload:hover {
  border-color: #409eff;
}

.avatar-uploader-icon {
  font-size: 28px;
  color: #8c939d;
  width: 120px;
  height: 120px;
  line-height: 120px;
  text-align: center;
}

.avatar {
  width: 120px;
  height: 120px;
  display: block;
  border-radius: 50%;
}

.teacher-info {
  flex: 1;
}

.teacher-name {
  font-size: 24px;
  font-weight: bold;
  margin: 0 0 10px 0;
}

.teacher-title {
  color: #666;
  margin: 0 0 15px 0;
}

.teacher-bio {
  color: #666;
  margin-bottom: 15px;
  line-height: 1.6;
}

.stats {
  display: flex;
  gap: 30px;
}

.stat-item {
  text-align: center;
}

.stat-value {
  font-size: 20px;
  font-weight: bold;
  color: #409eff;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.profile-content {
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.basic-info-form,
.password-form {
  max-width: 600px;
  padding: 20px;
}

.stats-container {
  padding: 20px;
}

.stats-card,
.chart-container {
  margin-bottom: 30px;
}

.chart-placeholder {
  height: 300px;
  background: #f5f5f5;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  color: #666;
}

/* 新增样式 */
.education-section,
.certificates-section,
.awards-section,
.experience-section,
.professional-section {
  padding: 20px;
}

.education-card,
.certificate-card,
.award-card,
.experience-card {
  background: #f9f9f9;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 15px;
  border-left: 4px solid #409eff;
}

.education-header,
.certificate-header,
.award-header,
.experience-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  flex-wrap: wrap;
}

.education-header h3,
.certificate-header h3,
.award-header h3,
.experience-header h3 {
  margin: 0;
  color: #333;
  flex: 1;
}

.school,
.institution {
  color: #666;
  font-weight: 500;
  margin: 0 10px;
}

.year,
.duration {
  color: #409eff;
  font-weight: bold;
}

.education-details,
.certificate-details,
.award-details,
.experience-details {
  color: #666;
  line-height: 1.6;
}

.info-card {
  background: #f9f9f9;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 20px;
}

.info-card h3 {
  margin-top: 0;
  margin-bottom: 15px;
  color: #333;
  border-bottom: 2px solid #409eff;
  padding-bottom: 5px;
}

.el-tag {
  margin-right: 8px;
  margin-bottom: 5px;
}

.language-item {
  padding: 5px 0;
  border-bottom: 1px solid #eee;
}

.language-item:last-child {
  border-bottom: none;
}

ul {
  padding-left: 20px;
}

li {
  margin-bottom: 5px;
}

a {
  color: #409eff;
  text-decoration: none;
}

a:hover {
  text-decoration: underline;
}

:deep(.el-tabs__nav-scroll) {
  padding-left: 20px;
}

:deep(.el-tabs__item) {
  font-size: 14px;
}

@media (max-width: 768px) {
  .profile-header {
    flex-direction: column;
    text-align: center;
  }

  .avatar-container {
    margin-right: 0;
    margin-bottom: 20px;
  }

  .stats {
    justify-content: center;
  }

  .education-header,
  .certificate-header,
  .award-header,
  .experience-header {
    flex-direction: column;
    align-items: flex-start;
  }

  .school,
  .institution,
  .year,
  .duration {
    margin: 5px 0;
  }
}
</style>