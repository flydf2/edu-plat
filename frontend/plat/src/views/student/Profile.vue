<template>
  <div class="profile-page">
    <div class="container">
      <div class="page-header">
        <h1>个人资料</h1>
        <p>管理您的个人信息和账户设置</p>
      </div>

      <div class="profile-content">
        <div class="profile-sidebar">
          <div class="user-info-card">
            <div class="avatar-container">
              <img :src="userInfo.avatar" alt="用户头像" class="user-avatar" />
              <input
                type="file"
                id="avatar-upload"
                class="avatar-upload"
                @change="handleAvatarUpload"
              />
              <label for="avatar-upload" class="change-avatar-btn">更换头像</label>
            </div>
            <div class="user-basic-info">
              <h3 class="user-name">{{ userInfo.name }}</h3>
              <p class="user-email">{{ userInfo.email }}</p>
              <p class="user-role">{{ userInfo.role }}</p>
            </div>
          </div>

          <el-menu
            :default-active="activeTab"
            class="profile-menu"
            @select="handleMenuSelect"
          >
            <el-menu-item index="profile">
              <el-icon><User /></el-icon>
              <span>基本资料</span>
            </el-menu-item>
            <el-menu-item index="password">
              <el-icon><Lock /></el-icon>
              <span>修改密码</span>
            </el-menu-item>
            <el-menu-item index="learning">
              <el-icon><Book /></el-icon>
              <span>学习统计</span>
            </el-menu-item>
          </el-menu>
        </div>

        <div class="profile-main-content">
          <div v-if="activeTab === 'profile'" class="profile-form-container">
            <el-card title="基本资料" class="profile-card">
              <el-form
                :model="profileForm"
                ref="profileFormRef"
                :rules="profileRules"
                label-width="100px"
                class="profile-form"
              >
                <el-form-item label="姓名" prop="name">
                  <el-input v-model="profileForm.name" placeholder="请输入姓名" />
                </el-form-item>
                <el-form-item label="昵称" prop="nickname">
                  <el-input v-model="profileForm.nickname" placeholder="请输入昵称" />
                </el-form-item>
                <el-form-item label="性别" prop="gender">
                  <el-radio-group v-model="profileForm.gender">
                    <el-radio label="male">男</el-radio>
                    <el-radio label="female">女</el-radio>
                    <el-radio label="other">其他</el-radio>
                  </el-radio-group>
                </el-form-item>
                <el-form-item label="出生日期" prop="birthDate">
                  <el-date-picker
                    v-model="profileForm.birthDate"
                    type="date"
                    placeholder="请选择出生日期"
                    value-format="YYYY-MM-DD"
                  />
                </el-form-item>
                <el-form-item label="手机号码" prop="phone">
                  <el-input v-model="profileForm.phone" placeholder="请输入手机号码" />
                </el-form-item>
                <el-form-item label="邮箱" prop="email">
                  <el-input v-model="profileForm.email" placeholder="请输入邮箱" disabled />
                </el-form-item>
                <el-form-item label="个人简介" prop="bio">
                  <el-input
                    v-model="profileForm.bio"
                    type="textarea"
                    placeholder="请输入个人简介"
                    rows="4"
                  />
                </el-form-item>
                <el-form-item>
                  <el-button type="primary" @click="submitProfileForm">保存修改</el-button>
                  <el-button @click="resetProfileForm">取消</el-button>
                </el-form-item>
              </el-form>
            </el-card>
          </div>

          <div v-else-if="activeTab === 'password'" class="password-form-container">
            <el-card title="修改密码" class="password-card">
              <el-form
                :model="passwordForm"
                ref="passwordFormRef"
                :rules="passwordRules"
                label-width="150px"
                class="password-form"
              >
                <el-form-item label="当前密码" prop="currentPassword">
                  <el-input
                    v-model="passwordForm.currentPassword"
                    type="password"
                    placeholder="请输入当前密码"
                  />
                </el-form-item>
                <el-form-item label="新密码" prop="newPassword">
                  <el-input
                    v-model="passwordForm.newPassword"
                    type="password"
                    placeholder="请输入新密码"
                    show-password
                  />
                </el-form-item>
                <el-form-item label="确认新密码" prop="confirmPassword">
                  <el-input
                    v-model="passwordForm.confirmPassword"
                    type="password"
                    placeholder="请确认新密码"
                    show-password
                  />
                </el-form-item>
                <el-form-item>
                  <el-button type="primary" @click="submitPasswordForm">保存修改</el-button>
                  <el-button @click="resetPasswordForm">取消</el-button>
                </el-form-item>
              </el-form>
            </el-card>
          </div>

          <div v-else-if="activeTab === 'learning'" class="learning-stats-container">
            <el-card title="学习统计" class="learning-card">
              <div class="stats-overview">
                <el-statistic
                  v-for="(stat, index) in learningStats"
                  :key="index"
                  :value="stat.value"
                  :precision="stat.precision || 0"
                  :prefix="stat.prefix || ''"
                  :suffix="stat.suffix || ''"
                  class="stat-item"
                >
                  <template #label>
                    <span class="stat-label">{{ stat.label }}</span>
                  </template>
                </el-statistic>
              </div>

              <div class="learning-trend-chart">
                <h3 class="section-title">学习趋势</h3>
                <div class="chart-container" ref="trendChartRef"></div>
              </div>

              <div class="learning-progress">
                <h3 class="section-title">课程学习进度</h3>
                <el-progress
                  v-for="(course, index) in courseProgress"
                  :key="index"
                  :percentage="course.progress"
                  :status="course.progress === 100 ? 'success' : 'normal'"
                  :format="(percentage: number) => `${percentage}%`"
                  class="progress-item"
                >
                  <div class="progress-info">
                    <span class="course-name">{{ course.name }}</span>
                    <span class="progress-percentage">{{ course.progress }}%</span>
                  </div>
                </el-progress>
              </div>

              <div class="recent-learning">
                <h3 class="section-title">最近学习</h3>
                <el-table
                  :data="recentLearning"
                  border
                  style="width: 100%"
                  class="recent-learning-table"
                >
                  <el-table-column prop="courseName" label="课程名称" width="300" />
                  <el-table-column prop="lastLearnTime" label="最后学习时间" width="200" />
                  <el-table-column prop="progress" label="进度" width="100" formatter="formatProgress" />
                  <el-table-column label="继续学习" width="100" fixed="right">
                    <template #default="scope">
                      <el-button type="primary" size="small" @click="continueLearning(scope.row.courseId)">
                        继续学习
                      </el-button>
                    </template>
                  </el-table-column>
                </el-table>
              </div>
            </el-card>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick, watch } from 'vue'
import { useRouter } from 'vue-router'
// Icons will be auto-imported by unplugin-vue-components
// import { User, Lock, Book, Upload } from '@element-plus/icons-vue'
import { ElMessage, ElForm } from 'element-plus'
import * as echarts from 'echarts'
import { userAPI } from '@/api/user'

declare interface LearningTrendData {
  date: string
  hours: number
  courses: number
  lessons: number
}

declare interface UserInfo {
  id: number
  name: string
  email: string
  avatar: string
  role: string
  nickname?: string
  gender?: string
  birthDate?: string
  phone?: string
  bio: string
}

declare interface ProfileForm {
  name: string
  nickname: string
  gender: string
  birthDate: string
  phone: string
  email: string
  bio: string
}

declare interface PasswordForm {
  currentPassword: string
  newPassword: string
  confirmPassword: string
}

declare interface LearningStat {
  label: string
  value: number
  prefix?: string
  suffix?: string
  precision?: number
}

declare interface CourseProgress {
  name: string
  progress: number
}

declare interface RecentLearning {
  courseId: number
  courseName: string
  lastLearnTime: string
  progress: number
}

const router = useRouter()
const activeTab = ref('profile')
const userInfo = reactive<UserInfo>({
  id: 0,
  name: '',
  email: '',
  avatar: '',
  role: ''
})
const profileForm = reactive<ProfileForm>({
  name: '',
  nickname: '',
  gender: 'male',
  birthDate: '',
  phone: '',
  email: '',
  bio: ''
})
const passwordForm = reactive<PasswordForm>({
  currentPassword: '',
  newPassword: '',
  confirmPassword: ''
})
const profileFormRef = ref<InstanceType<typeof ElForm>>()
  const passwordFormRef = ref<InstanceType<typeof ElForm>>()

  // 学习统计数据类型声明
  const learningStats = ref<LearningStat[]>([])
  const courseProgress = ref<CourseProgress[]>([])
  const recentLearning = ref<RecentLearning[]>([])
  const learningTrendData = ref<LearningTrendData[]>([])

  // 图表引用
  const trendChartRef = ref<HTMLDivElement | null>(null)
  const trendChartInstance = ref<echarts.ECharts | null>(null)

  // 验证规则
const profileRules = {
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  phone: [
    { required: true, message: '请输入手机号码', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入有效的手机号码', trigger: 'blur' }
  ],
  email: [{ required: true, message: '请输入邮箱', trigger: 'blur' },
    { pattern: /^\w+([-+.]\w+)*@\w+([-.]\w+)*\.\w+([-.]\w+)*$/, message: '请输入有效的邮箱地址', trigger: 'blur' }]
}

const passwordRules = {
  currentPassword: [{ required: true, message: '请输入当前密码', trigger: 'blur' }],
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

// 格式化进度
const formatProgress = (row: RecentLearning) => {
  return row.progress + '%'
}

// 菜单选择
const handleMenuSelect = (key: string) => {
  activeTab.value = key
}

// 头像上传
const handleAvatarUpload = (event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (file) {
    const formData = new FormData()
    formData.append('avatar', file)

    // 调用API上传头像
    userAPI.uploadAvatar(formData)
      .then(response => {
        userInfo.avatar = response.data.avatar_url
        ElMessage.success('头像上传成功')
      })
      .catch(error => {
        console.error('头像上传失败:', error)
        ElMessage.error('头像上传失败')
      })
  }
}

// 提交个人资料表单
const submitProfileForm = () => {
  profileFormRef.value?.validate((valid) => {
    if (valid) {
      // 准备提交数据
      const updateData = {
        real_name: profileForm.name,
        avatar_url: userInfo.avatar,
        gender: profileForm.gender === 'male' ? 1 : profileForm.gender === 'female' ? 2 : 0,
        birth_date: profileForm.birthDate,
        phone: profileForm.phone,
        bio: profileForm.bio
      }

      // 调用API更新用户信息
      userAPI.updateUserInfo(updateData)
        .then(response => {
          ElMessage.success('个人资料更新成功')
          // 更新用户信息
          userInfo.name = profileForm.name
          userInfo.nickname = profileForm.nickname
          userInfo.gender = profileForm.gender
          userInfo.birthDate = profileForm.birthDate
          userInfo.phone = profileForm.phone
          userInfo.bio = profileForm.bio
        })
        .catch(error => {
          console.error('更新个人资料失败:', error)
          ElMessage.error('更新个人资料失败')
        })
    }
  })
}

// 重置个人资料表单
const resetProfileForm = () => {
  profileFormRef.value?.resetFields()
}

// 提交密码表单
const submitPasswordForm = () => {
  passwordFormRef.value?.validate((valid) => {
    if (valid) {
      // 实际应用中，这里应该调用API提交表单
      ElMessage.success('密码修改成功')
      // 重置表单
      passwordForm.currentPassword = ''
      passwordForm.newPassword = ''
      passwordForm.confirmPassword = ''
    }
  })
}

// 重置密码表单
const resetPasswordForm = () => {
  passwordFormRef.value?.resetFields()
}

// 继续学习
const continueLearning = (courseId: number) => {
  router.push(`/student/courses/${courseId}`)
}

// 加载用户信息
const loadUserInfo = () => {
  // 使用API获取用户信息
  userAPI.getUserProfile()
    .then(response => {
      const data = response.data
      userInfo.id = data.id
      userInfo.name = data.real_name || data.username
      userInfo.email = data.email
      userInfo.avatar = data.avatar_url || 'https://picsum.photos/id/1027/200/200'
      userInfo.role = data.role
      userInfo.nickname = data.username
      userInfo.gender = data.gender === 1 ? 'male' : data.gender === 2 ? 'female' : 'other'
      userInfo.birthDate = data.birth_date
      userInfo.phone = data.phone
      userInfo.bio = data.bio || ''

      // 初始化表单数据
      profileForm.name = userInfo.name
      profileForm.nickname = userInfo.nickname || ''
      profileForm.gender = userInfo.gender || 'male'
      profileForm.birthDate = userInfo.birthDate || ''
      profileForm.phone = userInfo.phone || ''
      profileForm.email = userInfo.email
      profileForm.bio = userInfo.bio || ''
    })
    .catch(error => {
      console.error('获取用户信息失败:', error)
      ElMessage.error('获取用户信息失败')
    })
}

// 加载学习统计
const loadLearningStats = () => {
  if (!userInfo.id) {
    return
  }

  // 使用API获取学习统计
  userAPI.getLearningStats(userInfo.id)
    .then(response => {
      const statsData = response.data
      learningStats.value = [
        { label: '已完成课程', value: statsData.completed_courses, suffix: '门' },
        { label: '学习时长', value: statsData.learning_hours, suffix: '小时', precision: 1 },
        { label: '已报名课程', value: statsData.enrolled_courses, suffix: '门' },
        { label: '待完成作业', value: statsData.pending_assignments, suffix: '个' }
      ]

      // 这里课程进度和最近学习记录暂时使用模拟数据
      // 实际应用中，应该调用相应的API获取
      courseProgress.value = [
        { name: '高等数学基础', progress: 85 },
        { name: 'Python编程入门', progress: 60 },
        { name: '英语口语提升', progress: 100 },
        { name: '大学物理', progress: 40 }
      ]

      recentLearning.value = [
        {
          courseId: 1,
          courseName: '高等数学基础',
          lastLearnTime: '2023-06-20 14:30',
          progress: 85
        },
        {
          courseId: 3,
          courseName: 'Python编程入门',
          lastLearnTime: '2023-06-19 16:45',
          progress: 60
        },
        {
          courseId: 2,
          courseName: '英语口语提升',
          lastLearnTime: '2023-06-18 10:15',
          progress: 100
        }
      ]
    })
    .catch(error => {
      console.error('获取学习统计失败:', error)
      ElMessage.error('获取学习统计失败')
    })
}

// 初始化学习趋势图表
const initLearningTrendChart = () => {
  if (!trendChartRef.value || learningTrendData.value.length === 0) return
  
  // 销毁已存在的图表实例
  if (trendChartInstance.value) {
    trendChartInstance.value.dispose()
  }
  
  // 创建新的图表实例
  trendChartInstance.value = echarts.init(trendChartRef.value)
  
  // 配置图表选项
  const option = {
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'cross',
        label: {
          backgroundColor: '#6a7985'
        }
      }
    },
    legend: {
      data: ['学习时长(小时)', '完成课程数', '完成课时数'],
      top: 0
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: [
      {
        type: 'category',
        boundaryGap: false,
        data: learningTrendData.value.map(item => item.date)
      }
    ],
    yAxis: [
      {
        type: 'value',
        name: '时长(小时)',
        position: 'left',
        axisLabel: {
          formatter: '{value}'
        }
      },
      {
        type: 'value',
        name: '数量',
        position: 'right',
        axisLabel: {
          formatter: '{value}'
        }
      }
    ],
    series: [
      {
        name: '学习时长(小时)',
        type: 'line',
        stack: 'Total',
        areaStyle: {},
        emphasis: {
          focus: 'series'
        },
        data: learningTrendData.value.map(item => item.hours),
        smooth: true
      },
      {
        name: '完成课程数',
        type: 'line',
        yAxisIndex: 1,
        data: learningTrendData.value.map(item => item.courses),
        smooth: true
      },
      {
        name: '完成课时数',
        type: 'line',
        yAxisIndex: 1,
        data: learningTrendData.value.map(item => item.lessons),
        smooth: true
      }
    ]
  }
  
  // 设置图表选项
  trendChartInstance.value.setOption(option)
}

// 处理窗口大小变化
const handleResize = () => {
  if (trendChartInstance.value) {
    trendChartInstance.value.resize()
  }
}

// 监听学习趋势数据变化
watch(learningTrendData, (newData) => {
  if (newData.length > 0) {
    initLearningTrendChart()
  }
})

// 初始加载
onMounted(() => {
  loadUserInfo()
  loadLearningStats()
  
  // 延迟初始化图表，确保DOM已经渲染
  nextTick(() => {
    if (learningTrendData.value.length > 0) {
      initLearningTrendChart()
    }
    window.addEventListener('resize', handleResize)
  })
})

// 组件卸载时清理
onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  if (trendChartInstance.value) {
    trendChartInstance.value.dispose()
    trendChartInstance.value = null
  }
})

// 导入onUnmounted以支持组件卸载时的清理
import { onUnmounted } from 'vue'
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

.profile-content {
  display: flex;
  gap: 20px;
}

.profile-sidebar {
  flex: 0 0 300px;
}

.learning-trend-chart {
  margin-top: 30px;
}

.chart-container {
  width: 100%;
  height: 300px;
}

@media (max-width: 768px) {
  .chart-container {
    height: 250px;
  }
}

.user-info-card {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 20px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  text-align: center;
}

.avatar-container {
  position: relative;
  width: 120px;
  height: 120px;
  margin: 0 auto 15px;

  .user-avatar {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 50%;
    border: 4px solid #f0f9ff;
  }

  .avatar-upload {
    display: none;
  }

  .change-avatar-btn {
    position: absolute;
    bottom: 0;
    right: 0;
    width: 36px;
    height: 36px;
    background-color: #409eff;
    color: white;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    transition: background-color 0.3s;

    &:hover {
      background-color: #66b1ff;
    }
  }
}

.user-basic-info {
  .user-name {
    font-size: 1.2rem;
    font-weight: 600;
    color: #303133;
    margin-bottom: 5px;
  }

  .user-email,
  .user-role {
    font-size: 0.9rem;
    color: #606266;
    margin-bottom: 3px;
  }
}

.profile-menu {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

.profile-main-content {
  flex: 1;
}

.profile-form-container,
.password-form-container,
.learning-stats-container {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  padding: 20px;
}

.profile-card,
.password-card,
.learning-card {
  margin-bottom: 20px;
}

.profile-form,
.password-form {
  margin-top: 20px;
}

.stats-overview {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-bottom: 30px;
}

.stat-item {
  flex: 1;
  min-width: 150px;
  background-color: #f0f9ff;
  padding: 15px;
  border-radius: 8px;
  text-align: center;

  .stat-label {
    font-size: 0.9rem;
    color: #606266;
  }
}

.section-title {
  font-size: 1.1rem;
  color: #303133;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.learning-progress {
  margin-bottom: 30px;
}

.progress-item {
  margin-bottom: 15px;

  .progress-info {
    display: flex;
    justify-content: space-between;
    margin-bottom: 5px;

    .course-name {
      font-size: 0.9rem;
      color: #303133;
    }

    .progress-percentage {
      font-size: 0.9rem;
      color: #606266;
    }
  }
}

.recent-learning-table {
  .el-table__header-wrapper {
    background-color: #f5f7fa;
  }
}

@media (max-width: 768px) {
  .profile-content {
    flex-direction: column;
  }

  .profile-sidebar {
    flex: 0 0 auto;
  }

  .stats-overview {
    flex-direction: column;
  }

  .stat-item {
    min-width: 100%;
  }
}
</style>