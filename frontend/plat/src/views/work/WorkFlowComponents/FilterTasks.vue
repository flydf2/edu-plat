<template>
  <div class="tab-content">
    <div class="content-header">
      <h3>🔍 智能筛选</h3>
      <p>使用多种筛选条件，找到最适合的任务</p>
    </div>
    
    <div class="filter-section">
      <el-form :model="filterForm" label-width="100px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="关键词">
              <el-input v-model="filterForm.keyword" placeholder="搜索任务标题或描述" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="任务类型">
              <el-select v-model="filterForm.task_type" placeholder="选择任务类型">
                <el-option label="全部" value="" />
                <el-option label="家教需求" value="tutoring_request" />
                <el-option label="教学提供" value="teaching_offer" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="学科">
              <el-select v-model="filterForm.subject" placeholder="选择学科">
                <el-option label="全部" value="" />
                <el-option label="数学" value="数学" />
                <el-option label="语文" value="语文" />
                <el-option label="英语" value="英语" />
                <el-option label="物理" value="物理" />
                <el-option label="化学" value="化学" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="年级">
              <el-select v-model="filterForm.grade" placeholder="选择年级">
                <el-option label="全部" value="" />
                <el-option label="小学" value="小学" />
                <el-option label="初中" value="初中" />
                <el-option label="高中" value="高中" />
                <el-option label="大学" value="大学" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="价格范围">
              <div class="price-range">
                <el-input v-model="filterForm.price_min" placeholder="最低" />
                <span>-</span>
                <el-input v-model="filterForm.price_max" placeholder="最高" />
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="排序方式">
              <el-select v-model="filterForm.sort_by" placeholder="选择排序">
                <el-option label="最新发布" value="created_at_desc" />
                <el-option label="价格从低到高" value="price_asc" />
                <el-option label="价格从高到低" value="price_desc" />
                <el-option label="申请最多" value="applications_desc" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item>
          <el-button type="primary" @click="applyFilter" :loading="filterLoading">应用筛选</el-button>
          <el-button @click="resetFilter">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- 筛选结果 -->
    <div v-if="filteredTasks.length > 0" class="filter-results">
      <div class="section-header">
        <h4>筛选结果 ({{ filteredTasks.length }})</h4>
        <div class="section-actions">
          <el-button 
            size="small" 
            :type="compareMode ? 'primary' : 'default'"
            @click="toggleCompareMode"
          >
            <el-icon><Warning /></el-icon>
            {{ compareMode ? '退出比较' : '比较模式' }}
          </el-button>
          <el-button 
            size="small" 
            type="success" 
            :disabled="compareTasks.length < 2"
            @click="compareSelectedTasks"
          >
            比较选中 ({{ compareTasks.length }})
          </el-button>
        </div>
      </div>
      
      <div class="task-list">
        <div v-for="task in filteredTasks" :key="task.id" class="task-item" @click="compareMode ? null : selectTask(task)">
          <div class="task-header">
            <h5>{{ task.title }}</h5>
            <div class="task-meta">
              <el-tag :type="task.task_type === 'tutoring_request' ? 'primary' : 'success'">
                {{ task.task_type === 'tutoring_request' ? '家教需求' : '教学提供' }}
              </el-tag>
              <el-tag size="small">{{ task.subject }}</el-tag>
              <el-tag size="small" type="info">{{ task.grade }}</el-tag>
            </div>
            <div class="task-actions" v-if="compareMode">
              <el-checkbox 
                v-model="task.compareSelected"
                @change="updateCompareTasks(task)"
              >
                选择比较
              </el-checkbox>
            </div>
          </div>
          <div class="task-body">
            <p class="task-description">{{ task.description }}</p>
            <div class="task-info">
              <span class="price">¥{{ task.price?.amount }}/{{ task.price?.unit === 'per_hour' ? '小时' : '次' }}</span>
              <span class="location">{{ task.location?.address }}</span>
              <span class="applications">{{ task.applications_count }}人申请</span>
            </div>
          </div>
        </div>
      </div>
      
      <!-- 分页 -->
      <div class="pagination-container" v-if="pagination.total > 0">
        <el-pagination
          v-model:current-page="pagination.current"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[6, 12, 24, 48]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handlePageSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>
    
    <!-- 空状态 -->
    <div v-else-if="hasSearched && !filterLoading" class="empty-state">
      <el-empty description="没有找到符合条件的任务">
        <el-button type="primary" @click="resetFilter">重置筛选条件</el-button>
      </el-empty>
    </div>
    
    <!-- 加载状态 -->
    <div v-if="filterLoading" class="loading-container">
      <el-skeleton :rows="3" animated />
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue';
import { ElMessage } from 'element-plus';
import { Warning } from '@element-plus/icons-vue';
import { taskAPI } from '@/api/task';

const props = defineProps({
  filteredTasks: {
    type: Array,
    default: () => []
  },
  filterLoading: {
    type: Boolean,
    default: false
  }
});

const emit = defineEmits([
  'apply-filter',
  'reset-filter',
  'select-task',
  'compare-tasks'
]);

const filterForm = reactive({
  keyword: '',
  task_type: '',
  subject: '',
  grade: '',
  price_min: '',
  price_max: '',
  sort_by: 'created_at_desc'
});

const compareMode = ref(false);
const compareTasks = ref([]);
const hasSearched = ref(false);

// 本地状态管理
const localFilteredTasks = ref([]);
const localFilterLoading = ref(false);
const pagination = ref({
  current: 1,
  pageSize: 6,
  total: 0
});

// 计算属性
const filteredTasks = computed(() => props.filteredTasks.length > 0 ? props.filteredTasks : localFilteredTasks.value);
const filterLoading = computed(() => props.filterLoading || localFilterLoading.value);

// 初始化
onMounted(() => {
  // 组件挂载后的初始化逻辑
});

const applyFilter = async () => {
  try {
    hasSearched.value = true;
    localFilterLoading.value = true;
    
    // 构建筛选参数
    const params = {
      page: pagination.value.current,
      pageSize: pagination.value.pageSize,
      task_type: filterForm.task_type || undefined,
      subject: filterForm.subject || undefined,
      grade: filterForm.grade || undefined,
      price_min: filterForm.price_min ? Number(filterForm.price_min) : undefined,
      price_max: filterForm.price_max ? Number(filterForm.price_max) : undefined,
      status: 'active' // 只获取活跃状态的任务
    };
    
    // 移除undefined的参数
    Object.keys(params).forEach(key => {
      if (params[key] === undefined) {
        delete params[key];
      }
    });
    
    const response = await taskAPI.getTaskList(params);
    
    // 如果有关键词搜索，进行本地过滤
    let filteredList = response.data.list;
    if (filterForm.keyword) {
      const keyword = filterForm.keyword.toLowerCase();
      filteredList = filteredList.filter(task => 
        task.title.toLowerCase().includes(keyword) ||
        task.description.toLowerCase().includes(keyword) ||
        task.subject.toLowerCase().includes(keyword)
      );
    }
    
    // 根据排序方式排序
    if (filterForm.sort_by === 'price_asc') {
      filteredList.sort((a, b) => a.price.amount - b.price.amount);
    } else if (filterForm.sort_by === 'price_desc') {
      filteredList.sort((a, b) => b.price.amount - a.price.amount);
    } else if (filterForm.sort_by === 'applications_desc') {
      filteredList.sort((a, b) => b.applications_count - a.applications_count);
    }
    // created_at_desc 是默认排序，不需要额外处理
    
    localFilteredTasks.value = filteredList;
    pagination.value.total = filteredList.length;
    
    // 重置分页到第一页
    pagination.value.current = 1;
    
    ElMessage.success(`找到 ${filteredList.length} 个符合条件的任务`);
    
    // 如果父组件提供了filteredTasks，则发送事件
    if (props.filteredTasks.length === 0) {
      emit('apply-filter', filterForm);
    }
  } catch (error) {
    console.error('筛选任务失败:', error);
    ElMessage.error('筛选任务失败');
    localFilteredTasks.value = [];
    pagination.value.total = 0;
  } finally {
    localFilterLoading.value = false;
  }
};

const resetFilter = () => {
  Object.keys(filterForm).forEach(key => {
    filterForm[key] = '';
  });
  filterForm.sort_by = 'created_at_desc';
  
  // 重置本地状态
  localFilteredTasks.value = [];
  pagination.value.current = 1;
  pagination.value.total = 0;
  hasSearched.value = false;
  
  // 清空比较模式
  compareMode.value = false;
  compareTasks.value = [];
  
  emit('reset-filter');
};

const selectTask = (task) => {
  emit('select-task', task);
};

const toggleCompareMode = () => {
  compareMode.value = !compareMode.value;
  if (!compareMode.value) {
    // 退出比较模式时清空选择
    compareTasks.value = [];
    const currentTasks = filteredTasks.value;
    currentTasks.forEach(task => {
      task.compareSelected = false;
    });
  }
};

const updateCompareTasks = (task) => {
  if (task.compareSelected) {
    if (compareTasks.value.length < 3) {
      compareTasks.value.push(task);
    } else {
      task.compareSelected = false;
      ElMessage.warning('最多只能比较3个任务');
    }
  } else {
    compareTasks.value = compareTasks.value.filter(t => t.id !== task.id);
  }
};

const compareSelectedTasks = () => {
  if (compareTasks.value.length < 2) {
    ElMessage.warning('请至少选择2个任务进行比较');
    return;
  }
  
  emit('compare-tasks', compareTasks.value);
};

const handlePageSizeChange = async (size) => {
  pagination.value.pageSize = size;
  pagination.value.current = 1;
  await applyFilter();
};

const handleCurrentChange = async (current) => {
  pagination.value.current = current;
  await applyFilter();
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

.filter-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
  margin-bottom: 30px;
}

.price-range {
  display: flex;
  align-items: center;
  gap: 10px;
}

.price-range .el-input {
  width: 120px;
}

.filter-results {
  margin-top: 30px;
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

.section-actions {
  display: flex;
  gap: 10px;
}

.task-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.task-item {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 15px;
  border: 1px solid #e9ecef;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}

.task-item:hover {
  transform: translateY(-3px);
  box-shadow: 0 4px 15px rgba(0,0,0,0.08);
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.task-header h5 {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  flex: 1;
  margin-right: 10px;
}

.task-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.task-meta {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.task-body {
  color: #666;
  font-size: 14px;
}

.task-description {
  line-height: 1.5;
  margin-bottom: 10px;
  color: #555;
}

.task-info {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  color: #999;
  margin-top: 10px;
}

.task-info .price {
  color: #409eff;
  font-weight: bold;
}

.task-info .location {
  color: #666;
}

.task-info .applications {
  color: #999;
}

@media (max-width: 768px) {
  .task-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }

  .task-meta {
    justify-content: flex-start;
  }

  .task-info {
    flex-direction: column;
    gap: 5px;
  }
}
</style>
