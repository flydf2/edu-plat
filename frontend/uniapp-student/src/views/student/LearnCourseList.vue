<template>
  <div class="learn-course-list">
    <div class="page-header">
      <h2>学习课程</h2>
      <p>我已经报名的课程</p>
    </div>

    <!-- 搜索和排序 -->
    <div class="search-sort-bar">
      <div class="search-bar">
        <input type="text" v-model="searchKeyword" placeholder="搜索课程" class="search-input" :disabled="loading">
        <button class="btn-search" @click="fetchCourses" :disabled="loading">
          {{ loading ? '搜索中...' : '搜索' }}
        </button>
      </div>
      <div class="sort-bar">
        <label>排序：</label>
        <select v-model="sortBy" @change="fetchCourses" class="sort-select" :disabled="loading">
          <option value="enroll_date">报名时间</option>
          <option value="progress">学习进度</option>
          <option value="course_title">课程名称</option>
        </select>
      </div>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading" class="loading-state">
      <div class="loading-spinner"></div>
      <p>加载中...</p>
    </div>

    <!-- 错误状态 -->
    <div v-else-if="error" class="error-state">
      <div class="error-icon">⚠️</div>
      <h3>{{ error }}</h3>
      <button class="btn-primary" @click="fetchCourses">重新加载</button>
    </div>

    <div class="course-list" v-else-if="courses.length > 0">
      <div v-for="course in courses" :key="course.id" class="course-item">
        <div class="course-cover">
          <img :src="getCoverImage(course.course?.cover) || 'https://via.placeholder.com/200x120'" alt="课程封面">
        </div>
        <div class="course-info">
          <h3 class="course-title">{{ course.course?.title || '未知课程' }}</h3>
          <div class="course-meta">
            <span class="teacher">{{ course.course?.teacher_name || '未知教师' }}</span>
            <span class="enroll-date">报名时间：{{ formatDate(course.enroll_date) }}</span>
          </div>
          <div class="course-progress">
            <div class="progress-bar">
              <div class="progress-fill" :style="{ width: course.progress + '%' }"></div>
            </div>
            <span class="progress-text">{{ course.progress }}%</span>
          </div>
          <div class="course-actions">
            <button class="btn-primary" @click="goToLearn(course.course_id)">
              继续学习
            </button>
            <button class="btn-secondary" @click="viewDetail(course.course_id)">
              课程详情
            </button>
          </div>
        </div>
      </div>
    </div>

    <div v-else class="empty-state">
      <div class="empty-icon">📚</div>
      <h3>暂无已报名课程</h3>
      <p>{{ searchKeyword ? '未找到符合搜索条件的课程' : '您还没有报名任何课程，快去浏览课程列表吧！' }}</p>
      <div class="empty-actions">
        <button v-if="searchKeyword" class="btn-secondary" @click="resetSearch">重置搜索</button>
        <button class="btn-primary" @click="goToCourseList">浏览课程</button>
      </div>
    </div>

    <!-- 分页 -->
    <div class="pagination" v-if="total > pageSize">
      <button 
        class="page-btn" 
        :disabled="currentPage === 1" 
        @click="changePage(currentPage - 1)"
      >
        上一页
      </button>
      <span class="page-info">
        第 {{ currentPage }} 页，共 {{ totalPages }} 页
      </span>
      <button 
        class="page-btn" 
        :disabled="currentPage === totalPages" 
        @click="changePage(currentPage + 1)"
      >
        下一页
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { enrollmentApi } from '../../api/enrollment'

// 路由实例
const router = useRouter()

// 课程列表数据
const courses = ref<any[]>([])
// 课程总数
const total = ref(0)
// 当前页码
const currentPage = ref(1)
// 每页显示数量
const pageSize = ref(10)
// 搜索关键词
const searchKeyword = ref('')
// 排序方式
const sortBy = ref('enroll_date')
// 加载状态
const loading = ref(false)
// 错误信息
const error = ref('')

const totalPages = computed(() => {
  return Math.ceil(total.value / pageSize.value)
})

const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  })
}

const getCoverImage = (coverImage: string | undefined) => {
  if (!coverImage) return ''
  // 移除反引号和前后空格
  return coverImage.replace(/`/g, '').trim()
}

const fetchCourses = async () => {
  loading.value = true
  error.value = ''
  try {
    // 调用获取已报名课程的接口
    console.log('开始获取已报名课程...')
    const response = await enrollmentApi.fetchUserEnrollments({
      page: currentPage.value,
      pageSize: pageSize.value
    })
    
    console.log('接口返回数据:', response)
    
    // 处理不同的响应格式
    if (response) {
      const data = response.data || response
      let coursesList = data.list || []
      
      // 搜索功能
      if (searchKeyword.value) {
        const keyword = searchKeyword.value.toLowerCase()
        coursesList = coursesList.filter((course: any) => {
          return course.course?.title?.toLowerCase().includes(keyword) ||
                 course.course?.teacher_name?.toLowerCase().includes(keyword)
        })
      }
      
      // 排序功能
      coursesList.sort((a: any, b: any) => {
        switch (sortBy.value) {
          case 'enroll_date':
            return new Date(b.enroll_date).getTime() - new Date(a.enroll_date).getTime()
          case 'progress':
            return b.progress - a.progress
          case 'course_title':
            return (a.course?.title || '').localeCompare(b.course?.title || '')
          default:
            return 0
        }
      })
      
      console.log('课程列表:', coursesList)
      console.log('课程总数:', coursesList.length)
      courses.value = coursesList
      total.value = data.total || coursesList.length
      console.log('courses.value:', courses.value)
      console.log('courses.length:', courses.value.length)
    }
  } catch (err: any) {
    console.error('获取已报名课程失败:', err)
    error.value = err.message || '获取已报名课程失败'
    // 使用备用数据
    courses.value = [
      {
        id: 1,
        course_id: 1,
        enroll_date: new Date().toISOString(),
        progress: 25,
        course: {
          id: 1,
          title: '高等数学',
          cover: 'https://via.placeholder.com/200x120',
          teacher_name: '张老师'
        }
      },
      {
        id: 2,
        course_id: 2,
        enroll_date: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000).toISOString(),
        progress: 60,
        course: {
          id: 2,
          title: '英语听力',
          cover: 'https://via.placeholder.com/200x120',
          teacher_name: '李老师'
        }
      }
    ]
    total.value = courses.value.length
  } finally {
    loading.value = false
  }
}

const resetSearch = () => {
  if (!loading.value) {
    searchKeyword.value = ''
    sortBy.value = 'enroll_date'
    currentPage.value = 1
    fetchCourses()
  }
}

const changePage = (page: number) => {
  if (!loading.value) {
    currentPage.value = page
    fetchCourses()
  }
}

const goToLearn = (courseId: number) => {
  router.push(`/course/learn/${courseId}`)
}

const viewDetail = (courseId: number) => {
  router.push(`/course/detail/${courseId}`)
}

const goToCourseList = () => {
  router.push('/student/courses')
}

onMounted(() => {
  fetchCourses()
})
</script>

<style scoped>
.learn-course-list {
  padding: 20px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
}

.search-sort-bar {
  display: flex;
  gap: 20px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.search-bar {
  flex: 1;
  min-width: 200px;
  display: flex;
  gap: 10px;
}

.search-input {
  flex: 1;
  padding: 10px 15px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
}

.search-input:focus {
  outline: none;
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

.btn-search {
  padding: 10px 20px;
  background-color: #409eff;
  color: #fff;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: background-color 0.3s ease;
}

.btn-search:hover {
  background-color: #66b1ff;
}

.sort-bar {
  display: flex;
  align-items: center;
  gap: 10px;
}

.sort-select {
  padding: 8px 12px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  background-color: #fff;
  cursor: pointer;
}

.sort-select:focus {
  outline: none;
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

/* 加载状态 */
.loading-state {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  min-height: 400px;
  gap: 16px;
  color: #606266;
}

.loading-spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #409eff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

/* 错误状态 */
.error-state {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  min-height: 400px;
  gap: 16px;
  color: #f56c6c;
  text-align: center;
}

.error-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.error-state h3 {
  font-size: 18px;
  font-weight: 600;
  color: #f56c6c;
  margin: 0 0 16px 0;
}

.page-header {
  margin-bottom: 30px;
  padding-bottom: 20px;
  border-bottom: 1px solid #ebeef5;
}

.page-header h2 {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  margin: 0 0 8px 0;
}

.page-header p {
  font-size: 14px;
  color: #909399;
  margin: 0;
}

.course-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.course-item {
  display: flex;
  gap: 20px;
  padding: 20px;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  transition: all 0.3s ease;
}

.course-item:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transform: translateY(-2px);
}

.course-cover {
  flex-shrink: 0;
  width: 200px;
  height: 120px;
  border-radius: 6px;
  overflow: hidden;
}

.course-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.course-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.course-title {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
  margin: 0 0 10px 0;
  line-height: 1.4;
}

.course-meta {
  display: flex;
  gap: 20px;
  font-size: 14px;
  color: #909399;
  margin-bottom: 15px;
}

.course-progress {
  display: flex;
  align-items: center;
  gap: 15px;
  margin-bottom: 20px;
}

.progress-bar {
  flex: 1;
  height: 8px;
  background-color: #f0f2f5;
  border-radius: 4px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background-color: #409eff;
  border-radius: 4px;
  transition: width 0.3s ease;
}

.progress-text {
  font-size: 14px;
  font-weight: 500;
  color: #409eff;
  min-width: 40px;
}

.course-actions {
  display: flex;
  gap: 10px;
}

.btn-primary {
  padding: 8px 20px;
  background-color: #409eff;
  color: #fff;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 0.3s ease;
}

.btn-primary:hover {
  background-color: #66b1ff;
}

.btn-secondary {
  padding: 8px 20px;
  background-color: #fff;
  color: #409eff;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s ease;
}

.btn-secondary:hover {
  border-color: #409eff;
  color: #409eff;
}

.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: #909399;
}

.empty-icon {
  font-size: 64px;
  margin-bottom: 20px;
}

.empty-state h3 {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
  margin: 0 0 10px 0;
}

.empty-state p {
  font-size: 14px;
  margin: 0 0 20px 0;
}

.empty-actions {
  display: flex;
  gap: 10px;
  justify-content: center;
  flex-wrap: wrap;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 15px;
  margin-top: 30px;
  padding-top: 20px;
  border-top: 1px solid #ebeef5;
}

.page-btn {
  padding: 6px 12px;
  background-color: #fff;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.page-btn:hover:not(:disabled) {
  border-color: #409eff;
  color: #409eff;
}

.page-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.page-info {
  font-size: 14px;
  color: #606266;
}

@media (max-width: 768px) {
  .learn-course-list {
    padding: 12px;
  }
  
  .search-sort-bar {
    flex-direction: column;
    gap: 10px;
  }
  
  .search-bar {
    width: 100%;
  }
  
  .sort-bar {
    width: 100%;
    justify-content: space-between;
  }
  
  .course-item {
    flex-direction: column;
    padding: 15px;
  }
  
  .course-cover {
    width: 100%;
    height: 160px;
  }
  
  .course-actions {
    flex-direction: column;
  }
  
  .course-actions button {
    width: 100%;
  }
  
  .pagination {
    flex-direction: column;
    gap: 10px;
  }
  
  .page-btn {
    width: 100%;
    max-width: 200px;
  }
  
  .empty-actions {
    flex-direction: column;
    gap: 10px;
  }
  
  .empty-actions button {
    width: 100%;
  }
}
</style>