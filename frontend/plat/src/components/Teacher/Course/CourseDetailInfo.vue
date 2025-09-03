<template>
  <div class="course-detail-info">
    <!-- 基本信息卡片 -->
    <el-card class="info-card">
      <template #header>
        <div class="card-header">
          <h3>基本信息</h3>
          <el-button type="primary" size="small" @click="handleEdit">
            <el-icon><Edit /></el-icon>
            编辑
          </el-button>
        </div>
      </template>
      
      <div class="basic-info-grid">
        <div class="info-item">
          <label>课程标题</label>
          <span>{{ course?.title || '暂无' }}</span>
        </div>
        <div class="info-item">
          <label>课程状态</label>
          <el-tag :type="getStatusType(course?.status)" size="small">
            {{ getStatusText(course?.status) }}
          </el-tag>
        </div>
        <div class="info-item">
          <label>课程价格</label>
          <span class="price">¥{{ course?.price || 0 }}</span>
        </div>
        <div class="info-item">
          <label>学生数量</label>
          <span>{{ course?.studentCount || 0 }} 人</span>
        </div>
        <div class="info-item">
          <label>课程评分</label>
          <div class="rating-display">
            <el-rate :model-value="course?.rating || 0" disabled show-score></el-rate>
            <span class="rating-text">{{ course?.rating || 0 }}分</span>
          </div>
        </div>
        <div class="info-item">
          <label>浏览次数</label>
          <span>{{ course?.viewCount || 0 }} 次</span>
        </div>
      </div>
      
      <div class="description-section" v-if="course?.description">
        <h4>课程描述</h4>
        <p>{{ course.description }}</p>
      </div>
    </el-card>

    <!-- 课程大纲预览 -->
    <el-card class="info-card" v-if="course?.chapters && course.chapters.length > 0">
      <template #header>
        <div class="card-header">
          <h3>课程大纲预览</h3>
          <span class="chapter-count">共 {{ course.chapters.length }} 个章节</span>
        </div>
      </template>
      
      <div class="outline-preview">
        <div 
          v-for="(chapter, index) in course.chapters.slice(0, 3)" 
          :key="chapter.id || index"
          class="chapter-preview"
        >
          <div class="chapter-header">
            <span class="chapter-number">第{{ index + 1 }}章</span>
            <span class="chapter-title">{{ chapter.title }}</span>
            <span class="lesson-count">{{ chapter.lessons?.length || 0 }} 课时</span>
          </div>
          <div class="chapter-description" v-if="chapter.description">
            {{ chapter.description }}
          </div>
        </div>
        
        <div v-if="course.chapters.length > 3" class="more-chapters">
          <el-button type="text" @click="viewAllChapters">
            查看更多章节 ({{ course.chapters.length - 3 }})
          </el-button>
        </div>
      </div>
    </el-card>

    <!-- 统计信息 -->
    <el-card class="info-card">
      <template #header>
        <div class="card-header">
          <h3>统计信息</h3>
          <el-button type="text" @click="refreshStats">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>
      
      <div class="stats-grid">
        <div class="stat-item">
          <div class="stat-icon">
            <el-icon><User /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ course?.studentCount || 0 }}</div>
            <div class="stat-label">报名学生</div>
          </div>
        </div>
        
        <div class="stat-item">
          <div class="stat-icon">
            <el-icon><Money /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ course?.totalEarnings || 0 }}</div>
            <div class="stat-label">总收入</div>
          </div>
        </div>
        
        <div class="stat-item">
          <div class="stat-icon">
            <el-icon><Star /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ course?.rating || 0 }}</div>
            <div class="stat-label">平均评分</div>
          </div>
        </div>
        
        <div class="stat-item">
          <div class="stat-icon">
            <el-icon><View /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ course?.viewCount || 0 }}</div>
            <div class="stat-label">浏览次数</div>
          </div>
        </div>
      </div>
    </el-card>

    <!-- 快速操作 -->
    <el-card class="info-card">
      <template #header>
        <h3>快速操作</h3>
      </template>
      
      <div class="quick-actions">
        <el-button type="primary" @click="handleEdit" class="action-btn">
          <el-icon><Edit /></el-icon>
          编辑课程
        </el-button>
        
        <el-button type="success" @click="handlePreview" class="action-btn">
          <el-icon><View /></el-icon>
          预览课程
        </el-button>
        
        <el-button 
          :type="course?.status === 'published' ? 'warning' : 'success'"
          @click="handleToggleStatus" 
          class="action-btn"
        >
          <el-icon v-if="course?.status === 'published'"><Remove /></el-icon>
          <el-icon v-else><Check /></el-icon>
          {{ course?.status === 'published' ? '下架课程' : '发布课程' }}
        </el-button>
        
        <el-button type="info" @click="handleCopy" class="action-btn">
          <el-icon><CopyDocument /></el-icon>
          复制课程
        </el-button>
        
        <el-button type="danger" @click="handleDelete" class="action-btn">
          <el-icon><Delete /></el-icon>
          删除课程
        </el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { defineProps, defineEmits } from 'vue'
import { ElCard, ElButton, ElTag, ElRate, ElIcon } from 'element-plus'
import { 
  Edit, View, User, Money, Star, Refresh, 
  Remove, Check, CopyDocument, Delete 
} from '@element-plus/icons-vue'
import type { Course } from '@/types/teacher'

const props = defineProps<{
  course: Course | null
}>()

const emit = defineEmits<{
  edit: []
  preview: []
  toggleStatus: []
  copy: []
  delete: []
  viewAllChapters: []
  refreshStats: []
}>()

// 获取状态类型
const getStatusType = (status: string | undefined) => {
  switch (status) {
    case 'published':
      return 'success'
    case 'draft':
      return 'info'
    case 'offline':
      return 'warning'
    default:
      return 'info'
  }
}

// 获取状态文本
const getStatusText = (status: string | undefined) => {
  switch (status) {
    case 'published':
      return '已发布'
    case 'draft':
      return '草稿'
    case 'offline':
      return '已下架'
    default:
      return '未知'
  }
}

// 处理编辑
const handleEdit = () => {
  emit('edit')
}

// 处理预览
const handlePreview = () => {
  emit('preview')
}

// 处理状态切换
const handleToggleStatus = () => {
  emit('toggleStatus')
}

// 处理复制
const handleCopy = () => {
  emit('copy')
}

// 处理删除
const handleDelete = () => {
  emit('delete')
}

// 查看所有章节
const viewAllChapters = () => {
  emit('viewAllChapters')
}

// 刷新统计
const refreshStats = () => {
  emit('refreshStats')
}
</script>

<style scoped>
.course-detail-info {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.info-card {
  margin-bottom: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header h3 {
  margin: 0;
  font-size: 1.1rem;
  font-weight: 600;
  color: #303133;
}

.chapter-count {
  font-size: 0.9rem;
  color: #909399;
}

.basic-info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
  margin-bottom: 20px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.info-item label {
  font-size: 0.9rem;
  color: #909399;
  font-weight: 500;
}

.info-item span {
  font-size: 1rem;
  color: #303133;
}

.price {
  font-size: 1.2rem;
  font-weight: 600;
  color: #f56c6c;
}

.rating-display {
  display: flex;
  align-items: center;
  gap: 10px;
}

.rating-text {
  font-size: 0.9rem;
  color: #909399;
}

.description-section {
  margin-top: 20px;
  padding-top: 20px;
  border-top: 1px solid #f0f0f0;
}

.description-section h4 {
  margin: 0 0 10px 0;
  font-size: 1rem;
  font-weight: 600;
  color: #303133;
}

.description-section p {
  margin: 0;
  line-height: 1.6;
  color: #606266;
}

.outline-preview {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.chapter-preview {
  padding: 15px;
  background-color: #f5f7fa;
  border-radius: 6px;
  border: 1px solid #e4e7ed;
}

.chapter-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}

.chapter-number {
  font-size: 0.9rem;
  color: #909399;
  background-color: #e1f3d8;
  padding: 2px 8px;
  border-radius: 4px;
}

.chapter-title {
  font-size: 1rem;
  font-weight: 600;
  color: #303133;
  flex: 1;
}

.lesson-count {
  font-size: 0.9rem;
  color: #909399;
  background-color: #f0f9ff;
  padding: 2px 8px;
  border-radius: 4px;
}

.chapter-description {
  font-size: 0.9rem;
  color: #606266;
  line-height: 1.5;
}

.more-chapters {
  text-align: center;
  padding: 10px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
}

.stat-item {
  display: flex;
  align-items: center;
  gap: 15px;
  padding: 20px;
  background-color: #f5f7fa;
  border-radius: 8px;
  border: 1px solid #e4e7ed;
}

.stat-icon {
  width: 50px;
  height: 50px;
  background-color: #409eff;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 1.5rem;
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 1.5rem;
  font-weight: 600;
  color: #303133;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 0.9rem;
  color: #909399;
}

.quick-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
}

.action-btn {
  display: flex;
  align-items: center;
  gap: 5px;
  min-width: 120px;
}

@media (max-width: 768px) {
  .basic-info-grid {
    grid-template-columns: 1fr;
  }
  
  .stats-grid {
    grid-template-columns: 1fr;
  }
  
  .quick-actions {
    flex-direction: column;
  }
  
  .action-btn {
    width: 100%;
  }
}
</style>
