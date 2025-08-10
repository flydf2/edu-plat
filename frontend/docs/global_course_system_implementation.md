# 全局课程系统实现文档

## 功能概述
本文档详细记录了家教平台课程系统的前端实现方案，包括课程列表、课程详情、课程管理和报名功能等核心模块的设计与实现。

## 技术栈
- Vue.js 3.x
- TypeScript
- Vuex/Pinia
- Element Plus
- Axios
- Echarts (用于数据可视化)

## 目录结构
```
src/
├── api/
│   └── course.ts              # 课程相关API
├── components/
│   ├── Course/                # 课程相关组件
│   ├── CourseCard.vue         # 课程卡片组件
│   └── Charts/                # 图表组件
├── views/
│   ├── student/
│   │   ├── CourseList.vue     # 学生课程列表
│   │   └── CourseDetail.vue   # 学生课程详情
│   ├── teacher/
│   │   └── CourseManage.vue   # 教师课程管理
│   └── admin/
│       └── CourseManage.vue   # 管理员课程管理
├── store/
│   └── modules/
│       └── course.ts          # 课程状态
└── utils/
    └── request.ts             # 请求工具
```

## 核心功能实现

### 1. 课程列表与搜索

#### 课程列表组件
```vue
<!-- src/views/student/CourseList.vue -->
<template>
  <div class="course-list-page">
    <el-card class="search-card">
      <el-form :model="searchForm" class="search-form">
        <el-row :gutter="20">
          <el-col :span="6">
            <el-form-item label="课程名称">
              <el-input v-model="searchForm.name" placeholder="请输入课程名称" />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="科目">
              <el-select v-model="searchForm.subjectId" placeholder="请选择科目">
                <el-option value="" label="全部" />
                <el-option
                  v-for="subject in subjects"
                  :key="subject.id"
                  :label="subject.name"
                  :value="subject.id"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="教师">
              <el-input v-model="searchForm.teacherName" placeholder="请输入教师名称" />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="价格范围">
              <el-range-picker
                v-model="searchForm.priceRange"
                type="number"
                placeholder="价格范围"
                :min="0"
                :max="5000"
                range-separator="至"
                value-format="#"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row>
          <el-col :span="24" class="text-right">
            <el-button type="primary" @click="searchCourses">搜索</el-button>
            <el-button @click="resetSearch">重置</el-button>
          </el-col>
        </el-row>
      </el-form>
    </el-card>

    <div class="course-list-container">
      <el-row :gutter="20">
        <el-col :xs="24" :sm="12" :md="8" :lg="6"
          v-for="course in courses"
          :key="course.id"
        >
          <CourseCard :course="course" @enroll="handleEnroll" />
        </el-col>
      </el-row>
    </div>

    <div class="pagination-container">
      <el-pagination
        v-model:current-page="pagination.currentPage"
        v-model:page-size="pagination.pageSize"
        :page-sizes="[12, 24, 36, 48]"
        layout="total, sizes, prev, pager, next, jumper"
        :total="pagination.total"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useCourseStore } from '@/store/modules/course'
import { courseAPI } from '@/api/course'
import CourseCard from '@/components/CourseCard.vue'

const courseStore = useCourseStore()
const subjects = ref([])
const courses = ref([])

const searchForm = reactive({
  name: '',
  subjectId: '',
  teacherName: '',
  priceRange: [] as number[]
})

const pagination = reactive({
  currentPage: 1,
  pageSize: 12,
  total: 0
})

onMounted(async () => {
  try {
    // 获取科目列表
    const subjectsData = await courseAPI.getSubjects()
    subjects.value = subjectsData.subjects
    
    // 加载课程列表
    await loadCourses()
  } catch (error) {
    console.error('Failed to load course list:', error)
    ElMessage.error('加载课程列表失败')
  }
})

const loadCourses = async () => {
  try {
    const params = {
      page: pagination.currentPage,
      pageSize: pagination.pageSize,
      name: searchForm.name,
      subjectId: searchForm.subjectId,
      teacherName: searchForm.teacherName,
      minPrice: searchForm.priceRange[0] || undefined,
      maxPrice: searchForm.priceRange[1] || undefined
    }

    const response = await courseAPI.getCourses(params)
    courses.value = response.items
    pagination.total = response.total
  } catch (error) {
    console.error('Failed to load courses:', error)
    ElMessage.error('加载课程失败')
  }
}

const searchCourses = async () => {
  pagination.currentPage = 1
  await loadCourses()
}

const resetSearch = () => {
  Object.keys(searchForm).forEach(key => {
    if (key === 'priceRange') {
      searchForm[key] = []
    } else {
      searchForm[key] = ''
    }
  })
  pagination.currentPage = 1
  loadCourses()
}

const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  loadCourses()
}

const handleCurrentChange = (current: number) => {
  pagination.currentPage = current
  loadCourses()
}

const handleEnroll = async (courseId: string) => {
  try {
    const response = await courseAPI.enrollCourse(courseId)
    if (response.code === 200) {
      ElMessage.success('报名成功，请前往订单页面支付')
      // 跳转到订单页面
      window.location.href = `/student/orders`
    }
  } catch (error) {
    console.error('Failed to enroll course:', error)
    ElMessage.error('报名失败，请重试')
  }
}
</script>

<style scoped lang="scss">
.course-list-page {
  padding: 20px;
  .search-card {
    margin-bottom: 20px;
  }
  .search-form {
    .el-form-item {
      margin-bottom: 15px;
    }
  }
  .course-list-container {
    margin-bottom: 20px;
  }
  .pagination-container {
    text-align: center;
    margin-top: 20px;
  }
}
</style>
```

#### 课程卡片组件
```vue
<!-- src/components/CourseCard.vue -->
<template>
  <el-card class="course-card">
    <div class="course-image-container">
      <img :src="course.coverImage" alt="课程封面" class="course-image" />
      <div class="course-price-tag">{{ course.price }}元/课时</div>
    </div>
    <div class="course-info">
      <h3 class="course-title">{{ course.name }}</h3>
      <div class="course-teacher">
        <img :src="course.teacherAvatar" alt="教师头像" class="teacher-avatar" />
        <span>{{ course.teacherName }}</span>
        <span class="teacher-tag">{{ course.teacherTitle }}</span>
      </div>
      <div class="course-meta">
        <span class="meta-item">{{ course.subjectName }}</span>
        <span class="meta-item">{{ course.level }}</span>
        <span class="meta-item">{{ course.studentCount }}人已报名</span>
      </div>
      <div class="course-rating">
        <el-rate
          v-model="course.rating"
          disabled
          allow-half
          :max="5"
        />
        <span class="rating-text">{{ course.rating.toFixed(1) }}</span>
      </div>
      <div class="course-actions">
        <el-button type="primary" @click="handleEnroll">立即报名</el-button>
        <el-button @click="viewDetail">查看详情</el-button>
      </div>
    </div>
  </el-card>
</template>

<script setup lang="ts">
import { defineProps, defineEmits } from 'vue'

interface CourseItem {
  id: string
  name: string
  coverImage: string
  price: number
  teacherName: string
  teacherAvatar: string
  teacherTitle: string
  subjectName: string
  level: string
  studentCount: number
  rating: number
}

const props = defineProps<{
  course: CourseItem
}>()

const emit = defineEmits<{
  (e: 'enroll', courseId: string): void
}>()

const handleEnroll = () => {
  emit('enroll', props.course.id)
}

const viewDetail = () => {
  window.location.href = `/student/course/${props.course.id}`
}
</script>

<style scoped lang="scss">
.course-card {
  height: 100%;
  display: flex;
  flex-direction: column;
  .course-image-container {
    position: relative;
    height: 180px;
    overflow: hidden;
    .course-image {
      width: 100%;
      height: 100%;
      object-fit: cover;
      transition: transform 0.3s;
      &:hover {
        transform: scale(1.05);
      }
    }
    .course-price-tag {
      position: absolute;
      top: 10px;
      right: 10px;
      background-color: #ff4d4f;
      color: white;
      padding: 2px 8px;
      border-radius: 4px;
      font-size: 14px;
      font-weight: bold;
    }
  }
  .course-info {
    padding: 15px;
    flex: 1;
    display: flex;
    flex-direction: column;
    .course-title {
      font-size: 16px;
      font-weight: bold;
      margin-bottom: 10px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .course-teacher {
      display: flex;
      align-items: center;
      margin-bottom: 10px;
      .teacher-avatar {
        width: 30px;
        height: 30px;
        border-radius: 50%;
        margin-right: 8px;
      }
      .teacher-tag {
        margin-left: 8px;
        background-color: #e6f7ff;
        color: #1890ff;
        padding: 2px 6px;
        border-radius: 4px;
        font-size: 12px;
      }
    }
    .course-meta {
      display: flex;
      flex-wrap: wrap;
      margin-bottom: 10px;
      .meta-item {
        background-color: #f5f5f5;
        color: #666;
        padding: 2px 6px;
        border-radius: 4px;
        font-size: 12px;
        margin-right: 6px;
        margin-bottom: 6px;
      }
    }
    .course-rating {
      display: flex;
      align-items: center;
      margin-bottom: 15px;
      .rating-text {
        margin-left: 5px;
        color: #666;
      }
    }
    .course-actions {
      display: flex;
      justify-content: space-between;
      margin-top: auto;
      button {
        width: 48%;
      }
    }
  }
}
</style>
```

### 2. 课程详情页

```vue
<!-- src/views/student/CourseDetail.vue -->
<template>
  <div class="course-detail-page">
    <el-card v-if="course" class="course-detail-card">
      <div class="course-header">
        <img :src="course.coverImage" alt="课程封面" class="course-cover" />
        <div class="course-basic-info">
          <h1 class="course-title">{{ course.name }}</h1>
          <div class="course-teacher">
            <img :src="course.teacherAvatar" alt="教师头像" class="teacher-avatar" />
            <div class="teacher-info">
              <p class="teacher-name">{{ course.teacherName }}</p>
              <p class="teacher-title">{{ course.teacherTitle }}</p>
            </div>
          </div>
          <div class="course-meta">
            <span class="meta-item">{{ course.subjectName }}</span>
            <span class="meta-item">{{ course.level }}</span>
            <span class="meta-item">{{ course.studentCount }}人已报名</span>
            <span class="meta-item">{{ course.duration }}课时</span>
          </div>
          <div class="course-rating">
            <el-rate
              v-model="course.rating"
              disabled
              allow-half
              :max="5"
            />
            <span class="rating-text">{{ course.rating.toFixed(1) }} ({{ course.reviewCount }}条评价)</span>
          </div>
          <div class="course-price">
            <span class="original-price" v-if="course.originalPrice">¥{{ course.originalPrice }}</span>
            <span class="current-price">¥{{ course.price }}<span class="price-unit">/课时</span></span>
          </div>
          <div class="course-actions">
            <el-button type="primary" size="large" @click="handleEnroll">立即报名</el-button>
            <el-button size="large" @click="addToFavorite">收藏课程</el-button>
          </div>
        </div>
      </div>

      <div class="course-tabs">
        <el-tabs v-model="activeTab" type="card">
          <el-tab-pane label="课程介绍" name="introduction">
            <div class="tab-content" v-html="course.introduction"></div>
          </el-tab-pane>
          <el-tab-pane label="课程大纲" name="syllabus">
            <div class="syllabus-content">
              <el-timeline v-for="(chapter, index) in course.syllabus" :key="index">
                <el-timeline-item :timestamp="`第${index + 1}章`">
                  <el-card>
                    <h3 class="chapter-title">{{ chapter.title }}</h3>
                    <ul class="lesson-list">
                      <li v-for="(lesson, lessonIndex) in chapter.lessons" :key="lessonIndex">
                        <span class="lesson-title">{{ lesson.title }}</span>
                        <span class="lesson-duration">{{ lesson.duration }}分钟</span>
                      </li>
                    </ul>
                  </el-card>
                </el-timeline-item>
              </el-timeline>
            </div>
          </el-tab-pane>
          <el-tab-pane label="教师介绍" name="teacher">
            <div class="teacher-content">
              <div class="teacher-profile">
                <img :src="course.teacherAvatar" alt="教师头像" class="teacher-profile-avatar" />
                <div class="teacher-profile-info">
                  <h3>{{ course.teacherName }}</h3>
                  <p class="teacher-profile-title">{{ course.teacherTitle }}</p>
                  <p class="teacher-profile-experience">{{ course.teacherExperience }}年教学经验</p>
                  <div class="teacher-profile-rating">
                    <el-rate
                      v-model="course.teacherRating"
                      disabled
                      allow-half
                      :max="5"
                    />
                    <span>{{ course.teacherRating.toFixed(1) }}</span>
                  </div>
                </div>
              </div>
              <div class="teacher-introduction" v-html="course.teacherIntroduction"></div>
            </div>
          </el-tab-pane>
          <el-tab-pane label="学员评价" name="reviews">
            <div class="reviews-content">
              <div v-for="(review, index) in course.reviews" :key="index" class="review-item">
                <div class="review-header">
                  <img :src="review.userAvatar" alt="用户头像" class="review-user-avatar" />
                  <div class="review-user-info">
                    <p class="review-user-name">{{ review.userName }}</p>
                    <p class="review-date">{{ formatDate(review.createdAt) }}</p>
                  </div>
                  <div class="review-rating">
                    <el-rate
                      v-model="review.rating"
                      disabled
                      allow-half
                      :max="5"
                      size="small"
                    />
                  </div>
                </div>
                <div class="review-content">{{ review.content }}</div>
                <div class="review-images" v-if="review.images.length > 0">
                  <img v-for="(img, imgIndex) in review.images" :key="imgIndex" :src="img" alt="评价图片" class="review-image" />
                </div>
              </div>
              <el-pagination
                v-model:current-page="reviewPagination.currentPage"
                v-model:page-size="reviewPagination.pageSize"
                :page-sizes="[5, 10, 15, 20]"
                layout="total, sizes, prev, pager, next, jumper"
                :total="course.reviewCount"
                @size-change="handleReviewSizeChange"
                @current-change="handleReviewCurrentChange"
              />
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElLoading } from 'element-plus'
import { useRoute } from 'vue-router'
import { courseAPI } from '@/api/course'
import { formatDate } from '@/utils/format'

const route = useRoute()
const courseId = route.params.id as string
const course = ref<any>(null)
const activeTab = ref('introduction')
const reviewPagination = ref({
  currentPage: 1,
  pageSize: 5
})

onMounted(async () => {
  const loading = ElLoading.service({
    lock: true,
    text: '加载中...',
    background: 'rgba(0, 0, 0, 0.7)'
  })

  try {
    await loadCourseDetail()
  } catch (error) {
    console.error('Failed to load course detail:', error)
    ElMessage.error('加载课程详情失败')
  } finally {
    loading.close()
  }
})

const loadCourseDetail = async () => {
  try {
    const params = {
      page: reviewPagination.value.currentPage,
      pageSize: reviewPagination.value.pageSize
    }

    const response = await courseAPI.getCourseDetail(courseId, params)
    course.value = response
  } catch (error) {
    console.error('Failed to load course detail:', error)
    throw error
  }
}

const handleEnroll = async () => {
  try {
    const response = await courseAPI.enrollCourse(courseId)
    if (response.code === 200) {
      ElMessage.success('报名成功，请前往订单页面支付')
      // 跳转到订单页面
      window.location.href = `/student/orders`
    }
  } catch (error) {
    console.error('Failed to enroll course:', error)
    ElMessage.error('报名失败，请重试')
  }
}

const addToFavorite = async () => {
  try {
    const response = await courseAPI.addFavorite(courseId)
    if (response.code === 200) {
      ElMessage.success('收藏成功')
      // 更新收藏状态
      if (course.value) {
        course.value.isFavorite = true
        course.value.favoriteCount++
      }
    }
  } catch (error) {
    console.error('Failed to add favorite:', error)
    ElMessage.error('收藏失败，请重试')
  }
}

const handleReviewSizeChange = (size: number) => {
  reviewPagination.value.pageSize = size
  loadCourseDetail()
}

const handleReviewCurrentChange = (current: number) => {
  reviewPagination.value.currentPage = current
  loadCourseDetail()
}
</script>

<style scoped lang="scss">
.course-detail-page {
  padding: 20px;
  .course-detail-card {
    .course-header {
      display: flex;
      margin-bottom: 20px;
      .course-cover {
        width: 400px;
        height: 240px;
        object-fit: cover;
        margin-right: 20px;
      }
      .course-basic-info {
        flex: 1;
        .course-title {
          font-size: 24px;
          font-weight: bold;
          margin-bottom: 15px;
        }
        .course-teacher {
          display: flex;
          align-items: center;
          margin-bottom: 15px;
          .teacher-avatar {
            width: 40px;
            height: 40px;
            border-radius: 50%;
            margin-right: 10px;
          }
          .teacher-info {
            .teacher-name {
              font-weight: bold;
            }
            .teacher-title {
              color: #666;
              font-size: 14px;
            }
          }
        }
        .course-meta {
          display: flex;
          flex-wrap: wrap;
          margin-bottom: 15px;
          .meta-item {
            background-color: #f5f5f5;
            color: #666;
            padding: 4px 8px;
            border-radius: 4px;
            font-size: 14px;
            margin-right: 10px;
            margin-bottom: 10px;
          }
        }
        .course-rating {
          display: flex;
          align-items: center;
          margin-bottom: 15px;
          .rating-text {
            margin-left: 10px;
            color: #666;
          }
        }
        .course-price {
          margin-bottom: 20px;
          .original-price {
            color: #999;
            text-decoration: line-through;
            margin-right: 10px;
            font-size: 16px;
          }
          .current-price {
            color: #ff4d4f;
            font-size: 24px;
            font-weight: bold;
            .price-unit {
              font-size: 16px;
              font-weight: normal;
            }
          }
        }
        .course-actions {
          display: flex;
          button {
            margin-right: 10px;
            width: 160px;
          }
        }
      }
    }
    .course-tabs {
      margin-top: 20px;
      .tab-content {
        padding: 20px 0;
      }
      .syllabus-content {
        padding: 20px 0;
        .chapter-title {
          font-size: 18px;
          font-weight: bold;
          margin-bottom: 10px;
        }
        .lesson-list {
          list-style: none;
          padding-left: 20px;
          .lesson-item {
            display: flex;
            justify-content: space-between;
            padding: 8px 0;
            border-bottom: 1px dashed #eee;
            .lesson-title {
              font-size: 14px;
            }
            .lesson-duration {
              color: #999;
              font-size: 12px;
            }
          }
        }
      }
      .teacher-content {
        padding: 20px 0;
        .teacher-profile {
          display: flex;
          margin-bottom: 20px;
          .teacher-profile-avatar {
            width: 100px;
            height: 100px;
            border-radius: 50%;
            margin-right: 20px;
          }
          .teacher-profile-info {
            .teacher-profile-title {
              color: #1890ff;
              margin-bottom: 10px;
            }
            .teacher-profile-experience {
              color: #666;
              margin-bottom: 10px;
            }
          }
        }
        .teacher-introduction {
          line-height: 1.6;
        }
      }
      .reviews-content {
        padding: 20px 0;
        .review-item {
          margin-bottom: 20px;
          padding-bottom: 20px;
          border-bottom: 1px solid #eee;
          .review-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 10px;
            .review-user-avatar {
              width: 40px;
              height: 40px;
              border-radius: 50%;
              margin-right: 10px;
            }
            .review-user-info {
              flex: 1;
              .review-user-name {
                font-weight: bold;
              }
              .review-date {
                color: #999;
                font-size: 12px;
              }
            }
          }
          .review-content {
            margin-bottom: 10px;
            line-height: 1.6;
          }
          .review-images {
            display: flex;
            .review-image {
              width: 100px;
              height: 100px;
              object-fit: cover;
              margin-right: 10px;
              border-radius: 4px;
            }
          }
        }
      }
    }
  }
}
</style>
```

### 3. 课程管理功能

```vue
<!-- src/views/teacher/CourseManage.vue -->
<template>
  <div class="course-manage-page">
    <el-card class="action-card">
      <div class="actions">
        <el-button type="primary" @click="createCourse">创建新课程</el-button>
        <el-input
          v-model="searchKeyword"
          placeholder="搜索课程名称"
          class="search-input"
          prefix-icon="Search"
          @keyup.enter="searchCourses"
        />
      </div>
    </el-card>

    <el-card class="course-table-card">
      <el-table v-loading="loading" :data="courses" style="width: 100%">
        <el-table-column prop="id" label="课程ID" width="80" />
        <el-table-column label="课程封面" width="100">
          <template #default="scope">
            <img :src="scope.row.coverImage" alt="课程封面" class="course-cover-table" />
          </template>
        </el-table-column>
        <el-table-column prop="name" label="课程名称" width="200" />
        <el-table-column prop="subjectName" label="科目" width="100" />
        <el-table-column prop="level" label="难度级别" width="100" />
        <el-table-column prop="price" label="价格(元/课时)" width="120" />
        <el-table-column prop="studentCount" label="报名人数" width="100" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag
              :type="scope.row.status === 'published' ? 'success' : 'warning'"
              size="small"
            >
              {{ scope.row.status === 'published' ? '已发布' : '草稿' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="scope">
            <el-button
              type="primary"
              size="small"
              @click="editCourse(scope.row.id)"
              :disabled="scope.row.status === 'published'"
            >
              编辑
            </el-button>
            <el-button
              type="success"
              size="small"
              @click="publishCourse(scope.row.id)"
              :disabled="scope.row.status === 'published'"
            >
              发布
            </el-button>
            <el-button
              type="danger"
              size="small"
              @click="deleteCourse(scope.row.id)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.currentPage"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 30, 50]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="pagination.total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElConfirm } from 'element-plus'
import { courseAPI } from '@/api/course'

const loading = ref(false)
const courses = ref([])
const searchKeyword = ref('')

const pagination = reactive({
  currentPage: 1,
  pageSize: 10,
  total: 0
})

onMounted(async () => {
  await loadCourses()
})

const loadCourses = async () => {
  try {
    loading.value = true
    const params = {
      page: pagination.currentPage,
      pageSize: pagination.pageSize,
      name: searchKeyword.value
    }

    const response = await courseAPI.getTeacherCourses(params)
    courses.value = response.items
    pagination.total = response.total
  } catch (error) {
    console.error('Failed to load courses:', error)
    ElMessage.error('加载课程失败')
  } finally {
    loading.value = false
  }
}

const searchCourses = async () => {
  pagination.currentPage = 1
  await loadCourses()
}

const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  loadCourses()
}

const handleCurrentChange = (current: number) => {
  pagination.currentPage = current
  loadCourses()
}

const createCourse = () => {
  window.location.href = '/teacher/course/create'
}

const editCourse = (courseId: string) => {
  window.location.href = `/teacher/course/edit/${courseId}`
}

const publishCourse = async (courseId: string) => {
  try {
    ElConfirm('确认发布该课程吗？发布后将无法编辑课程基本信息。', '提示', {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      type: 'warning'
    })
      .then(async () => {
        const response = await courseAPI.publishCourse(courseId)
        if (response.code === 200) {
          ElMessage.success('课程发布成功')
          loadCourses()
        }
      })
      .catch(() => {
        // 取消操作
      })
  } catch (error) {
    console.error('Failed to publish course:', error)
    ElMessage.error('发布课程失败')
  }
}

const deleteCourse = async (courseId: string) => {
  try {
    ElConfirm('确认删除该课程吗？删除后将无法恢复。', '警告', {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      type: 'error'
    })
      .then(async () => {
        const response = await courseAPI.deleteCourse(courseId)
        if (response.code === 200) {
          ElMessage.success('课程删除成功')
          loadCourses()
        }
      })
      .catch(() => {
        // 取消操作
      })
  } catch (error) {
    console.error('Failed to delete course:', error)
    ElMessage.error('删除课程失败')
  }
}
</script>

<style scoped lang="scss">
.course-manage-page {
  padding: 20px;
  .action-card {
    margin-bottom: 20px;
    .actions {
      display: flex;
      justify-content: space-between;
      align-items: center;
      .search-input {
        width: 300px;
      }
    }
  }
  .course-table-card {
    .course-cover-table {
      width: 60px;
      height: 40px;
      object-fit: cover;
      border-radius: 4px;
    }
    .pagination-container {
      margin-top: 20px;
      text-align: center;
    }
  }
}
</style>
```

## API集成

### 课程相关API
```typescript
// src/api/course.ts
import request from '@/utils/request'

export interface CourseParams {
  page?: number
  pageSize?: number
  name?: string
  subjectId?: string
  teacherName?: string
  minPrice?: number
  maxPrice?: number
}

export interface CourseItem {
  id: string
  name: string
  coverImage: string
  price: number
  originalPrice?: number
  teacherId: string
  teacherName: string
  teacherAvatar: string
  teacherTitle: string
  teacherExperience: number
  teacherRating: number
  subjectId: string
  subjectName: string
  level: string
  duration: number
  studentCount: number
  rating: number
  reviewCount: number
  status: 'draft' | 'published'
  createdAt: string
  updatedAt: string
}

export interface CourseDetail extends CourseItem {
  introduction: string
  teacherIntroduction: string
  syllabus: Array<{
    title: string
    lessons: Array<{
      title: string
      duration: number
    }>
  }>
  reviews: Array<{
    id: string
    userId: string
    userName: string
    userAvatar: string
    rating: number
    content: string
    images: string[]
    createdAt: string
  }>
  isFavorite: boolean
  favoriteCount: number
}

export const courseAPI = {
  // 获取课程列表
  getCourses: (params?: CourseParams) => {
    return request<{
      items: CourseItem[]
      total: number
    }>({
      url: '/api/v1/courses',
      method: 'get',
      params
    })
  },
  
  // 获取教师的课程列表
  getTeacherCourses: (params?: CourseParams) => {
    return request<{
      items: CourseItem[]
      total: number
    }>({
      url: '/api/v1/teachers/courses',
      method: 'get',
      params
    })
  },
  
  // 获取课程详情
  getCourseDetail: (courseId: string, params?: { page?: number, pageSize?: number }) => {
    return request<CourseDetail>({
      url: `/api/v1/courses/${courseId}`,
      method: 'get',
      params
    })
  },
  
  // 创建课程
  createCourse: (data: any) => {
    return request({
      url: '/api/v1/teachers/courses',
      method: 'post',
      data
    })
  },
  
  // 更新课程
  updateCourse: (courseId: string, data: any) => {
    return request({
      url: `/api/v1/teachers/courses/${courseId}`,
      method: 'put',
      data
    })
  },
  
  // 发布课程
  publishCourse: (courseId: string) => {
    return request({
      url: `/api/v1/teachers/courses/${courseId}/publish`,
      method: 'post'
    })
  },
  
  // 删除课程
  deleteCourse: (courseId: string) => {
    return request({
      url: `/api/v1/teachers/courses/${courseId}`,
      method: 'delete'
    })
  },
  
  // 报名课程
  enrollCourse: (courseId: string) => {
    return request({
      url: `/api/v1/students/courses/${courseId}/enroll`,
      method: 'post'
    })
  },
  
  // 添加收藏
  addFavorite: (courseId: string) => {
    return request({
      url: `/api/v1/courses/${courseId}/favorite`,
      method: 'post'
    })
  },
  
  // 获取科目列表
  getSubjects: () => {
    return request({
      url: '/api/v1/subjects',
      method: 'get'
    })
  }
}
```

## 状态管理

### 课程状态管理
```typescript
// src/store/modules/course.ts
import { defineStore } from 'pinia'
import { courseAPI, type CourseItem, type CourseDetail } from '@/api/course'

export interface CourseState {
  courseList: CourseItem[]
  currentCourse: CourseDetail | null
  subjects: any[]
  total: number
  loading: boolean
}

export const useCourseStore = defineStore('course', {
  state: (): CourseState => ({
    courseList: [],
    currentCourse: null,
    subjects: [],
    total: 0,
    loading: false
  }),
  
  actions: {
    // 获取课程列表
    async fetchCourses(params?: any) {
      try {
        this.loading = true
        const response = await courseAPI.getCourses(params)
        this.courseList = response.items
        this.total = response.total
        return response
      } catch (error) {
        console.error('Failed to fetch courses:', error)
        throw error
      } finally {
        this.loading = false
      }
    },
    
    // 获取课程详情
    async fetchCourseDetail(courseId: string, params?: any) {
      try {
        this.loading = true
        const response = await courseAPI.getCourseDetail(courseId, params)
        this.currentCourse = response
        return response
      } catch (error) {
        console.error('Failed to fetch course detail:', error)
        throw error
      } finally {
        this.loading = false
      }
    },
    
    // 获取科目列表
    async fetchSubjects() {
      try {
        const response = await courseAPI.getSubjects()
        this.subjects = response.subjects
        return response
      } catch (error) {
        console.error('Failed to fetch subjects:', error)
        throw error
      }
    }
  }
})
```

## 实现难点及解决方案

### 1. 富文本编辑器集成
- **问题**: 课程介绍和教师介绍需要富文本编辑功能
- **解决方案**: 
  1. 集成TinyMCE或Quill等富文本编辑器
  2. 实现服务端渲染和客户端编辑的兼容性处理
  3. 添加图片上传和处理功能

### 2. 课程搜索和筛选
- **问题**: 需要实现多条件组合搜索和排序功能
- **解决方案**: 
  1. 使用URL参数保存搜索状态，支持页面刷新和分享
  2. 实现搜索条件的本地缓存
  3. 优化大数据量下的搜索性能

### 3. 课程大纲管理
- **问题**: 课程章节和课时的层级管理和排序
- **解决方案**: 
  1. 使用拖拽排序组件实现可视化排序
  2. 设计递归组件处理无限层级的课程结构
  3. 实现课程内容的批量导入和导出

## 后续优化方向
1. 实现课程内容的在线预览功能
2. 添加课程推荐算法，基于用户兴趣和历史行为
3. 优化课程列表的加载性能，实现虚拟滚动
4. 增加课程评价的情感分析，提取关键词和建议
5. 实现课程数据的可视化统计，帮助教师优化教学内容