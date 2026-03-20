<template>
  <div class="task-management-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>任务管理</span>
        </div>
      </template>

      <!-- 筛选区 -->
      <div class="filter-section">
        <el-row :gutter="20">
          <el-col :span="6">
            <el-input placeholder="搜索任务标题" v-model="searchKeyword" clearable />
          </el-col>
          <el-col :span="6">
            <el-select placeholder="选择任务状态" v-model="statusFilter" clearable>
              <el-option label="全部" value="" />
              <el-option label="招募中" value="active" />
              <el-option label="已暂停" value="paused" />
              <el-option label="已完成" value="completed" />
              <el-option label="已取消" value="cancelled" />
            </el-select>
          </el-col>
          <el-col :span="6">
            <el-select placeholder="选择学科" v-model="subjectFilter" clearable>
              <el-option v-for="subject in subjects" :key="subject" :label="subject" :value="subject" />
            </el-select>
          </el-col>
          <el-col :span="6">
            <el-button type="primary" @click="fetchTasks">查询</el-button>
            <el-button @click="resetFilters">重置</el-button>
          </el-col>
        </el-row>
      </div>

      <!-- 统计卡片 -->
      <div class="stats-section">
        <el-row :gutter="20">
          <el-col :span="6">
            <el-card class="stat-card" :body-style="{ padding: '15px' }">
              <div class="stat-content">
                <p class="stat-label">总任务数</p>
                <p class="stat-value">{{ totalTasks }}</p>
              </div>
            </el-card>
          </el-col>
          <el-col :span="6">
            <el-card class="stat-card" :body-style="{ padding: '15px' }">
              <div class="stat-content">
                <p class="stat-label">招募中</p>
                <p class="stat-value">{{ activeTasks }}</p>
              </div>
            </el-card>
          </el-col>
          <el-col :span="6">
            <el-card class="stat-card" :body-style="{ padding: '15px' }">
              <div class="stat-content">
                <p class="stat-label">已暂停</p>
                <p class="stat-value">{{ inProgressTasks }}</p>
              </div>
            </el-card>
          </el-col>
          <el-col :span="6">
            <el-card class="stat-card" :body-style="{ padding: '15px' }">
              <div class="stat-content">
                <p class="stat-label">已完成</p>
                <p class="stat-value">{{ completedTasks }}</p>
              </div>
            </el-card>
          </el-col>
          <el-col :span="6">
            <el-card class="stat-card" :body-style="{ padding: '15px' }">
              <div class="stat-content">
                <p class="stat-label">已取消</p>
                <p class="stat-value">{{ cancelledTasks }}</p>
              </div>
            </el-card>
          </el-col>
        </el-row>
      </div>

      <!-- 任务列表 -->
      <div class="task-list-section">
        <div class="batch-operations" v-if="tasks.length > 0">
          <el-button type="primary" size="small" @click="handleBatchOperation('active')" :disabled="selectedTaskIds.length === 0">批量上架</el-button>
          <el-button type="warning" size="small" @click="handleBatchOperation('paused')" :disabled="selectedTaskIds.length === 0">批量暂停</el-button>
          <el-button type="info" size="small" @click="handleBatchOperation('completed')" :disabled="selectedTaskIds.length === 0">批量完成</el-button>
          <el-button type="danger" size="small" @click="handleBatchOperation('cancelled')" :disabled="selectedTaskIds.length === 0">批量取消</el-button>
          <el-button type="danger" size="small" @click="handleBatchDelete" :disabled="selectedTaskIds.length === 0">批量删除</el-button>
          <span class="selected-count" v-if="selectedTaskIds.length > 0">已选择 {{ selectedTaskIds.length }} 个任务</span>
        </div>
        <el-table 
          v-loading="loading" 
          :data="tasks" 
          style="width: 100%"
          :fit="true"
          table-layout="auto"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" />

          <el-table-column prop="id" label="任务ID" min-width="80" width="80" />
          <el-table-column prop="title" label="任务标题" min-width="200" show-overflow-tooltip />
          <el-table-column prop="subject" label="学科" min-width="100" width="100" />
          <el-table-column prop="grade" label="年级" min-width="100" width="100" />
          <el-table-column label="价格" min-width="120" width="120">
            <template #default="scope">
              {{ scope.row.price.amount }}元/{{ scope.row.price.unit === 'per_hour' ? '小时' : '次' }}
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" min-width="100" width="100">
            <template #default="scope">
              <el-tag :type="getStatusTagType(scope.row.status)">
                {{ getStatusText(scope.row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="applications_count" label="报名人数" min-width="100" width="100" />
          <el-table-column prop="created_at" label="发布时间" min-width="180" width="180" />
          <el-table-column label="操作" min-width="400" width="400" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="viewTask(scope.row.id)">查看</el-button>
              <el-button v-if="scope.row.status !== 'active'" type="success" size="small" @click="updateTaskStatus(scope.row.id, 'active')">上架</el-button>
              <el-button v-if="scope.row.status === 'active'" type="warning" size="small" @click="updateTaskStatus(scope.row.id, 'paused')">暂停</el-button>
              <el-button v-if="scope.row.status !== 'completed'" type="info" size="small" @click="updateTaskStatus(scope.row.id, 'completed')">完成</el-button>
              <el-button v-if="scope.row.status !== 'cancelled'" type="danger" size="small" @click="updateTaskStatus(scope.row.id, 'cancelled')">取消</el-button>
              <el-button type="danger" size="small" @click="deleteTask(scope.row.id)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>

        <!-- 分页 -->
        <div class="pagination">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :total="totalTasks"
            layout="total, sizes, prev, pager, next, jumper"
            :page-size-options="[10, 20, 50]"
            @size-change="handleSizeChange"
            @current-change="handlePageChange"
          />
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup  lang="ts">
import { ref, onMounted, computed } from 'vue';
import { useRouter } from 'vue-router';
import { taskAdminAPI } from '@/api/task-admin';
import { TaskStatus } from '@/api/task';

const router = useRouter();

// 状态管理
const tasks = ref<any[]>([]);
const loading = ref(false);
const error = ref('');
const selectedTaskIds = ref<number[]>([]);

// 筛选条件
const searchKeyword = ref('');
const statusFilter = ref('');
const subjectFilter = ref('');

// 分页
const currentPage = ref(1);
const pageSize = ref(10);
const totalTasks = ref(0);
const activeTasks = ref(0);
const inProgressTasks = ref(0);
const completedTasks = ref(0);
const cancelledTasks = ref(0);

// 学科列表
const subjects = ['语文', '数学', '英语', '物理', '化学', '生物', '历史', '地理', '政治'];

// 获取任务列表
const fetchTasks = async () => {
  loading.value = true;
  try {
    const response = await taskAdminAPI.getTasks({
      page: currentPage.value,
      pageSize: pageSize.value,
      status: statusFilter.value,
      keyword: searchKeyword.value,
      subject: subjectFilter.value
    });
    tasks.value = response.data.list;
    totalTasks.value = response.data.total;
    
    // 更新统计数据
    activeTasks.value = tasks.value.filter(task => task.status === 'active').length;
    inProgressTasks.value = tasks.value.filter(task => task.status === 'paused').length;
    completedTasks.value = tasks.value.filter(task => task.status === 'completed').length;
    cancelledTasks.value = tasks.value.filter(task => task.status === 'cancelled').length;
  } catch (err) {
    error.value = '获取任务列表失败，请重试';
    console.error('Failed to fetch tasks:', err);
  } finally {
    loading.value = false;
  }
};

// 更新任务状态
const updateTaskStatus = async (taskId: number, status: string) => {
  try {
    await taskAdminAPI.updateTaskStatus(taskId, {
      status: status as TaskStatus
    });
    fetchTasks();
  } catch (err) {
    error.value = '更新任务状态失败，请重试';
    console.error('Failed to update task status:', err);
  }
};

// 删除任务
const deleteTask = async (taskId: number) => {
  try {
    await taskAdminAPI.deleteTask(taskId);
    fetchTasks();
  } catch (err) {
    error.value = '删除任务失败，请重试';
    console.error('Failed to delete task:', err);
  }
};

// 查看任务
const viewTask = (taskId: number) => {
  router.push(`/task/${taskId}`);
};

// 处理表格选择变化
const handleSelectionChange = (selection: any[]) => {
  selectedTaskIds.value = selection.map(item => item.id);
};

// 处理批量操作
const handleBatchOperation = async (status: string) => {
  if (selectedTaskIds.value.length === 0) return;
  
  loading.value = true;
  try {
    // 逐个更新任务状态
    for (const taskId of selectedTaskIds.value) {
      await taskAdminAPI.updateTaskStatus(taskId, {
        status: status as TaskStatus
      });
    }
    // 重新获取任务列表
    await fetchTasks();
    // 清空选择
    selectedTaskIds.value = [];
  } catch (err) {
    error.value = '批量操作失败，请重试';
    console.error('Failed to batch update task status:', err);
  } finally {
    loading.value = false;
  }
};

// 处理批量删除
const handleBatchDelete = async () => {
  if (selectedTaskIds.value.length === 0) return;
  
  if (!confirm('确定要删除选中的任务吗？')) return;
  
  loading.value = true;
  try {
    // 逐个删除任务
    for (const taskId of selectedTaskIds.value) {
      await taskAdminAPI.deleteTask(taskId);
    }
    // 重新获取任务列表
    await fetchTasks();
    // 清空选择
    selectedTaskIds.value = [];
  } catch (err) {
    error.value = '批量删除失败，请重试';
    console.error('Failed to batch delete tasks:', err);
  } finally {
    loading.value = false;
  }
};

// 重置筛选
const resetFilters = () => {
  searchKeyword.value = '';
  statusFilter.value = '';
  subjectFilter.value = '';
  currentPage.value = 1;
};

// 分页处理
const handleSizeChange = (size: number) => {
  pageSize.value = size;
  fetchTasks();
};

const handlePageChange = (current: number) => {
  currentPage.value = current;
  fetchTasks();
};

// 获取状态标签类型
const getStatusTagType = (status : string) => {
  const statusMap = {
    pending: 'info',
    active: 'success',
    paused: 'warning',
    completed: 'info',
    cancelled: 'danger'
  };
  return statusMap[status as keyof typeof statusMap] || 'default';
};

// 获取状态文本
const getStatusText = (status: string) => {
  const statusMap = {
    pending: '待审核',
    active: '招募中',
    paused: '已暂停',
    completed: '已完成',
    cancelled: '已取消'
  };
  return statusMap[status as keyof typeof statusMap] || status;
};

// 初始加载
onMounted(() => {
  fetchTasks();
});
</script>

<style scoped>
.task-management-container {
  padding: 20px;
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
}

.task-management-container .el-card {
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
}

.task-management-container .el-card__body {
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-section {
  margin-top: 20px;
  margin-bottom: 20px;
}

.stats-section {
  margin-bottom: 20px;
}

.stat-card {
  text-align: center;
  height: 100%;
}

.stat-content {
  padding: 10px;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.stat-label {
  font-size: 14px;
  color: #606266;
  margin-bottom: 5px;
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
}

.task-list-section {
  margin-top: 20px;
  width: 100%;
  overflow-x: auto;
}

.task-list-section .el-table {
  width: 100% !important;
  min-width: 100%;
}

.task-list-section .el-table__body-wrapper {
  width: 100%;
}

.batch-operations {
  margin-bottom: 15px;
  padding: 10px;
  background-color: #f9f9f9;
  border-radius: 4px;
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.selected-count {
  margin-left: auto;
  color: #606266;
  font-size: 14px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
  width: 100%;
}

/* 响应式布局 */
@media screen and (max-width: 1200px) {
  .stats-section .el-col {
    flex: 0 0 33.3333%;
    max-width: 33.3333%;
  }
}

@media screen and (max-width: 768px) {
  .stats-section .el-col {
    flex: 0 0 50%;
    max-width: 50%;
  }
  
  .filter-section .el-col {
    flex: 0 0 100%;
    max-width: 100%;
    margin-bottom: 10px;
  }
}

@media screen and (max-width: 480px) {
  .stats-section .el-col {
    flex: 0 0 100%;
    max-width: 100%;
  }
}
</style>