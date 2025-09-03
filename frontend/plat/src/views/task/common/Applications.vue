<template>
  <div class="applications-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <h1>申请管理</h1>
      <div class="header-actions">
        <el-button type="primary" @click="refreshApplications">
          <el-icon><Refresh /></el-icon> 刷新
        </el-button>
      </div>
    </div>

    <!-- 标签页切换 -->
    <div class="tab-section">
      <el-tabs v-model="activeTab" @tab-change="handleTabChange">
        <el-tab-pane label="我申请的任务" name="myApplications" />
        <el-tab-pane label="收到的申请" name="receivedApplications" />
      </el-tabs>
    </div>

    <!-- 搜索筛选区域 - 我申请的任务 -->
    <div v-if="activeTab === 'myApplications'" class="filter-section">
      <el-card>
        <el-form :inline="true" :model="myApplicationsSearchForm" class="search-form">
          <el-form-item label="关键词搜索">
            <el-input v-model="myApplicationsSearchForm.keyword" placeholder="搜索任务标题/科目" />
          </el-form-item>
          <el-form-item label="申请状态">
            <el-select v-model="myApplicationsSearchForm.status" placeholder="选择状态">
              <el-option label="全部" value="" />
              <el-option label="待审核" value="pending" />
              <el-option label="已通过" value="accepted" />
              <el-option label="已拒绝" value="rejected" />
              <el-option label="已取消" value="cancelled" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="searchMyApplications">搜索</el-button>
          </el-form-item>
          <el-form-item>
            <el-button @click="resetMyApplicationsFilters">重置</el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </div>

    <!-- 搜索筛选区域 - 收到的申请 -->
    <div v-if="activeTab === 'receivedApplications'" class="filter-section">
      <el-card>
        <el-form :inline="true" :model="receivedApplicationsSearchForm" class="search-form">
          <el-form-item label="关键词搜索">
            <el-input v-model="receivedApplicationsSearchForm.keyword" placeholder="搜索任务标题/申请人" />
          </el-form-item>
          <el-form-item label="申请状态">
            <el-select v-model="receivedApplicationsSearchForm.status" placeholder="选择状态">
              <el-option label="全部" value="" />
              <el-option label="待处理" value="pending" />
              <el-option label="已通过" value="accepted" />
              <el-option label="已拒绝" value="rejected" />
              <el-option label="已取消" value="cancelled" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="searchReceivedApplications">搜索</el-button>
          </el-form-item>
          <el-form-item>
            <el-button @click="resetReceivedApplicationsFilters">重置</el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </div>

    <!-- 统计卡片 -->
    <div class="stats-section">
      <div class="stats-grid">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.myApplicationsCount }}</div>
            <div class="stat-label">我的申请总数</div>
          </div>
        </el-card>
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.pendingMyApplications }}</div>
            <div class="stat-label">待审核申请</div>
          </div>
        </el-card>
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.acceptedMyApplications }}</div>
            <div class="stat-label">已通过申请</div>
          </div>
        </el-card>
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.receivedApplicationsCount }}</div>
            <div class="stat-label">收到的申请</div>
          </div>
        </el-card>
      </div>
    </div>

    <!-- 我申请的任务列表 -->
    <div v-if="activeTab === 'myApplications'" class="applications-list-section">
      <el-card>
        <el-table v-loading="loading" :data="myApplicationsData" style="width: 100%">
          <el-table-column prop="id" label="申请ID" width="80" />
          <el-table-column prop="task.title" label="任务标题" min-width="180" show-overflow-tooltip>
            <template #default="scope">
              <span class="task-title" @click="viewTaskDetail(scope.row.task.id)">{{ scope.row.task.title }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="task.subject" label="科目" width="100">
            <template #default="scope">
              <span>{{ formatSubject(scope.row.task.subject) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="task.grade" label="年级" width="100">
            <template #default="scope">
              <span>{{ formatGrade(scope.row.task.grade) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="price_offer" label="报价" width="100">
            <template #default="scope">
              ¥{{ scope.row.price_offer || 0 }}
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag :type="getStatusType(scope.row.status)">{{ formatApplicationStatus(scope.row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="申请时间" width="150" :formatter="formatDate" />
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="scope">
              <div class="action-buttons">
                <el-button size="small" @click="viewApplicationDetail(scope.row.id)">详情</el-button>
                <el-button 
                  v-if="scope.row.status === 'pending'" 
                  type="danger" 
                  size="small" 
                  @click="cancelApplication(scope.row.id)"
                >
                  取消申请
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>

        <!-- 分页 -->
        <div class="pagination">
          <el-pagination
            v-model:current-page="myApplicationsPagination.currentPage"
            v-model:page-size="myApplicationsPagination.pageSize"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="myApplicationsPagination.total"
            @size-change="handleMyApplicationsSizeChange"
            @current-change="handleMyApplicationsCurrentChange"
          />
        </div>
      </el-card>
    </div>

    <!-- 收到的申请列表 -->
    <div v-if="activeTab === 'receivedApplications'" class="applications-list-section">
      <el-card>
        <el-table v-loading="loading" :data="receivedApplicationsData" style="width: 100%">
          <el-table-column prop="id" label="申请ID" width="80" />
          <el-table-column prop="task.title" label="任务标题" min-width="180" show-overflow-tooltip>
            <template #default="scope">
              <span class="task-title" @click="viewTaskDetail(scope.row.task.id)">{{ scope.row.task.title }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="applicant_id" label="申请人ID" width="80" />
          <el-table-column prop="applicant.nickname" label="申请人" width="120" show-overflow-tooltip>
            <template #default="scope">
              <div class="applicant-info">
                <img :src="scope.row.applicant?.avatar_url || '/default-avatar.svg'" alt="头像" class="avatar" />
                <span>{{ scope.row.applicant ? (scope.row.applicant.nickname || scope.row.applicant.username) : '此人未上线' }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="price_offer" label="报价" width="100">
            <template #default="scope">
              ¥{{ scope.row.price_offer || 0 }}
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag :type="getStatusType(scope.row.status)">{{ formatApplicationStatus(scope.row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="申请时间" width="150" :formatter="formatDate" />
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="scope">
              <div class="action-buttons">
                <el-button size="small" @click="viewApplicationDetail(scope.row.id)">详情</el-button>
                <el-button 
                  v-if="scope.row.status === 'pending'" 
                  type="primary" 
                  size="small" 
                  @click="acceptApplication(scope.row.id)"
                >
                  接受
                </el-button>
                <el-button 
                  v-if="scope.row.status === 'pending'" 
                  type="danger" 
                  size="small" 
                  @click="rejectApplication(scope.row.id)"
                >
                  拒绝
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>

        <!-- 分页 -->
        <div class="pagination">
          <el-pagination
            v-model:current-page="receivedApplicationsPagination.currentPage"
            v-model:page-size="receivedApplicationsPagination.pageSize"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="receivedApplicationsPagination.total"
            @size-change="handleReceivedApplicationsSizeChange"
            @current-change="handleReceivedApplicationsCurrentChange"
          />
        </div>
      </el-card>
    </div>

    <!-- 申请详情弹窗组件 -->
    <ApplicationDetailDialog
      v-model="applicationDetailVisible"
      :application="selectedApplication"
      :is-received-application="activeTab === 'receivedApplications'"
      @contact-applicant="contactApplicant"
      @join-interview="joinInterview"
    />

    <!-- 确认弹窗 -->
    <el-dialog title="确认操作" v-model="confirmDialogVisible" width="400px">
      <p>{{ confirmMessage }}</p>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="confirmDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleConfirm">确认</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import type { ElTableColumn } from 'element-plus'
import { Refresh, MapLocation } from '@element-plus/icons-vue'
import { applicationAPI } from '@/api/application'
import { interviewAPI } from '@/api/interview'
import type { Application } from '@/api/application'
import type { Interview } from '@/api/interview'
import ApplicationDetailDialog from '@/components/Application/ApplicationDetailDialog.vue'

// 标签页状态
const activeTab = ref('myApplications')

// 加载状态
const loading = ref(false)

// 统计数据
const stats = ref({
  myApplicationsCount: 0,
  pendingMyApplications: 0,
  acceptedMyApplications: 0,
  receivedApplicationsCount: 0
})

// 我申请的任务搜索表单
const myApplicationsSearchForm = ref({
  keyword: '',
  status: ''
})

// 收到的申请搜索表单
const receivedApplicationsSearchForm = ref({
  keyword: '',
  status: ''
})

// 我申请的任务列表数据
const myApplicationsData = ref<Application[]>([])
const myApplicationsPagination = ref({
  currentPage: 1,
  pageSize: 10,
  total: 0
})

// 收到的申请列表数据
const receivedApplicationsData = ref<Application[]>([])
const receivedApplicationsPagination = ref({
  currentPage: 1,
  pageSize: 10,
  total: 0
})

// 申请详情相关
const applicationDetailVisible = ref(false)
const selectedApplication = ref<Application | null>(null)

// 确认弹窗相关
const confirmDialogVisible = ref(false)
const confirmMessage = ref('')
const confirmAction = ref<() => void>(() => {})

// 格式化函数
const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleString('zh-CN')
}



const formatSubject = (subject: string) => {
  const subjectMap: Record<string, string> = {
    chinese: '语文',
    math: '数学',
    english: '英语',
    physics: '物理',
    chemistry: '化学',
    biology: '生物',
    history: '历史',
    geography: '地理',
    politics: '政治'
  }
  return subjectMap[subject] || subject
}

const formatGrade = (grade: string) => {
  const gradeMap: Record<string, string> = {
    primary_school: '小学',
    middle_school: '初中',
    high_school: '高中'
  }
  return gradeMap[grade] || grade
}

const formatPriceUnit = (unit: string) => {
  return unit === 'hour' ? '/小时' : ''
}

const formatApplicationStatus = (status: string) => {
  const statusMap: Record<string, string> = {
    pending: '待处理',
    accepted: '已通过',
    rejected: '已拒绝',
    cancelled: '已取消'
  }
  return statusMap[status] || status
}

const getStatusType = (status: string) => {
  const typeMap: Record<string, string> = {
    pending: 'warning',
    accepted: 'success',
    rejected: 'danger',
    cancelled: 'info'
  }
  return typeMap[status] || 'default'
}

// 加载统计数据
const loadStats = async () => {
  try {
    // 这里可以根据实际API调整，获取统计数据
    // 暂时使用模拟数据
    stats.value = {
      myApplicationsCount: 15,
      pendingMyApplications: 8,
      acceptedMyApplications: 5,
      receivedApplicationsCount: 12
    }
  } catch (error) {
    ElMessage.error('获取统计数据失败')
    console.error('获取统计数据失败:', error)
  }
}

// 加载我申请的任务列表
const loadMyApplications = async () => {
  loading.value = true
  try {
    const response = await applicationAPI.getMyApplications({
      page: myApplicationsPagination.value.currentPage,
      pageSize: myApplicationsPagination.value.pageSize,
      status: myApplicationsSearchForm.value.status as any
    })
    
    // 如果有关键词搜索，在前端进行过滤
    let filteredData = response.data.list
    if (myApplicationsSearchForm.value.keyword) {
      const keyword = myApplicationsSearchForm.value.keyword.toLowerCase()
      filteredData = response.data.list.filter(app => 
        app.task.title.toLowerCase().includes(keyword) ||
        app.task.subject.toLowerCase().includes(keyword) ||
        app.message.toLowerCase().includes(keyword)
      )
    }
    
    myApplicationsData.value = filteredData
    myApplicationsPagination.value.total = filteredData.length
  } catch (error) {
    ElMessage.error('获取申请列表失败')
    console.error('获取申请列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 加载收到的申请列表
const loadReceivedApplications = async () => {
  loading.value = true
  try {
    const response = await applicationAPI.getReceivedApplications({
      page: receivedApplicationsPagination.value.currentPage,
      pageSize: receivedApplicationsPagination.value.pageSize,
      status: receivedApplicationsSearchForm.value.status as any
    })
    
    // 如果有关键词搜索，在前端进行过滤
    let filteredData = response.data.list
    if (receivedApplicationsSearchForm.value.keyword) {
      const keyword = receivedApplicationsSearchForm.value.keyword.toLowerCase()
      filteredData = response.data.list.filter(app => 
        app.task.title.toLowerCase().includes(keyword) ||
        app.applicant.nickname?.toLowerCase().includes(keyword) ||
        app.applicant.username.toLowerCase().includes(keyword) ||
        app.message.toLowerCase().includes(keyword)
      )
    }
    
    receivedApplicationsData.value = filteredData
    receivedApplicationsPagination.value.total = filteredData.length
    
    // 更新统计数据
    await loadStats()
  } catch (error) {
    ElMessage.error('获取收到的申请失败')
    console.error('获取收到的申请失败:', error)
  } finally {
    loading.value = false
  }
}



// 查看申请详情
const viewApplicationDetail = async (id: number) => {
  try {
    console.log('开始获取申请详情，ID:', id)
    const response = await applicationAPI.getApplicationDetail(id)
    console.log('API响应:', response)
    console.log('响应数据:', response.data)
    
    selectedApplication.value = response.data
    applicationDetailVisible.value = true
    
    console.log('设置后的状态:')
    console.log('selectedApplication:', selectedApplication.value)
    console.log('applicationDetailVisible:', applicationDetailVisible.value)
  } catch (error) {
    ElMessage.error('获取申请详情失败')
    console.error('获取申请详情失败:', error)
  }
}

// 取消申请
const cancelApplication = (id: number) => {
  confirmMessage.value = '确定要取消该申请吗？'
  confirmAction.value = async () => {
    try {
      await applicationAPI.cancelApplication(id, { reason: '申请人主动取消' })
      ElMessage.success('申请已取消')
      confirmDialogVisible.value = false
      loadMyApplications()
    } catch (error) {
      ElMessage.error('取消申请失败')
      console.error('取消申请失败:', error)
    }
  }
  confirmDialogVisible.value = true
}

// 接受申请
const acceptApplication = (id: number) => {
  confirmMessage.value = '确定要接受该申请吗？'
  confirmAction.value = async () => {
    try {
      await applicationAPI.handleApplication(id, { action: 'accept' })
      ElMessage.success('已接受申请')
      confirmDialogVisible.value = false
      loadReceivedApplications()
    } catch (error) {
      ElMessage.error('接受申请失败')
      console.error('接受申请失败:', error)
    }
  }
  confirmDialogVisible.value = true
}

// 拒绝申请
const rejectApplication = (id: number) => {
  confirmMessage.value = '确定要拒绝该申请吗？'
  confirmAction.value = async () => {
    try {
      await applicationAPI.handleApplication(id, { action: 'reject', message: '不符合要求' })
      ElMessage.success('已拒绝申请')
      confirmDialogVisible.value = false
      loadReceivedApplications()
    } catch (error) {
      ElMessage.error('拒绝申请失败')
      console.error('拒绝申请失败:', error)
    }
  }
  confirmDialogVisible.value = true
}

// 联系申请人
const contactApplicant = async (applicationId: number) => {
  try {
    // 这里可以打开联系对话框或直接调用联系API
    ElMessage.info('联系功能开发中')
  } catch (error) {
    ElMessage.error('联系失败')
    console.error('联系失败:', error)
  }
}

// 加入面试
const joinInterview = async (interviewId: number) => {
  try {
    // 使用类型断言确保TypeScript正确识别API方法
    const response = await (applicationAPI as any).joinInterview(interviewId)
    ElMessage.success('正在进入面试')
    console.log('加入面试响应:', response)
    // 实际项目中可能需要打开新窗口或重定向到会议链接
  } catch (error) {
    ElMessage.error('加入面试失败')
    console.error('加入面试失败:', error)
  }
}

// 查看任务详情
const viewTaskDetail = (taskId: number) => {
  // 跳转到任务详情页或打开任务详情弹窗
  ElMessage.info('任务详情查看功能开发中')
}

// 跳转到申请流程页面
const goToApplicationFlow = (applicationId: number | undefined) => {
  if (!applicationId) {
    ElMessage.warning('申请ID无效')
    return
  }
  
  // 关闭弹窗
  applicationDetailVisible.value = false
  
  // 跳转到申请流程页面
  window.open(`/application/${applicationId}`, '_blank')
}

// 刷新数据
const refreshApplications = () => {
  loadStats()
  if (activeTab.value === 'myApplications') {
    loadMyApplications()
  } else {
    loadReceivedApplications()
  }
}

// 搜索我申请的任务
const searchMyApplications = () => {
  myApplicationsPagination.value.currentPage = 1
  loadMyApplications()
}

// 重置我申请的任务筛选
const resetMyApplicationsFilters = () => {
  myApplicationsSearchForm.value = {
    keyword: '',
    status: ''
  }
  myApplicationsPagination.value.currentPage = 1
  loadMyApplications()
}

// 搜索收到的申请
const searchReceivedApplications = () => {
  receivedApplicationsPagination.value.currentPage = 1
  loadReceivedApplications()
}

// 重置收到的申请筛选
const resetReceivedApplicationsFilters = () => {
  receivedApplicationsSearchForm.value = {
    keyword: '',
    status: ''
  }
  receivedApplicationsPagination.value.currentPage = 1
  loadReceivedApplications()
}

// 处理标签页切换
const handleTabChange = () => {
  if (activeTab.value === 'myApplications') {
    loadMyApplications()
  } else {
    loadReceivedApplications()
  }
}

// 分页处理
const handleMyApplicationsSizeChange = (size: number) => {
  myApplicationsPagination.value.pageSize = size
  loadMyApplications()
}

const handleMyApplicationsCurrentChange = (current: number) => {
  myApplicationsPagination.value.currentPage = current
  loadMyApplications()
}

const handleReceivedApplicationsSizeChange = (size: number) => {
  receivedApplicationsPagination.value.pageSize = size
  loadReceivedApplications()
}

const handleReceivedApplicationsCurrentChange = (current: number) => {
  receivedApplicationsPagination.value.currentPage = current
  loadReceivedApplications()
}

// 处理确认
const handleConfirm = () => {
  confirmAction.value()
}

// 关闭申请详情弹窗
const handleApplicationDetailClose = () => {
  applicationDetailVisible.value = false
  selectedApplication.value = null
}

// 初始加载
onMounted(() => {
  // 未登录用户也可以查看统计数据和申请列表
  loadStats()
  if (activeTab.value === 'myApplications') {
    loadMyApplications()
  } else {
    loadReceivedApplications()
  }
})
</script>

<style scoped>
.applications-container {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.tab-section {
  margin-bottom: 20px;
}

.filter-section {
  margin-bottom: 20px;
}

.stats-section {
  margin-bottom: 20px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
}

.stat-card {
  text-align: center;
}

.stat-content {
  padding: 20px;
}

.stat-number {
  font-size: 24px;
  font-weight: bold;
  margin-bottom: 10px;
}

.stat-label {
  color: #666;
}

.applications-list-section {
  margin-bottom: 20px;
  overflow-x: auto;
}

.applications-list-section .el-table {
  width: 100%;
  min-width: 800px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.action-buttons {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.action-buttons .el-button {
  margin: 0;
  padding: 4px 8px;
  font-size: 12px;
}

.task-title {
  color: #1890ff;
  cursor: pointer;
}


</style>