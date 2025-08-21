<template>
  <div class="tab-content">
    <div class="content-header">
      <h3>⏳ 等待回复</h3>
      <p>耐心等待任务发布者的回复和决定</p>
    </div>
    
    <div class="waiting-section">
      <div class="waiting-status">
        <div class="status-card">
          <div class="status-icon">📤</div>
          <div class="status-title">申请已提交</div>
          <div class="status-time">{{ formatDate(applicationSubmitTime) }}</div>
        </div>
        
        <div class="status-timeline">
          <div class="timeline-item active">
            <div class="timeline-dot"></div>
            <div class="timeline-content">
              <div class="timeline-title">申请提交成功</div>
              <div class="timeline-desc">您的申请已成功提交，等待审核中</div>
              <div class="timeline-time">{{ formatDate(applicationSubmitTime) }}</div>
            </div>
          </div>
          
          <div class="timeline-item">
            <div class="timeline-dot"></div>
            <div class="timeline-content">
              <div class="timeline-title">任务发布者查看</div>
              <div class="timeline-desc">任务发布者正在查看您的申请</div>
              <div class="timeline-time">预计1-3天</div>
            </div>
          </div>
          
          <div class="timeline-item">
            <div class="timeline-dot"></div>
            <div class="timeline-content">
              <div class="timeline-title">收到回复</div>
              <div class="timeline-desc">任务发布者将回复您的申请</div>
              <div class="timeline-time">等待中...</div>
            </div>
          </div>
        </div>
      </div>
      
      <div class="waiting-tips">
        <h4>等待期间的建议</h4>
        <ul>
          <li>保持耐心，不要频繁催促</li>
          <li>可以继续浏览其他任务机会</li>
          <li>完善个人资料，提高竞争力</li>
          <li>准备相关教学材料</li>
        </ul>
      </div>

      <!-- 我的申请列表 -->
      <div class="my-applications">
        <div class="section-header">
          <h4>我的申请记录</h4>
          <div class="section-actions">
            <el-input
              v-model="searchKeyword"
              placeholder="搜索任务标题或描述"
              style="width: 200px; margin-right: 10px;"
              clearable
              @input="handleSearch"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <el-select
              v-model="statusFilter"
              placeholder="状态筛选"
              style="width: 120px; margin-right: 10px;"
              clearable
              @change="handleStatusFilter"
            >
              <el-option label="全部" value="" />
              <el-option label="等待中" value="pending" />
              <el-option label="已接受" value="accepted" />
              <el-option label="已拒绝" value="rejected" />
              <el-option label="已取消" value="cancelled" />
            </el-select>
            <el-button size="small" @click="refreshApplications" :loading="refreshing">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
            <el-button size="small" @click="exportApplications" :loading="exporting">
              <el-icon><Download /></el-icon>
              导出
            </el-button>
          </div>
        </div>
        
        <div class="applications-list">
          <div v-if="loading" class="loading-container">
            <el-skeleton :rows="3" animated />
          </div>
          
          <div v-else-if="myApplications.length === 0" class="empty-container">
            <el-empty description="暂无申请记录" />
          </div>
          
          <div v-else>
            <div v-for="app in myApplications" :key="app.id" class="application-item">
              <div class="app-header">
                <h5>{{ app.task?.title }}</h5>
                <el-tag :type="getApplicationStatusType(app.status)">
                  {{ getApplicationStatusText(app.status) }}
                </el-tag>
              </div>
              <div class="app-body">
                <p class="app-message">{{ app.message }}</p>
                <div class="app-info">
                  <span class="price">期望价格: ¥{{ app.price_offer || '面议' }}</span>
                  <span class="time">申请时间: {{ formatDate(app.created_at) }}</span>
                </div>
                <div class="app-details">
                  <span class="subject">学科: {{ app.task?.subject }}</span>
                  <span class="grade">年级: {{ app.task?.grade }}</span>
                  <span class="location">地点: {{ app.task?.location?.address || '线上' }}</span>
                </div>
              </div>
              <div class="app-actions">
                <el-button size="small" @click="viewApplicationDetail(app)">
                  查看详情
                </el-button>
                <el-button 
                  size="small" 
                  type="danger" 
                  v-if="app.status === 'pending'"
                  @click="cancelApplication(app.id)"
                  :loading="cancellingId === app.id"
                >
                  取消申请
                </el-button>
              </div>
            </div>
          </div>
        </div>
        
        <!-- 分页 -->
        <div v-if="total > 0" class="pagination-container">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="total"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
        
        <!-- 申请统计 -->
        <div class="application-stats">
          <h5>申请统计</h5>
          <div class="stats-summary">
            <div class="stat-item">
              <span class="label">总申请数:</span>
              <span class="value">{{ stats.total }}</span>
            </div>
            <div class="stat-item">
              <span class="label">等待中:</span>
              <span class="value">{{ stats.pending }}</span>
            </div>
            <div class="stat-item">
              <span class="label">已接受:</span>
              <span class="value">{{ stats.accepted }}</span>
            </div>
            <div class="stat-item">
              <span class="label">已拒绝:</span>
              <span class="value">{{ stats.rejected }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 加载状态 -->
    <el-loading v-model:visible="loading" />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from 'vue';
import { Search, Refresh, Download } from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { workflowAPI } from '@/api/workflow';

const props = defineProps({
  applicationSubmitTime: {
    type: Date,
    default: () => new Date()
  }
});

const emit = defineEmits([
  'refresh-applications',
  'export-applications',
  'view-application-detail',
  'cancel-application'
]);

// 响应式数据
const loading = ref(false);
const refreshing = ref(false);
const exporting = ref(false);
const cancellingId = ref(null);
const searchKeyword = ref('');
const statusFilter = ref('');
const currentPage = ref(1);
const pageSize = ref(10);
const total = ref(0);

const myApplications = ref([]);
const stats = reactive({
  total: 0,
  pending: 0,
  accepted: 0,
  rejected: 0
});

// 监听筛选条件变化
watch([searchKeyword, statusFilter], () => {
  currentPage.value = 1;
  fetchApplications();
});

// 组件挂载时获取数据
onMounted(() => {
  fetchApplications();
  fetchStats();
});

// 获取申请列表
const fetchApplications = async () => {
  try {
    loading.value = true;
    
    const params = {
      page: currentPage.value,
      pageSize: pageSize.value,
      status: statusFilter.value || undefined,
      keyword: searchKeyword.value || undefined
    };
    
    const response = await workflowAPI.getMyWorkflowApplications(params);
    
    myApplications.value = response.list;
    total.value = response.total;
    
  } catch (error) {
    console.error('获取申请列表失败:', error);
    ElMessage.error('获取申请列表失败，请重试');
  } finally {
    loading.value = false;
  }
};

// 获取统计数据
const fetchStats = async () => {
  try {
    const response = await workflowAPI.getApplicationStats();
    Object.assign(stats, response);
  } catch (error) {
    console.error('获取统计数据失败:', error);
  }
};

// 刷新申请列表
const refreshApplications = async () => {
  refreshing.value = true;
  await fetchApplications();
  await fetchStats();
  refreshing.value = false;
  ElMessage.success('刷新成功');
};

// 导出申请记录
const exportApplications = async () => {
  try {
    exporting.value = true;
    
    const params = {
      start_date: new Date(Date.now() - 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0], // 最近30天
      end_date: new Date().toISOString().split('T')[0],
      status: statusFilter.value || undefined,
      format: 'excel'
    };
    
    const response = await workflowAPI.exportApplications(params);
    
    // 创建下载链接
    const link = document.createElement('a');
    link.href = response.download_url;
    link.download = `申请记录_${new Date().toISOString().split('T')[0]}.xlsx`;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    
    ElMessage.success('导出成功');
    
  } catch (error) {
    console.error('导出失败:', error);
    ElMessage.error('导出失败，请重试');
  } finally {
    exporting.value = false;
  }
};

// 查看申请详情
const viewApplicationDetail = (application) => {
  emit('view-application-detail', application);
};

// 取消申请
const cancelApplication = async (applicationId) => {
  try {
    await ElMessageBox.prompt('请输入取消原因', '取消申请', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputPlaceholder: '请输入取消原因...',
      inputValidator: (value) => {
        if (!value || value.trim().length < 5) {
          return '取消原因至少需要5个字符';
        }
        return true;
      }
    });
    
    cancellingId.value = applicationId;
    
    await workflowAPI.cancelApplication(applicationId, ElMessageBox.promptValue);
    
    ElMessage.success('申请已取消');
    
    // 刷新数据
    await fetchApplications();
    await fetchStats();
    
  } catch (error) {
    if (error !== 'cancel') {
      console.error('取消申请失败:', error);
      ElMessage.error('取消申请失败，请重试');
    }
  } finally {
    cancellingId.value = null;
  }
};

// 搜索处理
const handleSearch = () => {
  // 防抖处理
  clearTimeout(searchTimeout.value);
  searchTimeout.value = setTimeout(() => {
    fetchApplications();
  }, 500);
};

// 状态筛选处理
const handleStatusFilter = () => {
  fetchApplications();
};

// 分页处理
const handleSizeChange = (newSize) => {
  pageSize.value = newSize;
  currentPage.value = 1;
  fetchApplications();
};

const handleCurrentChange = (newPage) => {
  currentPage.value = newPage;
  fetchApplications();
};

// 防抖定时器
const searchTimeout = ref(null);

const formatDate = (date) => {
  if (!date) return '';
  const d = new Date(date);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};

const getApplicationStatusText = (status) => {
  const statusMap = {
    'pending': '等待中',
    'accepted': '已接受',
    'rejected': '已拒绝',
    'cancelled': '已取消'
  };
  return statusMap[status] || status;
};

const getApplicationStatusType = (status) => {
  const typeMap = {
    'pending': 'warning',
    'accepted': 'success',
    'rejected': 'danger',
    'cancelled': 'info'
  };
  return typeMap[status] || 'default';
};
</script>

<style scoped>
.content-header {
  text-align: center;
  margin-bottom: 30px;
}

.content-header h3 {
  font-size: 24px;
  font-weight: bold;
  color: #333;
  margin-bottom: 10px;
}

.content-header p {
  font-size: 16px;
  color: #666;
}

.waiting-section {
  display: grid;
  gap: 30px;
}

.status-card {
  background: linear-gradient(135deg, #e6f7ff 0%, #f0f9ff 100%);
  border: 1px solid #d9ecff;
  border-radius: 12px;
  padding: 30px;
  text-align: center;
}

.status-icon {
  font-size: 48px;
  margin-bottom: 15px;
}

.status-title {
  font-size: 20px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 10px;
}

.status-time {
  font-size: 14px;
  color: #666;
}

.status-timeline {
  position: relative;
  padding-left: 30px;
}

.timeline-item {
  position: relative;
  margin-bottom: 30px;
}

.timeline-item::before {
  content: '';
  position: absolute;
  left: -30px;
  top: 0;
  width: 2px;
  height: 100%;
  background-color: #e9ecef;
}

.timeline-item:last-child::before {
  display: none;
}

.timeline-dot {
  position: absolute;
  left: -36px;
  top: 5px;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background-color: #e9ecef;
  border: 3px solid white;
}

.timeline-item.active .timeline-dot {
  background-color: #409eff;
}

.timeline-content {
  margin-left: 20px;
}

.timeline-title {
  font-size: 16px;
  font-weight: bold;
  color: #333;
  margin-bottom: 5px;
}

.timeline-desc {
  font-size: 14px;
  color: #666;
  margin-bottom: 5px;
}

.timeline-time {
  font-size: 12px;
  color: #999;
}

.waiting-tips {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.waiting-tips h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

.waiting-tips ul {
  margin: 0;
  padding-left: 20px;
}

.waiting-tips li {
  margin-bottom: 10px;
  color: #666;
}

.my-applications {
  margin-top: 30px;
}

.my-applications h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.section-actions {
  display: flex;
  gap: 10px;
}

.loading-container {
  padding: 20px;
  text-align: center;
}

.empty-container {
  padding: 40px 20px;
  text-align: center;
}

.applications-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.application-item {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 15px;
  border: 1px solid #e9ecef;
}

.app-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.app-header h5 {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  flex: 1;
  margin-right: 10px;
}

.app-body {
  color: #666;
  font-size: 14px;
}

.app-message {
  line-height: 1.5;
  margin-bottom: 10px;
  color: #555;
}

.app-info {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  color: #999;
}

.app-info .price {
  color: #409eff;
  font-weight: bold;
}

.app-info .time {
  color: #999;
}

.app-details {
  margin-top: 10px;
  font-size: 12px;
  color: #999;
}

.app-actions {
  display: flex;
  gap: 8px;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid #f0f0f0;
}

.pagination-container {
  margin-top: 20px;
  text-align: center;
}

.application-stats {
  margin-top: 30px;
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 20px;
}

.application-stats h5 {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

.stats-summary {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 15px;
}

.stats-summary .stat-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background-color: white;
  border-radius: 6px;
  padding: 12px;
  border: 1px solid #e9ecef;
}

.stats-summary .stat-item .label {
  font-size: 14px;
  color: #666;
}

.stats-summary .stat-item .value {
  font-size: 16px;
  font-weight: bold;
  color: #409eff;
}

@media (max-width: 768px) {
  .app-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }

  .app-info {
    flex-direction: column;
    gap: 5px;
  }
  
  .section-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .section-actions {
    width: 100%;
    justify-content: flex-start;
  }
}
</style>
