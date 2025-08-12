<template>
  <div class="teacher-course-detail">
    <!-- 返回按钮 -->
    <div class="back-button">
      <el-button @click="goBack" icon="ArrowLeft">返回课程列表</el-button>
    </div>

    <!-- 错误提示 -->
    <div v-if="error" class="error-message">
      <el-alert :message="error" type="error" show-icon closable />
    </div>

    <div v-if="!loading" class="course-content">
      <!-- 添加调试信息展示 -->
      <div v-if="debugInfo" class="debug-info">
        <el-card>
          <h3>调试信息</h3>
          <pre>{{ debugInfo }}</pre>
        </el-card>
      </div>

      <!-- 课程基本信息 -->
      <el-card v-if="course" class="course-info-card">
        <div class="course-header">
          <div class="course-image">
            <img :src="course.cover" :alt="course.title" />          </div>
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
      <div v-if="course" class="stats-cards">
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
      <el-card v-if="course" class="detail-tabs">
        <el-tabs v-model="activeTab" type="border-card">
          <!-- 课程章节 -->
          <el-tab-pane label="课程章节" name="chapters">
            <div class="chapters-section">
              <div class="section-header">
                <h3>课程章节</h3>
                <el-button type="primary" @click="addChapter">添加章节</el-button>
              </div>
              
              <div class="chapters-list" v-if="course.chapters && course.chapters.length > 0">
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
              <div v-else class="empty-state">
                <p>暂无章节，请点击添加章节按钮创建</p>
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
              
              <div class="reviews-list" v-if="reviews.length > 0">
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
              <div v-else class="empty-state">
                <p>暂无学生评价</p>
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
                  <div ref="progressChartRef" class="chart"></div>
                </div>
                <div class="chart-item">
                  <h4>收入趋势</h4>
                  <div ref="earningsChartRef" class="chart"></div>
                </div>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </el-card>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading" class="loading-container">
      <el-skeleton :rows="10" animated />
    </div>
    </div>  
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, User, Money, Star, View, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, ElAlert } from 'element-plus'
import { courseAPI } from '@/api/course'
import { enrollmentAPI } from '@/api/enrollment'
import * as echarts from 'echarts'


// 定义类型
interface Course {
  id: number
  title: string
  description: string
  cover: string
  price: number
  studentCount: number
  rating: number | null
  status: string
  totalEarnings: number | null
  viewCount: number | null
  chapters: Array<{
    id: number
    title: string
    lessons: Array<{
      id: number
      title: string
      duration: number
    }>
  }>
}

interface Student {
  id: number
  name: string
  email: string
  enrolledAt: string
  progress: number
  lastActive: string
}

interface Review {
  id: number
  student: {
    name: string
    avatar: string
  }
  rating: number
  content: string
  createdAt: string
}

// 初始化变量
const route = useRoute()
const router = useRouter()
const activeTab = ref('chapters')
const studentSearchKeyword = ref('')
const course = ref<Course | null>(null)
const enrolledStudents = ref<Student[]>([])
const reviews = ref<Review[]>([])
const loading = ref(true)
const error = ref<string | null>(null)
const debugInfo = ref<string | null>(null)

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

const getStatusTagType = (status: string) => {
  const typeMap = {
    draft: 'info',
    published: 'success',
    offline: 'warning'
  }
  return typeMap[status] || 'info'
}

const getStatusText = (status: string) => {
  const textMap = {
    draft: '草稿',
    published: '已发布',
    offline: '已下架'
  }
  return textMap[status] || '未知'
}

const editCourse = () => {
  if (course.value) {
    router.push(`/teacher/courses/${course.value.id}/edit`)
  }
}

const previewCourse = () => {
  if (course.value) {
    window.open(`/courses/${course.value.id}`, '_blank')
  }
}

const toggleCourseStatus = async () => {
  if (!course.value) return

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

    // 调用API切换课程状态
    const newStatus = course.value.status === 'published' ? 'offline' : 'published'
    if (course.value.status === 'published') {
      await courseAPI.unpublishCourse(course.value.id)
      ElMessage.success('课程已下架') 
    } else {
      await courseAPI.publishCourse(course.value.id)
      ElMessage.success('课程已发布')
    }
    course.value.status = newStatus
  } catch {
    // 用户取消
  }
}




const deleteChapter = async (chapterId: number) => {
  try {
    await ElMessageBox.confirm('确定要删除此章节吗？', '确认删除', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning'
    })

    // 更新本地数据
    if (course.value) {
      // 调用API删除章节
      await courseAPI.deleteChapter(course.value.id, chapterId)
      course.value.chapters = course.value.chapters.filter(chapter => chapter.id !== chapterId)
    }
    ElMessage.success('章节已删除')
  } catch {
    // 用户取消
  }
}

const viewStudentProgress = (student: Student) => {
  router.push(`/teacher/students/${student.id}`)
}

const formatDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleDateString()
}

// 图表相关变量
const progressChartRef = ref<HTMLDivElement | null>(null)
const earningsChartRef = ref<HTMLDivElement | null>(null)
const progressChart = ref<echarts.ECharts | null>(null)
const earningsChart = ref<echarts.ECharts | null>(null)

// 模拟数据 - 实际项目中应从API获取
const progressData = [
  { name: '0-20%', value: 15 },
  { name: '20-40%', value: 25 },
  { name: '40-60%', value: 30 },
  { name: '60-80%', value: 20 },
  { name: '80-100%', value: 10 }
]

const earningsData = [
  { month: '1月', revenue: 12000 },
  { month: '2月', revenue: 15000 },
  { month: '3月', revenue: 18000 },
  { month: '4月', revenue: 16000 },
  { month: '5月', revenue: 22000 },
  { month: '6月', revenue: 25000 }
]

// 初始化图表
const initCharts = () => {
  // 学习进度分布图表
  if (progressChartRef.value) {
    progressChart.value = echarts.init(progressChartRef.value)
    progressChart.value.setOption({
      tooltip: {
        trigger: 'item'
      },
      legend: {
        top: '5%',
        left: 'center'
      },
      series: [
        {
          name: '学习进度',
          type: 'pie',
          radius: ['40%', '70%'],
          avoidLabelOverlap: false,
          itemStyle: {
            borderRadius: 10,
            borderColor: '#fff',
            borderWidth: 2
          },
          label: {
            show: false,
            position: 'center'
          },
          emphasis: {
            label: {
              show: true,
              fontSize: '18',
              fontWeight: 'bold'
            }
          },
          labelLine: {
            show: false
          },
          data: progressData
        }
      ]
    })
  }

  // 收入趋势图表
  if (earningsChartRef.value) {
    earningsChart.value = echarts.init(earningsChartRef.value)
    earningsChart.value.setOption({
      tooltip: {
        trigger: 'axis'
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
          data: earningsData.map(item => item.month),
          axisTick: {
            alignWithLabel: true
          }
        }
      ],
      yAxis: [
        {
          type: 'value'
        }
      ],
      series: [
        {
          name: '收入',
          type: 'bar',
          barWidth: '60%',
          data: earningsData.map(item => item.revenue)
        }
      ]
    })
  }
}

// 窗口大小改变时重绘图表
const handleResize = () => {
  if (progressChart.value) progressChart.value.resize()
  if (earningsChart.value) earningsChart.value.resize()
}

// 加载数据
const loadCourseData = async () => {
  loading.value = true
  error.value = null
  debugInfo.value = null
  try {
    const courseId = Number(route.params.id)
    if (isNaN(courseId)) {
      throw new Error('无效的课程ID')
    }

    // 添加调试日志
    console.log('加载课程数据，课程ID:', courseId)
    debugInfo.value = `加载课程数据，课程ID: ${courseId}`

    // 并行加载数据
    const [courseRes, studentsRes, reviewsRes] = await Promise.all([
      courseAPI.getCourseDetail(courseId),
      courseAPI.getCourseStudents(courseId),
      courseAPI.getCourseReviews(courseId)
    ])

    // 添加调试日志查看API响应
    console.log('课程详情API响应:', courseRes)
    console.log('学生列表API响应:', studentsRes)
    console.log('章节数据:', courseRes.data.chapters)
    debugInfo.value += `\n课程详情API响应: ${JSON.stringify(courseRes.data)}\n学生列表API响应: ${JSON.stringify(studentsRes.data)}\n章节数据: ${JSON.stringify(courseRes.data.chapters)}`

    // 处理课程数据
    course.value = {
      id: courseRes.data.id,
      title: courseRes.data.title,
      description: courseRes.data.description,
      cover: courseRes.data.cover_image,
      price: courseRes.data.price,
      studentCount: courseRes.data.student_count || 0,
      rating: courseRes.data.rating || null,
      status: courseRes.data.status,
      totalEarnings: courseRes.data.total_earnings || null,
      viewCount: courseRes.data.view_count || null,
      chapters: courseRes.data.chapters || []
    }

    // 处理学生数据
    // 修正：API返回的是包含list的对象，需要正确提取
    enrolledStudents.value = studentsRes.data?.list || []
    // 转换学生数据结构以匹配模板需求
    enrolledStudents.value = enrolledStudents.value.map(student => ({
      id: student.user_id,
      name: student.user?.name || '未知',
      email: student.user?.email || '未知',
      enrolledAt: student.created_at || '',
      progress: student.progress || 0,
      lastActive: student.updated_at || ''
    }))

    console.log('处理后的学生数据:', enrolledStudents.value)
    console.log('处理后的章节数据:', course.value.chapters)
    debugInfo.value += `\n处理后的学生数据: ${JSON.stringify(enrolledStudents.value)}\n处理后的章节数据: ${JSON.stringify(course.value.chapters)}`

    // 处理评价数据
    reviews.value = reviewsRes.data || []

    // 延迟初始化图表，确保DOM已经渲染
    nextTick(() => {
      initCharts()
      window.addEventListener('resize', handleResize)
    })

  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载课程数据失败'
    ElMessage.error(error.value)
    console.error('加载课程数据失败:', err)
    debugInfo.value += `\n加载课程数据失败: ${err instanceof Error ? err.message : '未知错误'}`
  } finally {
    loading.value = false
    console.log('加载完成，loading:', loading.value)
    debugInfo.value += `\n加载完成，loading: ${loading.value}`
  }
}

// 章节管理功能
const addChapter = async () => {
  if (!course.value) return

  try {
    const result = await ElMessageBox.prompt('请输入章节标题', '添加章节', {
      confirmButtonText: '确定',
      cancelButtonText: '取消'
    })

    const newChapter = await courseAPI.createChapter({
      course_id: course.value.id,
      title: result.value,
      sort_order: course.value.chapters.length + 1
    })

    if (course.value.chapters) {
      course.value.chapters.push({
        id: newChapter.data.id,
        title: newChapter.data.title,
        lessons: []
      })
    }
    ElMessage.success('章节添加成功')
  } catch (error) {
    // 用户取消或添加失败
  }
}

const editChapter = async (chapter: any) => {
  try {
    const result = await ElMessageBox.prompt('编辑章节标题', '编辑章节', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputValue: chapter.title
    })

    await courseAPI.updateChapter({
      id: chapter.id,
      course_id: course.value?.id || 0,
      title: result.value
    })

    chapter.title = result.value
    ElMessage.success('章节编辑成功')
  } catch (error) {
    // 用户取消或编辑失败
  }
}


// 初始化
onMounted(() => {
  loadCourseData()
})

// 导出变量
defineExpose({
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
})
</script>

<style scoped>
.teacher-course-detail {
  padding: 20px;
}

.back-button {
  margin-bottom: 20px;
}

.error-message {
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
  flex-wrap: wrap;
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
  flex-wrap: wrap;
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

.empty-state {
  text-align: center;
  padding: 40px 0;
  color: #909399;
  background-color: #F5F7FA;
  border-radius: 8px;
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