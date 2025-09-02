<template>
  <div class="create-lesson">
    <div class="page-header">
      <h1 class="page-title">创建课时</h1>
    </div>
    
    <form @submit.prevent="handleSubmit" class="lesson-form">
      <div class="form-group">
        <label for="title" class="form-label">课时标题</label>
        <input
          id="title"
          v-model="form.title"
          type="text"
          class="form-input"
          placeholder="请输入课时标题"
          required
        />
      </div>
      
      <div class="form-group">
        <label for="description" class="form-label">课时描述</label>
        <textarea
          id="description"
          v-model="form.description"
          class="form-textarea"
          placeholder="请输入课时描述"
          rows="4"
          required
        ></textarea>
      </div>
      
      <div class="form-row">
        <div class="form-group">
          <label for="duration" class="form-label">课时时长（分钟）</label>
          <input
            id="duration"
            v-model="form.duration"
            type="number"
            class="form-input"
            min="15"
            max="180"
            required
          />
        </div>
        
        <div class="form-group">
          <label for="courseId" class="form-label">所属课程</label>
          <select id="courseId" v-model="form.courseId" class="form-select" required>
            <option value="">请选择课程</option>
            <option v-for="course in courses" :key="course.id" :value="course.id">
              {{ course.name }}
            </option>
          </select>
        </div>
      </div>
      
      <div class="form-group">
        <label for="content" class="form-label">课时内容</label>
        <textarea
          id="content"
          v-model="form.content"
          class="form-textarea"
          placeholder="请输入课时内容"
          rows="8"
        ></textarea>
      </div>
      
      <div class="form-actions">
        <button type="submit" class="submit-btn" :disabled="loading">
          {{ loading ? '创建中...' : '创建课时' }}
        </button>
        <router-link to="/lesson/list" class="cancel-btn">取消</router-link>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const loading = ref(false)

const form = reactive({
  title: '',
  description: '',
  duration: 45,
  courseId: '',
  content: ''
})

const courses = ref([
  { id: 1, name: '数学基础' },
  { id: 2, name: '英语入门' },
  { id: 3, name: '物理实验' }
])

const handleSubmit = async () => {
  loading.value = true
  try {
    // TODO: 实现创建课时逻辑
    console.log('创建课时表单:', form)
    // 模拟创建延迟
    await new Promise(resolve => setTimeout(resolve, 1000))
    
    // 创建成功后跳转到课时列表
    router.push('/lesson/list')
  } catch (error) {
    console.error('创建课时失败:', error)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.create-lesson {
  padding: 24px;
  max-width: 800px;
  margin: 0 auto;
}

.page-header {
  margin-bottom: 32px;
}

.page-title {
  font-size: 24px;
  font-weight: 600;
  color: #1a202c;
  margin: 0;
}

.lesson-form {
  background: white;
  border-radius: 12px;
  padding: 32px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.05);
}

.form-group {
  margin-bottom: 24px;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
}

.form-label {
  display: block;
  font-weight: 500;
  color: #374151;
  margin-bottom: 8px;
}

.form-input,
.form-textarea,
.form-select {
  width: 100%;
  padding: 12px 16px;
  border: 2px solid #e5e7eb;
  border-radius: 8px;
  font-size: 16px;
  transition: border-color 0.2s;
}

.form-input:focus,
.form-textarea:focus,
.form-select:focus {
  outline: none;
  border-color: #667eea;
}

.form-textarea {
  resize: vertical;
  min-height: 100px;
}

.form-actions {
  display: flex;
  gap: 16px;
  margin-top: 32px;
}

.submit-btn,
.cancel-btn {
  padding: 12px 24px;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
  text-decoration: none;
  text-align: center;
  transition: all 0.2s;
}

.submit-btn {
  background: #667eea;
  color: white;
  border: none;
}

.submit-btn:hover:not(:disabled) {
  background: #5a67d8;
}

.submit-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.cancel-btn {
  background: #e5e7eb;
  color: #374151;
  border: none;
}

.cancel-btn:hover {
  background: #d1d5db;
}

@media (max-width: 768px) {
  .form-row {
    grid-template-columns: 1fr;
  }
}
</style>
