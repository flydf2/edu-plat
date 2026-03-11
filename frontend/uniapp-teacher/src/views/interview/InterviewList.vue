<template>
  <div class="interview-list-container">
    <h1>面试管理</h1>
    
    <!-- 搜索和筛选 -->
    <el-card class="search-card">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-input v-model="searchQuery" placeholder="搜索面试" prefix-icon="el-icon-search">
            <template #append>
              <el-button type="primary" @click="handleSearch">搜索</el-button>
            </template>
          </el-input>
        </el-col>
        <el-col :span="8">
          <el-select v-model="statusFilter" placeholder="筛选状态">
            <el-option label="全部" value="" />
            <el-option label="待安排" value="pending" />
            <el-option label="已安排" value="scheduled" />
            <el-option label="已完成" value="completed" />
            <el-option label="已取消" value="cancelled" />
          </el-select>
        </el-col>
        <el-col :span="4">
          <el-button type="primary" @click="navigateTo('/teacher/interviews/create')">
            <el-icon><Plus /></el-icon> 安排面试
          </el-button>
        </el-col>
      </el-row>
    </el-card>
    
    <!-- 面试列表 -->
    <el-card class="interviews-card">
      <!-- 卡片布局 -->
      <div class="card-list">
        <el-card v-for="interview in interviews" :key="interview.id" class="interview-card">
          <div class="interview-card-content">
            <div class="interview-header">
              <h4>面试 {{ interview.id }}</h4>
              <el-tag :type="getStatusType(interview.status)">
                {{ interview.status }}
              </el-tag>
            </div>
            <div class="interview-body">
              <div class="interview-info">
                <span class="info-label">学生姓名:</span>
                <span class="info-value">{{ interview.studentName }}</span>
              </div>
              <div class="interview-info">
                <span class="info-label">任务名称:</span>
                <span class="info-value">{{ interview.taskTitle }}</span>
              </div>
              <div class="interview-info">
                <span class="info-label">面试时间:</span>
                <span class="info-value">{{ interview.interviewTime }}</span>
              </div>
              <div class="interview-actions">
                <el-button type="primary" size="small" @click="navigateTo(`/teacher/interviews/${interview.id}`)">
                  查看
                </el-button>
                <el-button type="success" size="small" @click="navigateTo(`/teacher/interviews/create?id=${interview.id}`)">
                  编辑
                </el-button>
              </div>
            </div>
          </div>
        </el-card>
      </div>
      
      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { interviewApi } from '../../api/interview'

const router = useRouter()
const searchQuery = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(100)
const loading = ref(false)

// 面试数据
const interviews = reactive<any[]>([])

// 获取状态对应的标签类型
const getStatusType = (status: string) => {
  switch (status) {
    case 'pending': return 'info'
    case 'scheduled': return 'success'
    case 'completed': return 'warning'
    case 'cancelled': return 'danger'
    default: return 'info'
  }
}

// 加载面试列表
const loadInterviews = async () => {
  try {
    loading.value = true
    const response = await interviewApi.getMyInterviews({
      page: currentPage.value,
      limit: pageSize.value,
      status: statusFilter.value as any,
      role: 'interviewer'
    })
    if (response.data && Array.isArray(response.data.list)) {
      // 清空现有数据
      interviews.length = 0
      // 添加新数据
      response.data.list.forEach((interview: any) => {
        interviews.push({
          id: interview.id,
          studentName: interview.interviewee_id ? '未知学生' : '未知用户',
          taskTitle: interview.task?.title || '未知任务',
          interviewTime: interview.scheduled_at,
          status: interview.status
        })
      })
      // 更新总数
      total.value = response.data.total || 0
    }
  } catch (error: any) {
    console.error('获取面试列表失败:', error)
    ElMessage.error('获取面试列表失败')
  } finally {
    loading.value = false
  }
}

// 搜索面试
const handleSearch = async () => {
  currentPage.value = 1
  await loadInterviews()
  // 注意：搜索功能暂未实现
  if (searchQuery.value) {
    ElMessage.info('搜索功能暂未实现')
  }
}

// 分页处理
const handleSizeChange = async (size: number) => {
  pageSize.value = size
  await loadInterviews()
}

const handleCurrentChange = async (current: number) => {
  currentPage.value = current
  await loadInterviews()
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}

// 组件挂载时加载数据
onMounted(async () => {
  await loadInterviews()
})
</script>

<style scoped>
.interview-list-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.interview-list-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.search-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.interviews-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  padding: 20px;
}

/* 卡片列表布局 */
.card-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 20px;
  margin-bottom: 20px;
}

/* 面试卡片样式 */
.interview-card {
  transition: all 0.3s ease;
  border-radius: 8px;
  overflow: hidden;
}

.interview-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 10px 20px rgba(0, 0, 0, 0.1);
}

.interview-card-content {
  padding: 15px;
}

.interview-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #e4e7ed;
}

.interview-header h4 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.interview-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.interview-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.info-label {
  font-size: 14px;
  color: #606266;
}

.info-value {
  font-size: 14px;
  color: #303133;
  font-weight: 500;
}

/* 操作按钮 */
.interview-actions {
  margin-top: 15px;
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .interview-list-container {
    padding: 10px;
  }
  
  .card-list {
    grid-template-columns: 1fr;
    gap: 15px;
  }
  
  .interview-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .interview-actions {
    flex-direction: column;
  }
  
  .interview-actions button {
    width: 100%;
  }
}
</style>