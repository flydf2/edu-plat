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
              <el-option label="进行中" value="in_progress" />
              <el-option label="已完成" value="completed" />
              <el-option label="已暂停" value="paused" />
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
                <p class="stat-label">进行中</p>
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
        </el-row>
      </div>

      <!-- 任务列表 -->
      <div class="task-list-section">
        <el-table v-loading="loading" :data="tasks" style="width: 100%">
          <el-table-column prop="id" label="任务ID" width="80" />
          <el-table-column prop="title" label="任务标题" width="200" />
          <el-table-column prop="subject" label="学科" width="100" />
          <el-table-column prop="grade" label="年级" width="100" />
          <el-table-column label="价格" width="120">
            <template #default="scope">
              {{ scope.row.price.amount }}元/{{ scope.row.price.unit === 'per_hour' ? '小时' : '次' }}
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag :type="getStatusTagType(scope.row.status)">
                {{ getStatusText(scope.row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="applications_count" label="报名人数" width="100" />
          <el-table-column prop="created_at" label="发布时间" width="180" />
          <el-table-column label="操作" width="200" fixed="right">
            <template #default="scope">
              <el-button size="small" @click="viewTaskDetails(scope.row.id)">查看详情</el-button>
              <el-button size="small" type="primary" @click="viewApplications(scope.row.id)">报名列表</el-button>
              <el-dropdown size="small">
                <el-button>更多</el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item @click="editTask(scope.row.id)">编辑任务</el-dropdown-item>
                    <el-dropdown-item v-if="scope.row.status === 'active'" @click="pauseTask(scope.row.id)">暂停招募</el-dropdown-item>
                    <el-dropdown-item v-if="scope.row.status === 'paused'" @click="resumeTask(scope.row.id)">恢复招募</el-dropdown-item>
                    <el-dropdown-item @click="deleteTask(scope.row.id)" danger>删除任务</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <!-- 分页 -->
      <div class="pagination-section">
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

    <!-- 报名学生列表对话框 -->
    <el-dialog v-model="applicationsDialogVisible" title="报名学生列表" width="800px">
      <el-table :data="applications" style="width: 100%">
        <el-table-column prop="id" label="申请ID" width="80" />
        <el-table-column label="学生信息" width="200">
          <template #default="scope">
            <div class="student-info">
              <img :src="scope.row.applicant.avatar" alt="头像" class="avatar">
              <div>
                <p>{{ scope.row.applicant.display_name }}</p>
                <p class="text-sm text-gray-500">{{ scope.row.applicant.student_id || 'ID: ' + scope.row.applicant.id }}</p>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="message" label="申请留言" width="250" />
        <el-table-column prop="price_offer" label="出价" width="100">
          <template #default="scope">
            {{ scope.row.price_offer || '未出价' }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="getApplicationStatusTagType(scope.row.status)">
              {{ getApplicationStatusText(scope.row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="申请时间" width="180" />
        <el-table-column label="操作" width="150">
          <template #default="scope">
            <el-button size="small" @click="contactStudent(scope.row.id)">联系学生</el-button>
            <el-button v-if="scope.row.status === 'pending'" size="small" type="primary" @click="acceptApplication(scope.row.id)">接受</el-button>
            <el-button v-if="scope.row.status === 'pending'" size="small" type="danger" @click="rejectApplication(scope.row.id)">拒绝</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="dialog-footer" slot="footer">
        <el-button @click="applicationsDialogVisible = false">关闭</el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Plus } from '@element-plus/icons-vue';
import { useRouter } from 'vue-router';

// 模拟API模块 - 实际开发中应替换为真实API导入
const taskAPI = {
  getTasks: (params: any) => {
    // 模拟异步请求
    return new Promise((resolve) => {
      setTimeout(() => {
        // 模拟数据
        const tasks = [
          {
            id: 1,
            title: '高中数学一对一辅导',
            subject: '数学',
            grade: '高二',
            price: { amount: 200, unit: 'per_hour' },
            status: 'active',
            applications_count: 5,
            created_at: '2024-01-10 14:30:00'
          },
          {
            id: 2,
            title: '英语口语提高训练',
            subject: '英语',
            grade: '高一',
            price: { amount: 250, unit: 'per_hour' },
            status: 'in_progress',
            applications_count: 2,
            created_at: '2024-01-08 09:15:00'
          },
          {
            id: 3,
            title: '物理力学专项辅导',
            subject: '物理',
            grade: '高三',
            price: { amount: 220, unit: 'per_hour' },
            status: 'completed',
            applications_count: 3,
            created_at: '2024-01-05 16:45:00'
          }
        ];
        resolve({
          code: 200,
          data: {
            list: tasks,
            total: 3
          }
        });
      }, 500);
    });
  },
  getApplications: (taskId: number) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        // 模拟数据
        const applications = [
          {
            id: 1,
            task_id: taskId,
            applicant_id: 1001,
            applicant_type: 'student',
            message: '老师您好，我对您的数学辅导很感兴趣，希望能提高我的函数成绩。',
            price_offer: 180,
            status: 'pending',
            created_at: '2024-01-11 09:00:00',
            applicant: {
              id: 1001,
              display_name: '张三',
              avatar: 'https://picsum.photos/200/200?random=1',
              student_id: '2023001'
            }
          },
          {
            id: 2,
            task_id: taskId,
            applicant_id: 1002,
            applicant_type: 'student',
            message: '我需要在高考前提高数学成绩，希望老师能给予指导。',
            price_offer: null,
            status: 'pending',
            created_at: '2024-01-11 10:30:00',
            applicant: {
              id: 1002,
              display_name: '李四',
              avatar: 'https://picsum.photos/200/200?random=2',
              student_id: '2023002'
            }
          }
        ];
        resolve({
          code: 200,
          data: applications
        });
      }, 500);
    });
  },
  updateTaskStatus: (taskId: number, status: string, reason?: string) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        resolve({
          code: 200,
          message: '任务状态更新成功'
        });
      }, 500);
    });
  },
  deleteTask: (taskId: number) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        resolve({
          code: 200,
          message: '任务删除成功'
        });
      }, 500);
    });
  },
  handleApplication: (applicationId: number, action: 'accept' | 'reject', message?: string) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        resolve({
          code: 200,
          message: `申请${action === 'accept' ? '接受' : '拒绝'}成功`
        });
      }, 500);
    });
  }
};

// 组件状态
const tasks = ref<any[]>([]);
const applications = ref<any[]>([]);
const loading = ref(false);
const currentPage = ref(1);
const pageSize = ref(10);
const total = ref(0);
const searchKeyword = ref('');
const statusFilter = ref('');
const subjectFilter = ref('');
const totalTasks = ref(0);
const activeTasks = ref(0);
const inProgressTasks = ref(0);
const completedTasks = ref(0);
const applicationsDialogVisible = ref(false);
const currentTaskId = ref(0);
const subjects = ['数学', '英语', '物理', '化学', '生物', '历史', '地理', '政治'];

const router = useRouter();

// 生命周期
onMounted(() => {
  fetchTasks();
  fetchTaskStats();
});

// 获取任务列表
const fetchTasks = async () => {
  loading.value = true;
  try {
    const params = {
      page: currentPage.value,
      pageSize: pageSize.value,
      keyword: searchKeyword.value,
      status: statusFilter.value,
      subject: subjectFilter.value
    };
    const res = await taskAPI.getTasks(params);
    if (res.code === 200) {
      tasks.value = res?.data?.list || [];
      total.value = res?.data?.total || 0;
    } else {
      ElMessage.error('获取任务列表失败');
    }
  } catch (error) {
    ElMessage.error('获取任务列表失败');
    console.error('Failed to fetch tasks:', error);
  } finally {
    loading.value = false;
  }
};

// 获取任务统计
const fetchTaskStats = async () => {
  try {
    // 模拟数据
    totalTasks.value = 10;
    activeTasks.value = 5;
    inProgressTasks.value = 3;
    completedTasks.value = 2;
  } catch (error) {
    console.error('Failed to fetch task stats:', error);
  }
};

// 查看任务详情
const viewTaskDetails = (taskId: number) => {
  router.push(`/teacher/tasks/${taskId}`);
};

// 查看报名列表
const viewApplications = async (taskId: number) => {
  currentTaskId.value = taskId;
  loading.value = true;
  try {
    const res = await taskAPI.getApplications(taskId);
    if (res.code === 200) {
      applications.value = res.data;
      applicationsDialogVisible.value = true;
    } else {
      ElMessage.error('获取报名列表失败');
    }
  } catch (error) {
    ElMessage.error('获取报名列表失败');
    console.error('Failed to fetch applications:', error);
  }
  finally {
    loading.value = false;
  }
};

// 创建新任务
const createNewTask = () => {
  router.push('/teacher/tasks/create');
};

// 编辑任务
const editTask = (taskId: number) => {
  router.push(`/teacher/tasks/${taskId}/edit`);
};

// 暂停任务招募
const pauseTask = async (taskId: number) => {
  ElMessageBox.prompt('请输入暂停原因', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消'
  }).then(async ({ value }) => {
    try {
      const res = await taskAPI.updateTaskStatus(taskId, 'paused', value);
      if (res.code === 200) {
        ElMessage.success(res.message);
        fetchTasks();
        fetchTaskStats();
      } else {
        ElMessage.error(res.message || '暂停任务失败');
      }
    } catch (error) {
      ElMessage.error('暂停任务失败');
      console.error('Failed to pause task:', error);
    }
  }).catch(() => {
    // 用户取消操作
  });
};

// 恢复任务招募
const resumeTask = async (taskId: number) => {
  try {
    const res = await taskAPI.updateTaskStatus(taskId, 'active');
    if (res.code === 200) {
      ElMessage.success(res.message);
      fetchTasks();
      fetchTaskStats();
    } else {
      ElMessage.error(res.message || '恢复任务失败');
    }
  } catch (error) {
    ElMessage.error('恢复任务失败');
    console.error('Failed to resume task:', error);
  }
};

// 删除任务
const deleteTask = async (taskId: number) => {
  ElMessageBox.confirm('确定要删除此任务吗？删除后将无法恢复。', '警告', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      const res = await taskAPI.deleteTask(taskId);
      if (res.code === 200) {
        ElMessage.success(res.message);
        fetchTasks();
        fetchTaskStats();
      } else {
        ElMessage.error(res.message || '删除任务失败');
      }
    } catch (error) {
      ElMessage.error('删除任务失败');
      console.error('Failed to delete task:', error);
    }
  }).catch(() => {
    // 用户取消操作
  });
};

// 联系学生
const contactStudent = (applicationId: number) => {
  // 找到对应的申请
  const application = applications.value.find(app => app.id === applicationId);
  if (application) {
    // 跳转到消息页面或打开聊天窗口
    router.push(`/teacher/messages/${application.applicant_id}`);
  }
};

// 接受申请
const acceptApplication = async (applicationId: number) => {
  ElMessageBox.prompt('请输入接受留言', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消'
  }).then(async ({ value }) => {
    try {
      const res = await taskAPI.handleApplication(applicationId, 'accept', value);
      if (res.code === 200) {
        ElMessage.success(res.message);
        viewApplications(currentTaskId.value);
      } else {
        ElMessage.error(res.message || '接受申请失败');
      }
    } catch (error) {
      ElMessage.error('接受申请失败');
      console.error('Failed to accept application:', error);
    }
  }).catch(() => {
    // 用户取消操作
  });
};

// 拒绝申请
const rejectApplication = async (applicationId: number) => {
  ElMessageBox.prompt('请输入拒绝原因', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消'
  }).then(async ({ value }) => {
    try {
      const res = await taskAPI.handleApplication(applicationId, 'reject', value);
      if (res.code === 200) {
        ElMessage.success(res.message);
        viewApplications(currentTaskId.value);
      } else {
        ElMessage.error(res.message || '拒绝申请失败');
      }
    } catch (error) {
      ElMessage.error('拒绝申请失败');
      console.error('Failed to reject application:', error);
    }
  }).catch(() => {
    // 用户取消操作
  });
};

// 重置筛选
const resetFilters = () => {
  searchKeyword.value = '';
  statusFilter.value = '';
  subjectFilter.value = '';
  fetchTasks();
};

// 分页处理
const handleSizeChange = (size: number) => {
  pageSize.value = size;
  fetchTasks();
};

const handleCurrentChange = (current: number) => {
  currentPage.value = current;
  fetchTasks();
};

// 状态文本映射
const getStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    'active': '招募中',
    'in_progress': '进行中',
    'completed': '已完成',
    'paused': '已暂停',
    'cancelled': '已取消'
  };
  return statusMap[status] || status;
};

// 状态标签类型映射
const getStatusTagType = (status: string) => {
  const typeMap: Record<string, string> = {
    'active': 'primary',
    'in_progress': 'success',
    'completed': 'info',
    'paused': 'warning',
    'cancelled': 'danger'
  };
  return typeMap[status] || 'default';
};

// 申请状态文本映射
const getApplicationStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    'pending': '待处理',
    'accepted': '已接受',
    'rejected': '已拒绝',
    'cancelled': '已取消'
  };
  return statusMap[status] || status;
};

// 申请状态标签类型映射
const getApplicationStatusTagType = (status: string) => {
  const typeMap: Record<string, string> = {
    'pending': 'primary',
    'accepted': 'success',
    'rejected': 'danger',
    'cancelled': 'warning'
  };
  return typeMap[status] || 'default';
};
</script>

<style scoped>
.task-management-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-section {
  margin: 20px 0;
}

.stats-section {
  margin: 20px 0;
}

.stat-card {
  height: 100%;
}

.stat-content {
  text-align: center;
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
}

.task-list-section {
  margin: 20px 0;
}

.pagination-section {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.student-info {
  display: flex;
  align-items: center;
}

.avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  margin-right: 10px;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
}
</style>