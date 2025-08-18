<template>
  <div class="admin-user-detail">
    <div class="page-header">
      <h2>用户详情</h2>
      <p class="subtitle">用户ID: {{ userId }}</p>
    </div>

    <el-card v-loading="loading" class="user-card">
      <div class="user-info-container">
        <div class="user-basic-info">
          <div class="avatar-container">
            <el-avatar :src="userInfo?.avatar_url" size="120" :alt="userInfo?.username">
              {{ userInfo?.username?.charAt(0) }}
            </el-avatar>
          </div>
          <div class="basic-info-content">
            <h3>{{ userInfo?.username }}</h3>
            <p class="role-tag"><el-tag :type="roleTagType[userInfo?.role || '']">{{ roleMap[userInfo?.role || ''] }}</el-tag></p>
            <div class="info-item"><span class="label">邮箱：</span>{{ userInfo?.email }}</div>
            <div class="info-item"><span class="label">电话：</span>{{ userInfo?.phone || '未设置' }}</div>
            <div class="info-item"><span class="label">状态：</span><el-tag :type="statusTagType[userInfo?.status || '']">{{ statusMap[userInfo?.status || ''] }}</el-tag></div>
            <div class="info-item"><span class="label">注册时间：</span>{{ formatDate(userInfo?.created_at) }}</div>
          </div>
        </div>
      </div>

      <div class="user-detail-tabs">
        <el-tabs v-model="activeTab" type="border-card">
          <el-tab-pane label="详细信息">
            <div class="detail-section">
              <h4>个人信息</h4>
              <div class="info-grid">
                <div class="info-item"><span class="label">姓名：</span>{{ userInfo?.real_name || '未设置' }}</div>
                <div class="info-item"><span class="label">性别：</span>{{ genderMap[userInfo?.gender || ''] }}</div>
                <div class="info-item"><span class="label">出生日期：</span>{{ userInfo?.birth_date || '未设置' }}</div>
              </div>
            </div>

            <div class="detail-section" v-if="userInfo?.role === 'teacher' && teacherInfo">
              <h4>教师信息</h4>
              <div class="info-grid">
                <div class="info-item"><span class="label">学历：</span>{{ teacherInfo?.education }}</div>
                <div class="info-item"><span class="label">教学经验：</span>{{ teacherInfo?.experience_years }}</div>
                <div class="info-item"><span class="label">专业：</span>{{ teacherInfo?.major }}</div>
                <div class="info-item"><span class="label">认证状态：</span><el-tag :type="certificationStatusTagType[teacherInfo?.verification_status || '']">{{ certificationStatusMap[teacherInfo?.verification_status || ''] }}</el-tag></div>
              </div>
              <div class="info-item full-width"><span class="label">简介：</span>{{ teacherInfo?.introduction }}</div>
            </div>

            <div class="detail-section" v-if="userInfo?.role === 'student' && studentInfo">
              <h4>学生信息</h4>
              <div class="info-grid">
                <div class="info-item"><span class="label">年级：</span>{{ studentInfo?.grade }}</div>
                <div class="info-item"><span class="label">科目：</span>{{ studentInfo?.subjects?.join(', ') }}</div>
                <div class="info-item full-width"><span class="label">学习目标：</span>{{ studentInfo?.learning_goals }}</div>
              </div>
            </div>
          </el-tab-pane>

          <el-tab-pane label="学习统计" v-if="userInfo?.role === 'student'">
            <div class="stats-container">
              <div class="stat-card">
                <div class="stat-value">{{ learningStats?.enrolled_courses || 0 }}</div>
                <div class="stat-label">已报名课程</div>
              </div>
              <div class="stat-card">
                <div class="stat-value">{{ learningStats?.learning_hours || 0 }}小时</div>
                <div class="stat-label">学习时长</div>
              </div>
              <div class="stat-card">
                <div class="stat-value">{{ learningStats?.completed_courses || 0 }}</div>
                <div class="stat-label">已完成课程</div>
              </div>
              <div class="stat-card">
                <div class="stat-value">{{ learningStats?.pending_assignments || 0 }}</div>
                <div class="stat-label">待完成作业</div>
              </div>
            </div>
            <div class="avg-score-container">
              <h4>平均成绩</h4>
              <div class="avg-score-value">{{ studentAverageScore?.average_score || 0 }}分</div>
            </div>
          </el-tab-pane>

          <el-tab-pane label="操作历史">
            <div class="placeholder-content">
              <p>操作历史记录将在此显示</p>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>

      <div class="action-buttons" v-if="!loading">
        <el-button v-if="userInfo?.status === 'active'" type="danger" @click="updateUserStatus('inactive')">禁用用户</el-button>
        <el-button v-else type="success" @click="updateUserStatus('active')">启用用户</el-button>
        <el-button v-if="userInfo?.role === 'teacher' && teacherInfo?.verification_status === 'pending'" type="success" @click="verifyTeacher">通过认证</el-button>
        <el-button v-if="userInfo?.role === 'teacher' && teacherInfo?.verification_status === 'pending'" type="danger" @click="rejectTeacher">拒绝认证</el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { useRoute } from 'vue-router'
import type { UserInfo, TeacherInfo, StudentInfo } from '@/api/user'
import { userAPI } from '@/api/user'

// 路由参数
const route = useRoute()
const userId = computed(() => Number(route.params.id))

// 响应式数据
const userInfo = ref<UserInfo | null>(null)
const teacherInfo = ref<TeacherInfo | null>(null)
const studentInfo = ref<StudentInfo | null>(null)
const learningStats = ref<{
  enrolled_courses: number
  learning_hours: number
  completed_courses: number
  pending_assignments: number
} | null>(null)
const studentAverageScore = ref<{
  average_score: number
} | null>(null)
const loading = ref(false)
const activeTab = ref('0')

// 映射关系
const roleMap: { [key: string]: string } = {
  admin: '管理员',
  teacher: '教师',
  student: '学生'
}

const roleTagType: { [key: string]: string } = {
  admin: 'primary',
  teacher: 'success',
  student: 'info'
}

const statusMap: { [key: string]: string } = {
  active: '活跃',
  inactive: '禁用',
  pending: '待审核'
}

const statusTagType: { [key: string]: string } = {
  active: 'success',
  inactive: 'danger',
  pending: 'warning'
}

const genderMap: { [key: number | string]: string } = {
  1: '男',
  2: '女',
  '': '未设置'
}

const certificationStatusMap: { [key: string]: string } = {
  pending: '待审核',
  approved: '已通过',
  rejected: '已拒绝'
}

const certificationStatusTagType: { [key: string]: string } = {
  pending: 'warning',
  approved: 'success',
  rejected: 'danger'
}

// 格式化日期
const formatDate = (dateString?: string) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

// 获取用户信息
const getUserInfo = async () => {
  loading.value = true
  try {
    const response = await userAPI.getUserInfo(userId.value)
    userInfo.value = response.data

    // 根据用户角色获取额外信息
    if (userInfo.value.role === 'teacher') {
      await getTeacherInfo()
    } else if (userInfo.value.role === 'student') {
      await getStudentInfo()
      await getLearningStats()
      await getStudentAverageScore()
    }
  } catch (error) {
    ElMessage.error('获取用户信息失败')
    console.error('Failed to get user info:', error)
  } finally {
    loading.value = false
  }
}

// 获取教师信息
const getTeacherInfo = async () => {
  try {
    const response = await userAPI.getTeacherInfo(userId.value)
    teacherInfo.value = response.data
  } catch (error) {
    ElMessage.error('获取教师信息失败')
    console.error('Failed to get teacher info:', error)
  }
}

// 获取学生信息
const getStudentInfo = async () => {
  try {
    const response = await userAPI.getStudentInfo(userId.value)
    studentInfo.value = response.data
  } catch (error) {
    ElMessage.error('获取学生信息失败')
    console.error('Failed to get student info:', error)
  }
}

// 获取学习统计
const getLearningStats = async () => {
  try {
    const response = await userAPI.getLearningStats(userId.value)
    learningStats.value = response.data
  } catch (error) {
    ElMessage.error('获取学习统计失败')
    console.error('Failed to get learning stats:', error)
  }
}

// 获取学生平均成绩
const getStudentAverageScore = async () => {
  try {
    const response = await userAPI.getStudentAverageScore(userId.value)
    studentAverageScore.value = response.data
  } catch (error) {
    ElMessage.error('获取平均成绩失败')
    console.error('Failed to get average score:', error)
  }
}

// 更新用户状态
const updateUserStatus = async (status: string) => {
  try {
    await userAPI.updateUserStatus(userId.value, { status })
    userInfo.value!.status = status
    ElMessage.success(`用户已${status === 'active' ? '启用' : '禁用'}`)
  } catch (error) {
    ElMessage.error(`更新用户状态失败`)
    console.error('Failed to update user status:', error)
  }
}

// 教师认证通过
const verifyTeacher = async () => {
  try {
    await userAPI.updateTeacherVerificationStatus(userId.value, { status: 'approved' })
    if (teacherInfo.value) {
      teacherInfo.value.verification_status = 'approved'
    }
    ElMessage.success('教师认证已通过')
  } catch (error) {
    ElMessage.error('更新教师认证状态失败')
    console.error('Failed to verify teacher:', error)
  }
}

// 拒绝教师认证
const rejectTeacher = async () => {
  try {
    await userAPI.updateTeacherVerificationStatus(userId.value, { status: 'rejected' })
    if (teacherInfo.value) {
      teacherInfo.value.verification_status = 'rejected'
    }
    ElMessage.success('已拒绝教师认证')
  } catch (error) {
    ElMessage.error('更新教师认证状态失败')
    console.error('Failed to reject teacher:', error)
  }
}

// 初始加载
onMounted(() => {
  getUserInfo()
})
</script>

<style scoped lang="scss">
.admin-user-detail {
  padding: 20px;

  .page-header {
    margin-bottom: 30px;
  }

  .page-header h2 {
    margin: 0 0 8px 0;
    color: #303133;
    font-size: 24px;
  }

  .subtitle {
    margin: 0;
    color: #909399;
    font-size: 14px;
  }

  .user-card {
    margin-bottom: 20px;
  }

  .user-info-container {
    padding: 20px 0;
  }

  .user-basic-info {
    display: flex;
    margin-bottom: 30px;

    .avatar-container {
      margin-right: 30px;
    }

    .basic-info-content {
      flex: 1;

      h3 {
        margin: 0 0 10px 0;
        font-size: 20px;
        color: #303133;
      }

      .role-tag {
        margin: 0 0 15px 0;
      }

      .info-item {
        margin-bottom: 10px;
        color: #606266;

        .label {
          font-weight: bold;
          margin-right: 10px;
          color: #303133;
        }
      }
    }
  }

  .user-detail-tabs {
    margin-top: 20px;
  }

  .detail-section {
    margin-bottom: 30px;

    h4 {
      margin: 0 0 15px 0;
      padding-bottom: 10px;
      border-bottom: 1px solid #e4e7ed;
      color: #303133;
      font-size: 16px;
    }

    .info-grid {
      display: grid;
      grid-template-columns: repeat(2, 1fr);
      gap: 15px;

      .info-item {
        color: #606266;

        .label {
          font-weight: bold;
          margin-right: 10px;
          color: #303133;
        }
      }

      .full-width {
        grid-column: 1 / -1;
      }
    }
  }

  .stats-container {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 20px;
    margin-bottom: 30px;

    .stat-card {
      background-color: #f5f7fa;
      padding: 20px;
      text-align: center;
      border-radius: 6px;

      .stat-value {
        font-size: 24px;
        font-weight: bold;
        color: #303133;
        margin-bottom: 5px;
      }

      .stat-label {
        color: #909399;
        font-size: 14px;
      }
    }
  }

  .avg-score-container {
    background-color: #f5f7fa;
    padding: 20px;
    border-radius: 6px;
    text-align: center;

    h4 {
      margin: 0 0 15px 0;
      color: #303133;
      font-size: 16px;
    }

    .avg-score-value {
      font-size: 48px;
      font-weight: bold;
      color: #4096ff;
    }
  }

  .placeholder-content {
    text-align: center;
    padding: 60px 20px;
    color: #909399;
  }

  .action-buttons {
    display: flex;
    gap: 10px;
    margin-top: 20px;
    justify-content: flex-end;
  }
}
</style>