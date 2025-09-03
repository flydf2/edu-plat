<template>
  <div class="trace-list">
    <!-- 页面标题 -->
    <div class="page-header">
      <h1>链路列表</h1>
      <p>查看和管理所有链路追踪记录</p>
    </div>

    <!-- 搜索和筛选区域 -->
    <el-card class="filter-card">
      <template #header>
        <div class="card-header">
          <span>搜索和筛选</span>
          <el-button type="primary" @click="handleSearch" :loading="loading">
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
        </div>
      </template>
      
      <el-form :model="searchForm" label-width="100px" class="search-form">
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="链路ID">
              <el-input
                v-model="searchForm.traceId"
                placeholder="输入完整的链路ID"
                clearable
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="服务名称">
              <el-select
                v-model="searchForm.serviceName"
                placeholder="选择服务"
                clearable
                filterable
                allow-create
              >
                <el-option
                  v-for="service in serviceOptions"
                  :key="service"
                  :label="service"
                  :value="service"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="操作名称">
              <el-input
                v-model="searchForm.operationName"
                placeholder="输入操作名称"
                clearable
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="状态">
              <el-select
                v-model="searchForm.status"
                placeholder="选择状态"
                clearable
              >
                <el-option label="运行中" value="running" />
                <el-option label="成功" value="success" />
                <el-option label="错误" value="error" />
                <el-option label="超时" value="timeout" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="时间范围">
              <TimeRangePicker
                :start-time="startTimeFrom"
                :end-time="startTimeTo"
                @change="handleTimeChange"
                @apply="handleTimeApply"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="持续时间">
              <el-input-number
                v-model="searchForm.durationFrom"
                placeholder="最小值(ms)"
                :min="0"
                style="width: 45%"
              />
              <span class="duration-separator">-</span>
              <el-input-number
                v-model="searchForm.durationTo"
                placeholder="最大值(ms)"
                :min="0"
                style="width: 45%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="排序字段">
              <el-select v-model="searchForm.sortBy">
                <el-option label="开始时间" value="start_time" />
                <el-option label="持续时间" value="duration" />
                <el-option label="创建时间" value="created_at" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="排序方向">
              <el-radio-group v-model="searchForm.sortOrder">
                <el-radio-button label="desc">降序</el-radio-button>
                <el-radio-button label="asc">升序</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item>
              <el-button @click="handleReset">重置</el-button>
              <el-button @click="handleExport" :disabled="!hasData">导出</el-button>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
    </el-card>

    <!-- 调试信息 -->
    <el-card class="debug-card" v-if="isDevelopment">
      <template #header>
        <div class="card-header">
          <span>调试信息</span>
        </div>
      </template>
      
      <div class="debug-content">
        <p><strong>加载状态:</strong> {{ loading }}</p>
        <p><strong>时间范围:</strong> {{ startTimeFrom }} - {{ startTimeTo }}</p>
        <p><strong>时间范围(微秒):</strong> {{ startTimeFrom * 1000 }} - {{ startTimeTo * 1000 }}</p>
        <p><strong>链路数据:</strong> {{ traceList.length }} 条</p>
        <p><strong>总数:</strong> {{ total }}</p>
        <p><strong>当前页:</strong> {{ page }}</p>
        <p><strong>页大小:</strong> {{ pageSize }}</p>
        <p><strong>服务选项:</strong> {{ serviceOptions.length }} 个</p>
        <p><strong>Store 查询参数:</strong> {{ JSON.stringify(traceStore.queryParams) }}</p>
      </div>
    </el-card>

    <!-- 链路列表 -->
    <el-card class="list-card">
      <template #header>
        <div class="card-header">
          <span>链路列表 (共 {{ total }} 条)</span>
          <div class="header-actions">
            <el-button @click="handleRefresh" :loading="loading">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
        </div>
      </template>
      
      <div v-if="loading" class="loading-container">
        <el-skeleton :rows="10" animated />
      </div>
      
      <div v-else-if="isEmpty" class="empty-container">
        <el-empty description="暂无链路数据" />
      </div>
      
      <div v-else class="trace-table-container">
        <el-table
          :data="traceList"
          stripe
          @row-click="handleRowClick"
          class="trace-table"
          row-class-name="trace-row"
        >
          <el-table-column prop="traceId" label="链路ID" width="280" show-overflow-tooltip>
            <template #default="{ row }">
              <el-tag type="info" size="small" class="trace-id-tag">
                {{ formatTraceId(row.traceId) }}
              </el-tag>
            </template>
          </el-table-column>
          
          <el-table-column prop="serviceName" label="服务名称" width="150">
            <template #default="{ row }">
              <el-tag
                :color="row.serviceColor"
                effect="plain"
                size="small"
              >
                {{ row.serviceName }}
              </el-tag>
            </template>
          </el-table-column>
          
          <el-table-column prop="operationName" label="操作名称" width="200" show-overflow-tooltip />
          
          <el-table-column prop="displayStartTime" label="开始时间" width="180" />
          
          <el-table-column prop="displayDuration" label="持续时间" width="120">
            <template #default="{ row }">
              <el-tag
                :type="getDurationTagType(row.duration)"
                size="small"
              >
                {{ row.displayDuration }}
              </el-tag>
            </template>
          </el-table-column>
          
          <el-table-column prop="status" label="状态" width="100">
            <template #default="{ row }">
              <el-tag
                :type="getStatusTagType(row.status)"
                size="small"
              >
                {{ getStatusText(row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          
          <el-table-column label="操作" width="120" fixed="right">
            <template #default="{ row }">
              <el-button
                type="primary"
                size="small"
                @click.stop="handleViewDetail(row.traceId)"
              >
                查看详情
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        
        <!-- 分页 -->
        <div class="pagination-container">
          <el-pagination
            v-model:current-page="page"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="total"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue';
import { useRouter } from 'vue-router';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Search, Refresh } from '@element-plus/icons-vue';
import { useTraceStore } from '@/stores/trace';
import TimeRangePicker from '@/components/common/TimeRangePicker.vue';
import type { QueryTraceRequest, TraceListItem } from '@/types';

const router = useRouter();
const traceStore = useTraceStore();

// 响应式数据
const loading = computed(() => traceStore.loading);
const traceList = computed(() => traceStore.traceList);
const total = computed(() => traceStore.total);
const page = computed({
  get: () => traceStore.page,
  set: (value) => traceStore.setPage(value)
});
const pageSize = computed({
  get: () => traceStore.pageSize,
  set: (value) => traceStore.setPageSize(value)
});
const hasData = computed(() => traceStore.hasData);
const isEmpty = computed(() => traceStore.isEmpty);

// 搜索表单
const searchForm = reactive<QueryTraceRequest>({
  traceId: '',
  serviceName: '',
  operationName: '',
  status: undefined,
  startTimeFrom: Date.now() - 24 * 60 * 60 * 1000, // 默认24小时前
  startTimeTo: Date.now(),
  durationFrom: undefined,
  durationTo: undefined,
  page: 1,
  pageSize: 20,
  sortBy: 'start_time',
  sortOrder: 'desc'
});

// 环境变量状态
const isDevelopment = computed(() => import.meta.env.MODE === 'development');

// 确保时间范围字段有默认值
const startTimeFrom = computed(() => searchForm.startTimeFrom || Date.now() - 24 * 60 * 60 * 1000);
const startTimeTo = computed(() => searchForm.startTimeTo || Date.now());

// 服务选项（从实际数据中获取）
const serviceOptions = ref<string[]>([]);

// 方法
const handleSearch = async () => {
  try {
    // 设置查询参数
    traceStore.setQueryParams({
      ...searchForm,
      page: 1
    });
    
    // 执行搜索
    await traceStore.fetchTraceList();
    
    ElMessage.success('搜索完成');
  } catch (error) {
    console.error('搜索失败:', error);
    ElMessage.error(`搜索失败: ${error instanceof Error ? error.message : '未知错误'}`);
  }
};

const handleReset = () => {
  // 重置搜索表单
  Object.assign(searchForm, {
    traceId: '',
    serviceName: '',
    operationName: '',
    status: undefined,
    startTimeFrom: Date.now() - 24 * 60 * 60 * 1000,
    startTimeTo: Date.now(),
    durationFrom: undefined,
    durationTo: undefined,
    page: 1,
    pageSize: 20,
    sortBy: 'start_time',
    sortOrder: 'desc'
  });
  
  // 重置 store 查询参数
  traceStore.resetQuery();
  
  // 重新获取数据
  fetchTraceList();
};

const handleTimeChange = (startTime: number, endTime: number) => {
  console.log('时间范围变化:', { startTime, endTime });
  searchForm.startTimeFrom = startTime;
  searchForm.startTimeTo = endTime;
};

const handleTimeApply = async (startTime: number, endTime: number) => {
  console.log('应用时间范围:', { startTime, endTime });
  searchForm.startTimeFrom = startTime;
  searchForm.startTimeTo = endTime;
  
  // 自动执行搜索
  await handleSearch();
};

const handleRefresh = () => {
  fetchTraceList();
};

const handleRowClick = (row: TraceListItem) => {
  handleViewDetail(row.traceId);
};

const handleViewDetail = (traceId: string) => {
  router.push(`/traces/${traceId}`);
};

const handleSizeChange = (newSize: number) => {
  pageSize.value = newSize;
  fetchTraceList();
};

const handleCurrentChange = (newPage: number) => {
  page.value = newPage;
  fetchTraceList();
};

const handleExport = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要导出当前筛选结果吗？',
      '导出确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'info'
      }
    );
    
    // TODO: 实现导出功能
    ElMessage.success('导出功能开发中');
  } catch {
    // 用户取消
  }
};

const fetchTraceList = async () => {
  try {
    console.log('开始获取链路列表...');
    console.log('查询参数:', searchForm);
    
    // 设置查询参数到 store
    traceStore.setQueryParams({
      ...searchForm,
      page: page.value,
      pageSize: pageSize.value
    });
    
    // 执行查询
    await traceStore.fetchTraceList();
    
    console.log('链路列表获取完成');
    console.log('结果数量:', traceList.value.length);
    console.log('总数:', total.value);
    
    // 更新服务选项
    const services = new Set(traceList.value.map(trace => trace.serviceName));
    serviceOptions.value = Array.from(services).sort();
    
  } catch (error) {
    console.error('获取链路列表失败:', error);
    ElMessage.error(`获取链路列表失败: ${error instanceof Error ? error.message : '未知错误'}`);
  }
};

// 工具方法
const formatTraceId = (traceId: string) => {
  if (traceId.length > 16) {
    return traceId.substring(0, 8) + '...' + traceId.substring(traceId.length - 8);
  }
  return traceId;
};

const getStatusTagType = (status: string) => {
  const statusMap = {
    running: 'warning' as const,
    success: 'success' as const,
    error: 'danger' as const,
    timeout: 'info' as const
  };
  return statusMap[status as keyof typeof statusMap] || 'info' as const;
};

const getStatusText = (status: string) => {
  const statusMap = {
    running: '运行中',
    success: '成功',
    error: '错误',
    timeout: '超时'
  };
  return statusMap[status as keyof typeof statusMap] || status;
};

const getDurationTagType = (duration: number) => {
  if (duration < 100) return 'success';
  if (duration < 1000) return 'warning';
  return 'danger';
};

// 监听搜索表单变化
watch(searchForm, () => {
  // 可以在这里添加防抖搜索
}, { deep: true });

// 生命周期
onMounted(async () => {
  console.log('TraceList 页面初始化...');
  
  try {
    // 设置默认时间范围到 store
    traceStore.setTimeRange(startTimeFrom.value, startTimeTo.value);
    
    // 自动获取数据
    await fetchTraceList();
    
    console.log('TraceList 页面初始化完成');
  } catch (error) {
    console.error('TraceList 页面初始化失败:', error);
    ElMessage.error('页面初始化失败，请刷新重试');
  }
});
</script>

<style scoped>
.trace-list {
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
}

.page-header h1 {
  margin: 0 0 8px 0;
  font-size: 24px;
  font-weight: 600;
  color: #303133;
}

.page-header p {
  margin: 0;
  color: #909399;
  font-size: 14px;
}

.filter-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.search-form {
  margin-top: 20px;
}

.duration-separator {
  margin: 0 8px;
  color: #909399;
}

.list-card {
  margin-bottom: 20px;
}

.trace-table-container {
  margin-top: 20px;
}

.trace-table {
  width: 100%;
}

.trace-row {
  cursor: pointer;
  transition: background-color 0.2s;
}

.trace-row:hover {
  background-color: #f5f7fa !important;
}

.trace-id-tag {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
}

.loading-container {
  padding: 40px 0;
}

.empty-container {
  padding: 60px 0;
}

.pagination-container {
  margin-top: 20px;
  text-align: center;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.debug-card {
  margin-top: 20px;
  margin-bottom: 20px;
}

.debug-content p {
  margin-bottom: 5px;
  font-size: 14px;
  color: #606266;
}

.debug-content strong {
  color: #303133;
  font-weight: 600;
}
</style>
