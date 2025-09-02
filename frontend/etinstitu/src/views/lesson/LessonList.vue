<template>
  <div class="lesson-list">
    <div class="page-header">
      <h1 class="page-title">课时列表</h1>
      <router-link to="/lesson/create" class="add-lesson-btn">创建课时</router-link>
    </div>
    
    <div class="lesson-grid">
      <div v-for="lesson in lessons" :key="lesson.id" class="lesson-card">
        <div class="lesson-header">
          <h3 class="lesson-title">{{ lesson.title }}</h3>
          <span class="lesson-duration">{{ lesson.duration }}分钟</span>
        </div>
        <p class="lesson-description">{{ lesson.description }}</p>
        <div class="lesson-meta">
          <span class="lesson-course">课程：{{ lesson.courseName }}</span>
          <span class="lesson-status" :class="lesson.status">
            {{ lesson.status === 'published' ? '已发布' : '草稿' }}
          </span>
        </div>
        <div class="lesson-actions">
          <router-link :to="`/lesson/${lesson.id}`" class="action-btn view">查看</router-link>
          <router-link :to="`/lesson/edit/${lesson.id}`" class="action-btn edit">编辑</router-link>
          <button @click="deleteLesson(lesson.id)" class="action-btn delete">删除</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const lessons = ref([
  {
    id: 1,
    title: '第一章：基础概念',
    description: '介绍课程的基本概念和核心知识点',
    duration: 45,
    courseName: '数学基础',
    status: 'published'
  },
  {
    id: 2,
    title: '第二章：进阶应用',
    description: '深入探讨高级应用和实际案例',
    duration: 60,
    courseName: '数学基础',
    status: 'draft'
  }
])

const deleteLesson = (id: number) => {
  if (confirm('确定要删除这个课时吗？')) {
    // TODO: 实现删除逻辑
    console.log('删除课时:', id)
  }
}
</script>

<style scoped>
.lesson-list {
  padding: 24px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.page-title {
  font-size: 24px;
  font-weight: 600;
  color: #1a202c;
  margin: 0;
}

.add-lesson-btn {
  background: #667eea;
  color: white;
  text-decoration: none;
  padding: 10px 20px;
  border-radius: 6px;
}

.lesson-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 24px;
}

.lesson-card {
  background: white;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.05);
  transition: transform 0.2s;
}

.lesson-card:hover {
  transform: translateY(-2px);
}

.lesson-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 12px;
}

.lesson-title {
  font-size: 18px;
  font-weight: 600;
  color: #1a202c;
  margin: 0;
  flex: 1;
  margin-right: 12px;
}

.lesson-duration {
  background: #e0e7ff;
  color: #3730a3;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.lesson-description {
  color: #6b7280;
  margin: 0 0 16px 0;
  line-height: 1.5;
}

.lesson-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  font-size: 14px;
}

.lesson-course {
  color: #374151;
}

.lesson-status {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.lesson-status.published {
  background: #d1fae5;
  color: #065f46;
}

.lesson-status.draft {
  background: #fef3c7;
  color: #92400e;
}

.lesson-actions {
  display: flex;
  gap: 8px;
}

.action-btn {
  padding: 6px 12px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  text-decoration: none;
  text-align: center;
}

.action-btn.view {
  background: #dbeafe;
  color: #1e40af;
}

.action-btn.edit {
  background: #d1fae5;
  color: #065f46;
}

.action-btn.delete {
  background: #fee2e2;
  color: #991b1b;
}
</style>
