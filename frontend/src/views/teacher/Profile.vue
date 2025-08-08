<template>
  <div class="profile-page">
    <div class="container">
      <div class="page-header">
        <h1>个人资料</h1>
        <p>管理您的个人信息和账户设置</p>
      </div>

      <div class="profile-container">
        <el-card class="profile-card">
          <div class="profile-header">
            <div class="avatar-container">
              <el-upload
                v-model:file-list="fileList"
                class="avatar-uploader"
                action="#"
                :auto-upload="false"
                :on-change="handleAvatarChange"
                :show-file-list="false"
              >
                <img
                  v-if="teacherInfo.avatar"
                  :src="teacherInfo.avatar"
                  alt="教师头像"
                  class="avatar"
                />
                <div v-else class="avatar-placeholder">
                  <el-icon class="avatar-icon"><User /></el-icon>
                </div>
              </el-upload>
              <div class="avatar-tip">点击更换头像</div>
            </div>
            <div class="teacher-info">
              <h2>{{ teacherInfo.name }}</h2>
              <p class="teacher-title">{{ teacherInfo.title }}</p>
              <p class="teacher-bio">{{ teacherInfo.bio }}</p>
              <div class="teacher-stats">
                <div class="stat-item">
                  <span class="stat-value">{{ teacherInfo.courses }}</span>
                  <span class="stat-label">课程数</span>
                </div>
                <div class="stat-item">
                  <span class="stat-value">{{ teacherInfo.students }}</span>
                  <span class="stat-label">学生数</span>
                </div>
                <div class="stat-item">
                  <span class="stat-value">{{ teacherInfo.rating }}</span>
                  <span class="stat-label">评分</span>
                </div>
              </div>
            </div>
          </div>
        </el-card>

        <el-tabs v-model="activeTab" class="profile-tabs">
          <el-tab-pane label="基本信息">
            <el-form
              :model="teacherInfo"
              ref="basicInfoFormRef"
              :rules="basicInfoRules"
              label-width="120px"
              class="basic-info-form"
            >
              <el-form-item label="姓名" prop="name">
                <el-input v-model="teacherInfo.name" placeholder="请输入姓名" />
              </el-form-item>
              <el-form-item label="职称" prop="title">
                <el-input v-model="teacherInfo.title" placeholder="请输入职称" />
              </el-form-item>
              <el-form-item label="邮箱" prop="email">
                <el-input v-model="teacherInfo.email" type="email" placeholder="请输入邮箱" />
              </el-form-item>
              <el-form-item label="电话" prop="phone">
                <el-input v-model="teacherInfo.phone" placeholder="请输入电话" />
              </el-form-item>
              <el-form-item label="简介" prop="bio">
                <el-input
                  v-model="teacherInfo.bio"
                  type="textarea"
                  placeholder="请输入个人简介"
                  rows="4"
                />
              </el-form-item>
              <el-form-item label="教学领域" prop="subjects">
                <el-select
                  v-model="teacherInfo.subjects"
                  multiple
                  placeholder="请选择教学领域"
                >
                  <el-option label="数学" value="math"></el-option>
                  <el-option label="英语" value="english"></el-option>
                  <el-option label="编程" value="programming"></el-option>
                  <el-option label="物理" value="physics"></el-option>
                  <el-option label="化学" value="chemistry"></el-option>
                </el-select>
              </el-form-item>
              <el-form-item label="教育背景" prop="education">
                <el-input
                  v-model="teacherInfo.education"
                  type="textarea"
                  placeholder="请输入教育背景"
                  rows="3"
                />
              </el-form-item>
              <el-form-item label="工作经历" prop="experience">
                <el-input
                  v-model="teacherInfo.experience"
                  type="textarea"
                  placeholder="请输入工作经历"
                  rows="3"
                />
              </el-form-item>
              <el-form-item>
                <el-button type="primary" @click="submitBasicInfo">保存修改</el-button>
              </el-form-item>
            </el-form>
          </el-tab-pane>

          <el-tab-pane label="修改密码">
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

          <el-tab-pane label="教学统计">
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
                <!-- 这里是图表占位，实际应用中可以使用ECharts、Chart.js等 -->
                <div class="chart-placeholder">
                  <p>学生增长趋势图表</p>
                </div>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElForm, ElUpload } from 'element-plus'
import { User, Upload } from '@element-plus/icons-vue'

declare interface TeacherInfo {
  name: string
  avatar: string
  title: string
  bio: string
  email: string
  phone: string
  subjects: string[]
  education: string
  experience: string
  courses: number
  students: number
  rating: number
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

const activeTab = ref('0')
const fileList = ref<UploadFile[]>([])
const basicInfoFormRef = ref<InstanceType<typeof ElForm>>()
const passwordFormRef = ref<InstanceType<typeof ElForm>>()

// 教师信息
const teacherInfo = reactive<TeacherInfo>({
  name: '张三',
  avatar: 'https://picsum.photos/120/120?random=1',
  title: '高级讲师',
  bio: '10年教学经验，专注于编程和数学教育。',
  email: 'teacher@example.com',
  phone: '13800138000',
  subjects: ['programming', 'math'],
  education: '计算机科学硕士，北京大学',
  experience: '曾任某知名科技公司高级工程师，现任某教育机构高级讲师。',
  courses: 5,
  students: 120,
  rating: 4.8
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
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  title: [{ required: true, message: '请输入职称', trigger: 'blur' }],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入有效的邮箱地址', trigger: 'blur' }
  ],
  phone: [
    { required: true, message: '请输入电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入有效的手机号码', trigger: 'blur' }
  ],
  bio: [{ required: true, message: '请输入个人简介', trigger: 'blur' }],
  subjects: [{ required: true, message: '请选择教学领域', trigger: 'change' }]
}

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
  // 实际应用中，这里应该上传文件到服务器
  // 模拟上传成功
  teacherInfo.avatar = URL.createObjectURL(file.raw as File);
  ElMessage.success('头像上传成功');
}


// 提交基本信息
const submitBasicInfo = async () => {
  try {
    const valid = await basicInfoFormRef.value?.validate();
    if (valid) {
      // 实际应用中，这里应该调用API提交数据
      ElMessage.success('基本信息保存成功');
    }
  } catch (error) {
    ElMessage.error('表单验证失败，请检查填写内容');
  }
}

// 提交密码修改
const submitPasswordChange = async () => {
  try {
    const valid = await passwordFormRef.value?.validate();
    if (valid) {
      // 实际应用中，这里应该调用API提交数据
      ElMessage.success('密码修改成功');
      // 重置表单
      passwordForm.oldPassword = '';
      passwordForm.newPassword = '';
      passwordForm.confirmPassword = '';
    }
  } catch (error) {
    ElMessage.error('表单验证失败，请检查填写内容');
  }
}

// 初始加载
onMounted(() => {
  // 实际应用中，这里应该调用API获取教师信息
})
</script>

<style lang="scss" scoped>
.profile-page {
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

.profile-container {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  padding: 20px;
}

.profile-card {
  margin-bottom: 20px;
}

.profile-header {
  display: flex;
  gap: 30px;
  padding-bottom: 20px;
  border-bottom: 1px solid #ebeef5;
}

.avatar-container {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.avatar {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  object-fit: cover;
  border: 4px solid #f0f2f5;
  cursor: pointer;
}

.avatar-placeholder {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  background-color: #f0f2f5;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;

  .avatar-icon {
    font-size: 48px;
    color: #909399;
  }
}

.avatar-tip {
  margin-top: 10px;
  font-size: 0.9rem;
  color: #909399;
}

.teacher-info {
  flex: 1;
}

.teacher-title {
  font-size: 1.1rem;
  color: #606266;
  margin-bottom: 10px;
}

.teacher-bio {
  font-size: 1rem;
  color: #606266;
  margin-bottom: 20px;
  line-height: 1.6;
}

.teacher-stats {
  display: flex;
  gap: 30px;
}

.stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.stat-value {
  font-size: 1.5rem;
  font-weight: bold;
  color: #303133;
}

.stat-label {
  font-size: 0.9rem;
  color: #909399;
}

.profile-tabs {
  margin-top: 20px;
}

.basic-info-form,
.password-form {
  margin-top: 20px;
}

.stats-container {
  margin-top: 20px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.stats-card {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  padding: 15px;
}

.chart-container {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  padding: 15px;
}

.chart-placeholder {
  width: 100%;
  height: 300px;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: #f5f7fa;
  border-radius: 4px;
  color: #909399;
}

@media (max-width: 768px) {
  .profile-header {
    flex-direction: column;
    align-items: center;
  }

  .teacher-info {
    text-align: center;
  }

  .teacher-stats {
    justify-content: center;
  }
}
</style>