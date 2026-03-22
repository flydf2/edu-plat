<template>
  <div class="course-list-page">
    <div class="container">
      <div class="page-header">
        <h1>课程列表</h1>
        <p>浏览和搜索您感兴趣的课程</p>
      </div>

      <div class="search-filter">
        <el-form :model="searchForm" class="search-form">
          <el-form-item>
            <el-input v-model="searchForm.keyword" placeholder="搜索课程名称或教师" :prefix-icon="Search" class="search-input" />
          </el-form-item>
          <el-form-item>
            <el-cascader
              v-model="searchForm.category"
              :options="categoryTree"
              :props="{ checkStrictly: true, emitPath: false, label: 'name', value: 'id' }"
              placeholder="选择课程分类"
              class="category-select"
            />
          </el-form-item>
          <el-form-item>
            <el-select v-model="searchForm.level" placeholder="选择难度级别" class="level-select">
              <el-option label="全部级别" value=""></el-option>
              <el-option label="初级" value="beginner"></el-option>
              <el-option label="中级" value="intermediate"></el-option>
              <el-option label="高级" value="advanced"></el-option>
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="searchCourses">搜索</el-button>
            <el-button @click="resetSearch">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 已报名课程表格 -->
      <div class="enrolled-courses">
        <h2>我已报名的课程</h2>
        <el-table v-loading="loadingEnrolledCourses" :data="enrolledCourses" style="width: 100%">
          <el-table-column label="课程名称" width="300">
            <template #default="scope">{{ scope.row.title || '未知课程' }}</template>
          </el-table-column>
          <el-table-column label="教师" width="180">
            <template #default="scope">{{ scope.row.teacherName || '未知教师' }}</template>
          </el-table-column>
          <el-table-column label="学习进度" width="180">
            <template #default="scope">
              <el-progress :percentage="scope.row.progress || 0"
                :status="(scope.row.progress || 0) === 100 ? 'success' : 'normal'" />
            </template>
          </el-table-column>
          <el-table-column label="最后学习时间" width="180">
            <template #default="scope">{{ scope.row.lastStudyTime || '未开始学习' }}</template>
          </el-table-column>
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="continueStudy(scope.row.id)">继续学习</el-button>
              <el-button type="danger" size="small" @click="unEnrollCourse(scope.row.id)"
                v-if="(scope.row.progress || 0) < 100">取消报名</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div v-if="enrolledCourses.length === 0 && !loadingEnrolledCourses" class="no-data">
          您还没有报名任何课程
        </div>
        <div class="pagination-container" v-if="enrolledPagination.total > 0 && !loadingEnrolledCourses">
          <el-pagination v-model:current-page="enrolledPagination.page" v-model:page-size="enrolledPagination.pageSize"
            :page-sizes="[5, 10, 20]" layout="total, sizes, prev, pager, next, jumper" :total="enrolledPagination.total"
            @size-change="handleEnrolledSizeChange" @current-change="handleEnrolledCurrentChange" />
        </div>
      </div>
        
      
      <div v-if="courses.length > 0">
        <h2>推荐课程</h2>
        <div class="course-grid">
          <el-card v-for="course in courses" :key="course.id" shadow="hover" class="course-card">
            <div v-if="course.image" class="course-image">
              <img :src="course.image" alt="课程封面" class="cover-image" />
              <div class="course-price">{{ course.price === 0 ? '免费' : '￥' + (course.price || 0) }}</div>
            </div>
            <div class="course-info">
              <div class="course-category">{{ getCategoryName(course.category) }}</div>
              <h3 class="course-title">{{ course.title || '未知课程' }}</h3>
              <div class="course-teacher">
                <img :src="course.teacherAvatar || 'https://via.placeholder.com/100x100?text=教师头像'" alt="教师头像" class="teacher-avatar" />
                <span>{{ course.teacherName || '未知教师' }}</span>
              </div>
              <div v-if="course.reviewCount > 0" class="course-rating">
              <el-rate :value="course.rating || 5" disabled show-score score-template="{{ course.rating || 5 }}"></el-rate>
              <span class="review-count">({{ course.reviewCount }}条评价)</span>
            </div>
            <div v-if="course.studentCount > 0" class="course-students"><el-icon size="14">
                <User />
              </el-icon> {{ course.studentCount }}人已报名</div>
            </div>
            <div class="course-actions">
              <el-button type="primary" @click="viewCourseDetail(course.id)">查看详情</el-button>
            </div>
          </el-card>
        </div>

        <div class="pagination-container">
          <el-pagination v-model:current-page="pagination.currentPage" v-model:page-size="pagination.pageSize"
            :page-sizes="[10, 20, 50, 100]" layout="total, sizes, prev, pager, next, jumper" :total="pagination.total"
            @size-change="handleSizeChange" @current-change="handleCurrentChange" />
        </div>
      </div>
      <div v-else class="no-data">
        暂无推荐课程
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Search, User } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { courseAPI } from '@/api/course'
import { userAPI } from '@/api/user'
import { enrollmentAPI } from '@/api/enrollment'
import type { Course as ApiCourse, SearchCourseParams } from '@/api/course'

declare interface SearchForm {
  keyword: string
  category: string
  level: string
}

// 本地课程接口定义，适配页面展示需求
declare interface Course {
  id: number;
  title: string;
  category: number;
  level: string;
  image: string;
  price: number;
  teacherId: number;
  teacherName: string;
  teacherAvatar: string;
  rating: number;
  reviewCount: number;
  studentCount: number;
}

// 已报名课程接口定义
declare interface EnrolledCourse {
  id: number
  title: string
  teacherName: string
  progress: number
  lastStudyTime: string
}

// 分类ID到名称的映射
declare interface CategoryMap {
  [key: number]: string
}

declare interface Pagination {
  currentPage: number
  pageSize: number
  total: number
}

const router = useRouter()
const searchForm = reactive<SearchForm>({
  keyword: '',
  category: '',
  level: ''
})
const courses = ref<Course[]>([])
const pagination = reactive<Pagination>({
  currentPage: 1,
  pageSize: 20,
  total: 0
})

// 已报名课程数据
const enrolledCourses = ref<EnrolledCourse[]>([])
const loadingEnrolledCourses = ref(false)

// 分类名称映射
const categoryMap = ref<CategoryMap>({})
const categories = ref<any[]>([])
const categoryTree = ref<any[]>([])
const categoriesLoaded = ref(false)

// 构建分类映射（包含路径）
const buildCategoryMap = (categories: any[], map: CategoryMap = {}, parentPath: string = '') => {
  categories.forEach(category => {
    const categoryPath = parentPath ? `${parentPath} / ${category.name}` : category.name
    map[category.id] = categoryPath
    if (category.children && category.children.length > 0) {
      buildCategoryMap(category.children, map, categoryPath)
    }
  })
  return map
}

// 获取课程分类
const loadCategories = async () => {
  try {
    const response = await courseAPI.getCourseCategories()
    const map: CategoryMap = {}
    console.log('获取课程分类:', response)
    categoryTree.value = response.data
    categories.value = response.data
    buildCategoryMap(response.data, map)
    categoryMap.value = map
    categoriesLoaded.value = true
  } catch (error) {
    ElMessage.error('获取课程分类失败')
    console.error('获取课程分类失败:', error)
  }
}

// 获取分类名称
const getCategoryName = (categoryId: number) => {
  return categoryMap.value[categoryId] || '未知分类'
}

// 加载课程数据
const loadCourses = async () => {
  try {
    // 等待分类加载完成
    if (!categoriesLoaded.value) {
      await loadCategories()
    }

    const params: SearchCourseParams = {
      page: pagination.currentPage,
      pageSize: pagination.pageSize
    }

    // 添加搜索条件
    if (searchForm.keyword) {
      params.keyword = searchForm.keyword;
    }

    // 注意：API使用category_id而不是category
    if (searchForm.category) {
      params.category_id = Number(searchForm.category);
    }

    // 添加难度级别筛选
    if (searchForm.level) {
      // @ts-ignore - 暂时忽略类型检查，后续需要更新SearchCourseParams接口
      params.level = searchForm.level;
    }

    // 调用API获取课程列表
    const response = await courseAPI.getCourseList(params)

    // 转换API数据为页面所需格式
    const courseList = response.data.list.map((apiCourse: ApiCourse) => ({
      id: apiCourse.id,
      title: apiCourse.title,
      category: apiCourse.category_id,
      level: apiCourse.level ?? 'beginner',
      image: apiCourse.cover_image,
      price: apiCourse.price,
      teacherId: apiCourse.teacher_id,
      teacherName: '加载中...',
      teacherAvatar: 'https://picsum.photos/id/1005/100/100',
      rating: apiCourse.rating ?? 0,
      reviewCount: 0, // 后续可从评价API获取
      studentCount: apiCourse.student_count || 0
    }))

    // 获取教师信息并填充
    await Promise.all(courseList.map(async (course: Course) => {
      try {
        const teacherInfo = await userAPI.getTeacherInfo(course.teacherId)
        course.teacherName = teacherInfo.data.real_name || '未知教师'
        course.teacherAvatar = teacherInfo.data.avatar_url || 'https://picsum.photos/id/1005/100/100'
      } catch (error) {
        console.error(`获取教师ID ${course.teacherId} 信息失败:`, error)
        // 保持默认值
      }
    }))

    courses.value = courseList

    pagination.total = response.data.total
  } catch (error) {
    ElMessage.error('获取课程数据失败')
    console.error('获取课程数据失败:', error)
  }
}

// 搜索课程
const searchCourses = async () => {
  try {
    pagination.currentPage = 1
    await loadCourses()
  } catch (error) {
    ElMessage.error('搜索课程失败')
    console.error('搜索课程失败:', error)
  }
}

// 重置搜索
const resetSearch = () => {
  searchForm.keyword = ''
  searchForm.category = ''
  searchForm.level = ''
  searchCourses()
}

// 查看课程详情
const viewCourseDetail = (courseId: number) => {
  router.push(`/courses/${courseId}`)
}

// 分页大小变化
const handleSizeChange = async (size: number) => {
  pagination.pageSize = size
  await loadCourses()
}

// 当前页码变化
const handleCurrentChange = async (current: number) => {
  pagination.currentPage = current
  await loadCourses()
}

// 已报名课程分页 - 页面大小变化
const handleEnrolledSizeChange = async (size: number) => {
  enrolledPagination.value.pageSize = size
  enrolledPagination.value.page = 1
  await loadEnrolledCourses()
}

// 已报名课程分页 - 当前页码变化
const handleEnrolledCurrentChange = async (current: number) => {
  enrolledPagination.value.page = current
  await loadEnrolledCourses()
}

// 加载已报名课程
// 添加分页支持
const enrolledPagination = ref<{ page: number; pageSize: number; total: number }>({
  page: 1,
  pageSize: 10,
  total: 0
})

const loadEnrolledCourses = async () => {
  try {
    loadingEnrolledCourses.value = true
    // 使用enrollmentAPI获取已报名课程，并添加分页参数
    const response = await enrollmentAPI.fetchUserEnrollments({
      page: enrolledPagination.value.page,
      pageSize: enrolledPagination.value.pageSize
    })

    // 更新总条数
    enrolledPagination.value.total = response.data.total

    // 格式化最后学习时间
    // 注意：根据API文档，课程数据在response.data数组中
    enrolledCourses.value = response.data.list.map((item: any) => ({
      id: item.course.id,
      title: item.course.title,
      teacherName: item.teacher_name || '未知教师',
      progress: item.progress || 0,
      lastStudyTime: item.last_study_time ? new Date(item.last_study_time).toLocaleString() : '未开始学习'
    }))
  } catch (error) {
    ElMessage.error('获取已报名课程失败')
    console.error('获取已报名课程失败:', error)
  } finally {
    loadingEnrolledCourses.value = false
  }
}

// 继续学习
const continueStudy = (courseId: number) => {
  router.push(`/courses/${courseId}/learn`)
}

// 取消报名
const unEnrollCourse = async (courseId: number) => {
  try {
    // 假设使用updateProgress方法并将状态设置为取消
    await enrollmentAPI.unEnrollCourse(courseId)
    ElMessage.success('取消报名成功')
    // 重新加载已报名课程
    await loadEnrolledCourses()
  } catch (error) {
    ElMessage.error('取消报名失败')
    console.error('取消报名失败:', error)
  }
}

// 初始加载数据
onMounted(async () => {
  await Promise.all([
    loadCourses(),
    loadEnrolledCourses()
  ])
})
</script>

<style lang="scss" scoped>
.course-list-page {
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

.search-filter {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 30px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

.search-form {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
  align-items: center;
}

.search-input {
  width: 300px;
}

.category-select,
.level-select {
  width: 180px;
}

.course-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
  margin-bottom: 30px;
}

.course-card {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;

  .course-image {
    position: relative;
    height: 180px;
    overflow: hidden;

    .cover-image {
      width: 100%;
      height: 100%;
      object-fit: cover;
      transition: transform 0.3s ease;

      &:hover {
        transform: scale(1.05);
      }
    }

    .course-price {
      position: absolute;
      bottom: 10px;
      right: 10px;
      background-color: rgba(64, 158, 255, 0.9);
      color: white;
      padding: 5px 10px;
      border-radius: 4px;
      font-size: 0.9rem;
      font-weight: 500;
    }
  }

  .course-info {
    padding: 15px;
    flex: 1;

    .course-category {
      display: inline-block;
      background-color: #f0f9ff;
      color: #409eff;
      padding: 2px 8px;
      border-radius: 4px;
      font-size: 0.8rem;
      margin-bottom: 10px;
    }

    .course-title {
      font-size: 1.1rem;
      font-weight: 500;
      color: #303133;
      margin-bottom: 10px;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      -webkit-box-orient: vertical;
      overflow: hidden;
    }

    .course-teacher {
      display: flex;
      align-items: center;
      margin-bottom: 10px;

      .teacher-avatar {
        width: 24px;
        height: 24px;
        border-radius: 50%;
        margin-right: 8px;
      }

      span {
        font-size: 0.9rem;
        color: #606266;
      }
    }

    .course-rating {
      margin-bottom: 10px;

      .review-count {
        font-size: 0.8rem;
        color: #909399;
        margin-left: 5px;
      }
    }

    .course-students {
      font-size: 0.8rem;
      color: #909399;
      display: flex;
      align-items: center;
    }
  }

  .course-actions {
    padding: 15px;
    padding-top: 0;
  }
}

.enrolled-courses {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 30px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);

  h2 {
    font-size: 1.5rem;
    color: #303133;
    margin-bottom: 20px;
    padding-bottom: 10px;
    border-bottom: 1px solid #f0f0f0;
  }

  .no-data {
    text-align: center;
    padding: 30px 0;
    color: #909399;
  }
}

.pagination-container {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  text-align: center;
}

@media (max-width: 768px) {
  .search-form {
    flex-direction: column;
    align-items: stretch;
  }

  .search-input,
  .category-select,
  .level-select {
    width: 100%;
  }

  .course-grid {
    grid-template-columns: 1fr;
  }
}
</style>