<template>
  <div class="testimonial-item">
    <div class="testimonial-header">
      <img :src="testimonial.avatar" :alt="testimonial.name" class="avatar">
      <div class="user-info">
        <h3>{{ testimonial.name }}</h3>
        <div class="rating">
          <el-rate :value="testimonial.rating" disabled size="small"></el-rate>
        </div>
      </div>
    </div>
    <div class="testimonial-content">
      <p>{{ testimonial.content }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { defineProps } from 'vue';

// 定义props
const props = defineProps<{
  testimonial: {
    id: number;
    name: string;
    avatar: string;
    content: string;
    rating: number;
  };
}>();
</script>

<style scoped lang="scss">
.testimonial-item {
  background-color: white;
  border-radius: 8px;
  padding: 24px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05);
  transition: transform 0.3s, box-shadow 0.3s;

  &:hover {
    transform: translateY(-5px);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
  }

  .testimonial-header {
    display: flex;
    align-items: center;
    margin-bottom: 16px;

    .avatar {
      width: 56px;
      height: 56px;
      border-radius: 50%;
      object-fit: cover;
      margin-right: 16px;
    }

    .user-info {
      flex: 1;

      h3 {
        font-size: 18px;
        margin-bottom: 6px;
        color: #333;
      }
    }
  }

  .testimonial-content {
    p {
      color: #666;
      line-height: 1.6;
      font-size: 16px;
      margin: 0;
    }
  }
}
</style>