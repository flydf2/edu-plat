<template>
  <div class="course-reviews">
    <h2>学员评价</h2>
    <div class="review-filter">
      <div class="filter-options">
        <el-radio-group v-model="currentFilter" @change="handleFilterChange">
          <el-radio :label="'all'"><span class="filter-text">全部评价</span></el-radio>
          <el-radio :label="'5'"><span class="filter-text">5星</span></el-radio>
          <el-radio :label="'4'"><span class="filter-text">4星</span></el-radio>
          <el-radio :label="'3'"><span class="filter-text">3星</span></el-radio>
          <el-radio :label="'2'"><span class="filter-text">2星</span></el-radio>
          <el-radio :label="'1'"><span class="filter-text">1星</span></el-radio>
        </el-radio-group>
      </div>
    </div>

    <!-- 评论表单 -->
    <div class="comment-form" v-if="canReview">
      <h3>发表评价</h3>
      <div class="comment-form-item">
        <el-rate v-model="userRating"></el-rate>
      </div>
      <div class="comment-form-item">
        <el-input
          type="textarea"
          v-model="userComment"
          placeholder="请输入您的评价"
          :rows="4"
        ></el-input>
      </div>
      <div class="comment-form-actions">
        <el-button type="primary" @click="submitReview">提交评价</el-button>
      </div>
    </div>

    <!-- 评论列表 -->
    <div class="review-list" v-if="reviews.length > 0">
      <div v-for="(review, index) in reviews" :key="index" class="review-item">
        <div class="reviewer-info">
          <img :src="review.userAvatar" alt="用户头像" class="reviewer-avatar">
          <div class="reviewer-name">{{ review.userName }}</div>
        </div>
        <div class="review-rating">
          <el-rate v-model="review.rating" disabled></el-rate>
        </div>
        <div class="review-date">{{ formatDate(review.createdAt) }}</div>
        <div class="review-content">{{ review.content }}</div>
      </div>
    </div>
    <div v-else class="no-reviews">
      暂无评价
    </div>

    <!-- 分页 -->
    <div class="pagination-container">
      <el-pagination
        v-model:current-page="currentPage"
        :page-size="pageSize"
        layout="total, prev, pager, next"
        :total="totalReviews"
        @current-change="handlePageChange"
      ></el-pagination>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { defineProps, ref, onMounted } from 'vue'
import { ElRate, ElInput, ElButton, ElRadioGroup, ElRadio, ElPagination, ElMessage } from 'element-plus'
import { commentAPI } from '@/api/comment'
import type { CourseReview } from '../CourseDetail.vue'

const props = defineProps<{
  courseId: number
}>()

const reviews = ref<CourseReview[]>([])
const totalReviews = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const currentFilter = ref('all')
const userRating = ref(5)
const userComment = ref('')
const canReview = ref(true) // 实际项目中可能需要根据用户是否购买课程来判断

// 加载评论
const loadReviews = async () => {
  try {
    const response = await commentAPI.getCourseComments(props.courseId, {
      page: currentPage.value,
      pageSize: pageSize.value,
      rating: currentFilter.value === 'all' ? undefined : parseInt(currentFilter.value)
    })
    reviews.value = response.data.list.map(item => ({
      id: item.id,
      userId: item.user_id,
      userName: item.user_name,
      userAvatar: item.user_avatar,
      rating: item.rating,
      content: item.content,
      createdAt: item.created_at
    } as CourseReview))
    totalReviews.value = response.data.total
  } catch (error) {
    console.error('获取评论失败:', error)
    ElMessage.error('获取评论失败')
  }
}

// 提交评论
const submitReview = async () => {
  if (!userComment.value.trim()) {
    ElMessage.warning('请输入评价内容')
    return
  }

  try {
    await commentAPI.createComment({
      course_id: props.courseId,
      rating: userRating.value,
      content: userComment.value
    })
    ElMessage.success('评价提交成功')
    userComment.value = ''
    userRating.value = 5
    // 重新加载评论
    await loadReviews()
  } catch (error) {
    console.error('提交评价失败:', error)
    ElMessage.error('提交评价失败')
  }
}

// 格式化日期
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString()
}

// 处理筛选变化
const handleFilterChange = () => {
  currentPage.value = 1
  loadReviews()
}

// 处理分页变化
const handlePageChange = () => {
  loadReviews()
}

// 初始加载
onMounted(() => {
  loadReviews()
})
</script>

<style lang="scss" scoped>
.course-reviews {
  padding: 20px;

  h2 {
    font-size: 1.3rem;
    font-weight: 600;
    margin-bottom: 15px;
    padding-bottom: 10px;
    border-bottom: 1px solid #f0f0f0;
  }

  h3 {
    font-size: 1.1rem;
    font-weight: 600;
    margin-bottom: 15px;
  }
}

.review-filter {
  margin-bottom: 20px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-options {
  display: flex;
  gap: 15px;
}

.filter-text {
  margin-left: 5px;
}

.comment-form {
  margin-bottom: 30px;
  padding: 15px;
  background-color: #f9f9f9;
  border-radius: 8px;
}

.comment-form-item {
  margin-bottom: 15px;
}

.comment-form-actions {
  display: flex;
  justify-content: flex-end;
}

.review-list {
  margin-bottom: 20px;
}

.review-item {
  padding: 15px 0;
  border-bottom: 1px dashed #ebeef5;

  &:last-child {
    border-bottom: none;
  }
}

.reviewer-info {
  display: flex;
  align-items: center;
  margin-bottom: 10px;

  .reviewer-avatar {
    width: 36px;
    height: 36px;
    border-radius: 50%;
    margin-right: 10px;
  }

  .reviewer-name {
    font-size: 0.9rem;
    font-weight: 500;
    color: #303133;
  }
}

.review-rating {
  margin-bottom: 10px;
}

.review-date {
  font-size: 0.8rem;
  color: #909399;
  margin-bottom: 10px;
}

.review-content {
  color: #303133;
  line-height: 1.6;
}

.no-reviews {
  text-align: center;
  padding: 30px 0;
  color: #909399;
}

.pagination-container {
  text-align: center;
}
</style>