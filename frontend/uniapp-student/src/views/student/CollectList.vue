<template>
  <div class="collect-list">
    <div class="page-header">
      <h1>我的收藏</h1>
      <p>收藏的内容列表</p>
    </div>
    
    <!-- 内容类型筛选 -->
    <div class="content-type-filter">
      <button 
        v-for="type in contentTypes" 
        :key="type.value"
        class="filter-btn" 
        :class="{ active: selectedContentType === type.value }"
        @click="selectContentType(type.value)"
      >
        {{ type.label }}
      </button>
    </div>
    
    <div v-if="loading" class="loading-state">
      <div class="loading-spinner"></div>
      <p>加载中...</p>
    </div>
    
    <div v-else-if="error" class="error-state">
      <div class="error-icon">⚠️</div>
      <p>{{ error }}</p>
      <button class="btn btn-primary" @click="fetchCollects">重新加载</button>
    </div>
    
    <div v-else class="content-grid">
      <!-- 课程卡片 -->
      <div 
        v-for="collect in collects" 
        :key="collect.id" 
        class="content-card"
        :class="collect.content_type"
      >
        <!-- 课程类型 -->
        <div v-if="collect.content_type === 'course'" class="course-content">
          <div class="content-image">
            <img :src="collect.content?.cover_image || 'https://via.placeholder.com/300x120'" alt="课程封面">
          </div>
          <div class="content-info">
            <h3 class="content-title">{{ collect.content?.title || '未知课程' }}</h3>
            <div class="content-meta">
              <span class="content-level">{{ collect.content?.level || '初级' }}</span>
              <span class="content-duration">{{ collect.content?.duration || 0 }}小时</span>
              <span class="content-students">{{ collect.content?.student_count || 0 }}人学习</span>
            </div>
            <div class="content-price">
              <span class="current-price">¥{{ collect.content?.price || 0 }}</span>
              <span v-if="collect.content?.original_price" class="original-price">¥{{ collect.content?.original_price }}</span>
            </div>
            <div class="collect-date">
              <span>收藏时间：{{ formatDate(collect.created_at) }}</span>
            </div>
            <div class="content-actions">
              <button class="btn btn-primary" @click="goToDetail(collect.content_type, collect.content?.id)">查看详情</button>
              <button class="btn btn-default" @click="removeCollect(collect.id, collect.content?.id, collect.content_type)">取消收藏</button>
            </div>
          </div>
        </div>
        
        <!-- 任务类型内容 -->
        <div v-else-if="collect.content_type === 'task'" class="task-content">
          <div class="content-info">
            <h3 class="content-title">{{ collect.content?.title || '未知任务' }}</h3>
            <div class="content-meta">
              <span class="content-type">{{ getContentTypeLabel(collect.content_type) }}</span>
              <span class="task-status">{{ collect.content?.status || '未知状态' }}</span>
              <span class="task-score">{{ collect.content?.score || 0 }}分</span>
            </div>
            <div class="collect-date">
              <span>收藏时间：{{ formatDate(collect.created_at) }}</span>
            </div>
            <div class="content-actions">
              <button class="btn btn-primary" @click="goToDetail(collect.content_type, collect.content?.id)">查看详情</button>
              <button class="btn btn-default" @click="removeCollect(collect.id, collect.content?.id, collect.content_type)">取消收藏</button>
            </div>
          </div>
        </div>
        
        <!-- 文章类型内容 -->
        <div v-else-if="collect.content_type === 'article'" class="article-content">
          <div class="content-info">
            <h3 class="content-title">{{ collect.content?.title || '未知文章' }}</h3>
            <div class="content-meta">
              <span class="content-type">{{ getContentTypeLabel(collect.content_type) }}</span>
              <span class="article-author">{{ collect.content?.author || '未知作者' }}</span>
              <span class="article-views">{{ collect.content?.views || 0 }}浏览</span>
            </div>
            <div class="collect-date">
              <span>收藏时间：{{ formatDate(collect.created_at) }}</span>
            </div>
            <div class="content-actions">
              <button class="btn btn-primary" @click="goToDetail(collect.content_type, collect.content?.id)">查看详情</button>
              <button class="btn btn-default" @click="removeCollect(collect.id, collect.content?.id, collect.content_type)">取消收藏</button>
            </div>
          </div>
        </div>
        
        <!-- 其他类型内容 -->
        <div v-else class="other-content">
          <div class="content-info">
            <h3 class="content-title">{{ collect.content?.title || '未知内容' }}</h3>
            <div class="content-meta">
              <span class="content-type">{{ getContentTypeLabel(collect.content_type) }}</span>
            </div>
            <div class="collect-date">
              <span>收藏时间：{{ formatDate(collect.created_at) }}</span>
            </div>
            <div class="content-actions">
              <button class="btn btn-primary" @click="goToDetail(collect.content_type, collect.content?.id)">查看详情</button>
              <button class="btn btn-default" @click="removeCollect(collect.id, collect.content?.id, collect.content_type)">取消收藏</button>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <div v-if="!loading && !error && collects.length === 0" class="empty-state">
      <div class="empty-icon">❤️</div>
      <h3>暂无收藏内容</h3>
      <p>您还没有收藏任何内容，快去浏览相关列表吧！</p>
      <button class="btn btn-primary" @click="goToContentList(selectedContentType)">浏览内容</button>
    </div>
    
    <!-- 分页 -->
    <div v-if="!loading && !error && total > pageSize" class="pagination">
      <button 
        class="page-btn" 
        :disabled="currentPage === 1" 
        @click="changePage(currentPage - 1)"
      >
        上一页
      </button>
      
      <!-- 页码列表 -->
      <div class="page-numbers">
        <button 
          v-for="page in pageNumbers" 
          :key="page"
          class="page-number-btn"
          :class="{ active: page === currentPage }"
          @click="changePage(page)"
        >
          {{ page }}
        </button>
      </div>
      
      <button 
        class="page-btn" 
        :disabled="currentPage === totalPages" 
        @click="changePage(currentPage + 1)"
      >
        下一页
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { collectApi } from '../../api/collect'
import { courseApi } from '../../api/course'

// 路由实例
const router = useRouter()
// 加载状态
const loading = ref(false)
// 错误信息
const error = ref('')
// 收藏列表数据
const collects = ref<any[]>([])
// 收藏总数
const total = ref(0)
// 当前页码
const currentPage = ref(1)
// 每页显示数量
const pageSize = ref(10)
// 选中的内容类型
const selectedContentType = ref<string>('all')

// 内容类型列表
const contentTypes = [
  { value: 'all', label: '全部' },
  { value: 'course', label: '课程' },
  { value: 'task', label: '任务' },
  { value: 'article', label: '文章' }
]

const totalPages = computed(() => {
  return Math.ceil(total.value / pageSize.value)
})

// 生成页码列表（显示5个页码，当前页前后各2个）
const pageNumbers = computed(() => {
  const pages = []
  const total = totalPages.value
  const current = currentPage.value
  
  // 计算起始和结束页码
  let start = Math.max(1, current - 2)
  let end = Math.min(total, start + 4)
  
  // 调整起始页码，确保显示5个页码
  if (end - start < 4) {
    start = Math.max(1, end - 4)
  }
  
  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  
  return pages
})

// 日期格式化
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  })
}

// 获取内容类型标签
const getContentTypeLabel = (contentType: string) => {
  const type = contentTypes.find(t => t.value === contentType)
  return type ? type.label : contentType
}

// 获取收藏列表
const fetchCollects = async () => {
  loading.value = true
  error.value = ''
  try {
    // 如果选择了全部类型，则不传递 content_type 参数
    const contentType = selectedContentType.value === 'all' ? undefined : selectedContentType.value
    const response = await collectApi.getCollects(contentType, currentPage.value, pageSize.value)
    console.log('获取收藏列表响应:', response)
    
    // 处理不同的响应格式
    if (response) {
      const data = response.data || response
      const collectsList = data.list || []
      
      // 对于不同类型的收藏，获取完整的详细信息
      const updatedCollects = await Promise.all(
        collectsList.map(async (collect: any) => {
          if (collect.content_id) {
            try {
              switch (collect.content_type) {
                case 'course':
                  // 调用课程详情 API 获取完整的课程信息
                  const courseResponse = await courseApi.getCourseDetail(collect.content_id)
                  console.log(`获取课程详情响应 (ID: ${collect.content_id}):`, courseResponse)
                  
                  // 处理不同的响应格式
                  if (courseResponse) {
                    const courseData = courseResponse.data || courseResponse
                    // 合并课程信息到 content 字段
                    return {
                      ...collect,
                      content: {
                        ...collect.content,
                        ...courseData
                      }
                    }
                  }
                  break
                case 'task':
                  // 这里可以添加任务详情 API 调用
                  // 暂时使用模拟数据
                  return {
                    ...collect,
                    content: {
                      ...collect.content,
                      title: collect.content?.title || `任务 ${collect.content_id}`,
                      status: collect.content?.status || '待完成',
                      score: collect.content?.score || 100
                    }
                  }
                case 'article':
                  // 这里可以添加文章详情 API 调用
                  // 暂时使用模拟数据
                  return {
                    ...collect,
                    content: {
                      ...collect.content,
                      title: collect.content?.title || `文章 ${collect.content_id}`,
                      author: collect.content?.author || '未知作者',
                      views: collect.content?.views || 0
                    }
                  }
                default:
                  return collect
              }
            } catch (err) {
              console.error(`获取${collect.content_type}详情失败 (ID: ${collect.content_id}):`, err)
              // 获取详情失败不影响收藏列表显示，继续使用原有数据
            }
          }
          return collect
        })
      )
      
      collects.value = updatedCollects
      total.value = data.total || 0
      console.log('更新后的收藏列表:', updatedCollects)
    }
  } catch (err) {
    console.error('获取收藏列表失败:', err)
    error.value = '获取收藏列表失败'
  } finally {
    loading.value = false
  }
}

// 选择内容类型
const selectContentType = (contentType: string) => {
  selectedContentType.value = contentType
  currentPage.value = 1
  fetchCollects()
}

// 跳转到详情页
const goToDetail = (contentType: string, contentId: number) => {
  if (!contentId) return
  
  switch (contentType) {
    case 'course':
      router.push(`/course/detail/${contentId}`)
      break
    case 'task':
      router.push(`/task/detail/${contentId}`)
      break
    // 可以添加其他类型的详情页路由
    default:
      console.warn('未知的内容类型:', contentType)
  }
}

// 跳转到内容列表页
const goToContentList = (contentType: string) => {
  switch (contentType) {
    case 'course':
      router.push('/student/courses')
      break
    case 'task':
      router.push('/student/tasks')
      break
    default:
      router.push('/student/dashboard')
  }
}

// 取消收藏
const removeCollect = async (collectId: number, contentId: number, contentType: string) => {
  try {
    const response = await collectApi.deleteCollect(contentId, contentType)
    console.log('取消收藏响应:', response)
    
    if (response && response.data) {
      // 从列表中移除
      collects.value = collects.value.filter(collect => collect.id !== collectId)
      total.value--
    }
  } catch (err) {
    console.error('取消收藏失败:', err)
  }
}

// 分页
const changePage = (page: number) => {
  currentPage.value = page
  fetchCollects()
}

onMounted(() => {
  fetchCollects()
})
</script>

<style scoped>
.collect-list {
  padding: 20px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
}

.page-header {
  margin-bottom: 30px;
  padding-bottom: 20px;
  border-bottom: 1px solid #ebeef5;
}

.page-header h1 {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  margin: 0 0 8px 0;
}

.page-header p {
  font-size: 14px;
  color: #909399;
  margin: 0;
}

/* 内容类型筛选 */
.content-type-filter {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.filter-btn {
  padding: 8px 16px;
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 20px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.filter-btn:hover {
  border-color: #409eff;
  color: #409eff;
}

.filter-btn.active {
  background-color: #ecf5ff;
  border-color: #409eff;
  color: #409eff;
}

/* 加载状态 */
.loading-state {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  min-height: 400px;
  gap: 16px;
  color: #606266;
}

.loading-spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #409eff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

/* 错误状态 */
.error-state {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  min-height: 400px;
  gap: 16px;
  color: #f56c6c;
  text-align: center;
}

.error-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

/* 空状态 */
.empty-state {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  min-height: 400px;
  gap: 16px;
  color: #909399;
  text-align: center;
}

.empty-icon {
  font-size: 64px;
  margin-bottom: 16px;
}

.empty-state h3 {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
  margin: 0 0 8px 0;
}

.empty-state p {
  font-size: 14px;
  margin: 0 0 24px 0;
}

/* 内容网格 */
.content-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.content-card {
  background-color: #fff;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  overflow: hidden;
  transition: all 0.3s ease;
}

.content-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

/* 课程内容 */
.course-content {
  display: flex;
  flex-direction: column;
}

.content-image {
  width: 100%;
  height: 160px;
  overflow: hidden;
}

.content-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.content-info {
  padding: 16px;
}

.content-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 12px;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.content-meta {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
  font-size: 12px;
  flex-wrap: wrap;
}

.content-level,
.content-duration,
.content-students,
.content-type {
  padding: 2px 8px;
  background-color: #f5f7fa;
  border-radius: 10px;
  color: #606266;
}

.content-price {
  margin-bottom: 12px;
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.current-price {
  font-size: 18px;
  font-weight: 600;
  color: #f56c6c;
}

.original-price {
  font-size: 14px;
  color: #909399;
  text-decoration: line-through;
}

.collect-date {
  font-size: 12px;
  color: #909399;
  margin-bottom: 16px;
}

.content-actions {
  display: flex;
  gap: 8px;
}

.btn {
  flex: 1;
  padding: 8px 12px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.btn-primary {
  background-color: #409eff;
  color: #fff;
}

.btn-primary:hover {
  background-color: #66b1ff;
}

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
}

/* 任务类型内容 */
.task-content {
  border-left: 4px solid #67c23a;
}

.task-status {
  padding: 2px 8px;
  background-color: #f0f9eb;
  border-radius: 10px;
  color: #67c23a;
  font-size: 12px;
}

.task-score {
  padding: 2px 8px;
  background-color: #fdf6ec;
  border-radius: 10px;
  color: #e6a23c;
  font-size: 12px;
}

/* 文章类型内容 */
.article-content {
  border-left: 4px solid #909399;
}

.article-author {
  padding: 2px 8px;
  background-color: #f4f4f5;
  border-radius: 10px;
  color: #909399;
  font-size: 12px;
}

.article-views {
  padding: 2px 8px;
  background-color: #f4f4f5;
  border-radius: 10px;
  color: #909399;
  font-size: 12px;
}

/* 其他类型内容 */
.other-content {
  border-left: 4px solid #409eff;
}

/* 分页 */
.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 15px;
  margin-top: 30px;
  padding-top: 20px;
  border-top: 1px solid #ebeef5;
}

.page-btn {
  padding: 6px 12px;
  background-color: #fff;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.page-btn:hover:not(:disabled) {
  border-color: #409eff;
  color: #409eff;
}

.page-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.page-numbers {
  display: flex;
  gap: 8px;
}

.page-number-btn {
  padding: 6px 12px;
  background-color: #fff;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.page-number-btn:hover {
  border-color: #409eff;
  color: #409eff;
}

.page-number-btn.active {
  background-color: #409eff;
  color: #fff;
  border-color: #409eff;
}

.page-number-btn.active:hover {
  background-color: #66b1ff;
  border-color: #66b1ff;
}

@media (max-width: 768px) {
  .collect-list {
    padding: 12px;
  }
  
  .content-type-filter {
    justify-content: center;
  }
  
  .content-grid {
    grid-template-columns: 1fr;
  }
  
  .content-image {
    height: 120px;
  }
  
  .content-actions {
    flex-direction: column;
  }
  
  .content-actions button {
    width: 100%;
  }
  
  .pagination {
    flex-direction: column;
    gap: 10px;
  }
  
  .page-btn {
    width: 100%;
    max-width: 200px;
  }
  
  .page-numbers {
    flex-wrap: wrap;
    justify-content: center;
  }
  
  .page-number-btn {
    flex: 1;
    min-width: 30px;
  }
  
  .empty-state {
    padding: 40px 12px;
  }
  
  .empty-state button {
    width: 100%;
  }
}
</style>
