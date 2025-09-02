<template>
  <div class="lesson-detail">
    <div class="lesson-header">
      <h1 class="lesson-title">{{ lesson.title }}</h1>
      <div class="lesson-meta">
        <span class="lesson-duration">{{ lesson.duration }}分钟</span>
        <span class="lesson-status" :class="lesson.status">
          {{ lesson.status === 'published' ? '已发布' : '草稿' }}
        </span>
      </div>
    </div>
    
    <div class="lesson-content">
      <div class="lesson-section">
        <h2>课时描述</h2>
        <p>{{ lesson.description }}</p>
      </div>
      
      <div class="lesson-section">
        <h2>课程信息</h2>
        <p><strong>所属课程：</strong>{{ lesson.courseName }}</p>
        <p><strong>创建时间：</strong>{{ lesson.createdAt }}</p>
      </div>
      
      <div class="lesson-section">
        <h2>课时内容</h2>
        <div class="content-preview">
          {{ lesson.content || '暂无内容' }}
        </div>
      </div>
    </div>
    
    <div class="lesson-actions">
      <router-link :to="`/lesson/edit/${lesson.id}`" class="action-btn edit">编辑课时</router-link>
      <router-link to="/lesson/list" class="action-btn back">返回列表</router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const lesson = ref({
  id: 1,
  title: '第一章：基础概念',
  description: '介绍课程的基本概念和核心知识点',
  duration: 45,
  courseName: '数学基础',
  status: 'published',
  createdAt: '2024-01-01',
  content: '这里是课时的详细内容...'
})
</script>

<style scoped>
.lesson-detail {
  padding: 24px;
  max-width: 800px;
  margin: 0 auto;
}

.lesson-header {
  margin-bottom: 32px;
  text-align: center;
}

.lesson-title {
  font-size: 32px;
  font-weight: 700;
  color: #1a202c;
  margin: 0 0 16px 0;
}

.lesson-meta {
  display: flex;
  gap: 16px;
  justify-content: center;
}

.lesson-duration {
  background: #e0e7ff;
  color: #3730a3;
  padding: 8px 16px;
  border-radius: 6px;
  font-weight: 500;
}

.lesson-status {
  padding: 8px 16px;
  border-radius: 6px;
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

.lesson-content {
  background: white;
  border-radius: 12px;
  padding: 24px;
  margin-bottom: 24px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.05);
}

.lesson-section {
  margin-bottom: 24px;
}

.lesson-section:last-child {
  margin-bottom: 0;
}

.lesson-section h2 {
  font-size: 20px;
  font-weight: 600;
  color: #1a202c;
  margin: 0 0 16px 0;
}

.lesson-section p {
  color: #6b7280;
  line-height: 1.6;
  margin: 0 0 8px 0;
}

.content-preview {
  background: #f9fafb;
  padding: 16px;
  border-radius: 8px;
  color: #6b7280;
  line-height: 1.6;
}

.lesson-actions {
  display: flex;
  gap: 16px;
  justify-content: center;
}

.action-btn {
  padding: 12px 24px;
  border-radius: 6px;
  text-decoration: none;
  font-weight: 500;
  transition: all 0.2s;
}

.action-btn.edit {
  background: #667eea;
  color: white;
}

.action-btn.edit:hover {
  background: #5a67d8;
}

.action-btn.back {
  background: #e5e7eb;
  color: #374151;
}

.action-btn.back:hover {
  background: #d1d5db;
}
</style>
