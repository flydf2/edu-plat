<template>
  <el-card class="course-info-card">
    <div class="course-header">
      <div class="course-image">
        <img :src="course.cover" :alt="course.title" />
      </div>
      <div class="course-basic-info">
        <h1>{{ course.title }}</h1>
        <div class="course-meta">
          <el-tag :type="getStatusTagType(course.status)">
            {{ getStatusText(course.status) }}
          </el-tag>
          <span class="meta-item">价格: ¥{{ course.price }}</span>
          <span class="meta-item">学生数: {{ course.studentCount }}</span>
          <span class="meta-item">评分: {{ course.rating || '暂无' }}</span>
        </div>
        <p class="course-description">{{ course.description }}</p>
        <div class="course-actions">
          <el-button type="primary" @click="$emit('edit')">编辑课程</el-button>
          <el-button @click="$emit('preview')">预览课程</el-button>
          <el-button 
            :type="course.status === 'published' ? 'warning' : 'success'"
            @click="$emit('toggle-status')"
          >
            {{ course.status === 'published' ? '下架课程' : '发布课程' }}
          </el-button>
        </div>
      </div>
    </div>
  </el-card>
</template>

<script setup lang="ts">
import { ElTag, ElButton } from 'element-plus'
import { User, Money, Star } from '@element-plus/icons-vue'

interface Course {
  id: number
  title: string
  description: string
  cover: string
  price: number
  studentCount: number
  rating: number | null
  status: 'draft' | 'published' | 'offline'
}

const props = defineProps<{
  course: Course
}>()

defineEmits<{
  edit: []
  preview: []
  'toggle-status': []
}>()

const getStatusTagType = (status: string) => {
  const typeMap = {
    draft: 'info',
    published: 'success',
    offline: 'warning'
  } as const;
  return typeMap[status as keyof typeof typeMap] || 'info'
}

const getStatusText = (status: string) => {
  const textMap = {
    draft: '草稿',
    published: '已发布',
    offline: '已下架'
  } as const;
  return textMap[status as keyof typeof textMap] || '未知'
}
</script>

<style scoped>
.course-info-card {
  margin-bottom: 20px;
}

.course-header {
  display: flex;
  gap: 20px;
}

.course-image {
  flex-shrink: 0;
}

.course-image img {
  width: 200px;
  height: 120px;
  object-fit: cover;
  border-radius: 8px;
}

.course-basic-info {
  flex: 1;
}

.course-basic-info h1 {
  margin: 0 0 15px 0;
  color: #303133;
  font-size: 24px;
}

.course-meta {
  display: flex;
  align-items: center;
  gap: 15px;
  margin-bottom: 15px;
  flex-wrap: wrap;
}

.meta-item {
  color: #606266;
  font-size: 14px;
}

.course-description {
  color: #606266;
  line-height: 1.6;
  margin-bottom: 20px;
}

.course-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

@media (max-width: 768px) {
  .course-header {
    flex-direction: column;
  }
  
  .course-image img {
    width: 100%;
    max-width: 300px;
  }
}
</style>