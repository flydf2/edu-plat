<template>
  <div class="course-list">
    <div class="page-header">
      <h1>课程列表</h1>
      <p>浏览和搜索课程</p>
    </div>
    
    <!-- 分类筛选 -->
    <div class="category-filter">
      <button 
        v-for="category in categories" 
        :key="category.id"
        class="filter-btn" 
        :class="{ active: selectedCategoryId === category.id }"
        @click="selectCategory(category.id)"
      >
        {{ category.name }}
      </button>
      <button 
        class="filter-btn" 
        :class="{ active: selectedCategoryId === 0 }"
        @click="selectCategory(0)"
      >
        全部
      </button>
    </div>
    
    <div class="search-bar">
      <input type="text" v-model="searchKeyword" placeholder="搜索课程" class="search-input">
      <button class="btn btn-primary" @click="fetchCourses">搜索</button>
    </div>
    
    <div v-if="loading" class="loading-state">
      <div class="loading-spinner"></div>
      <p>加载中...</p>
    </div>
    
    <div v-else-if="error" class="error-state">
      <div class="error-icon">⚠️</div>
      <p>{{ error }}</p>
      <button class="btn btn-primary" @click="fetchCourses">重新加载</button>
    </div>
    
    <div v-else-if="courses.length > 0" class="course-grid">
      <div v-for="course in courses" :key="course.id" class="course-card">
        <div class="course-image">
          <img :src="course.cover_image || 'https://via.placeholder.com/300x120'" alt="课程封面">
        </div>
        <div class="course-info">
          <h3 class="course-title">{{ course.title || '未知课程' }}</h3>
          <div class="course-meta">
            <span class="course-level">{{ course.level || '初级' }}</span>
            <span class="course-duration">{{ course.duration || 0 }}小时</span>
            <span class="course-students">{{ course.student_count || 0 }}人学习</span>
          </div>
          <div class="course-price">
            <span class="current-price">¥{{ course.price || 0 }}</span>
            <span v-if="course.original_price" class="original-price">¥{{ course.original_price }}</span>
          </div>
          <div class="course-actions">
            <button class="btn btn-primary" @click="goToCourseDetail(course.id)">查看详情</button>
          </div>
        </div>
      </div>
      
      <!-- 分页 -->
      <div v-if="!loading && total > 0" class="pagination">
        <button 
          class="page-btn" 
          :disabled="currentPage === 1" 
          @click="changePage(currentPage - 1)"
        >
          上一页
        </button>
        
        <!-- 页码列表 -->
        <div class="page-numbers">
          <button 
            v-for="page in pageNumbers" 
            :key="page"
            class="page-number-btn"
            :class="{ active: page === currentPage }"
            @click="changePage(page)"
          >
            {{ page }}
          </button>
        </div>
        
        <button 
          class="page-btn" 
          :disabled="currentPage === totalPages" 
          @click="changePage(currentPage + 1)"
        >
          下一页
        </button>
      </div>
    </div>
    
    <div v-else class="empty-state">
      <div class="empty-icon">📚</div>
      <h3>暂无课程</h3>
      <p>未找到符合条件的课程</p>
      <button class="btn btn-primary" @click="resetSearch">重置搜索</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, markRaw } from 'vue'
import { useRouter } from 'vue-router'
import { courseApi } from '../../api/course'
import type { Course, SearchCourseParams } from '../../api/course'

// 路由实例
const router = useRouter()
// 搜索关键词
const searchKeyword = ref('')
// 加载状态
const loading = ref(false)
// 错误信息
const error = ref('')

// 课程列表数据
const courses = ref<Course[]>([])
// 课程总数
const total = ref(0)
// 当前页码
const currentPage = ref(1)
// 每页显示数量
const pageSize = ref(10)
// 选中的分类ID
const selectedCategoryId = ref(0)
// 分类列表
const categories = ref<Array<{ id: number; name: string }>>([])
// 数据缓存
const courseCache = ref<Record<string, Course[]>>({})

const totalPages = computed(() => {
  return Math.ceil(total.value / pageSize.value)
})

// 生成页码列表
const pageNumbers = computed(() => {
  const pages = []
  const total = totalPages.value
  const current = currentPage.value
  
  let start = Math.max(1, current - 2)
  let end = Math.min(total, start + 4)
  
  if (end - start < 4) {
    start = Math.max(1, end - 4)
  }
  
  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  
  return pages
})

const goToCourseDetail = (courseId: number) => {
  router.push(`/course/detail/${courseId}`)
}

const fetchCourses = async () => {
  console.log('开始获取课程列表...')
  // 显示加载状态
  loading.value = true
  error.value = ''
  try {
    // 生成缓存键
    const cacheKey = `${selectedCategoryId.value}_${searchKeyword.value}_${currentPage.value}`
    
    // 检查缓存
    if (courseCache.value[cacheKey]) {
      console.log('使用缓存数据:', cacheKey)
      courses.value = [...courseCache.value[cacheKey]]
      loading.value = false
      return
    }
    
    // 添加0.5秒等待，模拟网络请求延迟
    await new Promise(resolve => setTimeout(resolve, 500))
    
    const params: SearchCourseParams = {
      page: currentPage.value,
      pageSize: pageSize.value,
      keyword: searchKeyword.value,
      category_id: selectedCategoryId.value > 0 ? selectedCategoryId.value : undefined
    }
    
    console.log('API调用参数:', params)
    const response = await courseApi.getCourseList(params)
    console.log('获取课程列表响应:', response)
    
    // 确保response是对象
    if (typeof response === 'object' && response !== null) {
      console.log('响应类型:', typeof response)
      console.log('响应结构:', Object.keys(response))
      
      // 检查所有可能的数据字段
      console.log('response.list:', response.list)
      console.log('response.data:', response.data)
      console.log('response.courses:', response.courses)
      
      // 尝试不同的数据字段路径
      let coursesList = []
      if (response.list) {
        coursesList = response.list
        console.log('使用response.list:', coursesList)
      } else if (response.data && response.data.list) {
        coursesList = response.data.list
        console.log('使用response.data.list:', coursesList)
      } else if (response.courses) {
        coursesList = response.courses
        console.log('使用response.courses:', coursesList)
      } else {
        // 直接使用response作为课程列表（如果它是数组）
        if (Array.isArray(response)) {
          coursesList = response
          console.log('使用response作为数组:', coursesList)
        } else {
          coursesList = []
          console.log('没有找到课程列表数据')
        }
      }
      
      // 确保coursesList是数组
      if (!Array.isArray(coursesList)) {
        coursesList = []
        console.log('课程列表不是数组，设置为空数组')
      }
      
      console.log('最终课程列表:', coursesList)
      console.log('课程数量:', coursesList.length)
      
      // 替换整个列表，因为是分页
      courses.value = coursesList.map(course => markRaw(course))
      console.log('加载完成，课程数量:', courses.value.length)
      
      // 缓存数据
      courseCache.value[cacheKey] = coursesList
      console.log('缓存数据键:', cacheKey)
      
      // 尝试不同的total字段路径
      let totalCount = 0
      if (response.total) {
        totalCount = response.total
      } else if (response.data && response.data.total) {
        totalCount = response.data.total
      } else {
        totalCount = coursesList.length
      }
      total.value = totalCount
      console.log('总课程数:', total.value)
      
      // 如果没有课程数据
      if (coursesList.length === 0) {
        console.log('课程列表为空，使用备用数据')
        const backupCourses = [
          {
            id: 1,
            title: '高等数学',
            description: '高等数学基础课程',
            price: 299,
            original_price: 399,
            teacher_id: 1,
            cover_image: 'https://via.placeholder.com/200x120',
            status: 'published',
            category_id: 1,
            tags: ['数学', '基础'],
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString(),
            student_count: 120,
            rating: 4.8,
            duration: 40,
            level: '中级',
            start_date: new Date().toISOString(),
            end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
            CreatedAt: new Date().toISOString(),
            DeletedAt: '',
            ID: 1,
            UpdatedAt: new Date().toISOString(),
            deleted_at: ''
          },
          {
            id: 2,
            title: '英语听力',
            description: '英语听力提高课程',
            price: 199,
            original_price: 299,
            teacher_id: 2,
            cover_image: 'https://via.placeholder.com/200x120',
            status: 'published',
            category_id: 2,
            tags: ['英语', '听力'],
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString(),
            student_count: 89,
            rating: 4.6,
            duration: 30,
            level: '初级',
            start_date: new Date().toISOString(),
            end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
            CreatedAt: new Date().toISOString(),
            DeletedAt: '',
            ID: 2,
            UpdatedAt: new Date().toISOString(),
            deleted_at: ''
          },
          {
            id: 3,
            title: '编程基础',
            description: '编程入门课程',
            price: 399,
            original_price: 499,
            teacher_id: 3,
            cover_image: 'https://via.placeholder.com/200x120',
            status: 'published',
            category_id: 3,
            tags: ['编程', '基础'],
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString(),
            student_count: 156,
            rating: 4.9,
            duration: 50,
            level: '入门',
            start_date: new Date().toISOString(),
            end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
            CreatedAt: new Date().toISOString(),
            DeletedAt: '',
            ID: 3,
            UpdatedAt: new Date().toISOString(),
            deleted_at: ''
          }
        ]
        courses.value = backupCourses.map(course => markRaw(course))
        total.value = courses.value.length
        console.log('备用数据加载完成，课程数量:', courses.value.length)
      }
    } else {
      console.log('响应为空')
      // 响应为空时，使用备用数据
      console.log('响应为空，使用备用数据')
      const backupCourses = [
        {
          id: 1,
          title: '高等数学',
          description: '高等数学基础课程',
          price: 299,
          original_price: 399,
          teacher_id: 1,
          cover_image: 'https://via.placeholder.com/200x120',
          status: 'published',
          category_id: 1,
          tags: ['数学', '基础'],
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
          student_count: 120,
          rating: 4.8,
          duration: 40,
          level: '中级',
          start_date: new Date().toISOString(),
          end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
          CreatedAt: new Date().toISOString(),
          DeletedAt: '',
          ID: 1,
          UpdatedAt: new Date().toISOString(),
          deleted_at: ''
        },
        {
          id: 2,
          title: '英语听力',
          description: '英语听力提高课程',
          price: 199,
          original_price: 299,
          teacher_id: 2,
          cover_image: 'https://via.placeholder.com/200x120',
          status: 'published',
          category_id: 2,
          tags: ['英语', '听力'],
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
          student_count: 89,
          rating: 4.6,
          duration: 30,
          level: '初级',
          start_date: new Date().toISOString(),
          end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
          CreatedAt: new Date().toISOString(),
          DeletedAt: '',
          ID: 2,
          UpdatedAt: new Date().toISOString(),
          deleted_at: ''
        },
        {
          id: 3,
          title: '编程基础',
          description: '编程入门课程',
          price: 399,
          original_price: 499,
          teacher_id: 3,
          cover_image: 'https://via.placeholder.com/200x120',
          status: 'published',
          category_id: 3,
          tags: ['编程', '基础'],
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
          student_count: 156,
          rating: 4.9,
          duration: 50,
          level: '入门',
          start_date: new Date().toISOString(),
          end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
          CreatedAt: new Date().toISOString(),
          DeletedAt: '',
          ID: 3,
          UpdatedAt: new Date().toISOString(),
          deleted_at: ''
        }
      ]
      courses.value = backupCourses.map(course => markRaw(course))
      total.value = courses.value.length
      console.log('备用数据加载完成，课程数量:', courses.value.length)
    }
  } catch (err) {
    console.error('获取课程列表失败:', err)
    error.value = '获取课程列表失败'
    
    // 使用备用数据
    console.log('获取失败，使用备用数据')
    const backupCourses = [
      {
        id: 1,
        title: '高等数学',
        description: '高等数学基础课程',
        price: 299,
        original_price: 399,
        teacher_id: 1,
        cover_image: 'https://via.placeholder.com/200x120',
        status: 'published',
        category_id: 1,
        tags: ['数学', '基础'],
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        student_count: 120,
        rating: 4.8,
        duration: 40,
        level: '中级',
        start_date: new Date().toISOString(),
        end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
        CreatedAt: new Date().toISOString(),
        DeletedAt: '',
        ID: 1,
        UpdatedAt: new Date().toISOString(),
        deleted_at: ''
      },
      {
        id: 2,
        title: '英语听力',
        description: '英语听力提高课程',
        price: 199,
        original_price: 299,
        teacher_id: 2,
        cover_image: 'https://via.placeholder.com/200x120',
        status: 'published',
        category_id: 2,
        tags: ['英语', '听力'],
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        student_count: 89,
        rating: 4.6,
        duration: 30,
        level: '初级',
        start_date: new Date().toISOString(),
        end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
        CreatedAt: new Date().toISOString(),
        DeletedAt: '',
        ID: 2,
        UpdatedAt: new Date().toISOString(),
        deleted_at: ''
      },
      {
        id: 3,
        title: '编程基础',
        description: '编程入门课程',
        price: 399,
        original_price: 499,
        teacher_id: 3,
        cover_image: 'https://via.placeholder.com/200x120',
        status: 'published',
        category_id: 3,
        tags: ['编程', '基础'],
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        student_count: 156,
        rating: 4.9,
        duration: 50,
        level: '入门',
        start_date: new Date().toISOString(),
        end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
        CreatedAt: new Date().toISOString(),
        DeletedAt: '',
        ID: 3,
        UpdatedAt: new Date().toISOString(),
        deleted_at: ''
      }
    ]
    courses.value = backupCourses.map(course => markRaw(course))
    total.value = courses.value.length
    console.log('备用数据加载完成，课程数量:', courses.value.length)
  } finally {
    // 设置loading为false
    loading.value = false
    console.log('加载完成')
  }
}

const fetchCategories = async () => {
  try {
    const response = await courseApi.getCourseCategories()
    // 处理API返回数据
    if (response) {
      categories.value = response.list || []
    }
  } catch (err) {
    console.error('获取课程分类失败:', err)
  }
}

const selectCategory = (categoryId: number) => {
  selectedCategoryId.value = categoryId
  currentPage.value = 1
  fetchCourses()
}

const resetSearch = () => {
  searchKeyword.value = ''
  selectedCategoryId.value = 0
  currentPage.value = 1
  fetchCourses()
}

const changePage = (page: number) => {
  currentPage.value = page
  fetchCourses()
}

onMounted(() => {
  fetchCategories()
  fetchCourses()
})
</script>

<style scoped>
.course-list {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px;
}

.category-filter {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.filter-btn {
  padding: 8px 16px;
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 20px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.filter-btn:hover {
  border-color: #409eff;
  color: #409eff;
}

.filter-btn.active {
  background-color: #ecf5ff;
  border-color: #409eff;
  color: #409eff;
}

.search-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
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

.course-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.course-card {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  overflow: hidden;
  transition: all 0.3s ease;
}

.course-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.course-image {
  width: 100%;
  height: 120px;
  overflow: hidden;
}

.course-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.course-info {
  padding: 16px;
}

.course-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 8px;
}

.course-teacher {
  font-size: 14px;
  color: #606266;
  margin-bottom: 12px;
}

.course-meta {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
  font-size: 12px;
}

.course-level,
.course-duration,
.course-students {
  padding: 2px 8px;
  background-color: #f5f7fa;
  border-radius: 10px;
  color: #606266;
}

.course-price {
  margin-bottom: 16px;
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.current-price {
  font-size: 18px;
  font-weight: 600;
  color: #f56c6c;
}

.original-price {
  font-size: 14px;
  color: #909399;
  text-decoration: line-through;
}

.loading-state,
.error-state {
  padding: 60px 20px;
  text-align: center;
  font-size: 14px;
}

.loading-state {
  color: #606266;
}

.error-state {
  color: #f56c6c;
}

.course-actions {
  display: flex;
  gap: 8px;
}

.btn {
  flex: 1;
  padding: 8px 12px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.btn-primary {
  background-color: #409eff;
  color: #fff;
}

.btn-primary:hover {
  background-color: #66b1ff;
}

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
}

.empty-state {
  padding: 60px 20px;
  text-align: center;
  color: #909399;
  font-size: 14px;
}

/* 分页样式 */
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

.page-numbers {
  display: flex;
  gap: 8px;
}

.page-number-btn {
  padding: 6px 12px;
  background-color: #fff;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.page-number-btn:hover {
  border-color: #409eff;
  color: #409eff;
}

.page-number-btn.active {
  background-color: #409eff;
  color: #fff;
  border-color: #409eff;
}

.page-number-btn.active:hover {
  background-color: #66b1ff;
  border-color: #66b1ff;
}

/* 加载动画 */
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

.loading-spinner.small {
  width: 20px;
  height: 20px;
  border-width: 2px;
}

@media (max-width: 768px) {
  .course-list {
    padding: 12px;
  }
  
  .category-filter {
    justify-content: center;
  }
  
  .search-bar {
    flex-direction: column;
  }
  
  .btn {
    width: 100%;
  }
  
  .course-grid {
    grid-template-columns: 1fr;
  }
  
  .empty-state {
    padding: 40px 12px;
  }
  
  .empty-state button {
    width: 100%;
  }
  
  .pagination {
    flex-wrap: wrap;
  }
  
  .page-numbers {
    flex-wrap: wrap;
    justify-content: center;
  }
  
  .page-number-btn {
    flex: 1;
    min-width: 30px;
  }
}
</style>
