<template>
  <div class="review-list">
    <div class="review-summary">
      <h3>评价反馈</h3>
      <div class="rating-overview">
        <div class="average-rating">
          <div class="rating-number">{{ averageRating }}</div>
          <div class="rating-stars">
            <el-rate 
              v-model="averageRating" 
              disabled 
              :colors="['#F7BA2A', '#F7BA2A', '#F7BA2A']"
            />
          </div>
          <div class="rating-count">{{ totalReviews }} 条评价</div>
        </div>
        <div class="rating-distribution">
          <div 
            v-for="item in ratingDistribution" 
            :key="item.rating"
            class="rating-item"
          >
            <span class="rating-label">{{ item.rating }}星</span>
            <el-progress 
              :percentage="item.percentage" 
              :color="getRatingColor(item.rating)"
              :show-text="false"
            />
            <span class="rating-count">{{ item.count }}</span>
          </div>
        </div>
      </div>
    </div>

    <div class="reviews-container">
      <div 
        v-for="review in reviews" 
        :key="review.id"
        class="review-item"
      >
        <div class="review-header">
          <div class="reviewer-info">
            <el-avatar :size="40" :src="review.avatar" />
            <div class="reviewer-details">
              <div class="reviewer-name">{{ review.name }}</div>
              <div class="review-date">{{ formatDate(review.createdAt) }}</div>
            </div>
          </div>
          <el-rate 
            v-model="review.rating" 
            disabled 
            :colors="['#F7BA2A', '#F7BA2A', '#F7BA2A']"
          />
        </div>
        <div class="review-content">
          <p>{{ review.content }}</p>
        </div>
      </div>
    </div>

    <div v-if="reviews.length > 0" class="pagination-container">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :total="totalReviews"
        :page-sizes="[10, 20, 50]"
        layout="total, prev, pager, next"
        @current-change="handleCurrentChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'

interface Review {
  id: number
  name: string
  avatar?: string
  rating: number
  content: string
  createdAt: string
}

const props = defineProps<{
  reviews: Review[]
}>()

const currentPage = ref(1)
const pageSize = ref(10)

const averageRating = computed(() => {
  if (!props.reviews || props.reviews.length === 0) return 0
  const sum = props.reviews.reduce((acc, review) => acc + review.rating, 0)
  return Math.round((sum / props.reviews.length) * 10) / 10
})

const totalReviews = computed(() => props.reviews.length)

const ratingDistribution = computed(() => {
  const distribution = [5, 4, 3, 2, 1].map(rating => {
    const count = props.reviews.filter(r => r.rating === rating).length
    return {
      rating,
      count,
      percentage: totalReviews.value > 0 ? Math.round((count / totalReviews.value) * 100) : 0
    }
  })
  return distribution
})

const pagedReviews = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return props.reviews.slice(start, end)
})

const handleCurrentChange = (val: number) => {
  currentPage.value = val
}

const formatDate = (date: string) => {
  return new Date(date).toLocaleDateString('zh-CN')
}

const getRatingColor = (rating: number) => {
  const colors = {
    5: '#67C23A',
    4: '#409EFF',
    3: '#E6A23C',
    2: '#F56C6C',
    1: '#F56C6C'
  }
  return colors[rating as keyof typeof colors]
}
</script>

<style scoped>
.review-list {
  background: #fff;
  border-radius: 8px;
  padding: 20px;
}

.review-summary h3 {
  margin: 0 0 20px 0;
  color: #303133;
}

.rating-overview {
  display: flex;
  gap: 40px;
  margin-bottom: 30px;
  padding-bottom: 20px;
  border-bottom: 1px solid #e4e7ed;
}

.average-rating {
  text-align: center;
}

.rating-number {
  font-size: 48px;
  font-weight: bold;
  color: #F7BA2A;
  line-height: 1;
}

.rating-stars {
  margin: 10px 0;
}

.rating-count {
  font-size: 14px;
  color: #909399;
}

.rating-distribution {
  flex: 1;
}

.rating-item {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}

.rating-label {
  width: 40px;
  font-size: 14px;
  color: #606266;
}

.rating-count {
  width: 40px;
  font-size: 14px;
  color: #909399;
  text-align: right;
}

.review-item {
  padding: 20px 0;
  border-bottom: 1px solid #e4e7ed;
}

.review-item:last-child {
  border-bottom: none;
}

.review-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.reviewer-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.reviewer-details {
  display: flex;
  flex-direction: column;
}

.reviewer-name {
  font-weight: 500;
  color: #303133;
}

.review-date {
  font-size: 12px;
  color: #909399;
}

.review-content {
  color: #606266;
  line-height: 1.6;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: center;
}

@media (max-width: 768px) {
  .rating-overview {
    flex-direction: column;
    gap: 20px;
  }
}
</style>