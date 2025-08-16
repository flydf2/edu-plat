<template>
  <div class="teacher-profile-page">
    <div class="container">
      <div class="page-header">
        <h1>教师详情</h1>
        <el-button type="primary" @click="contactTeacher" v-if="teacher.id">联系教师</el-button>
      </div>

      <!-- 教师基本信息 -->
      <div class="teacher-basic-info">
        <div class="avatar-container">
          <img :src="teacher.avatar || 'https://picsum.photos/200/200'" alt="教师头像" class="teacher-avatar">
        </div>
        <div class="info-container">
          <div class="name-rating">
            <h2>{{ teacher.name }}</h2>
            <div class="rating-container">
              <el-rate v-model="teacher.rating" disabled :max="5" show-score score-template="{{ teacher.rating }}" />
              <span class="review-count">({{ teacher.reviewCount }} 条评价)</span>
            </div>
          </div>
          <div class="subject-teaching-method">
            <span class="subject-tag">{{ formatSubject(teacher.subject) }}</span>
            <span class="method-tag">{{ formatTeachingMethod(teacher.teachingMethod) }}</span>
          </div>
          <div class="experience-price">
            <span class="experience">{{ teacher.experience }}年教学经验</span>
            <span class="price">¥{{ teacher.hourlyRate }}/小时</span>
          </div>
          <div class="location">
            <Location size="16" class="location-icon" />
            <span>{{ teacher.location || '未设置' }}</span>
          </div>
        </div>
      </div>

      <!-- 教师介绍 -->
      <el-card class="info-card" style="margin-bottom: 20px;">
        <template #header>
          <div class="card-header">
            <span>教师介绍</span>
          </div>
        </template>
        <div class="introduction-content">
          <p>{{ teacher.introduction || '暂无介绍' }}</p>
        </div>
      </el-card>

      <!-- 教学特点 -->
      <el-card class="info-card" style="margin-bottom: 20px;">
        <template #header>
          <div class="card-header">
            <span>教学特点</span>
          </div>
        </template>
        <div class="teaching-features">
          <div v-for="feature in teacher.teachingFeatures" :key="feature.id" class="feature-item">
            <div class="feature-icon">{{ feature.icon }}</div>
            <div class="feature-text">
              <h4>{{ feature.title }}</h4>
              <p>{{ feature.description }}</p>
            </div>
          </div>
        </div>
      </el-card>

      <!-- 教学经历 -->
      <el-card class="info-card" style="margin-bottom: 20px;">
        <template #header>
          <div class="card-header">
            <span>教学经历</span>
          </div>
        </template>
        <div class="teaching-experiences">
          <div v-for="exp in teacher.experiences" :key="exp.id" class="experience-item">
            <div class="experience-time">
              <span>{{ exp.startDate }} - {{ exp.endDate || '至今' }}</span>
            </div>
            <div class="experience-details">
              <h4>{{ exp.title }}</h4>
              <p>{{ exp.organization }}</p>
              <p>{{ exp.description }}</p>
            </div>
          </div>
        </div>
      </el-card>

      <!-- 评价列表 -->
      <el-card class="info-card">
        <template #header>
          <div class="card-header">
            <span>学生评价</span>
          </div>
        </template>

        <!-- 空状态 -->
        <div v-if="teacher.reviews.length === 0" class="empty-state">
          <el-empty description="暂无评价" />
        </div>

        <!-- 评价列表 -->
        <div v-else class="reviews-list">
          <div v-for="review in teacher.reviews" :key="review.id" class="review-item">
            <div class="reviewer-info">
              <img :src="review.studentAvatar || 'https://picsum.photos/200/200?random=' + review.id" alt="学生头像" class="reviewer-avatar">
              <div class="reviewer-details">
                <h4>{{ review.studentName }}</h4>
                <div class="review-rating-time">
                  <el-rate v-model="review.rating" disabled :max="5" :show-score="false" />
                  <span class="review-time">{{ formatDate(review.createdAt) }}</span>
                </div>
              </div>
            </div>
            <div class="review-content">
              <p>{{ review.content }}</p>
              <div v-if="review.reply" class="review-reply">
                <div class="reply-header">
                  <img :src="teacher.avatar || 'https://picsum.photos/200/200'" alt="教师头像" class="teacher-avatar-small">
                  <span class="teacher-name">{{ teacher.name }} 回复</span>
                </div>
                <p class="reply-content">{{ review.reply }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- 分页 -->
        <div class="pagination-container" v-if="teacher.reviews.length > 0">
          <el-pagination
            v-model:current-page="currentPage"
            :page-size="pageSize"
            layout="total, prev, pager, next"
            :total="teacher.reviewCount"
            @current-change="handleCurrentChange"
          />
        </div>
      </el-card>

      <!-- 相关课程 -->
      <el-card class="info-card" style="margin-top: 20px;">
        <template #header>
          <div class="card-header">
            <span>相关课程</span>
          </div>
        </template>

        <!-- 空状态 -->
        <div v-if="teacher.courses.length === 0" class="empty-state">
          <el-empty description="暂无课程" />
        </div>

        <!-- 课程列表 -->
        <div v-else class="courses-list">
          <div v-for="course in teacher.courses" :key="course.id" class="course-item" @click="viewCourseDetail(course.id)">
            <div class="course-image">
              <img :src="course.coverImage || 'https://picsum.photos/400/200?random=' + course.id" alt="课程封面">
            </div>
            <div class="course-details">
              <h4>{{ course.title }}</h4>
              <p class="course-description">{{ course.description }}</p>
              <div class="course-info">
                <span class="course-price">¥{{ course.price }}</span>
                <span class="course-students">{{ course.studentCount }} 学生已报名</span>
              </div>
            </div>
          </div>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Location, Clock, Star, BookOpen, User, Message } from '@element-plus/icons-vue'

// 临时声明API模块，实际开发中应替换为真实API
const teacherAPI = {
  getTeacherProfile: async (teacherId: number) => {
    // 模拟API请求
    return {
      id: teacherId,
      name: '张数学老师',
      avatar: 'https://picsum.photos/200/200?random=1',
      subject: 'math',
      teachingMethod: 'both',
      experience: 5,
      hourlyRate: 150,
      location: '北京市海淀区',
      rating: 4.8,
      reviewCount: 56,
      introduction: '毕业于北京大学数学系，拥有5年高中数学教学经验，擅长高考数学冲刺辅导，尤其是几何和代数部分。注重培养学生的解题思路和数学思维能力，教学风格生动有趣，深受学生喜爱。',
      teachingFeatures: [
        {
          id: 1,
          icon: '📚',
          title: '系统讲解',
          description: '循序渐进，系统讲解数学知识点，帮助学生构建完整知识体系。'
        },
        {
          id: 2,
          icon: '🔍',
          title: '真题解析',
          description: '深入分析历年高考真题，总结解题技巧和规律。'
        },
        {
          id: 3,
          icon: '💡',
          title: '思维训练',
          description: '注重数学思维训练，培养学生独立解题能力。'
        }
      ],
      experiences: [
        {
          id: 1,
          startDate: '2018-09',
          endDate: '至今',
          title: '数学教师',
          organization: '北京某重点高中',
          description: '担任高中数学教师，负责高三数学教学工作，所带班级学生高考数学平均分达到135分以上。'
        },
        {
          id: 2,
          startDate: '2016-09',
          endDate: '2018-08',
          title: '数学教师',
          organization: '北京某教育培训机构',
          description: '担任高中数学培训教师，专注于高考数学辅导，帮助学生提高数学成绩。'
        }
      ],
      reviews: [
        {
          id: 1,
          studentId: 1001,
          studentName: '李同学',
          studentAvatar: 'https://picsum.photos/200/200?random=101',
          rating: 5,
          content: '张老师讲课非常清晰，解题思路很独特，帮助我解决了很多数学难题，高考数学考了142分，非常感谢张老师！',
          createdAt: '2023-06-10T10:30:00Z',
          reply: '感谢你的认可，看到你取得好成绩我也很开心，继续加油！'
        },
        {
          id: 2,
          studentId: 1002,
          studentName: '王同学',
          studentAvatar: 'https://picsum.photos/200/200?random=102',
          rating: 4,
          content: '张老师教学经验丰富，讲解耐心细致，我的数学成绩从90分提高到了120分，非常满意。',
          createdAt: '2023-05-15T14:20:00Z',
          reply: '谢谢你的反馈，继续努力，你会取得更好的成绩！'
        },
        {
          id: 3,
          studentId: 1003,
          studentName: '赵同学',
          studentAvatar: 'https://picsum.photos/200/200?random=103',
          rating: 5,
          content: '张老师的解题方法很巧妙，让我对数学产生了兴趣，不再害怕数学了，非常感谢！',
          createdAt: '2023-04-20T09:15:00Z',
          reply: '兴趣是最好的老师，很高兴你对数学产生了兴趣，继续保持！'
        }
      ],
      courses: [
        {
          id: 1,
          title: '高考数学冲刺班',
          description: '针对高考数学进行系统复习和冲刺训练，帮助学生在高考中取得优异成绩。',
          coverImage: 'https://picsum.photos/400/200?random=201',
          price: 2980,
          studentCount: 156
        },
        {
          id: 2,
          title: '高中数学几何专项突破',
          description: '专注于高中数学几何部分的专项训练，帮助学生攻克几何难题。',
          coverImage: 'https://picsum.photos/400/200?random=202',
          price: 1980,
          studentCount: 98
        }
      ]
    }
  }
}

// 类型定义
interface Teacher {
  id: number
  name: string
  avatar?: string
  subject: string
  teachingMethod: string
  experience: number
  hourlyRate: number
  location?: string
  rating: number
  reviewCount: number
  introduction?: string
  teachingFeatures: Array<{
    id: number
    icon: string
    title: string
    description: string
  }>
  experiences: Array<{
    id: number
    startDate: string
    endDate?: string
    title: string
    organization: string
    description: string
  }>
  reviews: Array<{
    id: number
    studentId: number
    studentName: string
    studentAvatar?: string
    rating: number
    content: string
    createdAt: string
    reply?: string
  }>
  courses: Array<{
    id: number
    title: string
    description: string
    coverImage?: string
    price: number
    studentCount: number
  }>
}

const router = useRouter()
const route = useRoute()
const teacherId = Number(route.params.id || 0)

// 状态定义
const teacher = ref<Teacher>({} as Teacher)
const loading = ref(true)
const currentPage = ref(1)
const pageSize = ref(5)

// 格式化函数
const formatDate = (dateString: string) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  }).format(date)
}

const formatSubject = (subject: string) => {
  const subjectMap: Record<string, string> = {
    'math': '数学',
    'physics': '物理',
    'english': '英语',
    'chemistry': '化学',
    'biology': '生物',
    'history': '历史',
    'geography': '地理',
    'politics': '政治',
    'computer': '计算机',
    'art': '美术',
    'music': '音乐',
    'sports': '体育',
    'other': '其他'
  }
  return subjectMap[subject] || subject
}

const formatTeachingMethod = (method: string) => {
  const methodMap: Record<string, string> = {
    'online': '线上教学',
    'offline': '线下教学',
    'both': '线上/线下'
  }
  return methodMap[method] || method
}

// 获取教师详情
const fetchTeacherProfile = async () => {
  try {
    loading.value = true
    const response = await teacherAPI.getTeacherProfile(teacherId)
    teacher.value = response
  } catch (error: any) {
    ElMessage.error('获取教师详情失败：' + (error.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

// 联系教师
const contactTeacher = () => {
  ElMessage.info('跳转到消息界面与教师联系')
  // 实际开发中应跳转到消息界面
}

// 查看课程详情
const viewCourseDetail = (courseId: number) => {
  router.push(`/student/course-detail/${courseId}`)
}

// 分页变化处理
const handleCurrentChange = (current: number) => {
  currentPage.value = current
  // 实际开发中应根据分页加载不同的评价数据
}

// 组件挂载时执行
onMounted(() => {
  if (teacherId) {
    fetchTeacherProfile()
  } else {
    ElMessage.error('无效的教师ID')
    router.push('/student/order-management')
  }
})
</script>

<style scoped lang="scss">
.teacher-profile-page {
  min-height: 100vh;
  background-color: #f5f7fa;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  h1 {
    font-size: 24px;
    font-weight: 600;
    color: #303133;
    margin: 0;
  }
}

// 教师基本信息
.teacher-basic-info {
  display: flex;
  margin-bottom: 20px;
  padding: 20px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.08);

  .avatar-container {
    flex-shrink: 0;
    width: 160px;
    height: 160px;
    border-radius: 8px;
    overflow: hidden;
    .teacher-avatar {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
  }

  .info-container {
    flex: 1;
    margin-left: 20px;
    display: flex;
    flex-direction: column;
    justify-content: center;

    .name-rating {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      margin-bottom: 10px;

      h2 {
        font-size: 22px;
        font-weight: 600;
        color: #303133;
        margin: 0;
      }

      .rating-container {
        display: flex;
        flex-direction: column;
        align-items: flex-end;

        .review-count {
          font-size: 14px;
          color: #606266;
          margin-top: 4px;
        }
      }
    }

    .subject-teaching-method {
      display: flex;
      gap: 10px;
      margin-bottom: 10px;

      .subject-tag {
        background-color: #e6f7ff;
        color: #1890ff;
        padding: 4px 10px;
        border-radius: 4px;
        font-size: 14px;
      }

      .method-tag {
        background-color: #fff0f6;
        color: #f5222d;
        padding: 4px 10px;
        border-radius: 4px;
        font-size: 14px;
      }
    }

    .experience-price {
      display: flex;
      gap: 20px;
      margin-bottom: 10px;

      .experience {
        color: #606266;
        font-size: 14px;
      }

      .price {
        color: #f5222d;
        font-size: 16px;
        font-weight: 600;
      }
    }

    .location {
      display: flex;
      align-items: center;
      color: #606266;
      font-size: 14px;

      .location-icon {
        margin-right: 5px;
      }
    }
  }
}

// 卡片样式
.info-card {
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 16px;
    font-weight: 600;
    color: #303133;
  }

  .empty-state {
    padding: 40px 0;
    text-align: center;
  }
}

// 教师介绍
.introduction-content {
  padding: 15px 0;
  p {
    line-height: 1.6;
    color: #303133;
    margin: 0;
  }
}

// 教学特点
.teaching-features {
  padding: 15px 0;
  .feature-item {
    display: flex;
    margin-bottom: 15px;
    &:last-child {
      margin-bottom: 0;
    }

    .feature-icon {
      font-size: 24px;
      margin-right: 15px;
      width: 36px;
      height: 36px;
      display: flex;
      align-items: center;
      justify-content: center;
    }

    .feature-text {
      flex: 1;
      h4 {
        font-size: 16px;
        font-weight: 600;
        color: #303133;
        margin: 0 0 5px 0;
      }
      p {
        color: #606266;
        margin: 0;
        line-height: 1.6;
      }
    }
  }
}

// 教学经历
.teaching-experiences {
  padding: 15px 0;
  .experience-item {
    margin-bottom: 20px;
    &:last-child {
      margin-bottom: 0;
    }

    .experience-time {
      color: #606266;
      font-size: 14px;
      margin-bottom: 5px;
    }

    .experience-details {
      h4 {
        font-size: 16px;
        font-weight: 600;
        color: #303133;
        margin: 0 0 5px 0;
      }
      p {
        color: #606266;
        margin: 0 0 5px 0;
        line-height: 1.6;
      }
    }
  }
}

// 评价列表
.reviews-list {
  padding: 15px 0;
  .review-item {
    margin-bottom: 20px;
    padding-bottom: 20px;
    border-bottom: 1px solid #eee;
    &:last-child {
      margin-bottom: 0;
      padding-bottom: 0;
      border-bottom: none;
    }

    .reviewer-info {
      display: flex;
      margin-bottom: 10px;

      .reviewer-avatar {
        width: 40px;
        height: 40px;
        border-radius: 50%;
        object-fit: cover;
        margin-right: 15px;
      }

      .reviewer-details {
        flex: 1;
        h4 {
          font-size: 16px;
          font-weight: 600;
          color: #303133;
          margin: 0 0 5px 0;
        }

        .review-rating-time {
          display: flex;
          justify-content: space-between;
          align-items: center;

          .review-time {
            color: #606266;
            font-size: 14px;
          }
        }
      }
    }

    .review-content {
      p {
        color: #303133;
        margin: 0 0 10px 0;
        line-height: 1.6;
      }

      .review-reply {
        background-color: #f5f7fa;
        padding: 10px;
        border-radius: 4px;

        .reply-header {
          display: flex;
          align-items: center;
          margin-bottom: 5px;

          .teacher-avatar-small {
            width: 30px;
            height: 30px;
            border-radius: 50%;
            object-fit: cover;
            margin-right: 10px;
          }

          .teacher-name {
            font-size: 14px;
            font-weight: 600;
            color: #303133;
          }
        }

        .reply-content {
          color: #606266;
          font-size: 14px;
          margin: 0;
          line-height: 1.6;
        }
      }
    }
  }
}

// 分页
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: center;
}

// 课程列表
.courses-list {
  padding: 15px 0;
  .course-item {
    display: flex;
    margin-bottom: 20px;
    padding: 15px;
    border-radius: 8px;
    background-color: #f5f7fa;
    cursor: pointer;
    transition: all 0.3s;
    &:last-child {
      margin-bottom: 0;
    }
    &:hover {
      transform: translateY(-3px);
      box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    }

    .course-image {
      width: 200px;
      height: 120px;
      border-radius: 4px;
      overflow: hidden;
      flex-shrink: 0;
      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }
    }

    .course-details {
      flex: 1;
      margin-left: 20px;
      h4 {
        font-size: 16px;
        font-weight: 600;
        color: #303133;
        margin: 0 0 10px 0;
      }

      .course-description {
        color: #606266;
        margin: 0 0 10px 0;
        line-height: 1.6;
        display: -webkit-box;
        -webkit-line-clamp: 2;
        -webkit-box-orient: vertical;
        overflow: hidden;
      }

      .course-info {
        display: flex;
        justify-content: space-between;
        align-items: center;

        .course-price {
          color: #f5222d;
          font-size: 16px;
          font-weight: 600;
        }

        .course-students {
          color: #606266;
          font-size: 14px;
        }
      }
    }
  }
}

// 响应式调整
@media (max-width: 768px) {
  .teacher-basic-info {
    flex-direction: column;
    align-items: center;

    .avatar-container {
      width: 120px;
      height: 120px;
      margin-bottom: 15px;
    }

    .info-container {
      margin-left: 0;
      width: 100%;

      .name-rating {
        flex-direction: column;
        align-items: center;
        text-align: center;

        h2 {
          margin-bottom: 10px;
        }

        .rating-container {
          align-items: center;
        }
      }

      .subject-teaching-method {
        justify-content: center;
      }

      .experience-price {
        justify-content: center;
      }

      .location {
        justify-content: center;
      }
    }
  }

  .teaching-features {
    .feature-item {
      flex-direction: column;
      align-items: center;
      text-align: center;

      .feature-icon {
        margin-right: 0;
        margin-bottom: 10px;
      }
    }
  }

  .courses-list {
    .course-item {
      flex-direction: column;

      .course-image {
        width: 100%;
        height: 180px;
        margin-bottom: 15px;
      }

      .course-details {
        margin-left: 0;
      }
    }
  }
}
</style>