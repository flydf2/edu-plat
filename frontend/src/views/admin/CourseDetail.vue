<template>
  <div class="admin-course-detail">
    <div class="page-header">
      <h2>课程详情</h2>
      <div class="actions">
        <el-button type="primary" @click="editCourse">编辑课程</el-button>
        <el-button :type="course.status === 'published' ? 'warning' : 'success'"
                  @click="togglePublishStatus">
          {{ course.status === 'published' ? '下架课程' : '发布课程' }}
        </el-button>
      </div>
    </div>

    <el-card v-if="loading" class="loading-card">
      <el-skeleton active :rows="10" />
    </el-card>

    <el-card v-else-if="error" class="error-card">
      <div class="error-content">
        <el-icon size="48" color="#F56C6C"><WarningFilled /></el-icon>
        <p>{{ error }}</p>
        <el-button type="primary" @click="fetchCourseDetail">重新加载</el-button>
      </div>
    </el-card>

    <template v-else>
      <!-- 课程基本信息 -->
      <el-card class="course-info-card">
        <div class="course-header">
          <img :src="course.cover_image" alt="课程封面" class="course-cover" />
          <div class="course-basic-info">
            <h3 class="course-title">{{ course.title }}</h3>
            <div class="course-meta">
              <span class="teacher-name">教师: {{ teacherName }}</span>
              <span class="course-price" v-if="course.price > 0">¥{{ course.price }}</span>
              <span class="course-price free" v-else>免费</span>
              <span class="course-status" :class="course.status === 'published' ? 'published' : 'draft'">{{ course.status === 'published' ? '已发布' : '草稿' }}</span>
            </div>
            <p class="course-description">{{ course.description }}</p>
          </div>
        </div>

        <div class="course-stats">
          <div class="stat-item">
            <span class="stat-label">学生数</span>
            <span class="stat-value">{{ course.student_count || 0 }}</span>
          </div>
          <div class="stat-item">
            <span class="stat-label">评分</span>
            <span class="stat-value">{{ course.rating || 0 }} <i class="el-icon-star"></i></span>
          </div>
          <div class="stat-item">
            <span class="stat-label">创建时间</span>
            <span class="stat-value">{{ formatDate(course.created_at) }}</span>
          </div>
          <div class="stat-item">
            <span class="stat-label">更新时间</span>
            <span class="stat-value">{{ formatDate(course.updated_at) }}</span>
          </div>
        </div>

        <div class="course-tags">
          <el-tag v-for="tag in course.tags" :key="tag" size="small">{{ tag }}</el-tag>
        </div>
      </el-card>

      <!-- 课程章节信息 -->
      <el-card class="mt-4" v-if="chapters.length > 0">
        <template #header>
          <div class="card-header">
            <span>课程章节</span>
            <el-button type="primary" size="small" @click="addChapter">添加章节</el-button>
          </div>
        </template>

        <el-accordion v-model="activeChapter" class="chapter-accordion">
          <el-accordion-item
            v-for="chapter in chapters"
            :key="chapter.id"
            :title="`${chapter.sort_order}. ${chapter.title}`"
          >
            <div class="chapter-actions">
              <el-button type="primary" size="small" @click="editChapter(chapter)">编辑</el-button>
              <el-button type="danger" size="small" @click="deleteChapter(chapter)">删除</el-button>
              <el-button type="success" size="small" @click="addLesson(chapter.id)">添加课时</el-button>
            </div>

            <el-table :data="chapter.lessons || []" style="width: 100%; margin-top: 10px;">
              <el-table-column prop="sort_order" label="序号" width="80" />
              <el-table-column prop="title" label="课时名称" width="300" />
              <el-table-column prop="duration" label="时长(分钟)" width="100" />
              <el-table-column prop="created_at" label="创建时间" width="180" :formatter="formatDate" />
              <el-table-column label="操作" width="150">
                <template #default="scope">
                  <el-button size="small" @click="editLesson(scope.row)">编辑</el-button>
                  <el-button size="small" type="danger" @click="deleteLesson(chapter.id, scope.row.id)">删除</el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-accordion-item>
        </el-accordion>
      </el-card>

      <el-card class="mt-4" v-else>
        <div class="no-chapters">
          <el-icon size="48" color="#C0C4CC"><Document /></el-icon>
          <p>该课程暂无章节</p>
          <el-button type="primary" @click="addChapter">添加章节</el-button>
        </div>
      </el-card>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { WarningFilled, Document } from '@element-plus/icons-vue'
// 创建本地类型定义，因为@/api/course和@/api/user模块无法正常导入类型
interface Course {
  id: number
  ID: number
  title: string
  description: string
  price: number
  original_price: number
  teacher_id: number
  cover_image: string
  status: string
  category_id: number
  tags: string[]
  created_at: string
  updated_at: string
  student_count?: number
  rating?: number
  detail?: string
  duration: number
  end_date: string
  level: string
  start_date: string
  CreatedAt: string
  DeletedAt: string
  UpdatedAt: string
  deleted_at: string
}

interface Chapter {
  id: number
  course_id: number
  title: string
  description: string
  sort_order: number
  level: string
  created_at: string
  updated_at: string
  lessons?: Lesson[]
}

interface Lesson {
  id: number
  chapter_id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  document_url?: string
  content?: string
  type: 'video' | 'document' | 'quiz'
  is_free: boolean
  sort_order: number
  created_at: string
  updated_at: string
}

interface TeacherInfo {
  id: number
  user_id: number
  real_name: string
  avatar_url?: string
  education: string
  major: string
  university: string
  experience_years: number
  subjects: string[]
  certificate_urls: string[]
  introduction: string
  hourly_rate: number
  location: string
  verification_status: string
  rating: number
  total_students: number
  total_hours: number
  created_at: string
  updated_at: string
}

// 使用模拟数据服务
import { adminCourseDetailMockAPI } from '@/api/mock/admin-course-detail-mock'

// 路由和路由参数
const route = useRoute()
const router = useRouter()
const courseId = Number(route.params.id)

// 响应式状态
const course = ref<Course>({} as Course)
const chapters = ref<Chapter[]>([])
const teacherInfo = ref<TeacherInfo | null>(null)
const loading = ref(true)
const error = ref('')
const activeChapter = ref<string | number>('0')

// 格式化日期
const formatDate = (dateString: string) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return date.toLocaleString()
}

// 获取教师名称
const teacherName = computed(() => {
  return teacherInfo.value?.real_name || '未知教师'
})

// 获取课程详情
const fetchCourseDetail = async () => {
  try {
    loading.value = true
    error.value = ''

    // 获取课程基本信息
    const courseResponse = await adminCourseDetailMockAPI.getCourseDetail(courseId)
    course.value = courseResponse.data

    // 获取教师信息
    if (course.value.teacher_id) {
      const teacherResponse = await adminCourseDetailMockAPI.getTeacherInfo(course.value.teacher_id)
      teacherInfo.value = teacherResponse.data
    }

    // 获取课程章节
    const chaptersResponse = await adminCourseDetailMockAPI.getCourseChapters(courseId)
    chapters.value = chaptersResponse.data

    // 展开第一个章节
    if (chapters.value.length > 0) {
      activeChapter.value = chapters.value[0].id.toString()
    }
  } catch (err) {
    error.value = '获取课程详情失败，请重试'
    console.error('Failed to fetch course detail:', err)
  } finally {
    loading.value = false
  }
}

// 切换发布状态
const togglePublishStatus = async () => {
  const action = course.value.status === 'published' ? 'unpublish' : 'publish'
  const actionText = course.value.status === 'published' ? '下架' : '发布'

  try {
    ElMessageBox.confirm(
      `确定要${actionText}课程《${course.value.title}》吗？`,
      `${actionText}确认`,
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: action === 'publish' ? 'success' : 'warning'
      }
    )
    .then(async () => {
      if (action === 'publish') {
        await adminCourseDetailMockAPI.publishCourse(courseId)
      } else {
        await adminCourseDetailMockAPI.unpublishCourse(courseId)
      }

      ElMessage.success(`课程${actionText}成功`)
      // 重新获取课程详情
      fetchCourseDetail()
    })
    .catch(() => {
      // 取消操作
    })
  } catch (err) {
    ElMessage.error(`课程${action === 'publish' ? '发布' : '下架'}失败`)
    console.error(`Failed to ${action} course:`, err)
  }
}

// 编辑课程
const editCourse = () => {
  router.push({ name: 'AdminCourseEdit', params: { id: courseId } })
}

// 添加章节
const addChapter = () => {
  // 这里只是示例，实际应该打开一个模态框
  ElMessage.info('添加章节功能待实现')
}

// 编辑章节
const editChapter = (chapter: Chapter) => {
  ElMessage.info(`编辑章节 ${chapter.title} 功能待实现`)
}

// 删除章节
const deleteChapter = async (chapter: Chapter) => {
  try {
    ElMessageBox.confirm(
      `确定要删除章节《${chapter.title}》吗？`,
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    .then(async () => {
      await adminCourseDetailMockAPI.deleteChapter(courseId, chapter.id)
      ElMessage.success('章节删除成功')
      // 重新获取章节列表
      const chaptersResponse = await adminCourseDetailMockAPI.getCourseChapters(courseId)
      chapters.value = chaptersResponse.data
    })
    .catch(() => {
      // 取消操作
    })
  } catch (err) {
    ElMessage.error('章节删除失败')
    console.error('Failed to delete chapter:', err)
  }
}

// 添加课时
const addLesson = (chapterId: number) => {
  ElMessage.info(`添加课时到章节 ${chapterId} 功能待实现`)
}

// 编辑课时
const editLesson = (lesson: Lesson) => {
  ElMessage.info(`编辑课时 ${lesson.title} 功能待实现`)
}

// 删除课时
const deleteLesson = async (chapterId: number, lessonId: number) => {
  try {
    ElMessageBox.confirm(
      '确定要删除该课时吗？',
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    .then(async () => {
      await adminCourseDetailMockAPI.deleteLesson(chapterId, lessonId)
      ElMessage.success('课时删除成功')
      // 重新获取章节列表
      const chaptersResponse = await adminCourseDetailMockAPI.getCourseChapters(courseId)
      chapters.value = chaptersResponse.data
    })
    .catch(() => {
      // 取消操作
    })
  } catch (err) {
    ElMessage.error('课时删除失败')
    console.error('Failed to delete lesson:', err)
  }
}

// 组件挂载时获取课程详情
onMounted(() => {
  fetchCourseDetail()
})
</script>

<style scoped>
.admin-course-detail {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.actions {
  display: flex;
  gap: 10px;
}

.course-info-card .course-header {
  display: flex;
  gap: 20px;
  margin-bottom: 20px;
}

.course-cover {
  width: 200px;
  height: 140px;
  object-fit: cover;
  border-radius: 4px;
}

.course-basic-info {
  flex: 1;
}

.course-title {
  margin: 0 0 10px 0;
  font-size: 20px;
  font-weight: bold;
}

.course-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
  margin-bottom: 10px;
}

.teacher-name {
  color: #606266;
}

.course-price {
  color: #F56C6C;
  font-weight: bold;
}

.course-price.free {
  color: #67C23A;
}

.course-status {
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
}

.course-status.published {
  background-color: #E1F3D8;
  color: #67C23A;
}

.course-status.draft {
  background-color: #FDF6EC;
  color: #E6A23C;
}

.course-description {
  color: #606266;
  line-height: 1.6;
  margin-bottom: 10px;
}

.course-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-bottom: 20px;
  padding: 10px 0;
  border-top: 1px solid #E4E7ED;
  border-bottom: 1px solid #E4E7ED;
}

.stat-item {
  display: flex;
  flex-direction: column;
}

.stat-label {
  font-size: 12px;
  color: #909399;
}

.stat-value {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
}

.course-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.chapter-accordion .el-accordion__header {
  font-weight: bold;
}

.chapter-actions {
  display: flex;
  gap: 10px;
  margin-bottom: 10px;
}

.no-chapters {
  text-align: center;
  padding: 40px 20px;
  color: #909399;
}

.no-chapters p {
  margin: 20px 0;
}

.loading-card,
.error-card {
  min-height: 400px;
}

.error-content {
  text-align: center;
  padding: 60px 20px;
}

.error-content p {
  margin: 20px 0;
  color: #F56C6C;
}

.mt-4 {
  margin-top: 20px;
}
</style>