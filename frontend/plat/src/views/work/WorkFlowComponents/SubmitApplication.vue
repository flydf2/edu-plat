<template>
  <div class="tab-content">
    <div class="content-header">
      <h3>📝 申请提交</h3>
      <p>填写申请信息，展示您的优势和诚意</p>
    </div>
    
    <!-- 我的申请记录 -->
    <div class="application-records-section">
      <div class="section-header">
        <h4>我的申请记录</h4>
        <div class="header-actions">
          <el-button size="small" @click="refreshApplications" :loading="loading">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </div>
      
      <!-- 搜索筛选区域 -->
      <div class="filter-section">
        <el-card>
          <el-form :inline="true" :model="applicationSearchForm" class="search-form">
            <el-form-item label="关键词搜索">
              <el-input v-model="applicationSearchForm.keyword" placeholder="搜索任务标题/科目" />
            </el-form-item>
            <el-form-item label="申请状态">
              <el-select v-model="applicationSearchForm.status" placeholder="选择状态">
                <el-option label="全部" value="" />
                <el-option label="待审核" value="pending" />
                <el-option label="已通过" value="accepted" />
                <el-option label="已拒绝" value="rejected" />
                <el-option label="已取消" value="cancelled" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="searchApplications">搜索</el-button>
            </el-form-item>
            <el-form-item>
              <el-button @click="resetFilters">重置</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 统计卡片 -->
      <div class="stats-section">
        <div class="stats-grid">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-number">{{ applicationStats.totalCount }}</div>
              <div class="stat-label">申请总数</div>
            </div>
          </el-card>
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-number">{{ applicationStats.pendingCount }}</div>
              <div class="stat-label">待审核</div>
            </div>
          </el-card>
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-number">{{ applicationStats.acceptedCount }}</div>
              <div class="stat-label">已通过</div>
            </div>
          </el-card>
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-number">{{ applicationStats.rejectedCount }}</div>
              <div class="stat-label">已拒绝</div>
            </div>
          </el-card>
        </div>
      </div>
      
      <!-- 申请记录表格 -->
      <div class="applications-list-section">
        <el-card>
          <el-table v-loading="loading" :data="filteredApplicationsData" style="width: 100%">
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
              v-model:current-page="pagination.currentPage"
              v-model:page-size="pagination.pageSize"
              :page-sizes="[10, 20, 50, 100]"
              layout="total, sizes, prev, pager, next, jumper"
              :total="pagination.total"
              @size-change="handleSizeChange"
              @current-change="handleCurrentChange"
            />
          </div>
        </el-card>
      </div>
    </div>

    <!-- 选择任务区域 -->
    <div class="select-task-section">
      <div class="section-header">
        <h4>选择任务</h4>
        <el-button type="primary" @click="goToTaskMarket">
          <el-icon><Plus /></el-icon>
          去任务广场
        </el-button>
      </div>
      
      <div class="task-selection-info">
        <el-alert
          title="选择任务提示"
          type="info"
          :closable="false"
          show-icon
        >
          <template #default>
            <p>🎯 在任务广场中，您可以浏览各种教学任务，找到最适合您的机会</p>
            <p>🔍 使用筛选功能，按学科、年级、价格等条件快速找到心仪任务</p>
            <p>⭐ 收藏感兴趣的任务，方便后续申请</p>
            <p>📱 点击"去任务广场"按钮，开始您的任务发现之旅</p>
          </template>
        </el-alert>
      </div>
    </div>

    <!-- 推荐任务列表 -->
    <div class="recommended-tasks-section">
      <div class="section-header">
        <h4>为您推荐 ({{ recommendedTasks.length }})</h4>
        <el-button size="small" @click="refreshRecommendedTasks" :loading="recommendationLoading">
          <el-icon><Refresh /></el-icon>
          换一批
        </el-button>
      </div>
      
      <div v-if="recommendedTasks.length > 0" class="recommended-tasks-grid">
        <div v-for="task in recommendedTasks.slice(0, 5)" :key="task.id" class="task-card">
          <div class="task-header">
            <h5>{{ task.title }}</h5>
            <el-tag :type="task.task_type === 'tutoring_request' ? 'primary' : 'success'" size="small">
              {{ task.task_type === 'tutoring_request' ? '家教需求' : '教学提供' }}
            </el-tag>
          </div>
          <div class="task-body">
            <p class="task-description">{{ task.description }}</p>
            <div class="task-meta">
              <span class="subject">{{ task.subject }} · {{ task.grade }}</span>
              <span class="price">¥{{ task.price?.amount }}/{{ task.price?.unit === 'per_hour' ? '小时' : '次' }}</span>
            </div>
            <div class="task-footer">
              <span class="location">{{ task.location?.address }}</span>
              <span class="applications">{{ task.applications_count }}人申请</span>
            </div>
          </div>
          <div class="task-actions">
            <el-button size="small" type="primary" @click="selectTask(task)">选择此任务</el-button>
            <el-button size="small" @click="viewTaskDetail(task)">查看详情</el-button>
          </div>
        </div>
      </div>
      
      <div v-else class="empty-recommendations">
        <el-empty description="暂无推荐任务">
          <el-button type="primary" @click="refreshRecommendedTasks">刷新推荐</el-button>
        </el-empty>
      </div>
    </div>

    <!-- 申请表单区域 -->
    <div v-if="selectedTask.id" class="apply-section">
      <div class="section-header">
        <h4>申请表单 - {{ selectedTask.title }}</h4>
        <el-button size="small" @click="clearSelection">选择其他任务</el-button>
      </div>
      
      <el-form :model="applicationForm" :rules="applicationRules" ref="applicationFormRef" label-width="120px">
        <el-form-item label="申请理由" prop="message">
          <el-input
            v-model="applicationForm.message"
            type="textarea"
            :rows="4"
            placeholder="请详细说明您为什么适合这个任务，您的优势是什么..."
            :disabled="submitting"
          />
        </el-form-item>
        
        <el-form-item label="期望价格" prop="price_offer">
          <el-input 
            v-model="applicationForm.price_offer" 
            placeholder="请输入您的期望价格"
            :disabled="submitting"
            type="number"
            min="0"
          >
            <template #append>元/{{ selectedTask.price?.unit === 'per_hour' ? '小时' : '次' }}</template>
          </el-input>
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="submitApplication" :loading="submitting">
            {{ submitting ? '提交中...' : '提交申请' }}
          </el-button>
          <el-button @click="saveDraft" :disabled="submitting">保存草稿</el-button>
          <el-button @click="loadDraft" :disabled="submitting">加载草稿</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- 加载状态 -->
    <el-loading v-model:visible="loading" />

    <!-- 申请详情弹窗 -->
    <el-dialog title="申请详情" v-model="applicationDetailVisible" width="600px" :before-close="handleApplicationDetailClose">
      <div v-if="selectedApplication" class="application-detail">
        <div class="detail-section">
          <h3>任务信息</h3>
          <p><strong>任务标题：</strong>{{ selectedApplication.task?.title || '未知任务' }}</p>
          <p><strong>任务ID：</strong>{{ selectedApplication.task_id }}</p>
          <p><strong>科目：</strong>{{ formatSubject(selectedApplication.task?.subject) }}</p>
          <p><strong>年级：</strong>{{ formatGrade(selectedApplication.task?.grade) }}</p>
          <p><strong>任务价格：</strong>¥{{ selectedApplication.task?.price?.amount }}/{{ selectedApplication.task?.price?.unit === 'per_hour' ? '小时' : '次' }}</p>
        </div>
        <div class="detail-section">
          <h3>申请信息</h3>
          <p><strong>申请时间：</strong>{{ formatDate(selectedApplication.created_at) }}</p>
          <p><strong>申请状态：</strong><el-tag :type="getStatusType(selectedApplication.status)">{{ formatApplicationStatus(selectedApplication.status) }}</el-tag></p>
          <p><strong>申请留言：</strong>{{ selectedApplication.message }}</p>
          <p v-if="selectedApplication.price_offer"><strong>价格报价：</strong>¥{{ selectedApplication.price_offer }}</p>
        </div>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="handleApplicationDetailClose">关闭</el-button>
        </div>
      </template>
    </el-dialog>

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

<script setup>
import { ref, reactive, onMounted, watch, computed } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Refresh, Plus } from '@element-plus/icons-vue';
import { applicationAPI } from '@/api/application';
import { taskAPI } from '@/api/task';
import { useUserStore } from '@/store/modules/user';

const props = defineProps({
  selectedTask: {
    type: Object,
    default: () => ({})
  },
  submitting: {
    type: Boolean,
    default: false
  }
});

const emit = defineEmits([
  'submit-application',
  'save-draft',
  'go-back-to-detail',
  'application-submitted',
  'select-task'
]);

const userStore = useUserStore();
const applicationFormRef = ref();

// 响应式数据
const myApplications = ref([]);
const recommendedTasks = ref([]);
const loading = ref(false);
const recommendationLoading = ref(false);

// 申请记录相关状态
const applicationDetailVisible = ref(false);
const selectedApplication = ref(null);
const confirmDialogVisible = ref(false);
const confirmMessage = ref('');
const confirmAction = ref(() => {});

// 搜索筛选表单
const applicationSearchForm = ref({
  keyword: '',
  status: ''
});

// 分页配置
const pagination = ref({
  currentPage: 1,
  pageSize: 10,
  total: 0
});

// 统计数据
const applicationStats = ref({
  totalCount: 0,
  pendingCount: 0,
  acceptedCount: 0,
  rejectedCount: 0
});

// 计算属性 - 过滤后的申请数据
const filteredApplicationsData = computed(() => {
  let filteredData = myApplications.value;
  
  // 状态筛选
  if (applicationSearchForm.value.status) {
    filteredData = filteredData.filter(app => app.status === applicationSearchForm.value.status);
  }
  
  // 关键词搜索
  if (applicationSearchForm.value.keyword) {
    const keyword = applicationSearchForm.value.keyword.toLowerCase();
    filteredData = filteredData.filter(app => 
      app.task?.title?.toLowerCase().includes(keyword) ||
      app.task?.subject?.toLowerCase().includes(keyword) ||
      app.message?.toLowerCase().includes(keyword)
    );
  }
  
  // 更新分页总数
  pagination.value.total = filteredData.length;
  
  // 分页处理
  const start = (pagination.value.currentPage - 1) * pagination.value.pageSize;
  const end = start + pagination.value.pageSize;
  
  return filteredData.slice(start, end);
});

// 格式化函数
const formatSubject = (subject) => {
  const subjectMap = {
    'chinese': '语文',
    'math': '数学',
    'english': '英语',
    'physics': '物理',
    'chemistry': '化学',
    'biology': '生物',
    'history': '历史',
    'geography': '地理',
    'politics': '政治'
  };
  return subjectMap[subject] || subject;
};

const formatGrade = (grade) => {
  const gradeMap = {
    'primary_school': '小学',
    'middle_school': '初中',
    'high_school': '高中'
  };
  return gradeMap[grade] || grade;
};

const formatApplicationStatus = (status) => {
  const statusMap = {
    'pending': '待审核',
    'accepted': '已通过',
    'rejected': '已拒绝',
    'cancelled': '已取消'
  };
  return statusMap[status] || status;
};

const getStatusType = (status) => {
  const typeMap = {
    'pending': 'warning',
    'accepted': 'success',
    'rejected': 'danger',
    'cancelled': 'info'
  };
  return typeMap[status] || 'default';
};

// 更新统计数据
const updateApplicationStats = () => {
  const total = myApplications.value.length;
  const pending = myApplications.value.filter(app => app.status === 'pending').length;
  const accepted = myApplications.value.filter(app => app.status === 'accepted').length;
  const rejected = myApplications.value.filter(app => app.status === 'rejected').length;
  
  applicationStats.value = {
    totalCount: total,
    pendingCount: pending,
    acceptedCount: accepted,
    rejectedCount: rejected
  };
};

// 搜索申请记录
const searchApplications = () => {
  pagination.value.currentPage = 1;
  // 数据已经在computed中过滤，这里只需要重置分页
};

// 重置筛选条件
const resetFilters = () => {
  applicationSearchForm.value = {
    keyword: '',
    status: ''
  };
  pagination.value.currentPage = 1;
};

// 分页处理
const handleSizeChange = (size) => {
  pagination.value.pageSize = size;
  pagination.value.currentPage = 1;
};

const handleCurrentChange = (current) => {
  pagination.value.currentPage = current;
};

// 查看任务详情
const viewTaskDetail = (taskId) => {
  ElMessage.info(`查看任务详情：${taskId}`);
  // 这里可以跳转到任务详情页面或打开任务详情弹窗
};

// 取消申请
const cancelApplication = (applicationId) => {
  confirmMessage.value = '确定要取消该申请吗？';
  confirmAction.value = async () => {
    try {
      await applicationAPI.cancelApplication(applicationId, { reason: '申请人主动取消' });
      ElMessage.success('申请已取消');
      confirmDialogVisible.value = false;
      await loadMyApplications();
    } catch (error) {
      console.error('取消申请失败:', error);
      ElMessage.error('取消申请失败');
    }
  };
  confirmDialogVisible.value = true;
};

// 处理确认操作
const handleConfirm = () => {
  confirmAction.value();
};

// 关闭申请详情弹窗
const handleApplicationDetailClose = () => {
  applicationDetailVisible.value = false;
  selectedApplication.value = null;
};

const applicationForm = reactive({
  message: '',
  price_offer: ''
});

const applicationRules = {
  message: [{ required: true, message: '请填写申请理由', trigger: 'blur' }],
  price_offer: [
    { required: true, message: '请填写期望价格', trigger: 'blur' },
    { type: 'number', min: 0, message: '价格必须大于0', trigger: 'blur' }
  ]
};

// 组件挂载时加载数据
onMounted(async () => {
  await Promise.all([
    loadMyApplications(),
    loadRecommendedTasks()
  ]);
  
  if (props.selectedTask.id) {
    loadDraft();
  }
});

// 监听任务变化，自动加载草稿
watch(() => props.selectedTask.id, (newTaskId) => {
  if (newTaskId) {
    loadDraft();
  }
});

// API调用方法
const loadMyApplications = async () => {
  try {
    loading.value = true;
    const response = await applicationAPI.getMyApplications({
      page: pagination.value.currentPage,
      pageSize: pagination.value.pageSize
    });
    myApplications.value = response.data.list;
    updateApplicationStats(); // 更新统计数据
  } catch (error) {
    console.error('加载申请记录失败:', error);
    ElMessage.error('加载申请记录失败');
  } finally {
    loading.value = false;
  }
};

// 加载推荐任务
const loadRecommendedTasks = async () => {
  try {
    recommendationLoading.value = true;
    const teacherId = userStore.userInfo?.id;
    if (!teacherId) {
      ElMessage.warning('请先登录');
      return;
    }

    const response = await taskAPI.getRecommendedTasks();
    recommendedTasks.value = response.data.list;
  } catch (error) {
    console.error('加载推荐任务失败:', error);
    ElMessage.error('加载推荐任务失败');
  } finally {
    recommendationLoading.value = false;
  }
};

const refreshApplications = async () => {
  await loadMyApplications();
  ElMessage.success('申请记录已刷新');
};

const refreshRecommendedTasks = async () => {
  await loadRecommendedTasks();
  ElMessage.success('推荐任务已更新');
};

// 任务选择相关方法
const selectTask = (task) => {
  emit('select-task', task);
};

const clearSelection = () => {
  emit('select-task', {});
};

const goToTaskMarket = () => {
  // 跳转到任务广场页面
  ElMessage.info('跳转到任务广场');
};

// 申请相关方法
const viewApplicationDetail = (applicationId) => {
  const application = myApplications.value.find(app => app.id === applicationId);
  if (application) {
    selectedApplication.value = application;
    applicationDetailVisible.value = true;
  } else {
    ElMessage.warning('未找到该申请记录');
  }
};

// 表单相关方法
const submitApplication = async () => {
  if (!applicationFormRef.value) return;
  
  try {
    await applicationFormRef.value.validate();
    
    loading.value = true;
    
    const data = {
      task_id: props.selectedTask.id,
      message: applicationForm.message,
      price_offer: Number(applicationForm.price_offer)
    };
    
    const response = await applicationAPI.createApplication(data);
    
    ElMessage.success('申请提交成功！');
    
    // 清空表单
    resetForm();
    
    // 刷新申请记录
    await loadMyApplications();
    
    // 通知父组件
    emit('application-submitted', response.data);
    
  } catch (error) {
    console.error('提交申请失败:', error);
    if (error.response?.data?.message) {
      ElMessage.error(error.response.data.message);
    } else {
      ElMessage.error('提交申请失败，请重试');
    }
  } finally {
    loading.value = false;
  }
};

const saveDraft = async () => {
  try {
    loading.value = true;
    
    const draft = {
      task_id: props.selectedTask.id,
      message: applicationForm.message,
      price_offer: Number(applicationForm.price_offer) || 0
    };
    
    // 这里应该调用保存草稿的API
    ElMessage.success('草稿保存成功！');
    emit('save-draft', draft);
    
  } catch (error) {
    console.error('保存草稿失败:', error);
    ElMessage.error('保存草稿失败，请重试');
  } finally {
    loading.value = false;
  }
};

const loadDraft = async () => {
  if (!props.selectedTask.id) return;
  
  try {
    loading.value = true;
    
    // 这里应该调用加载草稿的API
    // 暂时使用模拟数据
    const draft = {
      message: '',
      price_offer: ''
    };
    
    if (draft) {
      applicationForm.message = draft.message || '';
      applicationForm.price_offer = draft.price_offer || '';
    }
    
  } catch (error) {
    console.error('加载草稿失败:', error);
  } finally {
    loading.value = false;
  }
};

const resetForm = () => {
  applicationForm.message = '';
  applicationForm.price_offer = '';
  
  if (applicationFormRef.value) {
    applicationFormRef.value.resetFields();
  }
};

// 工具方法
const formatDate = (date) => {
  if (!date) return '';
  const d = new Date(date);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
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

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.section-header h4 {
  margin: 0;
  font-size: 20px;
  font-weight: bold;
  color: #333;
}

/* 申请记录区域 */
.application-records-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
  margin-bottom: 30px;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.filter-section {
  margin-bottom: 20px;
}

.search-form {
  margin-bottom: 0;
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
  color: #409eff;
}

.stat-label {
  color: #666;
  font-size: 14px;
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

.task-title:hover {
  text-decoration: underline;
}

/* 申请详情弹窗 */
.application-detail {
  max-height: 500px;
  overflow-y: auto;
}

.detail-section {
  margin-bottom: 20px;
}

.detail-section h3 {
  margin-bottom: 10px;
  border-bottom: 1px solid #eee;
  padding-bottom: 5px;
  color: #333;
  font-size: 16px;
}

.detail-section p {
  margin-bottom: 8px;
  line-height: 1.6;
}

.detail-section strong {
  color: #333;
  font-weight: 600;
}

/* 确认弹窗 */
.dialog-footer {
  text-align: right;
}

/* 空状态处理 */
.empty-applications {
  padding: 40px 20px;
  text-align: center;
}

/* 选择任务区域 */
.select-task-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
  margin-bottom: 30px;
}

.task-selection-info {
  margin-top: 20px;
}

.task-selection-info .el-alert {
  margin-bottom: 0;
}

.task-selection-info p {
  margin: 5px 0;
  font-size: 14px;
  color: #666;
}

/* 推荐任务区域 */
.recommended-tasks-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
  margin-bottom: 30px;
}

.recommended-tasks-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.task-card {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  border: 1px solid #e9ecef;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
  transition: transform 0.2s, box-shadow 0.2s;
}

.task-card:hover {
  transform: translateY(-3px);
  box-shadow: 0 4px 15px rgba(0,0,0,0.1);
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.task-header h5 {
  font-size: 16px;
  font-weight: bold;
  color: #333;
  margin: 0;
  flex: 1;
  margin-right: 10px;
}

.task-body {
  margin-bottom: 15px;
}

.task-description {
  font-size: 14px;
  color: #666;
  line-height: 1.5;
  margin-bottom: 10px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.task-meta {
  display: flex;
  justify-content: space-between;
  margin-bottom: 10px;
  font-size: 13px;
}

.task-meta .subject {
  color: #666;
}

.task-meta .price {
  color: #409eff;
  font-weight: bold;
}

.task-footer {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #999;
}

.task-actions {
  display: flex;
  gap: 10px;
}

.empty-recommendations {
  padding: 40px 20px;
  text-align: center;
}

/* 申请表单区域 */
.apply-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

@media (max-width: 768px) {
  .recommended-tasks-grid {
    grid-template-columns: 1fr;
  }
  
  .application-info {
    flex-direction: column;
    gap: 10px;
  }
  
  .task-actions {
    flex-direction: column;
  }
}
</style>
