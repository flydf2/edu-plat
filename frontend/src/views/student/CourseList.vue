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
            <el-input
              v-model="searchForm.keyword"
              placeholder="搜索课程名称或教师"
              :prefix-icon="Search"
              class="search-input"
            />
          </el-form-item>
          <el-form-item>
            <el-select
              v-model="searchForm.category"
              placeholder="选择课程分类"
              class="category-select"
            >
              <el-option label="全部课程" value=""></el-option>
              <el-option label="数学" value="math"></el-option>
              <el-option label="英语" value="english"></el-option>
              <el-option label="编程" value="programming"></el-option>
              <el-option label="物理" value="physics"></el-option>
              <el-option label="化学" value="chemistry"></el-option>
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-select
              v-model="searchForm.level"
              placeholder="选择难度级别"
              class="level-select"
            >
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

      <div class="course-grid">
        <el-card
          v-for="course in courses"
          :key="course.id"
          shadow="hover"
          class="course-card"
        >
          <div class="course-image">
            <img :src="course.image" alt="课程封面" class="cover-image" />
            <div class="course-price">{{ course.price === 0 ? '免费' : '￥' + course.price }}</div>
          </div>
          <div class="course-info">
            <div class="course-category">{{ getCategoryName(course.category) }}</div>
            <h3 class="course-title">{{ course.title }}</h3>
            <div class="course-teacher">
              <img :src="course.teacherAvatar" alt="教师头像" class="teacher-avatar" />
              <span>{{ course.teacherName }}</span>
            </div>
            <div class="course-rating">
              <el-rate
                v-model="course.rating"
                disabled
                show-score
                score-template="{{ course.rating }}"
              ></el-rate>
              <span class="review-count">({{ course.reviewCount }}条评价)</span>
            </div>
            <div class="course-students"><el-icon size="14"><User /></el-icon> {{ course.studentCount }}人已报名</div>
          </div>
          <div class="course-actions">
            <el-button type="primary" @click="viewCourseDetail(course.id)">查看详情</el-button>
          </div>
        </el-card>
      </div>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.currentPage"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="pagination.total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { Search, User } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

declare interface SearchForm {
  keyword: string
  category: string
  level: string
}

declare interface Course {
  id: number
  title: string
  category: string
  level: string
  image: string
  price: number
  teacherName: string
  teacherAvatar: string
  rating: number
  reviewCount: number
  studentCount: number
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
  pageSize: 10,
  total: 0
})

// 分类名称映射
const categoryMap: Record<string, string> = {
  'math': '数学',
  'english': '英语',
  'programming': '编程',
  'physics': '物理',
  'chemistry': '化学'
}

// 获取分类名称
const getCategoryName = (category: string) => {
  return categoryMap[category] || category
}

// 模拟数据加载
const loadCourses = () => {
  // 实际应用中，这里应该调用API获取数据
  courses.value = [
    {
      id: 1,
      title: '高等数学基础',
      category: 'math',
      level: 'beginner',
      image: 'https://picsum.photos/id/1/400/200',
      price: 299,
      teacherName: '李老师',
      teacherAvatar: 'https://picsum.photos/id/1005/100/100',
      rating: 4.8,
      reviewCount: 120,
      studentCount: 356
    },
    {
      id: 2,
      title: '英语口语提升',
      category: 'english',
      level: 'intermediate',
      image: 'https://picsum.photos/id/20/400/200',
      price: 399,
      teacherName: '王老师',
      teacherAvatar: 'https://picsum.photos/id/1006/100/100',
      rating: 4.7,
      reviewCount: 98,
      studentCount: 289
    },
    {
      id: 3,
      title: 'Python编程入门',
      category: 'programming',
      level: 'beginner',
      image: 'https://picsum.photos/id/48/400/200',
      price: 499,
      teacherName: '张老师',
      teacherAvatar: 'https://picsum.photos/id/1012/100/100',
      rating: 4.9,
      reviewCount: 156,
      studentCount: 421
    },
    {
      id: 4,
      title: '大学物理',
      category: 'physics',
      level: 'intermediate',
      image: 'https://picsum.photos/id/96/400/200',
      price: 349,
      teacherName: '赵老师',
      teacherAvatar: 'https://picsum.photos/id/1025/100/100',
      rating: 4.6,
      reviewCount: 87,
      studentCount: 198
    },
    {
      id: 5,
      title: '有机化学',
      category: 'chemistry',
      level: 'advanced',
      image: 'https://picsum.photos/id/225/400/200',
      price: 399,
      teacherName: '陈老师',
      teacherAvatar: 'https://picsum.photos/id/1027/100/100',
      rating: 4.5,
      reviewCount: 65,
      studentCount: 145
    },
    {
      id: 6,
      title: '数据结构与算法',
      category: 'programming',
      level: 'advanced',
      image: 'https://picsum.photos/id/3/400/200',
      price: 599,
      teacherName: '刘老师',
      teacherAvatar: 'https://picsum.photos/id/1025/100/100',
      rating: 4.9,
      reviewCount: 132,
      studentCount: 287
    }
  ]
  pagination.total = 24 // 模拟总数据量
}

// 搜索课程
const searchCourses = () => {
  ElMessage.info('搜索课程: ' + JSON.stringify(searchForm))
  // 实际应用中，这里应该调用API搜索课程
  pagination.currentPage = 1
  loadCourses() // 模拟重新加载数据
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
  router.push(`/student/courses/${courseId}`)
}

// 分页大小变化
const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  loadCourses() // 模拟重新加载数据
}

// 当前页码变化
const handleCurrentChange = (current: number) => {
  pagination.currentPage = current
  loadCourses() // 模拟重新加载数据
}

// 初始加载数据
loadCourses()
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
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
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