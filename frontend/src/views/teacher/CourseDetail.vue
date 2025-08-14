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

    <!-- 加载状态 -->
    <div v-if="loading" class="loading-container">
      <el-skeleton :rows="5" animated />
    </div>

    <div v-else-if="course" class="course-content">
      <!-- 课程基本信息 -->
      <CourseBasicInfo
        :course="course"
        @edit="editCourse"
        @preview="previewCourse"
        @toggle-status="toggleCourseStatus"
      />

      <!-- 统计数据 -->
      <CourseStats :stats="stats" />

      <!-- 详细信息标签页 -->
      <el-card class="detail-tabs">
        <el-tabs v-model="activeTab" type="border-card">
          <!-- 课程章节 -->
          <el-tab-pane label="课程章节" name="chapters">
            <Suspense>
              <template #default>
                <ChapterList
                  :chapters="course.chapters"
                  @add-chapter="addChapter"
                  @edit-chapter="editChapter"
                  @delete-chapter="deleteChapter"
                />
              </template>
              <template #fallback>
                <el-skeleton :rows="3" animated />
              </template>
            </Suspense>
          </el-tab-pane>

          <!-- 学生列表 -->
          <el-tab-pane label="学生列表" name="students">
            <Suspense>
              <template #default>
                <StudentList
                  :students="students"
                  @view-progress="viewStudentProgress"
                />
              </template>
              <template #fallback>
                <el-skeleton :rows="3" animated />
              </template>
            </Suspense>
          </el-tab-pane>

          <!-- 评价反馈 -->
          <el-tab-pane label="评价反馈" name="reviews">
            <Suspense>
              <template #default>
                <ReviewList 
                  :reviews="reviews" 
                  :course-id="courseId"
                  @refresh="loadCourseReviews"
                />
              </template>
              <template #fallback>
                <el-skeleton :rows="3" animated />
              </template>
            </Suspense>
          </el-tab-pane>

          <!-- 数据分析 -->
          <el-tab-pane label="数据分析" name="analytics">
            <Suspense>
              <template #default>
                <CourseAnalytics
                  :progress-data="progressData"
                  :earnings-data="earningsData"
                  @refresh="refreshData"
                />
              </template>
              <template #fallback>
                <el-skeleton :rows="3" animated />
              </template>
            </Suspense>
          </el-tab-pane>
        </el-tabs>
      </el-card>
    </div>

    <!-- 章节编辑对话框 -->
    <ChapterEditDialog
      v-model="showChapterDialog"
      :chapter="editingChapter"
      @save="saveChapter"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, defineAsyncComponent } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, User, Money, Star, View } from '@element-plus/icons-vue'
import { courseAPI } from '@/api/course'
import { commentAPI } from '@/api/comment'
import type { Chapter as ApiChapter, Student as ApiStudent } from '@/api/course'
import type { Comment as ApiComment } from '@/api/comment'

// 基础组件
import CourseBasicInfo from '@/components/Teacher/Course/CourseBasicInfo.vue'
import CourseStats from '@/components/Teacher/Course/CourseStats.vue'

// 异步组件 - 分块加载
const ChapterList = defineAsyncComponent(() => 
  import('@/components/Teacher/Course/ChapterList.vue')
)
const StudentList = defineAsyncComponent(() => 
  import('@/components/Teacher/Course/StudentList.vue')
)
const ReviewList = defineAsyncComponent(() => 
  import('@/components/Teacher/Course/ReviewList.vue')
)
const CourseAnalytics = defineAsyncComponent(() => 
  import('@/components/Teacher/Course/CourseAnalytics.vue')
)
const ChapterEditDialog = defineAsyncComponent(() => 
  import('@/components/Teacher/Course/ChapterEditDialog.vue')
)

// 类型定义
interface Course {
  id: number
  title: string
  description: string
  cover: string
  price: number
  studentCount: number
  rating: number | null
  status: 'draft' | 'published' | 'offline'
  chapters: Chapter[]
  totalEarnings: number
  viewCount: number
}

interface Chapter {
  id: number
  title: string
  description?: string
  lessons?: Lesson[]
  videoCount?: number
  duration?: string
  order?: number
}

interface Lesson {
  id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  order?: number
}

interface Student {
  id: number
  name: string
  email: string
  avatar?: string
  enrollmentDate: string
  progress: number
  phone?: string
  grade?: string
}

interface Review {
  id: number
  name: string
  avatar?: string
  rating: number
  content: string
  createdAt: string
}

// 路由和状态
const route = useRoute()
const router = useRouter()
const courseId = computed(() => Number(route.params.id))

const loading = ref(false)
const error = ref('')
const course = ref<Course | null>(null)
const activeTab = ref('chapters')

// 组件数据
const students = ref<Student[]>([])
const reviews = ref<Review[]>([])
const progressData = ref([])
const earningsData = ref([])

// 对话框状态
const showChapterDialog = ref(false)
const editingChapter = ref<Chapter | null>(null)

// 计算属性
const stats = computed(() => ({
  studentCount: course.value?.studentCount || 0,
  totalEarnings: course.value?.totalEarnings || 0,
  averageRating: course.value?.rating || null,
  viewCount: course.value?.viewCount || 0
}))

// 生命周期
onMounted(() => {
  loadCourseData()
})

// 方法
const loadCourseData = async () => {
  loading.value = true
  error.value = ''
  
  try {
    // 获取课程基本信息
    const courseResponse = await courseAPI.getCourseDetail(courseId.value)
    const courseData = courseResponse.data
    
    course.value = {
      id: courseData.id,
      title: courseData.title,
      description: courseData.description || '',
      cover: courseData.cover_image || '',
      price: courseData.price || 0,
      studentCount: courseData.student_count || 0,
      rating: courseData.rating || null,
      status: courseData.status as 'draft' | 'published' | 'offline',
      totalEarnings: courseData.total_earnings || 0,
      viewCount: courseData.view_count || 0,
      chapters: []
    }

    // 获取课程章节
    await loadCourseChapters()

    // 获取课程学生
    await loadCourseStudents()

    // 获取课程评价
    await loadCourseReviews()

    // 更新图表数据
    updateChartData()
    
  } catch (err) {
    error.value = '加载课程数据失败，请稍后重试'
    console.error('Failed to load course data:', err)
  } finally {
    loading.value = false
  }
}

// 加载课程章节
const loadCourseChapters = async () => {
  try {
    const chaptersResponse = await courseAPI.getCourseChapters(courseId.value)
    const apiChapters: any[] = chaptersResponse.data
    
    course.value!.chapters = apiChapters.map(chapter => ({
      id: chapter.id,
      title: chapter.title,
      description: chapter.description || '',
      lessons: chapter.lessons?.map((lesson: any) => ({
        id: lesson.id,
        title: lesson.title,
        description: lesson.description || '',
        duration: lesson.duration || 0,
        video_url: lesson.video_url || '',
        order: lesson.sort_order || 0,
        is_free: lesson.is_free || false
      })) || [],
      videoCount: chapter.lessons?.length || 0,
      duration: formatDuration(chapter.lessons?.reduce((total: number, lesson: any) => total + (lesson.duration || 0), 0) || 0),
      order: chapter.sort_order || 0
    }))
  } catch (error) {
    console.error('加载课程章节失败:', error)
    ElMessage.error('加载课程章节失败')
  }
}

// 加载课程学生
const loadCourseStudents = async () => {
  try {
    const studentsResponse = await courseAPI.getCourseStudents(courseId.value)
    const apiStudents: ApiStudent[] = studentsResponse.data.list
    
    students.value = apiStudents.map(student => ({
      id: student.id,
      name: student.name || student.user_name || '未知学生',
      email: student.email || '',
      avatar: student.avatar || student.user_avatar || '',
      enrollmentDate: student.created_at || new Date().toISOString(),
      progress: student.progress || 0,
      phone: student.phone || '',
      grade: student.grade || ''
    }))
  } catch (error) {
    console.error('加载课程学生失败:', error)
    ElMessage.error('加载课程学生失败')
  }
}

// 加载课程评价（包含回复）
const loadCourseReviews = async () => {
  try {
    const reviewsResponse = await commentAPI.getCourseCommentsWithReplies(courseId.value, {
      page: 1,
      pageSize: 100
    })
    
    const apiComments: ApiComment[] = reviewsResponse.data.list
    reviews.value = apiComments.map(comment => ({
      id: comment.id,
      name: comment.user_name || '匿名用户',
      avatar: comment.user_avatar || '',
      rating: comment.rating || 0,
      content: comment.content || '',
      createdAt: comment.created_at || new Date().toISOString(),
      replies: comment.replies || [],
      course_id: comment.course_id
    }))
  } catch (error) {
    console.error('加载课程评价失败:', error)
    ElMessage.error('加载课程评价失败')
  }
}

// 格式化时长（秒转可读格式）
const formatDuration = (seconds: number): string => {
  if (!seconds || seconds <= 0) return '0分钟'
  
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  
  if (hours > 0) {
    return `${hours}小时${minutes > 0 ? minutes + '分钟' : ''}`
  } else {
    return `${minutes}分钟`
  }
}

const updateChartData = () => {
  // 这里可以根据实际数据计算学习进度分布
  const totalStudents = students.value.length
  const completedStudents = students.value.filter(s => s.progress >= 100).length
  const inProgressStudents = students.value.filter(s => s.progress > 0 && s.progress < 100).length
  const notStartedStudents = students.value.filter(s => s.progress === 0).length

  progressData.value = [
    { name: '已完成', value: totalStudents > 0 ? Math.round((completedStudents / totalStudents) * 100) : 0 },
    { name: '进行中', value: totalStudents > 0 ? Math.round((inProgressStudents / totalStudents) * 100) : 0 },
    { name: '未开始', value: totalStudents > 0 ? Math.round((notStartedStudents / totalStudents) * 100) : 0 }
  ]

  // 收入数据暂时使用模拟数据，后续可以从API获取
  earningsData.value = [
    { name: '1月', value: 50000 },
    { name: '2月', value: 75000 },
    { name: '3月', value: 120000 },
    { name: '4月', value: 150000 },
    { name: '5月', value: 180000 }
  ]
}

const refreshData = async () => {
  await loadCourseData()
  ElMessage.success('数据已刷新')
}

const goBack = () => {
  router.push('/teacher/courses')
}

const editCourse = () => {
  router.push(`/teacher/courses/${courseId.value}/edit`)
}

const previewCourse = () => {
  window.open(`/courses/${courseId.value}`, '_blank')
}

const toggleCourseStatus = async () => {
  if (!course.value) return
  
  const newStatus = course.value.status === 'published' ? 'offline' : 'published'
  const actionText = newStatus === 'published' ? '发布' : '下架'
  
  try {
    await ElMessageBox.confirm(
      `确定要${actionText}该课程吗？`,
      '确认操作',
      { type: 'warning' }
    )
    
    // 模拟API调用
    course.value.status = newStatus
    ElMessage.success(`${actionText}成功`)
    
  } catch {
    // 用户取消
  }
}

const addChapter = () => {
  editingChapter.value = null
  showChapterDialog.value = true
}

const editChapter = (chapter: Chapter) => {
  editingChapter.value = chapter
  showChapterDialog.value = true
}

const deleteChapter = async (chapterId: number) => {
  try {
    await ElMessageBox.confirm('确定要删除该章节吗？', '确认删除', {
      type: 'warning'
    })
    
    await courseAPI.deleteChapter(courseId.value, chapterId)
    await loadCourseChapters()
    ElMessage.success('删除成功')
    
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除章节失败:', error)
      ElMessage.error('删除章节失败，请重试')
    }
  }
}

const saveChapter = async (chapter: Chapter) => {
  if (!course.value) return
  
  try {
    if (chapter.id) {
      // 编辑现有章节
      await courseAPI.updateChapter({
        id: chapter.id,
        course_id: courseId.value,
        title: chapter.title,
        description: chapter.description || '',
        sort_order: chapter.order || 0
      })
      ElMessage.success('章节更新成功')
    } else {
      // 添加新章节
      await courseAPI.createChapter({
        course_id: courseId.value,
        title: chapter.title,
        description: chapter.description || '',
        sort_order: chapter.order || 0
      })
      ElMessage.success('章节创建成功')
    }
    
    // 重新加载章节数据
    await loadCourseChapters()
    showChapterDialog.value = false
  } catch (error) {
    console.error('保存章节失败:', error)
    ElMessage.error('保存章节失败，请重试')
  }
}

const viewStudentProgress = (student: Student) => {
  ElMessage.info(`查看 ${student.name} 的学习详情`)
}
</script>

<style scoped>
.teacher-course-detail {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
}

.back-button {
  margin-bottom: 20px;
}

.loading-container {
  display: flex;
  justify-content: center;
  padding: 40px;
}

.error-message {
  margin-bottom: 20px;
}

.course-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.detail-tabs {
  margin-top: 20px;
}

@media (max-width: 768px) {
  .teacher-course-detail {
    padding: 10px;
  }
}
</style>