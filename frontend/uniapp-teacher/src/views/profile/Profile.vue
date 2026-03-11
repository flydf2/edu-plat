<template>
  <div class="profile-container">
    <div class="profile-header">
      <h1>个人资料</h1>
    </div>
    
    <el-card class="profile-card" hoverable>
      <el-row :gutter="20" :xs="1" :sm="1" :md="24" :lg="24" :xl="24">
        <el-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8" class="avatar-col">
          <div class="avatar-container">
            <el-image :src="profile.avatar" fit="cover" class="avatar" />
            <el-button type="primary" class="avatar-upload-btn">更换头像</el-button>
          </div>
        </el-col>
        <el-col :xs="24" :sm="24" :md="16" :lg="16" :xl="16" class="info-col">
          <h2>{{ profile.name }}</h2>
          <div class="profile-meta">
            <el-tag type="primary">{{ profile.role }}</el-tag>
            <el-tag v-if="profile.certified" type="success">已认证</el-tag>
            <el-tag v-else type="warning">未认证</el-tag>
          </div>
          <div class="profile-info">
            <div class="info-item">
              <span class="info-label">邮箱：</span>
              <span class="info-value">{{ profile.email }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">电话：</span>
              <span class="info-value">{{ profile.phone }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">专业：</span>
              <span class="info-value">{{ profile.specialty }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">教学经验：</span>
              <span class="info-value">{{ profile.experience }}</span>
            </div>
            <div class="info-item bio-item">
              <span class="info-label">简介：</span>
              <span class="info-value">{{ profile.bio }}</span>
            </div>
          </div>
          <el-button type="primary" @click="navigateTo('/teacher/profile/settings')" style="margin-top: 20px;">
            编辑资料
          </el-button>
        </el-col>
      </el-row>
    </el-card>
    
    <el-card class="stats-card" hoverable>
      <template #header>
        <h3>教学统计</h3>
      </template>
      <el-row :gutter="20">
        <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
          <div class="stat-item">
            <div class="stat-icon courses-icon">
              <el-icon><Document /></el-icon>
            </div>
            <div class="stat-number">{{ stats.courses }}</div>
            <div class="stat-label">发布课程</div>
          </div>
        </el-col>
        <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
          <div class="stat-item">
            <div class="stat-icon students-icon">
              <el-icon><User /></el-icon>
            </div>
            <div class="stat-number">{{ stats.students }}</div>
            <div class="stat-label">学生总数</div>
          </div>
        </el-col>
        <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
          <div class="stat-item">
            <div class="stat-icon rating-icon">
              <el-icon><Star /></el-icon>
            </div>
            <div class="stat-number">{{ stats.rating }}</div>
            <div class="stat-label">平均评分</div>
          </div>
        </el-col>
        <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
          <div class="stat-item">
            <div class="stat-icon income-icon">
              <el-icon><Money /></el-icon>
            </div>
            <div class="stat-number">¥{{ stats.income }}</div>
            <div class="stat-label">总收入</div>
          </div>
        </el-col>
      </el-row>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Document, User, Star, Money } from '@element-plus/icons-vue'
import { userAPI } from '../../api/user'
import { courseAPI } from '../../api/course'
import { ElMessage } from 'element-plus'

const router = useRouter()

// 个人资料数据
const profile = reactive({
  name: '',
  email: '',
  phone: '',
  specialty: '',
  experience: '',
  bio: '',
  avatar: '',
  role: '教师',
  certified: false
})

// 教学统计数据
const stats = reactive({
  courses: 0,
  students: 0,
  rating: 0,
  income: 0
})

// 加载状态
const loading = reactive({
  profile: false,
  stats: false
})

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}

// 加载个人资料
const loadProfile = async () => {
  loading.profile = true
  try {
    const response = await userAPI.getUserProfile()
    const data = response.data
    
    // 更新个人资料数据
    profile.name = data.real_name || data.username
    profile.email = data.email
    profile.phone = data.phone || ''
    profile.specialty = (data as any).specialty || ''
    profile.experience = (data as any).experience || ''
    profile.bio = (data as any).bio || ''
    profile.avatar = data.avatar_url || ''
    profile.role = data.role
    profile.certified = (data as any).is_certified || false
  } catch (error: any) {
    ElMessage.error(error.message || '获取个人资料失败')
    console.error('获取个人资料失败:', error)
  } finally {
    loading.profile = false
  }
}

// 加载教学统计
const loadStats = async () => {
  loading.stats = true
  try {
    // 获取用户信息
    const userInfoResponse = await userAPI.getUserProfile()
    const userInfo = userInfoResponse.data
    const teacherId = userInfo.id
    
    // 获取课程列表
    const courseResponse = await courseAPI.getCourses({ 
      page: 1,
      pageSize: 10,
      teacher_id: teacherId 
    })
    const courses = courseResponse.data.list
    
    // 获取收入统计
    const revenueResponse = await courseAPI.getTeacherRevenue(teacherId)
    const revenueData = revenueResponse.data
    
    // 更新统计数据
    stats.courses = courses.length
    stats.students = courses.reduce((total: number, course: any) => total + (course.student_count || 0), 0)
    stats.rating = courses.length > 0 ? courses.reduce((total: number, course: any) => total + (course.rating || 0), 0) / courses.length : 0
    stats.income = revenueData.total_revenue || 0
  } catch (error: any) {
    ElMessage.error(error.message || '获取教学统计失败')
    console.error('获取教学统计失败:', error)
  } finally {
    loading.stats = false
  }
}

// 组件挂载时加载数据
onMounted(async () => {
  await loadProfile()
  await loadStats()
})
</script>

<style scoped>
.profile-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.profile-header {
  margin-bottom: 30px;
}

.profile-header h1 {
  margin: 0;
  color: #303133;
}

.profile-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.avatar-col {
  display: flex;
  justify-content: center;
  padding: 20px 0;
}

.avatar-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px;
}

.avatar {
  width: 150px;
  height: 150px;
  border-radius: 50%;
  margin-bottom: 20px;
  border: 3px solid #f0f0f0;
  transition: all 0.3s ease;
}

.avatar:hover {
  transform: scale(1.05);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.avatar-upload-btn {
  width: 120px;
  transition: all 0.3s ease;
}

.avatar-upload-btn:hover {
  transform: translateY(-2px);
}

.info-col {
  padding: 20px;
}

.info-col h2 {
  margin: 0 0 15px 0;
  color: #303133;
  font-size: 24px;
}

.profile-meta {
  margin: 15px 0;
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.profile-meta .el-tag {
  margin-right: 10px;
  margin-bottom: 10px;
}

.profile-info {
  margin-top: 20px;
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.info-item {
  display: flex;
  align-items: flex-start;
  gap: 15px;
  padding: 10px 0;
  border-bottom: 1px solid #f0f0f0;
}

.info-item:last-child {
  border-bottom: none;
}

.info-label {
  font-weight: bold;
  color: #606266;
  min-width: 80px;
  flex-shrink: 0;
}

.info-value {
  color: #303133;
  flex: 1;
  word-break: break-word;
}

.bio-item .info-value {
  line-height: 1.5;
}

.stats-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.stats-card h3 {
  margin: 0;
  color: #303133;
  padding: 15px 20px;
  border-bottom: 1px solid #f0f0f0;
}

.stat-item {
  text-align: center;
  padding: 30px 20px;
  background-color: #f9f9f9;
  border-radius: 8px;
  transition: all 0.3s ease;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}

.stat-item:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.stat-icon {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  margin-bottom: 10px;
}

.courses-icon {
  background-color: #e6f7ff;
  color: #1890ff;
}

.students-icon {
  background-color: #f6ffed;
  color: #52c41a;
}

.rating-icon {
  background-color: #fff7e6;
  color: #fa8c16;
}

.income-icon {
  background-color: #f9f0ff;
  color: #722ed1;
}

.stat-number {
  font-size: 24px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 14px;
  color: #606266;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .profile-container {
    padding: 15px;
  }
  
  .avatar-col {
    padding: 15px 0;
  }
  
  .info-col {
    padding: 15px;
  }
  
  .info-col h2 {
    font-size: 20px;
    text-align: center;
  }
  
  .profile-meta {
    justify-content: center;
  }
  
  .info-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 5px;
  }
  
  .info-label {
    min-width: auto;
  }
  
  .stat-item {
    padding: 20px 15px;
  }
  
  .stat-number {
    font-size: 20px;
  }
  
  .stat-label {
    font-size: 12px;
  }
}
</style>