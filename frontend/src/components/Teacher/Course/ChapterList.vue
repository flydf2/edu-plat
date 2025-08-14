<template>
  <div class="chapter-list">
    <div class="chapter-header">
      <h3>课程章节</h3>
      <el-button type="primary" @click="$emit('add-chapter')">
        <el-icon><Plus /></el-icon>
        添加章节
      </el-button>
    </div>
    
    <el-empty v-if="!chapters || chapters.length === 0" description="暂无章节" />
    
    <div v-else class="chapters-container">
      <el-collapse v-model="activeNames" accordion>
        <el-collapse-item
          v-for="(chapter, index) in chapters" 
          :key="chapter.id"
          :title="`第${index + 1}章: ${chapter.title}`"
          :name="chapter.id"
        >
          <div class="chapter-content">
            <div class="chapter-description" v-if="chapter.description">
              {{ chapter.description }}
            </div>
            
            <div class="chapter-stats">
              <el-tag size="small" type="info">
                {{ chapter.videoCount || 0 }} 个课时
              </el-tag>
              <el-tag size="small" type="info">
                总时长: {{ chapter.duration || '0分钟' }}
              </el-tag>
            </div>

            <div class="lessons-list" v-if="chapter.lessons && chapter.lessons.length > 0">
              <div 
                v-for="(lesson, lessonIndex) in chapter.lessons" 
                :key="lesson.id"
                class="lesson-item"
              >
                <div class="lesson-info">
                  <div class="lesson-title">
                    {{ lessonIndex + 1 }}. {{ lesson.title }}
                    <el-tag v-if="lesson.is_free" size="mini" type="success">免费</el-tag>
                  </div>
                  <div class="lesson-meta">
                    <span>时长: {{ formatDuration(lesson.duration) }}</span>
                    <span v-if="lesson.video_url">有视频</span>
                  </div>
                  <div class="lesson-description" v-if="lesson.description">
                    {{ lesson.description }}
                  </div>
                </div>
              </div>
            </div>

            <div class="chapter-actions">
              <el-button 
                type="primary" 
                size="small" 
                @click="$emit('edit-chapter', chapter)"
              >
                编辑章节
              </el-button>
              <el-button 
                type="danger" 
                size="small" 
                @click="$emit('delete-chapter', chapter)"
              >
                删除章节
              </el-button>
            </div>
          </div>
        </el-collapse-item>
      </el-collapse>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Plus } from '@element-plus/icons-vue'

interface Lesson {
  id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  order?: number
  is_free?: boolean
}

interface Chapter {
  id: number
  title: string
  description?: string
  lessons?: Lesson[]
  videoCount?: number
  duration?: string
  order?: number
}

const props = defineProps<{
  chapters: Chapter[]
}>()

defineEmits<{
  'add-chapter': []
  'edit-chapter': [chapter: Chapter]
  'delete-chapter': [chapter: Chapter]
}>()

const activeNames = ref<string[]>([])

// 格式化时长
const formatDuration = (seconds: number): string => {
  if (!seconds || seconds <= 0) return '0分钟'
  
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  
  if (hours > 0) {
    return `${hours}小时${minutes > 0 ? minutes + '分钟' : ''}`
  } else {
    return `${minutes}分钟`
  }
}
</script>

<style scoped>
.chapter-list {
  background: #fff;
  border-radius: 8px;
  padding: 20px;
}

.chapter-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.chapter-header h3 {
  margin: 0;
  color: #303133;
}

.chapters-container {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.chapter-content {
  padding: 10px 0;
}

.chapter-description {
  margin-bottom: 15px;
  color: #606266;
  line-height: 1.6;
}

.chapter-stats {
  margin-bottom: 15px;
  display: flex;
  gap: 10px;
}

.lessons-list {
  margin: 15px 0;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
}

.lesson-item {
  padding: 12px 15px;
  border-bottom: 1px solid #e4e7ed;
}

.lesson-item:last-child {
  border-bottom: none;
}

.lesson-info {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.lesson-title {
  font-weight: 500;
  color: #303133;
  display: flex;
  align-items: center;
  gap: 8px;
}

.lesson-meta {
  font-size: 13px;
  color: #909399;
  display: flex;
  gap: 15px;
}

.lesson-description {
  font-size: 13px;
  color: #606266;
  line-height: 1.5;
}

.chapter-actions {
  margin-top: 15px;
  display: flex;
  gap: 10px;
}

@media (max-width: 768px) {
  .chapter-actions {
    flex-direction: column;
  }
  
  .chapter-actions .el-button {
    width: 100%;
  }
}
</style>