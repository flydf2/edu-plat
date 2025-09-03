<template>
  <div class="course-card" @click="navigateToDetail">
    <div class="card-header">
      <img :src="course.cover_image" :alt="course.title" class="cover-image">
      <div class="course-badge" v-if="course.badge">{{ course.badge }}</div>
    </div>
    <div class="card-body">
      <div class="course-title">{{ course.title }}</div>
      <div class="course-teacher">
        <img :src="course.teacher?.avatar" :alt="course.teacher?.name" class="teacher-avatar" v-if="course.teacher">
        <span class="teacher-name">{{ course.teacher?.name }}</span>
      </div>
      <div class="course-rating">
        <el-rate :value="course.rating" disabled size="small"></el-rate>
        <span class="rating-text">{{ course.rating }}</span>
        <span class="student-count">({{ course.students }}人已报名)</span>
      </div>
      <div class="course-price">
        <span class="price-current">{{ formatPrice(course.price) }}</span>
        <span class="price-original" v-if="course.original_price && course.original_price > course.price">{{ formatPrice(course.original_price) }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { defineProps } from 'vue';
import { useRouter } from 'vue-router';

// 定义props
const props = defineProps<{
  course: {
    id: number;
    title: string;
    cover_image: string;
    price: number;
    original_price?: number;
    rating: number;
    students: number;
    badge?: string;
    teacher?: {
      name: string;
      avatar: string;
    };
  };
}>();

// 路由相关
const router = useRouter();

// 格式化价格
const formatPrice = (price: number) => {
  return `¥${price.toFixed(2)}`;
};

// 跳转到课程详情页
const navigateToDetail = () => {
  router.push(`/courses/${props.course.id}`);
};
</script>

<style scoped lang="scss">
.course-card {
  background-color: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05);
  transition: transform 0.3s, box-shadow 0.3s;
  cursor: pointer;

  &:hover {
    transform: translateY(-5px);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
  }

  .card-header {
    position: relative;
    height: 180px;
    overflow: hidden;

    .cover-image {
      width: 100%;
      height: 100%;
      object-fit: cover;
      transition: transform 0.5s;

      &:hover {
        transform: scale(1.05);
      }
    }

    .course-badge {
      position: absolute;
      top: 10px;
      right: 10px;
      background-color: #f56c6c;
      color: white;
      padding: 4px 8px;
      border-radius: 4px;
      font-size: 12px;
      font-weight: 600;
    }
  }

  .card-body {
    padding: 16px;

    .course-title {
      font-size: 16px;
      font-weight: 600;
      margin-bottom: 10px;
      color: #333;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      -webkit-box-orient: vertical;
      overflow: hidden;
      height: 42px;
    }

    .course-teacher {
      display: flex;
      align-items: center;
      margin-bottom: 10px;

      .teacher-avatar {
        width: 24px;
        height: 24px;
        border-radius: 50%;
        margin-right: 6px;
        object-fit: cover;
      }

      .teacher-name {
        font-size: 14px;
        color: #666;
      }
    }

    .course-rating {
      display: flex;
      align-items: center;
      margin-bottom: 12px;

      .el-rate {
        margin-right: 6px;
      }

      .rating-text {
        font-size: 14px;
        color: #f59a23;
        font-weight: 600;
      }

      .student-count {
        font-size: 12px;
        color: #999;
        margin-left: 6px;
      }
    }

    .course-price {
      display: flex;
      align-items: center;

      .price-current {
        font-size: 18px;
        font-weight: 700;
        color: #f56c6c;
      }

      .price-original {
        font-size: 14px;
        color: #999;
        text-decoration: line-through;
        margin-left: 8px;
      }
    }
  }
}
</style>