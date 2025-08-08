<template>
  <div class="teacher-course-detail">
    <!-- 返回按钮 -->
    <div class="back-button">
      <el-button @click="goBack" icon="ArrowLeft">返回课程列表</el-button>
    </div>

    <div v-if="course" class="course-content">
      <!-- 课程基本信息 -->
      <el-card class="course-info-card">
        <div class="course-header">
          <div class="course-image">
            <img :src="course.cover" :alt="course.title" />
          </div>
          <div class="course-basic-info">
            <h1>{{ course.title }}</h1>
            <div class="course-meta">
              <el-tag :type="getStatusTagType(course.status)">
                {{ getStatusText(course.status) }}
              </el-tag>
              <span class="meta-item">价格: ¥{{ course.price }}</span>
              <span class="meta-item">学生数: {{ course.studentCount }}</span>
              <span class="meta-item">评分: {{ course.rating || '暂无' }}</span>
            </div>
            <p class="course-description">{{ course.description }}</p>
            <div class="course-actions">
              <el-button type="primary" @click="editCourse">编辑课程</el-button>
              <el-button @click="previewCourse">预览课程</el-button>
              <el-button 
                :type="course.status === 'published' ? 'warning' : 'success'"
                @click="toggleCourseStatus"
              >
                {{ course.status === 'published' ? '下架课程' : '发布课程' }}
              </el-button>
            </div>
          </div>
        </div>
      </el-card>

      <!-- 统计数据 -->
      <div class="stats-cards">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon">
              <el-icon><User /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ course.studentCount }}</h3>
              <p>已报名学生</p>
            </div>
          </div>
        </el-card>
        
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon">
              <el-icon><Money /></el-icon>
            </div>
            <div class="stat-info">
              <h3>¥{{ course.totalEarnings || 0 }}</h3>
              <p>总收入</p>
            </div>
          </div>
        </el-card>
        
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon">
              <el-icon><Star /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ course.rating || '暂无' }}</h3>
              <p>平均评分</p>
            </div>
          </div>
        </el-card>
        
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon">
              <el-icon><View /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ course.viewCount || 0 }}</h3>
              <p>浏览次数</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 详细信息标签页 -->
      <el-card class="detail-tabs">
        <el-tabs v-model="activeTab" type="border-card">
          <!-- 课程章节 -->
          <el-tab-pane label="课程章节" name="chapters">
            <div class="chapters-section">
              <div class="section-header">
                <h3>课程章节</h3>
                <el-button type="primary" @click="addChapter">添加章节</el-button>
              </div>
              
              <div class="chapters-list">
                <div 
                  v-for="(chapter, index) in course.chapters" 
                  :key="chapter.id"
                  class="chapter-item"
                >
                  <div class="chapter-header">
                    <span class="chapter-title">第{{ index + 1 }}章 {{ chapter.title }}</span>
                    <div class="chapter-actions">
                      <el-button size="small" @click="editChapter(chapter)">编辑</el-button>
                      <el-button size="small" type="danger" @click="deleteChapter(chapter.id)">删除</el-button>
                    </div>
                  </div>
                  <div class="lessons-list">
                    <div 
                      v-for="lesson in chapter.lessons" 
                      :key="lesson.id"
                      class="lesson-item"
                    >
                      <span class="lesson-title">{{ lesson.title }}</span>
                      <span class="lesson-duration">{{ lesson.duration }}分钟</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </el-tab-pane>

          <!-- 学生列表 -->
          <el-tab-pane label="学生列表" name="students">
            <div class="students-section">
              <div class="section-header">
                <h3>已报名学生 ({{ enrolledStudents.length }})</h3>
                <el-input
                  v-model="studentSearchKeyword"
                  placeholder="搜索学生"
                  style="width: 200px"
                  clearable
                >
                  <template #prefix>
                    <el-icon><Search /></el-icon>
                  </template>
                </el-input>
              </div>
              
              <el-table :data="filteredStudents" style="width: 100%">
                <el-table-column prop="name" label="姓名" width="120" />
                <el-table-column prop="email" label="邮箱" width="200" />
                <el-table-column prop="enrolledAt" label="报名时间" width="150" />
                <el-table-column prop="progress" label="学习进度" width="120">
                  <template #default="scope">
                    <el-progress :percentage="scope.row.progress" />
                  </template>
                </el-table-column>
                <el-table-column prop="lastActive" label="最后活跃" width="150" />
                <el-table-column label="操作" width="150">
                  <template #default="scope">
                    <el-button size="small" @click="viewStudentProgress(scope.row)">
                      查看详情
                    </el-button>
                  </template>
                </el-table-column>
              </el-table>
            </div>
          </el-tab-pane>

          <!-- 评价反馈 -->
          <el-tab-pane label="评价反馈" name="reviews">
            <div class="reviews-section">
              <div class="section-header">
                <h3>学生评价 ({{ reviews.length }})</h3>
                <div class="rating-summary">
                  <el-rate v-model="course.rating" disabled show-score />
                </div>
              </div>
              
              <div class="reviews-list">
                <div v-for="review in reviews" :key="review.id" class="review-item">
                  <div class="review-header">
                    <div class="student-info">
                      <img :src="review.student.avatar" :alt="review.student.name" class="student-avatar" />
                      <div>
                        <h4>{{ review.student.name }}</h4>
                        <el-rate v-model="review.rating" disabled size="small" />
                      </div>
                    </div>
                    <span class="review-date">{{ formatDate(review.createdAt) }}</span>
                  </div>
                  <p class="review-content">{{ review.content }}</p>
                </div>
              </div>
            </div>
          </el-tab-pane>

          <!-- 数据分析 -->
          <el-tab-pane label="数据分析" name="analytics">
            <div class="analytics-section">
              <h3>课程数据分析</h3>
              <div class="charts-container">
                <div class="chart-item">
                  <h4>学习进度分布</h4>
                  <div class="chart" id="progressChart"></div>
                </div>
                <div class="chart-item">
                  <h4>收入趋势</h4>
                  <div class="chart" id="earningsChart"></div>
                </div>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </el-card>
    </div>

    <!-- 加载状态 -->
    <div v-else class="loading-container">
      <el-skeleton :rows="10" animated />
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, User, Money, Star, View, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'

export default {
  name: 'TeacherCourseDetail',
  components: {
    ArrowLeft,
    User,
    Money,
    Star,
    View,
    Search
  },
  setup() {
    const route = useRoute()
    const router = useRouter()
    const activeTab = ref('chapters')
    const studentSearchKeyword = ref('')
    
    // 模拟课程数据
    const course = ref({
      id: route.params.id,
      title: '高中数学进阶课程',
      description: '这是一门针对高中生的数学进阶课程，涵盖微积分、线性代数等重要内容。',
      cover: '/images/course-math.jpg',
      price: 299,
      studentCount: 156,
      rating: 4.8,
      status: 'published',
      totalEarnings: 46644,
      viewCount: 2341,
      chapters: [
        {
          id: 1,
          title: '函数基础',
          lessons: [
            { id: 1, title: '函数的定义', duration: 45 },
            { id: 2, title: '函数的性质', duration: 50 },
            { id: 3, title: '复合函数', duration: 40 }
          ]
        },
        {
          id: 2,
          title: '导数与微分',
          lessons: [
            { id: 4, title: '导数的概念', duration: 55 },
            { id: 5, title: '求导法则', duration: 60 }
          ]
        }
      ]
    })
    
    // 模拟学生数据
    const enrolledStudents = ref([
      {
        id: 1,
        name: '张小明',
        email: 'zhangxm@example.com',
        enrolledAt: '2024-01-10',
        progress: 75,
        lastActive: '2024-01-15'
      },
      {
        id: 2,
        name: '李小红',
        email: 'lixh@example.com',
        enrolledAt: '2024-01-12',
        progress: 60,
        lastActive: '2024-01-14'
      }
    ])
    
    // 模拟评价数据
    const reviews = ref([
      {
        id: 1,
        student: {
          name: '张小明',
          avatar: '/images/avatar1.jpg'
        },
        rating: 5,
        content: '老师讲解得很清楚，课程内容丰富，受益匪浅！',
        createdAt: '2024-01-14'
      }
    ])
    
    // 计算属性
    const filteredStudents = computed(() => {
      if (!studentSearchKeyword.value) return enrolledStudents.value
      return enrolledStudents.value.filter(student =>
        student.name.includes(studentSearchKeyword.value) ||
        student.email.includes(studentSearchKeyword.value)
      )
    })
    
    // 方法
    const goBack = () => {
      router.push('/teacher/courses')
    }
    
    const getStatusTagType = (status) => {
      const typeMap = {
        draft: 'info',
        published: 'success',
        offline: 'warning'
      }
      return typeMap[status] || 'info'
    }
    
    const getStatusText = (status) => {
      const textMap = {
        draft: '草稿',
        published: '已发布',
        offline: '已下架'
      }
      return textMap[status] || '未知'
    }
    
    const editCourse = () => {
      router.push(`/teacher/courses/${course.value.id}/edit`)
    }
    
    const previewCourse = () => {
      window.open(`/courses/${course.value.id}`, '_blank')
    }
    
    const toggleCourseStatus = async () => {
      try {
        await ElMessageBox.confirm(
          course.value.status === 'published' ? '确定要下架此课程吗？' : '确定要发布此课程吗？',
          '确认操作',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'warning'
          }
        )
        
        course.value.status = course.value.status === 'published' ? 'offline' : 'published'
        ElMessage.success(course.value.status === 'published' ? '课程已发布' : '课程已下架')
      } catch {
        // 用户取消
      }
    }
    
    const addChapter = () => {
      // 添加章节逻辑
      ElMessage.info('添加章节功能开发中')
    }
    
    const editChapter = (chapter) => {
      // 编辑章节逻辑
      ElMessage.info('编辑章节功能开发中')
    }
    
    const deleteChapter = async (chapterId) => {
      try {
        await ElMessageBox.confirm('确定要删除此章节吗？', '确认删除', {
          confirmButtonText: '删除',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        // 删除章节逻辑
        ElMessage.success('章节已删除')
      } catch {
        // 用户取消
      }
    }
    
    const viewStudentProgress = (student) => {
      router.push(`/teacher/students/${student.id}`)
    }
    
    const formatDate = (dateStr) => {
      return new Date(dateStr).toLocaleDateString()
    }
    
    onMounted(() => {
      // 初始化图表
      console.log('初始化课程详情页面')
    })
    
    return {
      course,
      activeTab,
      studentSearchKeyword,
      enrolledStudents,
      reviews,
      filteredStudents,
      goBack,
      getStatusTagType,
      getStatusText,
      editCourse,
      previewCourse,
      toggleCourseStatus,
      addChapter,
      editChapter,
      deleteChapter,
      viewStudentProgress,
      formatDate
    }
  }
}
</script>

<style scoped>
.teacher-course-detail {
  padding: 20px;
}

.back-button {
  margin-bottom: 20px;
}

.course-info-card {
  margin-bottom: 20px;
}

.course-header {
  display: flex;
  gap: 20px;
}

.course-image {
  flex-shrink: 0;
}

.course-image img {
  width: 200px;
  height: 120px;
  object-fit: cover;
  border-radius: 8px;
}

.course-basic-info {
  flex: 1;
}

.course-basic-info h1 {
  margin: 0 0 15px 0;
  color: #303133;
  font-size: 24px;
}

.course-meta {
  display: flex;
  align-items: center;
  gap: 15px;
  margin-bottom: 15px;
}

.meta-item {
  color: #606266;
  font-size: 14px;
}

.course-description {
  color: #606266;
  line-height: 1.6;
  margin-bottom: 20px;
}

.course-actions {
  display: flex;
  gap: 10px;
}

.stats-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-bottom: 20px;
}

.stat-card {
  text-align: center;
}

.stat-content {
  display: flex;
  align-items: center;
  gap: 15px;
}

.stat-icon {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: #F0F9FF;
  color: #409EFF;
}

.stat-info h3 {
  margin: 0 0 5px 0;
  font-size: 24px;
  color: #303133;
}

.stat-info p {
  margin: 0;
  color: #909399;
  font-size: 14px;
}

.detail-tabs {
  margin-bottom: 20px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.section-header h3 {
  margin: 0;
  color: #303133;
}

.chapters-list {
  space-y: 15px;
}

.chapter-item {
  border: 1px solid #EBEEF5;
  border-radius: 8px;
  padding: 15px;
  margin-bottom: 15px;
}

.chapter-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.chapter-title {
  font-weight: 600;
  color: #303133;
}

.chapter-actions {
  display: flex;
  gap: 10px;
}

.lessons-list {
  margin-left: 20px;
}

.lesson-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid #F2F6FC;
}

.lesson-item:last-child {
  border-bottom: none;
}

.lesson-title {
  color: #606266;
}

.lesson-duration {
  color: #909399;
  font-size: 12px;
}

.rating-summary {
  display: flex;
  align-items: center;
  gap: 10px;
}

.reviews-list {
  space-y: 15px;
}

.review-item {
  border: 1px solid #EBEEF5;
  border-radius: 8px;
  padding: 15px;
  margin-bottom: 15px;
}

.review-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.student-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.student-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  object-fit: cover;
}

.student-info h4 {
  margin: 0 0 5px 0;
  color: #303133;
  font-size: 14px;
}

.review-date {
  color: #909399;
  font-size: 12px;
}

.review-content {
  color: #606266;
  line-height: 1.6;
  margin: 0;
}

.charts-container {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}

.chart-item h4 {
  margin: 0 0 15px 0;
  color: #303133;
}

.chart {
  height: 300px;
  background: #F5F7FA;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #909399;
}

.loading-container {
  padding: 40px;
}

@media (max-width: 768px) {
  .course-header {
    flex-direction: column;
  }
  
  .course-image img {
    width: 100%;
    max-width: 300px;
  }
  
  .stats-cards {
    grid-template-columns: 1fr;
  }
  
  .charts-container {
    grid-template-columns: 1fr;
  }
  
  .course-actions {
    flex-wrap: wrap;
  }
}
</style> 