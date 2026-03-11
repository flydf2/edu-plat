<template>
  <div class="task-management-container">
    <h1>任务管理</h1>
    
    <!-- 搜索和筛选 -->
    <el-card class="search-card">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-input v-model="searchQuery" placeholder="搜索任务" prefix-icon="el-icon-search">
            <template #append>
              <el-button type="primary" @click="handleSearch">搜索</el-button>
            </template>
          </el-input>
        </el-col>
        <el-col :span="8">
          <el-select v-model="statusFilter" placeholder="筛选状态">
            <el-option label="全部" value="" />
            <el-option label="待发布" value="pending" />
            <el-option label="已发布" value="published" />
            <el-option label="已结束" value="ended" />
          </el-select>
        </el-col>
        <el-col :span="4">
          <el-button type="primary" @click="navigateTo('/teacher/tasks/create')">
            <el-icon><Plus /></el-icon> 新建任务
          </el-button>
        </el-col>
      </el-row>
    </el-card>
    
    <!-- 任务列表 -->
    <el-card class="tasks-card">
      <!-- 卡片布局 -->
      <div class="card-list">
        <el-card v-for="task in tasks" :key="task.id" class="task-card">
          <div class="task-card-content">
            <div class="task-header">
              <h4>{{ task.title }}</h4>
              <el-tag :type="task.status === 'pending' ? 'info' : task.status === 'published' ? 'success' : 'warning'">
                {{ task.status }}
              </el-tag>
            </div>
            <div class="task-body">
              <div class="task-info">
                <span class="info-label">任务类型:</span>
                <span class="info-value">{{ task.type }}</span>
              </div>
              <div class="task-info">
                <span class="info-label">难度:</span>
                <el-tag :type="task.difficulty === 'high' ? 'danger' : task.difficulty === 'medium' ? 'warning' : 'info'" size="small">
                  {{ task.difficulty }}
                </el-tag>
              </div>
              <div class="task-info">
                <span class="info-label">奖励:</span>
                <span class="info-value">¥{{ task.reward }}</span>
              </div>
              <div class="task-info">
                <span class="info-label">截止日期:</span>
                <span class="info-value">{{ task.deadline }}</span>
              </div>
              <div class="task-actions">
                <el-button type="primary" size="small" @click="navigateTo(`/teacher/tasks/${task.id}`)">
                  查看
                </el-button>
                <el-button type="success" size="small" @click="navigateTo(`/teacher/tasks/create?id=${task.id}`)">
                  编辑
                </el-button>
                <el-button type="danger" size="small" @click="handleDelete(String(task.id))">
                  删除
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
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { taskAPI } from '../../../api/task'

const router = useRouter()
const searchQuery = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(100)
const loading = ref(false)

// 任务数据
const tasks = reactive<any[]>([])

// 加载任务列表
const loadTasks = async () => {
  try {
    loading.value = true
    const response = await taskAPI.getMyTasks({
      page: currentPage.value,
      pageSize: pageSize.value,
      status: statusFilter.value as any
    })
    const data = response.data
    if (data && Array.isArray(data.list)) {
      // 清空现有数据
      tasks.length = 0
      // 添加新数据
      data.list.forEach((task: any) => {
        // 映射任务状态
        let statusText = task.status
        switch (task.status) {
          case 'active':
            statusText = '已发布'
            break
          case 'paused':
            statusText = '待发布'
            break
          case 'completed':
          case 'cancelled':
            statusText = '已结束'
            break
        }
        
        tasks.push({
          id: task.id,
          title: task.title,
          type: task.task_type,
          difficulty: task.level,
          reward: task.price?.amount || 0,
          deadline: task.schedule?.end_date || '',
          status: statusText
        })
      })
      // 更新总数
      total.value = data.total || 0
    }
  } catch (error: any) {
    console.error('获取任务列表失败:', error)
    ElMessage.error('获取任务列表失败')
  } finally {
    loading.value = false
  }
}

// 搜索任务
const handleSearch = async () => {
  currentPage.value = 1
  await loadTasks()
  // 注意：当前使用的 getMyTasks 接口可能不支持搜索功能
  if (searchQuery.value) {
    ElMessage.info('搜索功能暂未实现')
  }
}

// 删除任务
const handleDelete = async (id: string) => {
  try {
    await ElMessageBox.confirm('确定要删除这个任务吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    // 调用 API 删除任务
    await taskAPI.deleteTask(id)
    ElMessage.success('任务删除成功')
    // 重新加载任务列表
    await loadTasks()
  } catch (error) {
    // 取消删除
    if (error !== 'cancel') {
      console.error('删除任务失败:', error)
      ElMessage.error('删除任务失败')
    }
  }
}

// 分页处理
const handleSizeChange = async (size: number) => {
  pageSize.value = size
  await loadTasks()
}

const handleCurrentChange = async (current: number) => {
  currentPage.value = current
  await loadTasks()
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}

// 组件挂载时获取任务列表
onMounted(async () => {
  await loadTasks()
})
</script>

<style scoped>
.task-management-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.task-management-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.search-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.tasks-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

/* 卡片布局样式 */
.card-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 15px;
  margin-bottom: 20px;
}

.task-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.task-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.task-card-content {
  padding: 15px;
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.task-header h4 {
  margin: 0;
  color: #303133;
  font-size: 16px;
  flex: 1;
  margin-right: 10px;
}

.task-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.task-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.info-label {
  font-size: 14px;
  color: #606266;
  min-width: 80px;
}

.info-value {
  font-size: 14px;
  color: #303133;
}

.task-actions {
  display: flex;
  gap: 8px;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid #f0f0f0;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .task-management-container {
    padding: 10px;
  }
  
  .task-management-container h1 {
    font-size: 20px;
    margin-bottom: 20px;
  }
  
  .search-card {
    margin-bottom: 15px;
  }
  
  .card-list {
    grid-template-columns: 1fr;
    gap: 10px;
  }
  
  .task-card-content {
    padding: 12px;
  }
  
  .task-header h4 {
    font-size: 14px;
  }
  
  .info-label {
    font-size: 13px;
    min-width: 70px;
  }
  
  .info-value {
    font-size: 13px;
  }
  
  .task-actions {
    flex-wrap: wrap;
  }
  
  .task-actions .el-button {
    flex: 1;
    min-width: 80px;
  }
}

@media (min-width: 769px) and (max-width: 1024px) {
  .card-list {
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  }
}
</style>