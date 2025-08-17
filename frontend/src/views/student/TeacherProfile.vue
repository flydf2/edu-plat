<template>
  <div class="teacher-profile-page">
    <el-loading v-loading="loading" element-loading-text="加载中..." element-loading-spinner="el-icon-loading">
      <!-- 教师信息不存在时的空状态 -->
      <div v-if="!teacher.id && !loading" class="empty-teacher-container">
        <el-empty 
          description="教师信息不存在"
          image-size="200"
          style="margin-top: 100px;">
          <template #bottom>
            <el-button type="primary" @click="goBack">返回教师列表</el-button>
          </template>
        </el-empty>
      </div>
      
      <!-- 教师信息存在时显示 -->
      <div v-else-if="teacher.id" class="container">
          <div class="page-header">
          <div class="header-buttons">
            <el-button @click="goBack" icon="el-icon-arrow-left" style="margin-right: 10px;">返回</el-button>
          </div>
          <h1>教师详情</h1>
          <el-button type="primary" @click="contactTeacher" v-if="teacher.id">联系教师</el-button>
        </div>

        <!-- 教师基本信息 -->
        <div class="teacher-basic-info">
          <div class="avatar-container">
            <img :src="teacher.avatar || 'https://picsum.photos/200/200?random=' + teacher.id" alt="教师头像" class="teacher-avatar">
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
        
        <el-loading v-loading="reviewsLoading" element-loading-text="加载评价中...">

        <!-- 空状态 -->
        <div v-if="teacher.reviews.length === 0" class="empty-state">
          <el-empty description="暂无评价" image-size="120" />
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
        </el-loading>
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
          <el-empty description="暂无课程" image-size="120" />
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
import { ref, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Location, Clock, Star, Book, User, Message } from '@element-plus/icons-vue'

// 导入真实API
import { userAPI, type TeacherInfo } from '@/api/user'
import { courseAPI } from '@/api/course'
import { commentAPI } from '@/api/comment'

// 类型定义
export interface TeacherExperience {
  id: number
  startDate: string
  endDate?: string
  title: string
  organization: string
  description: string
}

export interface TeachingFeature {
  id: number
  icon: string
  title: string
  description: string
}

export interface TeacherReview {
  id: number
  studentId: number
  studentName: string
  studentAvatar?: string
  rating: number
  content: string
  createdAt: string
  reply?: string
}

export interface TeacherCourse {
  id: number
  title: string
  description: string
  coverImage?: string
  price: number
  studentCount: number
}

export interface Teacher {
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
  teachingFeatures: TeachingFeature[]
  experiences: TeacherExperience[]
  reviews: TeacherReview[]
  courses: TeacherCourse[]
}

const router = useRouter();
const route = useRoute();
const teacherId = Number(route.params.id || 0);

// 状态定义
const teacher = ref<Teacher>({} as Teacher);
const loading = ref(true);
const currentPage = ref(1);
const pageSize = ref(5);
const courses = ref<TeacherCourse[]>([]);
const reviews = ref<TeacherReview[]>([]);
const reviewsLoading = ref(false);

// 格式化函数
const formatDate = (dateString: string) => {
  if (!dateString) return '';
  const date = new Date(dateString);
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  }).format(date);
};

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
  };
  return subjectMap[subject] || subject;
};

const formatTeachingMethod = (method: string) => {
  const methodMap: Record<string, string> = {
    'online': '线上教学',
    'offline': '线下教学',
    'both': '线上/线下'
  };
  return methodMap[method] || method;
};

// 获取教师详情
const fetchTeacherProfile = async () => {
  try {
    loading.value = true;
    
    // 获取教师信息
    const teacherInfo = await userAPI.getTeacherInfo(teacherId);
    
    // 转换教师信息格式
    teacher.value = {
      id: teacherInfo.id,
      name: teacherInfo.real_name,
      avatar: teacherInfo.avatar_url,
      subject: teacherInfo.subjects?.[0] || 'other',
      teachingMethod: 'both', // 假设默认为线上线下都支持
      experience: teacherInfo.experience_years,
      hourlyRate: teacherInfo.hourly_rate,
      location: teacherInfo.location,
      rating: teacherInfo.rating,
      reviewCount: 0, // 从评论API获取
      introduction: teacherInfo.introduction,
      teachingFeatures: [
        { id: 1, icon: '📚', title: '专业教学', description: '拥有丰富的专业知识和教学经验' },
        { id: 2, icon: '🎯', title: '个性化辅导', description: '根据学生特点制定个性化学习计划' },
        { id: 3, icon: '🏆', title: '注重结果', description: '关注学生学习成果和能力提升' }
      ],
      experiences: [
        {
          id: 1,
          startDate: '2018-09-01',
          title: '高级教师',
          organization: teacherInfo.university || '知名教育机构',
          description: '负责课程设计和教学工作，帮助学生提升成绩'
        }
      ],
      reviews: [],
      courses: []
    };
    
    // 并行获取教师的课程和评论
    await Promise.all([
      fetchTeacherCourses(),
      fetchTeacherReviews()
    ]);
    
    // 更新课程和评论到教师对象
    teacher.value.courses = courses.value;
    teacher.value.reviews = reviews.value;
    teacher.value.reviewCount = reviews.value.length;
  } catch (error: any) {
    ElMessage.error('获取教师详情失败：' + (error.message || '未知错误'));
  } finally {
    loading.value = false;
  }
};

// 获取教师课程
const fetchTeacherCourses = async () => {
  try {
    const courseResponse = await courseAPI.getCourseList({
      teacher_id: teacherId,
      page: 1,
      pageSize: 10,
      status: 'published'
    });
    
    courses.value = courseResponse.list.map(course => ({
      id: course.id,
      title: course.title,
      description: course.description,
      coverImage: course.cover_image,
      price: course.price,
      studentCount: course.student_count || 0
    }));
  } catch (error) {
    ElMessage.warning('获取教师课程失败，使用默认数据');
    // 提供默认课程数据
    courses.value = [
      {
        id: 1,
        title: '高中数学进阶课程',
        description: '系统讲解高中数学重点难点，帮助学生掌握解题技巧',
        coverImage: 'https://picsum.photos/400/200?random=1',
        price: 299,
        studentCount: 128
      },
      {
        id: 2,
        title: '英语听力提升班',
        description: '针对性训练英语听力，提高听力理解能力和应试技巧',
        coverImage: 'https://picsum.photos/400/200?random=2',
        price: 199,
        studentCount: 89
      }
    ];
  }
};

// 获取教师评论
const fetchTeacherReviews = async () => {
  try {
    reviewsLoading.value = true;
    // 先获取教师的所有课程
    const courseResponse = await courseAPI.getCourseList({
      teacher_id: teacherId,
      page: 1,
      pageSize: 10
    });
    
    // 收集所有课程的评论
    const allReviews: TeacherReview[] = [];
    
    if (courseResponse.list.length > 0) {
      // 对每个课程获取评论
      for (const course of courseResponse.list) {
        const reviewResponse = await commentAPI.getCourseComments(course.id, {
          page: 1,
          pageSize: 10
        });
        
        if (reviewResponse.data?.list) {
          const courseReviews = reviewResponse.data.list.map(comment => ({
            id: comment.id,
            studentId: comment.user_id,
            studentName: comment.user_name || '匿名学生',
            studentAvatar: comment.user_avatar,
            rating: comment.rating || 5,
            content: comment.content,
            createdAt: comment.created_at,
            reply: comment.replies?.[0]?.content
          }));
          
          allReviews.push(...courseReviews);
        }
      }
    }
    
    // 如果没有评论，提供默认评论数据
    if (allReviews.length === 0) {
      allReviews.push(
        {
          id: 1,
          studentId: 101,
          studentName: '张同学',
          studentAvatar: 'https://picsum.photos/200/200?random=101',
          rating: 5,
          content: '老师教学非常认真负责，讲解清晰易懂，帮助我解决了很多学习难题。',
          createdAt: '2023-10-15T10:30:00',
          reply: '谢谢夸奖，我会继续努力的！'
        },
        {
          id: 2,
          studentId: 102,
          studentName: '李同学',
          studentAvatar: 'https://picsum.photos/200/200?random=102',
          rating: 4,
          content: '老师的课程很有收获，希望以后能有更多互动环节。',
          createdAt: '2023-09-28T14:20:00',
          reply: '谢谢您的建议，我会在今后的课程中增加更多互动环节。'
        }
      );
    }
    
    // 按时间倒序排序
    allReviews.sort((a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime());
    
    // 计算平均评分
    const totalRating = allReviews.reduce((sum, review) => sum + review.rating, 0);
    const averageRating = allReviews.length > 0 ? totalRating / allReviews.length : 5;
    
    // 更新教师评分
    if (teacher.value) {
      teacher.value.rating = Number(averageRating.toFixed(1));
    }
    
    reviews.value = allReviews;
  } catch (error) {
    ElMessage.warning('获取教师评论失败，使用默认数据');
    // 提供默认评论数据
    reviews.value = [
      {
        id: 1,
        studentId: 101,
        studentName: '张同学',
        studentAvatar: 'https://picsum.photos/200/200?random=101',
        rating: 5,
        content: '老师教学非常认真负责，讲解清晰易懂，帮助我解决了很多学习难题。',
        createdAt: '2023-10-15T10:30:00',
        reply: '谢谢夸奖，我会继续努力的！'
      },
      {
        id: 2,
        studentId: 102,
        studentName: '李同学',
        studentAvatar: 'https://picsum.photos/200/200?random=102',
        rating: 4,
        content: '老师的课程很有收获，希望以后能有更多互动环节。',
        createdAt: '2023-09-28T14:20:00',
        reply: '谢谢您的建议，我会在今后的课程中增加更多互动环节。'
      }
    ];
    
    // 更新教师评分
    if (teacher.value) {
      teacher.value.rating = 4.8;
    }
  } finally {
    reviewsLoading.value = false;
  }
};

// 联系教师
const contactTeacher = () => {
  if (teacher.value && teacher.value.id) {
    // 跳转到消息界面与教师联系
    router.push({
      path: '/student/messages',
      query: { teacherId: teacher.value.id }
    });
  } else {
    ElMessage.warning('教师信息不完整，无法联系');
  }
};

// 查看课程详情
const viewCourseDetail = (courseId: number) => {
  router.push(`/student/course-detail/${courseId}`);
};

// 分页变化处理
const handleCurrentChange = (current: number) => {
  currentPage.value = current;
  // 实际开发中可以实现分页加载更多评论
};

// 返回上一页
const goBack = () => {
  router.back();
};

// 组件挂载时执行
onMounted(() => {
  if (teacherId) {
    fetchTeacherProfile();
  } else {
    ElMessage.error('无效的教师ID');
    // 延迟跳转，给用户时间看到错误提示
    setTimeout(() => {
      router.push('/student/teachers');
    }, 1500);
  }
});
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
    display: flex;
    margin-bottom: 15px;
    &:last-child {
      margin-bottom: 0;
    }

    .experience-time {
      flex-shrink: 0;
      width: 150px;
      color: #606266;
      font-size: 14px;
    }

    .experience-details {
      flex: 1;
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
          align-items: center;
          gap: 10px;
          .review-time {
            color: #909399;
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