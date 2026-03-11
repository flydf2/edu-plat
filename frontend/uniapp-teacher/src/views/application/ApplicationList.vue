<template>
  <div class="application-list-container">
    <h1>家教订单管理</h1>
    
    <!-- 标签页 -->
    <el-card class="tabs-card">
      <el-tabs v-model="activeTab" @tab-click="handleTabChange">
        <el-tab-pane label="我的订单" name="my"></el-tab-pane>
        <el-tab-pane label="收到的订单" name="received"></el-tab-pane>
      </el-tabs>
    </el-card>
    
    <!-- 搜索和筛选 -->
    <el-card class="search-card">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-input v-model="searchQuery" placeholder="搜索订单" prefix-icon="el-icon-search">
            <template #append>
              <el-button type="primary" @click="handleSearch">搜索</el-button>
            </template>
          </el-input>
        </el-col>
        <el-col :span="8">
          <el-select v-model="statusFilter" placeholder="筛选状态">
            <el-option label="全部" value="" />
            <el-option label="待处理" value="pending" />
            <el-option label="已批准" value="approved" />
            <el-option label="已拒绝" value="rejected" />
          </el-select>
        </el-col>
      </el-row>
    </el-card>
    
    <!-- 订单列表 -->
    <el-card class="applications-card">
      <!-- 卡片布局 -->
      <div class="card-list">
        <el-card v-for="application in applications" :key="application.id" class="application-card">
          <div class="application-card-content">
            <div class="application-header">
              <h4>{{ application.taskTitle }}</h4>
              <el-tag :type="getStatusType(application.status)">
                {{ application.status }}
              </el-tag>
            </div>
            <div class="application-body">
              <div class="application-info">
                <span class="info-label">订单ID:</span>
                <span class="info-value">{{ application.id }}</span>
              </div>
              <div class="application-info">
                <span class="info-label">{{ activeTab === 'my' ? '学生姓名:' : '订单人:' }}</span>
                <span class="info-value">{{ application.studentName }}</span>
              </div>
              <div class="application-info">
                <span class="info-label">订单日期:</span>
                <span class="info-value">{{ application.applicationDate }}</span>
              </div>
              <div class="application-actions">
                <el-button type="primary" size="small" @click="navigateTo(`/teacher/applications/${application.id}`)">
                  查看
                </el-button>
                <el-button 
                  v-if="application.status === 'pending' && activeTab === 'received'" 
                  type="success" 
                  size="small" 
                  @click="handleApprove(application.id)"
                >
                  批准
                </el-button>
                <el-button 
                  v-if="application.status === 'pending' && activeTab === 'received'" 
                  type="danger" 
                  size="small" 
                  @click="handleReject(application.id)"
                >
                  拒绝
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
import { applicationApi } from '../../api/application'

const router = useRouter()
const searchQuery = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(100)
const activeTab = ref('my')
const loading = ref(false)

// 订单数据
const applications = reactive<any[]>([])

// 获取状态对应的标签类型
const getStatusType = (status: string) => {
  switch (status) {
    case 'pending': return 'info'
    case 'accepted': return 'success'
    case 'rejected': return 'danger'
    case 'cancelled': return 'warning'
    default: return 'info'
  }
}

// 加载订单列表
const loadApplications = async () => {
  try {
    loading.value = true
    let response
    if (activeTab.value === 'my') {
      response = await applicationApi.getMyApplications({
        page: currentPage.value,
        limit: pageSize.value,
        status: statusFilter.value as any
      })
    } else {
      response = await applicationApi.getReceivedApplications({
        page: currentPage.value,
        limit: pageSize.value,
        status: statusFilter.value as any
      })
    }
    console.log('订单列表数据:', response)
    if (response && Array.isArray(response.data.list)) {
      // 清空现有数据
      applications.length = 0
      // 添加新数据
      response.data.list.forEach((app: any) => {
        applications.push({
          id: app.id,
          studentName: app.applicant?.username || '未知用户',
          taskTitle: app.task?.title || '未知任务',
          applicationDate: app.created_at,
          status: app.status
        })
      })
      // 更新总数
      total.value = response.data.total || 0
    } else {
      console.error('订单列表数据格式错误:', response)
      ElMessage.error('获取订单列表失败：数据格式错误')
    }
  } catch (error: any) {
    console.error('获取订单列表失败:', error)
    ElMessage.error('获取订单列表失败')
  } finally {
    loading.value = false
  }
}

// 搜索订单
const handleSearch = async () => {
  currentPage.value = 1
  await loadApplications()
  // 注意：搜索功能暂未实现
  if (searchQuery.value) {
    ElMessage.info('搜索功能暂未实现')
  }
}

// 处理标签页切换
const handleTabChange = (tab: any) => {
  // 确保 activeTab 已经更新
  activeTab.value = tab.props.name
  currentPage.value = 1
  loadApplications()
}

// 批准订单
const handleApprove = async (id: string) => {
  try {
    await applicationApi.handleApplication(id, { action: 'accept' })
    ElMessage.success('订单批准成功')
    // 重新加载数据
    await loadApplications()
  } catch (error: any) {
    if (error.response && error.response.data && error.response.data.error && error.response.data.error.includes('permission denied')) {
      ElMessage.error('权限不足：您不是任务的所有者，无法处理此订单')
    } else {
      ElMessage.error(error.message || '批准订单失败')
    }
  }
}

// 拒绝订单
const handleReject = async (id: string) => {
  try {
    await applicationApi.handleApplication(id, { action: 'reject' })
    ElMessage.success('订单拒绝成功')
    // 重新加载数据
    await loadApplications()
  } catch (error: any) {
    if (error.response && error.response.data && error.response.data.error && error.response.data.error.includes('permission denied')) {
      ElMessage.error('权限不足：您不是任务的所有者，无法处理此订单')
    } else {
      ElMessage.error(error.message || '拒绝订单失败')
    }
  }
}

// 分页处理
const handleSizeChange = async (size: number) => {
  pageSize.value = size
  await loadApplications()
}

const handleCurrentChange = async (current: number) => {
  currentPage.value = current
  await loadApplications()
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}

// 组件挂载时加载数据
onMounted(async () => {
  await loadApplications()
})
</script>

<style scoped>
.application-list-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.application-list-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.search-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.applications-card {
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

.application-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.application-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.application-card-content {
  padding: 15px;
}

.application-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 15px;
}

.application-header h4 {
  margin: 0;
  color: #303133;
  font-size: 16px;
  flex: 1;
  margin-right: 10px;
}

.application-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.application-info {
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
  word-break: break-word;
}

.application-actions {
  display: flex;
  gap: 8px;
  margin-top: 15px;
  padding-top: 10px;
  border-top: 1px solid #f0f0f0;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .application-list-container {
    padding: 10px;
  }
  
  .application-list-container h1 {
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
  
  .application-card-content {
    padding: 12px;
  }
  
  .application-header h4 {
    font-size: 14px;
  }
  
  .info-label {
    font-size: 13px;
    min-width: 70px;
  }
  
  .info-value {
    font-size: 13px;
  }
  
  .application-actions {
    flex-wrap: wrap;
  }
  
  .application-actions .el-button {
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