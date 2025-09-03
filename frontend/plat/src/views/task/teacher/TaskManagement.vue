<template>
  <div class="task-management-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>我的教学任务</span>
          <el-button type="primary" size="small" @click="createNewTask">
            <el-icon><Plus /></el-icon> 发布新任务
          </el-button>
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
              <el-option label="全部" value="" />
              <el-option v-for="subject in subjects" :key="subject.value" :label="subject.label" :value="subject.value" />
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
        <div class="stats-grid">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-number">{{ totalTasks }}</div>
              <div class="stat-label">总任务数</div>
            </div>
          </el-card>
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-number">{{ activeTasks }}</div>
              <div class="stat-label">招募中</div>
            </div>
          </el-card>
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-number">{{ inProgressTasks }}</div>
              <div class="stat-label">已暂停</div>
            </div>
          </el-card>
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-number">{{ completedTasks }}</div>
              <div class="stat-label">已完成</div>
            </div>
          </el-card>
        </div>
      </div>

      <!-- 任务列表 -->
      <div class="task-list-section">
        <el-table 
          v-loading="loading" 
          :data="tasks" 
          style="width: 100%"
          :fit="true"
          table-layout="auto"
        >
          <el-table-column prop="id" label="任务ID" min-width="80" width="80" />
          <el-table-column prop="title" label="任务标题" min-width="160" show-overflow-tooltip />
          <el-table-column prop="subject" label="学科" min-width="100" width="100">
            <template #default="scope">
              <span>{{ formatSubject(scope.row.subject) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="grade" label="年级" min-width="100" width="100">
            <template #default="scope">
              <span>{{ formatGrade(scope.row.grade) }}</span>
            </template>
          </el-table-column>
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
          <el-table-column label="操作" min-width="200" width="250" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="viewTaskDetail(scope.row.id)">查看详情</el-button>
              <el-button size="small" @click="editTask(scope.row.id)">编辑</el-button>
              <el-button v-if="scope.row.status === 'active'" type="danger" size="small" @click="pauseTask(scope.row.id)">暂停</el-button>
              <el-button v-else-if="scope.row.status === 'paused'" type="success" size="small" @click="resumeTask(scope.row.id)">恢复</el-button>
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
import { Plus } from '@element-plus/icons-vue';
import { taskAPI } from '@/api/task';
import type { Task, ChangeTaskStatusParams} from '@/api/task'

const router = useRouter();

// 状态管理
const tasks = ref<Task[]>([]);
const loading = ref(false);
const error = ref('');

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

// 学科列表
const subjects = [
  { label: '语文', value: 'chinese' },
  { label: '数学', value: 'math' },
  { label: '英语', value: 'english' },
  { label: '物理', value: 'physics' },
  { label: '化学', value: 'chemistry' },
  { label: '生物', value: 'biology' },
  { label: '历史', value: 'history' },
  { label: '地理', value: 'geography' },
  { label: '政治', value: 'politics' }
];

// 获取任务列表
const fetchTasks = async () => {
  loading.value = true;
  try {
    const response = await taskAPI.getMyTasks({
      page: currentPage.value,
      pageSize: pageSize.value,
      // status: statusFilter.value as TaskStatus | undefined,
      // subject: subjectFilter.value as string | undefined,
    });
    tasks.value = response.data.list;
    totalTasks.value = response.data.total;
    
    // 更新统计数据 - 使用TaskStatus枚举中实际存在的状态值
    activeTasks.value = tasks.value.filter(task => task.status === 'active').length;
    inProgressTasks.value = tasks.value.filter(task => task.status === 'paused').length; // 使用paused状态代替in_progress
    completedTasks.value = tasks.value.filter(task => task.status === 'completed').length;
  } catch (err) {
    error.value = '获取任务列表失败，请重试';
    console.error('Failed to fetch tasks:', err);
  } finally {
    loading.value = false;
  }
};

// 发布新任务
const createNewTask = () => {
  router.push('/teacher/tasks/create');
};

// 查看任务详情
const viewTaskDetail = (taskId: number) => {
  router.push(`/teacher/tasks/${taskId}`);
};

// 编辑任务
const editTask = (taskId: number) => {
  router.push(`/teacher/tasks/${taskId}/edit`);
};

// 暂停任务
const pauseTask = async (taskId: number) => {
  try {
    var status = {
      status: 'paused',
      reason: '暂停任务'
    } as ChangeTaskStatusParams
    await taskAPI.changeTaskStatus(taskId, status);
    fetchTasks();
  } catch (err) {
    error.value = '暂停任务失败，请重试';
    console.error('Failed to pause task:', err);
  }
};

// 恢复任务
const resumeTask = async (taskId: number) => {
  try {
    var status = {
      status: 'active',
      reason: '恢复任务'
    } as ChangeTaskStatusParams
    await taskAPI.changeTaskStatus(taskId, status);
    fetchTasks();
  } catch (err) {
    error.value = '恢复任务失败，请重试';
    console.error('Failed to resume task:', err);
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
    active: 'success',
    paused: 'warning',
    completed: 'info',
    cancelled: 'danger'
  };
  return statusMap[status as keyof typeof statusMap] || 'default';
};

// 格式化学科名称
const formatSubject = (subject: string) => {
  switch (subject) {
    case 'chinese':
      return '语文'
    case 'math':
      return '数学'
    case 'english':
      return '英语'
    case 'physics':
      return '物理'
    case 'chemistry':
      return '化学'
    case 'biology':
      return '生物'
    case 'history':
      return '历史'
    case 'geography':
      return '地理'
    case 'politics':
      return '政治'
    default:
      return subject
  }
}

// 格式化年级名称
const formatGrade = (grade: string) => {
  switch (grade) {
    case 'primary_school':
    case 'primary':
      return '小学'
    case 'middle_school':
    case 'junior':
      return '初中'
    case 'high_school':
    case 'senior':
      return '高中'
    case 'university':
      return '大学'
    default:
      return grade
  }
}

// 获取状态文本
const getStatusText = (status: string) => {
  const statusMap = {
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
  background-color: #f5f7fa;
}

.task-management-container .el-card {
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
  border: none;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  border-radius: 8px;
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

.search-form {
  margin-bottom: 15px;
  .el-form-item {
    margin-bottom: 15px;
  }
}

.stats-section {
  margin-bottom: 20px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.stat-card {
  border: none;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  text-align: center;
}

.stat-content {
  padding: 15px;
}

.stat-label {
  font-size: 14px;
  color: #606266;
  margin-bottom: 5px;
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 8px;
}

.stat-number {
  font-size: 32px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 8px;
}

.task-list-section {
  margin-top: 20px;
  width: 100%;
  overflow-x: auto;
}

.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
  width: 100%;
}

.task-list-section .el-table {
  width: 100% !important;
  min-width: 100%;
}

.task-list-section .el-table__body-wrapper {
  width: 100%;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
  width: 100%;
}
</style>