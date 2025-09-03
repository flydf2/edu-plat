<template>
  <div class="search-page">
    <el-card class="search-card">
      <template #header>
        <div class="card-header">
          <h3>链路搜索</h3>
          <p class="subtitle">通过多种条件快速查找链路信息</p>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form 
        :model="searchForm" 
        :rules="searchRules"
        ref="searchFormRef"
        label-width="120px" 
        class="search-form"
      >
        <!-- 快速搜索 -->
        <el-form-item label="快速搜索" prop="quickSearch">
          <el-input
            v-model="searchForm.quickSearch"
            placeholder="输入链路ID、服务名称、操作名称或标签"
            clearable
            @keyup.enter="handleQuickSearch"
          >
            <template #append>
              <el-button @click="handleQuickSearch" type="primary">
                <el-icon><Search /></el-icon>
                搜索
              </el-button>
            </template>
          </el-input>
        </el-form-item>

        <!-- 高级搜索 -->
        <el-collapse v-model="activeCollapse">
          <el-collapse-item title="高级搜索" name="advanced">
            <el-row :gutter="20">
              <el-col :span="12">
                <el-form-item label="链路ID" prop="traceId">
                  <el-input
                    v-model="searchForm.traceId"
                    placeholder="完整的链路ID"
                    clearable
                  />
                </el-form-item>
              </el-col>
              <el-col :span="12">
                <el-form-item label="服务名称" prop="serviceName">
                  <el-input
                    v-model="searchForm.serviceName"
                    placeholder="服务名称"
                    clearable
                  />
                </el-form-item>
              </el-col>
            </el-row>

            <el-row :gutter="20">
              <el-col :span="12">
                <el-form-item label="操作名称" prop="operationName">
                  <el-input
                    v-model="searchForm.operationName"
                    placeholder="操作名称"
                    clearable
                  />
                </el-form-item>
              </el-col>
              <el-col :span="12">
                <el-form-item label="状态" prop="status">
                  <el-select v-model="searchForm.status" placeholder="选择状态" clearable>
                    <el-option label="成功" value="success" />
                    <el-option label="错误" value="error" />
                    <el-option label="运行中" value="running" />
                    <el-option label="超时" value="timeout" />
                  </el-select>
                </el-form-item>
              </el-col>
            </el-row>

            <el-row :gutter="20">
              <el-col :span="12">
                <el-form-item label="时间范围" prop="timeRange">
                  <TimeRangePicker
                    :start-time="searchForm.startTimeFrom"
                    :end-time="searchForm.startTimeTo"
                    @change="handleTimeRangeChange"
                  />
                </el-form-item>
              </el-col>
              <el-col :span="12">
                <el-form-item label="持续时间" prop="duration">
                  <el-input-number
                    v-model="searchForm.durationFrom"
                    :min="0"
                    placeholder="最小持续时间(ms)"
                    style="width: 100%"
                  />
                  <span class="duration-separator">至</span>
                  <el-input-number
                    v-model="searchForm.durationTo"
                    :min="0"
                    placeholder="最大持续时间(ms)"
                    style="width: 100%"
                  />
                </el-form-item>
              </el-col>
            </el-row>

            <el-row :gutter="20">
              <el-col :span="12">
                <el-form-item label="标签" prop="tags">
                  <el-input
                    v-model="searchForm.tags"
                    placeholder="标签格式: key1=value1,key2=value2"
                    clearable
                  />
                </el-form-item>
              </el-col>
              <el-col :span="12">
                <el-form-item label="排序" prop="sortBy">
                  <el-select v-model="searchForm.sortBy" placeholder="排序字段">
                    <el-option label="开始时间" value="start_time" />
                    <el-option label="持续时间" value="duration" />
                    <el-option label="服务名称" value="service_name" />
                  </el-select>
                  <el-radio-group v-model="searchForm.sortOrder" style="margin-left: 10px">
                    <el-radio-button label="desc">降序</el-radio-button>
                    <el-radio-button label="asc">升序</el-radio-button>
                  </el-radio-group>
                </el-form-item>
              </el-col>
            </el-row>
          </el-collapse-item>
        </el-collapse>

        <!-- 搜索按钮 -->
        <el-form-item>
          <el-button type="primary" @click="handleAdvancedSearch" :loading="loading">
            <el-icon><Search /></el-icon>
            高级搜索
          </el-button>
          <el-button @click="handleReset">
            <el-icon><Refresh /></el-icon>
            重置
          </el-button>
          <el-button @click="handleExport" :disabled="!hasResults">
            <el-icon><Download /></el-icon>
            导出结果
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 搜索结果 -->
    <el-card v-if="hasResults" class="results-card">
      <template #header>
        <div class="results-header">
          <span>搜索结果 ({{ total }} 条)</span>
          <el-button-group>
            <el-button size="small" @click="refreshResults">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
            <el-button size="small" @click="clearResults">
              <el-icon><Delete /></el-icon>
              清空
            </el-button>
          </el-button-group>
        </div>
      </template>

      <!-- 结果表格 -->
      <el-table
        :data="searchResults"
        v-loading="loading"
        stripe
        @row-click="handleRowClick"
        class="results-table"
      >
        <el-table-column prop="traceId" label="链路ID" width="200">
          <template #default="{ row }">
            <el-link type="primary" @click="viewTraceDetail(row.traceId)">
              {{ formatTraceId(row.traceId) }}
            </el-link>
          </template>
        </el-table-column>
        
        <el-table-column prop="serviceName" label="服务名称" width="150">
          <template #default="{ row }">
            <el-tag :color="getServiceColor(row.serviceName)" effect="plain">
              {{ row.serviceName }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="operationName" label="操作名称" min-width="200">
          <template #default="{ row }">
            <span class="operation-name">{{ row.operationName }}</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusTagType(row.status)">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="duration" label="持续时间" width="120">
          <template #default="{ row }">
            <span class="duration">{{ formatDuration(row.duration) }}</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="startTime" label="开始时间" width="180">
          <template #default="{ row }">
            <span class="time">{{ formatTime(row.startTime) }}</span>
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click.stop="viewTraceDetail(row.traceId)">
              查看详情
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container">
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
    </el-card>

    <!-- 无结果提示 -->
    <el-empty
      v-else-if="hasSearched && !loading"
      description="未找到匹配的链路"
      :image-size="200"
    >
      <el-button type="primary" @click="handleReset">重新搜索</el-button>
    </el-empty>

    <!-- 搜索历史 -->
    <el-card v-if="searchHistory.length > 0" class="history-card">
      <template #header>
        <div class="history-header">
          <span>搜索历史</span>
          <el-button size="small" @click="clearHistory">
            <el-icon><Delete /></el-icon>
            清空历史
          </el-button>
        </div>
      </template>
      
      <div class="history-list">
        <el-tag
          v-for="(item, index) in searchHistory"
          :key="index"
          class="history-tag"
          @click="loadHistorySearch(item)"
        >
          {{ item.query }}
          <el-icon class="history-close" @click.stop="removeHistoryItem(index)">
            <Close />
          </el-icon>
        </el-tag>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Search, Refresh, Download, Delete, Close } from '@element-plus/icons-vue';
import TimeRangePicker from '@/components/TimeRangePicker.vue';
import { useTraceStore } from '@/stores/trace';
import type { QueryTraceRequest, Trace, TraceStatus } from '@/types';

const router = useRouter();
const traceStore = useTraceStore();

// 响应式数据
const loading = ref(false);
const activeCollapse = ref(['advanced']);
const searchFormRef = ref();
const hasSearched = ref(false);
const currentPage = ref(1);
const pageSize = ref(20);
const searchResults = ref<Trace[]>([]);
const total = ref(0);
const searchHistory = ref<Array<{ query: string; params: any; timestamp: number }>>([]);

// 搜索表单
const searchForm = reactive<{
  quickSearch: string;
  traceId: string;
  serviceName: string;
  operationName: string;
  status: TraceStatus | undefined;
  startTimeFrom: number;
  startTimeTo: number;
  durationFrom: number | undefined;
  durationTo: number | undefined;
  tags: string;
  sortBy: 'start_time' | 'duration' | 'created_at' | 'service_name';
  sortOrder: 'asc' | 'desc';
  page: number;
  pageSize: number;
}>({
  quickSearch: '',
  traceId: '',
  serviceName: '',
  operationName: '',
  status: undefined,
  startTimeFrom: 0,
  startTimeTo: 0,
  durationFrom: undefined,
  durationTo: undefined,
  tags: '',
  sortBy: 'start_time',
  sortOrder: 'desc',
  page: 1,
  pageSize: 20
});

// 表单验证规则
const searchRules = {
  quickSearch: [
    { min: 1, message: '请输入搜索内容', trigger: 'blur' }
  ]
};

// 计算属性
const hasResults = computed(() => searchResults.value.length > 0);

// 方法
const handleQuickSearch = async () => {
  if (!searchForm.quickSearch.trim()) {
    ElMessage.warning('请输入搜索内容');
    return;
  }

  // 设置时间范围（默认最近24小时）
  const now = Date.now();
  const oneDayAgo = now - 24 * 60 * 60 * 1000;
  searchForm.startTimeFrom = oneDayAgo;
  searchForm.startTimeTo = now;

  await performSearch();
};

const handleAdvancedSearch = async () => {
  if (!searchForm.startTimeFrom || !searchForm.startTimeTo) {
    ElMessage.warning('请设置时间范围');
    return;
  }

  await performSearch();
};

const performSearch = async () => {
  try {
    loading.value = true;
    
    // 构建完整的搜索参数，包含所有表单字段
    const searchParams: QueryTraceRequest = {
      // 快速搜索
      quickSearch: searchForm.quickSearch || undefined,
      
      // 基础搜索条件
      traceId: searchForm.traceId || undefined,
      serviceName: searchForm.serviceName || undefined,
      operationName: searchForm.operationName || undefined,
      status: searchForm.status,
      
      // 时间范围
      startTimeFrom: searchForm.startTimeFrom,
      startTimeTo: searchForm.startTimeTo,
      
      // 持续时间范围
      durationFrom: searchForm.durationFrom,
      durationTo: searchForm.durationTo,
      
      // 标签搜索
      tags: searchForm.tags ? parseTags(searchForm.tags) : undefined,
      
      // 分页
      page: currentPage.value,
      pageSize: pageSize.value,
      
      // 排序
      sortBy: searchForm.sortBy,
      sortOrder: searchForm.sortOrder
    };

    // 执行搜索，传递完整的搜索参数
    const response = await traceStore.searchTracesWithParams(searchParams);
    
    if (response) {
      searchResults.value = response.traces || [];
      total.value = response.total || 0;
      hasSearched.value = true;
      
      // 保存搜索历史
      saveSearchHistory(searchForm.quickSearch || '高级搜索', searchParams);
      
      ElMessage.success(`找到 ${total.value} 条链路`);
    }
  } catch (error) {
    console.error('搜索失败:', error);
    ElMessage.error('搜索失败，请重试');
  } finally {
    loading.value = false;
  }
};

const handleTimeRangeChange = (startTime: number, endTime: number) => {
  searchForm.startTimeFrom = startTime;
  searchForm.startTimeTo = endTime;
};

const handleReset = () => {
  searchFormRef.value?.resetFields();
  Object.assign(searchForm, {
    quickSearch: '',
    traceId: '',
    serviceName: '',
    operationName: '',
    status: undefined,
    startTimeFrom: 0,
    startTimeTo: 0,
    durationFrom: undefined,
    durationTo: undefined,
    tags: '',
    sortBy: 'start_time',
    sortOrder: 'desc'
  });
  
  searchResults.value = [];
  total.value = 0;
  hasSearched.value = false;
  currentPage.value = 1;
};

const handleSizeChange = (size: number) => {
  pageSize.value = size;
  currentPage.value = 1;
  if (hasSearched.value) {
    performSearch();
  }
};

const handleCurrentChange = (page: number) => {
  currentPage.value = page;
  if (hasSearched.value) {
    performSearch();
  }
};

const handleRowClick = (row: Trace) => {
  viewTraceDetail(row.traceId);
};

const viewTraceDetail = (traceId: string) => {
  router.push(`/traces/${traceId}`);
};

const refreshResults = () => {
  if (hasSearched.value) {
    performSearch();
  }
};

const clearResults = () => {
  searchResults.value = [];
  total.value = 0;
  hasSearched.value = false;
};

const handleExport = async () => {
  try {
    // 这里可以实现导出功能
    ElMessage.success('导出功能开发中...');
  } catch (error) {
    ElMessage.error('导出失败');
  }
};

const saveSearchHistory = (query: string, params: any) => {
  const historyItem = {
    query,
    params,
    timestamp: Date.now()
  };
  
  // 添加到历史记录开头
  searchHistory.value.unshift(historyItem);
  
  // 限制历史记录数量
  if (searchHistory.value.length > 10) {
    searchHistory.value = searchHistory.value.slice(0, 10);
  }
  
  // 保存到本地存储
  localStorage.setItem('trace-search-history', JSON.stringify(searchHistory.value));
};

const loadHistorySearch = (historyItem: any) => {
  Object.assign(searchForm, historyItem.params);
  performSearch();
};

const removeHistoryItem = (index: number) => {
  searchHistory.value.splice(index, 1);
  localStorage.setItem('trace-search-history', JSON.stringify(searchHistory.value));
};

const clearHistory = () => {
  ElMessageBox.confirm('确定要清空搜索历史吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    searchHistory.value = [];
    localStorage.removeItem('trace-search-history');
    ElMessage.success('搜索历史已清空');
  });
};

// 工具方法
const getServiceColor = (serviceName: string) => {
  const colors = ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399', '#9C27B0', '#FF9800'];
  const index = serviceName.charCodeAt(0) % colors.length;
  return colors[index];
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
  const statusMap: Record<string, string> = {
    running: '运行中',
    success: '成功',
    error: '错误',
    timeout: '超时'
  };
  return statusMap[status] || status;
};

const formatTraceId = (traceId: string) => {
  if (traceId.length > 16) {
    return traceId.substring(0, 8) + '...' + traceId.substring(traceId.length - 8);
  }
  return traceId;
};

const formatDuration = (duration: number) => {
  if (duration < 1000) {
    return `${duration}ms`;
  } else if (duration < 60000) {
    return `${(duration / 1000).toFixed(2)}s`;
  } else {
    return `${(duration / 60000).toFixed(2)}m`;
  }
};

const formatTime = (timestamp: number) => {
  return new Date(timestamp).toLocaleString('zh-CN', { 
    hour12: false,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  });
};

// 解析标签字符串为对象
const parseTags = (tagsString: string): Record<string, string> => {
  const tags: Record<string, string> = {};
  const tagPairs = tagsString.split(',').map(tag => tag.trim());
  
  tagPairs.forEach(tagPair => {
    if (tagPair.includes('=')) {
      const [key, value] = tagPair.split('=');
      if (key && value) {
        tags[key.trim()] = value.trim();
      }
    }
  });
  
  return tags;
};

// 初始化
onMounted(() => {
  // 加载搜索历史
  const savedHistory = localStorage.getItem('trace-search-history');
  if (savedHistory) {
    try {
      searchHistory.value = JSON.parse(savedHistory);
    } catch (error) {
      console.error('加载搜索历史失败:', error);
    }
  }
  
  // 设置默认时间范围（最近1小时）
  const now = Date.now();
  const oneHourAgo = now - 60 * 60 * 1000;
  searchForm.startTimeFrom = oneHourAgo;
  searchForm.startTimeTo = now;
});
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.search-page {
  .search-card {
    margin-bottom: 20px;
    
    .card-header {
      h3 {
        margin: 0 0 8px 0;
        color: $text-primary;
      }
      
      .subtitle {
        margin: 0;
        color: $text-secondary;
        font-size: $font-size-small;
      }
    }
  }
  
  .search-form {
    .duration-separator {
      margin: 0 10px;
      color: $text-secondary;
    }
  }
  
  .results-card {
    margin-bottom: 20px;
    
    .results-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
    
    .results-table {
      .operation-name {
        font-weight: 500;
        color: $text-primary;
      }
      
      .duration {
        color: $warning-color;
        font-weight: 600;
      }
      
      .time {
        color: $text-secondary;
        font-size: $font-size-small;
      }
    }
    
    .pagination-container {
      margin-top: 20px;
      text-align: center;
    }
  }
  
  .history-card {
    .history-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
    
    .history-list {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      
      .history-tag {
        cursor: pointer;
        transition: all $transition-fast $ease-in-out;
        
        &:hover {
          transform: translateY(-1px);
          box-shadow: $box-shadow-light;
        }
        
        .history-close {
          margin-left: 4px;
          font-size: 12px;
          
          &:hover {
            color: $danger-color;
          }
        }
      }
    }
  }
}

// 响应式设计
@include respond-to(sm) {
  .search-page {
    .search-form {
      .el-form-item {
        margin-bottom: 16px;
      }
    }
    
    .results-table {
      .el-table-column {
        min-width: auto !important;
      }
    }
  }
}
</style>
