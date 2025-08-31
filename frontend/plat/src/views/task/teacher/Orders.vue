<template>
  <div class="orders-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <h1>接单管理</h1>
      <div class="header-actions">
        <el-button type="primary" @click="refreshOrders">
          <el-icon><Refresh /></el-icon> 刷新
        </el-button>
      </div>
      
      <!-- 接单管理流程步骤指示器 -->
      <div class="order-management-steps">
        <el-steps :active="getCurrentProcessStep()" finish-status="success" align-center size="small">
          <el-step title="浏览任务" description="查看可接单的任务" />
          <el-step title="筛选匹配" description="筛选适合的任务" />
          <el-step title="评估任务" description="评估任务要求和条件" />
          <el-step title="提交申请" description="填写申请信息" />
          <el-step title="等待回复" description="等待学生审核" />
          <el-step title="确认合作" description="双方确认细节" />
          <el-step title="开始教学" description="按约定提供服务" />
        </el-steps>
        <div class="process-description">
          <p>当前阶段：<strong>{{ getCurrentProcessDescription() }}</strong></p>
          <p class="process-tip">{{ getProcessTip() }}</p>
        </div>
      </div>
    </div>

    <!-- 搜索筛选区域 -->
    <div class="filter-section">
      <el-card>
        <el-form :inline="true" :model="searchForm" class="search-form">
          <el-form-item label="关键词搜索">
            <el-input v-model="searchForm.keyword" placeholder="搜索任务标题/科目" />
          </el-form-item>
          <el-form-item label="科目">
            <el-select v-model="searchForm.subject" placeholder="选择科目" style="width: 180px;">
              <el-option label="全部" value="" />
              <el-option label="语文" value="chinese" />
              <el-option label="数学" value="math" />
              <el-option label="英语" value="english" />
              <el-option label="物理" value="physics" />
              <el-option label="化学" value="chemistry" />
              <el-option label="生物" value="biology" />
              <el-option label="历史" value="history" />
              <el-option label="地理" value="geography" />
              <el-option label="政治" value="politics" />
            </el-select>
          </el-form-item>
          <el-form-item label="年级">
            <el-select v-model="searchForm.grade" placeholder="选择年级" style="width: 180px;">
              <el-option label="全部" value="" />
              <el-option label="小学" value="primary_school" />
              <el-option label="初中" value="middle_school" />
              <el-option label="高中" value="high_school" />
            </el-select>
          </el-form-item>
          <el-form-item label="任务状态">
            <el-select v-model="searchForm.status" placeholder="选择任务状态" style="width: 180px;">
              <el-option label="全部" value="" />
              <el-option label="可接单" value="active" />
              <el-option label="已完成" value="completed" />
              <el-option label="已取消" value="cancelled" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="searchOrders">搜索</el-button>
          </el-form-item>
          <el-form-item>
            <el-button @click="resetFilters">重置</el-button>
          </el-form-item>
        </el-form>

        <div class="advanced-filter">
          <el-button type="primary" plain @click="openMapDialog">
            <el-icon><MapLocation /></el-icon> 地图筛选
          </el-button>
        </div>
      </el-card>
    </div>

    <!-- 统计卡片 -->
    <div class="stats-section">
      <div class="stats-grid">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.availableTasks }}</div>
            <div class="stat-label">可接单数量</div>
          </div>
        </el-card>
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.appliedTasks }}</div>
            <div class="stat-label">已申请任务</div>
          </div>
        </el-card>
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.inProgressTasks }}</div>
            <div class="stat-label">进行中任务</div>
          </div>
        </el-card>
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.completedTasks }}</div>
            <div class="stat-label">已完成任务</div>
          </div>
        </el-card>
      </div>
    </div>

    <!-- 任务列表 -->
    <div class="order-list-section">
      <el-card>
        <el-table v-loading="loading" :data="ordersData" style="width: 100%" :row-class-name="getRowClass">
          <el-table-column prop="id" label="任务ID" width="80" />
          <el-table-column prop="title" label="任务标题" width="200">
            <template #default="scope">
              <a href="javascript:void(0)" @click="viewOrderDetail(scope.row.id)">{{ scope.row.title }}</a>
            </template>
          </el-table-column>
          <el-table-column prop="subject" label="学科" width="100" />
          <el-table-column prop="grade" label="年级" width="100" />
          <el-table-column label="价格" width="120">
            <template #default="scope">
              {{ scope.row.price?.amount || 0 }}{{ formatPriceUnit(scope.row.price?.unit) }}
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag :type="getStatusTagType(scope.row.status)">
                {{ formatStatus(scope.row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="distance" label="距离" width="100">
            <template #default="scope">
              {{ scope.row.distance ? scope.row.distance.toFixed(1) : '0' }} 公里
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="发布时间" width="180" />
          <el-table-column label="操作" width="200" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="viewOrderDetail(scope.row.id)">查看详情</el-button>
              <el-button 
                v-if="scope.row.status === 'active' && !scope.row.applied"
                type="success" 
                size="small" 
                @click="applyForTask(scope.row.id)"
              >
                申请接单
              </el-button>
            </template>
          </el-table-column>
        </el-table>

        <!-- 分页 -->
        <div class="pagination">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :total="totalCount"
            layout="total, sizes, prev, pager, next, jumper"
            :page-size-options="['10', '20', '50']"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </el-card>
    </div>

    <!-- 地图筛选对话框 -->
    <el-dialog v-model="mapDialogVisible" title="地图筛选" width="800px" height="600px">
      <div class="map-dialog-content">
        <div class="map-container">
          <!-- 地图组件将在这里渲染 -->
          <div class="map-placeholder">
            <p>地图加载中...</p>
          </div>
        </div>
        <div class="map-controls">
          <el-form :model="mapFilter" label-width="80px">
            <el-form-item label="搜索地点">
              <el-input v-model="mapFilter.location" placeholder="请输入地点名称" />
            </el-form-item>
            <el-form-item label="搜索范围">
              <el-input-number v-model="mapFilter.radius" :min="1" :max="20" :step="1" />
              <span class="unit">公里</span>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="searchByMap">搜索</el-button>
              <el-button @click="resetMapFilter">重置</el-button>
            </el-form-item>
          </el-form>
        </div>
      </div>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="mapDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="applyMapFilter">应用筛选</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue';
import { useRouter } from 'vue-router';
import { Refresh, MapLocation } from '@element-plus/icons-vue';
import * as orderApi from '@/api/order';

const router = useRouter();

// 状态
const loading = ref(false);
const error = ref('');
const ordersData = ref([]);
const totalCount = ref(0);
const currentPage = ref(1);
const pageSize = ref(10);

// 搜索表单
const searchForm = reactive({
  keyword: '',
  subject: '',
  grade: '',
  status: ''
});

// 统计数据
const stats = reactive({
  availableTasks: 0,
  appliedTasks: 0,
  inProgressTasks: 0,
  completedTasks: 0
});

// 地图筛选对话框
const mapDialogVisible = ref(false);
const mapFilter = reactive({
  location: '',
  radius: 5
});

// 获取任务列表
const fetchOrders = async () => {
  loading.value = true;
  try {
    const response = await orderApi.getAvailableOrders({
      page: currentPage.value,
      pageSize: pageSize.value,
      keyword: searchForm.keyword,
      subject: searchForm.subject,
      grade: searchForm.grade,
      status: searchForm.status
    });
    ordersData.value = response.data.items;
    totalCount.value = response.data.total;
    
    // 更新统计数据
    stats.availableTasks = ordersData.value.filter(order => order.status === 'active' && !order.applied).length;
    stats.appliedTasks = ordersData.value.filter(order => order.applied).length;
    stats.inProgressTasks = ordersData.value.filter(order => order.status === 'in_progress').length;
    stats.completedTasks = ordersData.value.filter(order => order.status === 'completed').length;
  } catch (err) {
    error.value = '获取任务列表失败，请重试';
    console.error('Failed to fetch orders:', err);
  } finally {
    loading.value = false;
  }
};

// 搜索任务
const searchOrders = () => {
  currentPage.value = 1;
  fetchOrders();
};

// 重置筛选
const resetFilters = () => {
  searchForm.keyword = '';
  searchForm.subject = '';
  searchForm.grade = '';
  searchForm.status = '';
  currentPage.value = 1;
  fetchOrders();
};

// 刷新任务列表
const refreshOrders = () => {
  fetchOrders();
};

// 查看任务详情
const viewOrderDetail = (orderId) => {
  router.push(`/teacher/orders/${orderId}`);
};

// 申请接单
const applyForTask = async (orderId) => {
  try {
    await orderApi.applyForOrder(orderId);
    fetchOrders();
    ElMessage.success('申请成功');
  } catch (err) {
    ElMessage.error('申请失败，请重试');
    console.error('Failed to apply for order:', err);
  }
};

// 分页处理
const handleSizeChange = (size) => {
  pageSize.value = size;
  fetchOrders();
};

const handleCurrentChange = (current) => {
  currentPage.value = current;
  fetchOrders();
};

// 获取状态标签类型
const getStatusTagType = (status) => {
  const statusMap = {
    active: 'success',
    in_progress: 'primary',
    completed: 'info',
    cancelled: 'danger'
  };
  return statusMap[status] || 'default';
};

// 格式化状态文本
const formatStatus = (status) => {
  const statusMap = {
    active: '可接单',
    in_progress: '进行中',
    completed: '已完成',
    cancelled: '已取消'
  };
  return statusMap[status] || status;
};

// 格式化价格单位
const formatPriceUnit = (unit) => {
  const unitMap = {
    per_hour: '元/小时',
    per_session: '元/次',
    per_course: '元/课程'
  };
  return unitMap[unit] || '元';
};

// 打开地图筛选对话框
const openMapDialog = () => {
  mapDialogVisible.value = true;
};

// 地图搜索
const searchByMap = () => {
  // 这里应该实现地图搜索逻辑
  console.log('Search by map:', mapFilter);
};

// 重置地图筛选
const resetMapFilter = () => {
  mapFilter.location = '';
  mapFilter.radius = 5;
};

// 应用地图筛选
const applyMapFilter = () => {
  // 这里应该实现应用地图筛选的逻辑
  console.log('Apply map filter:', mapFilter);
  mapDialogVisible.value = false;
  fetchOrders();
};

// 获取行样式
const getRowClass = ({ row }) => {
  return row.applied ? 'applied-row' : '';
};

// 流程步骤相关方法
const getCurrentProcessStep = () => {
  // 根据当前状态返回流程步骤
  if (searchForm.keyword || searchForm.subject || searchForm.grade || searchForm.status) {
    return 2; // 筛选匹配
  }
  
  if (stats.value.appliedTasks > 0) {
    return 5; // 等待回复
  }
  
  if (stats.value.inProgressTasks > 0) {
    return 7; // 开始教学
  }
  
  return 1; // 浏览任务
};

const getCurrentProcessDescription = () => {
  const step = getCurrentProcessStep();
  const descriptions = [
    '浏览任务',
    '筛选匹配',
    '评估任务',
    '提交申请',
    '等待回复',
    '确认合作',
    '开始教学'
  ];
  return descriptions[step - 1] || '准备中';
};

const getProcessTip = () => {
  const step = getCurrentProcessStep();
  const tips = [
    '浏览可接单的任务列表，发现适合的机会',
    '使用筛选条件找到最匹配的任务',
    '仔细评估任务要求和您的条件是否匹配',
    '填写申请信息，展示您的优势',
    '耐心等待学生审核您的申请',
    '确认合作细节和时间安排',
    '按约定开始提供教学服务'
  ];
  return tips[step - 1] || '开始浏览任务吧！';
};

// 初始加载
onMounted(() => {
  fetchOrders();
});
</script>

<style scoped>
.orders-container {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 20px;
  flex-wrap: wrap;
  gap: 20px;
}

.order-management-steps {
  flex: 1;
  min-width: 300px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
  border: 1px solid #e9ecef;
}

.process-description {
  text-align: center;
  margin-top: 15px;
}

.process-description p {
  margin: 5px 0;
  font-size: 14px;
  color: #606266;
}

.process-description strong {
  color: #1890ff;
  font-weight: 600;
}

.process-tip {
  color: #909399;
  font-style: italic;
  font-size: 13px;
}

.filter-section {
  margin-bottom: 20px;
}

.search-form {
  margin-bottom: 15px;
}

.advanced-filter {
  text-align: right;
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
  padding: 15px;
}

.stat-number {
  font-size: 28px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 14px;
  color: #606266;
}

.order-list-section {
  margin-bottom: 20px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.applied-row {
  background-color: #f0f9ff;
}

.map-dialog-content {
  display: flex;
  gap: 20px;
  height: 400px;
}

.map-container {
  flex: 1;
  border: 1px solid #e6e6e6;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.map-controls {
  width: 200px;
}

.unit {
  margin-left: 10px;
  color: #606266;
}
</style>