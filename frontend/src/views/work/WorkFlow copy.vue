<template>
  <div class="workflow-container">
    <div class="workflow-header">
      <h2>🚀 工作流程管理</h2>
      <p>管理您的教学任务从申请到完成的整个流程</p>
    </div>
    
    <div class="workflow-content">
      <el-tabs v-model="activeTab" @tab-change="handleTabChange" type="border-card">
        <el-tab-pane label="提交申请" name="submit">
          <SubmitApplication
            :selected-task="selectedTask"
            :submitting="submitting"
            @submit-application="handleSubmitApplication"
            @save-draft="handleSaveDraft"
            @go-back-to-detail="handleGoBackToDetail"
            @application-submitted="handleApplicationSubmitted"
            @select-task="handleSelectTask"
          />
        </el-tab-pane>
        
        <el-tab-pane label="等待回复" name="waiting">
          <WaitingResponse
            :application-submit-time="applicationSubmitTime"
            @refresh-applications="handleRefreshApplications"
            @export-applications="handleExportApplications"
            @view-application-detail="handleViewApplicationDetail"
            @cancel-application="handleCancelApplication"
          />
        </el-tab-pane>
        
        <el-tab-pane label="确认合作" name="confirm">
          <ConfirmCooperation
            :application-id="currentApplicationId || undefined"
            :submitting="submitting"
            @confirm-cooperation="handleConfirmCooperation"
            @negotiate-terms="handleNegotiateTerms"
            @cooperation-confirmed="handleCooperationConfirmed"
          />
        </el-tab-pane>
        
        <el-tab-pane label="开始工作" name="working">
          <StartWorking
            :application-id="currentApplicationId || undefined"
            @open-course-record="handleOpenCourseRecord"
            @track-progress="handleTrackProgress"
            @open-chat="handleOpenChat"
            @manage-schedule="handleManageSchedule"
            @task-started="handleTaskStarted"
            @task-completed="handleTaskCompleted"
          />
        </el-tab-pane>
        
        <el-tab-pane label="成就总结" name="achievements">
          <AchievementSummary
            :user-id="currentUserId || undefined"
            :auto-load="true"
            @achievement-clicked="handleAchievementClicked"
            @achievement-completed="handleAchievementCompleted"
            @share-achievement="handleShareAchievement"
          />
        </el-tab-pane>
        
        <el-tab-pane label="工作统计" name="statistics">
          <WorkStatistics
            :user-id="currentUserId || undefined"
            :auto-load="true"
            @statistics-loaded="handleStatisticsLoaded"
            @export-statistics="handleExportStatistics"
          />
        </el-tab-pane>
      </el-tabs>
    </div>
    
    <!-- 全局通知 -->
    <el-backtop :right="40" :bottom="40" />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage, ElMessageBox } from 'element-plus';
import SubmitApplication from './WorkFlowComponents/SubmitApplication.vue';
import WaitingResponse from './WorkFlowComponents/WaitingResponse.vue';
import ConfirmCooperation from './WorkFlowComponents/ConfirmCooperation.vue';
import StartWorking from './WorkFlowComponents/StartWorking.vue';
import AchievementSummary from './WorkFlowComponents/components/AchievementSummary.vue';
import WorkStatistics from './WorkFlowComponents/components/WorkStatistics.vue';

// 类型定义
interface Task {
  id: number;
  title?: string;
  price?: {
    amount: number;
    unit: string;
  };
}

interface ApplicationResponse {
  id: number;
  [key: string]: any;
}

// 路由相关
const route = useRoute();
const router = useRouter();

// 响应式数据
const activeTab = ref('submit');
const submitting = ref(false);
const selectedTask = ref<Task>({} as Task);
const currentApplicationId = ref<number | null>(null);
const applicationSubmitTime = ref<Date | null>(null);
const currentUserId = ref<number | null>(null);

// 工作流程状态
const workflowState = reactive({
  currentStep: 'submit',
  applicationData: null as any,
  cooperationData: null as any,
  workProgress: null as any
});

// 计算属性
const canAccessTab = computed(() => {
  const tabAccessMap = {
    'submit': true,
    'waiting': !!currentApplicationId.value,
    'confirm': !!currentApplicationId.value,
    'working': !!currentApplicationId.value,
    'achievements': true,
    'statistics': true
  };
  return tabAccessMap[activeTab.value as keyof typeof tabAccessMap] || false;
});

// 组件挂载时初始化
onMounted(() => {
  initializeWorkflow();
});

// 初始化工作流程
const initializeWorkflow = () => {
  // 从路由参数获取数据
  const { taskId, applicationId, userId } = route.params;
  
  if (taskId) {
    selectedTask.value = { id: Number(taskId) } as Task;
  }
  
  if (applicationId) {
    currentApplicationId.value = Number(applicationId);
    // 根据申请状态确定当前标签页
    determineActiveTab();
  }
  
  if (userId) {
    currentUserId.value = Number(userId);
  } else {
    // 从用户状态获取当前用户ID
    currentUserId.value = getCurrentUserId();
  }
  
  // 加载工作流程数据
  loadWorkflowData();
};

// 确定当前活动标签页
const determineActiveTab = () => {
  if (!currentApplicationId.value) return;
  
  // 这里应该根据申请状态来确定
  // 暂时使用默认逻辑
  activeTab.value = 'waiting';
};

// 获取当前用户ID
const getCurrentUserId = (): number => {
  // 从用户状态或localStorage获取
  // 这里使用模拟数据
  return 1;
};

// 加载工作流程数据
const loadWorkflowData = async () => {
  try {
    // 加载任务数据
    if (selectedTask.value.id) {
      await loadTaskData(selectedTask.value.id);
    }
    
    // 加载申请数据
    if (currentApplicationId.value) {
      await loadApplicationData(currentApplicationId.value);
    }
    
  } catch (error) {
    console.error('加载工作流程数据失败:', error);
    ElMessage.error('加载数据失败，请重试');
  }
};

// 加载任务数据
const loadTaskData = async (taskId: number) => {
  // 这里应该调用实际的API
  console.log('加载任务数据:', taskId);
};

// 加载申请数据
const loadApplicationData = async (applicationId: number) => {
  // 这里应该调用实际的API
  console.log('加载申请数据:', applicationId);
};

// 标签页切换处理
const handleTabChange = (tabName: string) => {
  console.log('切换到标签页:', tabName);
  
  // 检查访问权限
  if (!canAccessTab.value) {
    ElMessage.warning('请先完成前置步骤');
    return;
  }
  
  // 根据标签页加载相应数据
  switch (tabName) {
    case 'waiting':
      // 加载申请列表
      break;
    case 'confirm':
      // 加载合作确认数据
      break;
    case 'working':
      // 加载工作安排数据
      break;
    case 'achievements':
      // 加载成就数据
      break;
    case 'statistics':
      // 加载统计数据
      break;
  }
};

// 提交申请处理
const handleSubmitApplication = async (data: any) => {
  try {
    submitting.value = true;
    
    // 调用API提交申请
    const response = await submitApplicationAPI(data) as ApplicationResponse;
    
    ElMessage.success('申请提交成功！');
    
    // 更新状态
    currentApplicationId.value = response.id;
    applicationSubmitTime.value = new Date();
    workflowState.currentStep = 'waiting';
    
    // 切换到等待回复标签页
    activeTab.value = 'waiting';
    
  } catch (error) {
    console.error('提交申请失败:', error);
    ElMessage.error('提交申请失败，请重试');
  } finally {
    submitting.value = false;
  }
};

// 保存草稿处理
const handleSaveDraft = (draft: any) => {
  console.log('保存草稿:', draft);
  ElMessage.success('草稿保存成功！');
};

// 返回任务详情
const handleGoBackToDetail = () => {
  // 返回任务详情页面
  router.push('/tasks');
};

// 申请提交成功处理
const handleApplicationSubmitted = (response: any) => {
  console.log('申请提交成功:', response);
  // 可以在这里更新全局状态
};

// 刷新申请列表
const handleRefreshApplications = () => {
  console.log('刷新申请列表');
};

// 导出申请记录
const handleExportApplications = () => {
  console.log('导出申请记录');
};

// 查看申请详情
const handleViewApplicationDetail = (application: any) => {
  console.log('查看申请详情:', application);
  // 可以打开详情对话框或跳转到详情页面
};

// 取消申请
const handleCancelApplication = async (applicationId: number) => {
  try {
    // 调用API取消申请
    await cancelApplicationAPI(applicationId);
    
    ElMessage.success('申请已取消');
    
    // 刷新数据
    // 这里可以触发子组件刷新
    
  } catch (error) {
    console.error('取消申请失败:', error);
    ElMessage.error('取消申请失败，请重试');
  }
};

// 确认合作处理
const handleConfirmCooperation = async (data: any) => {
  try {
    submitting.value = true;
    
    if (!currentApplicationId.value) {
      ElMessage.error('申请ID不存在');
      return;
    }
    
    // 调用API确认合作
    await confirmCooperationAPI(currentApplicationId.value, data);
    
    ElMessage.success('合作确认成功！');
    
    // 更新状态
    workflowState.currentStep = 'working';
    workflowState.cooperationData = data;
    
    // 切换到开始工作标签页
    activeTab.value = 'working';
    
  } catch (error) {
    console.error('确认合作失败:', error);
    ElMessage.error('确认合作失败，请重试');
  } finally {
    submitting.value = false;
  }
};

// 协商条款处理
const handleNegotiateTerms = () => {
  console.log('协商条款');
  // 可以打开协商对话框或跳转到协商页面
};

// 合作确认成功处理
const handleCooperationConfirmed = (data: any) => {
  console.log('合作确认成功:', data);
  // 可以在这里更新全局状态
};

// 打开课程记录
const handleOpenCourseRecord = () => {
  console.log('打开课程记录');
  // 可以打开课程记录对话框
};

// 进度跟踪
const handleTrackProgress = () => {
  console.log('进度跟踪');
  // 可以打开进度跟踪页面
};

// 打开聊天
const handleOpenChat = () => {
  console.log('打开聊天');
  // 可以打开聊天窗口
};

// 管理日程
const handleManageSchedule = () => {
  console.log('管理日程');
  // 可以打开日程管理页面
};

// 任务开始处理
const handleTaskStarted = (task: any) => {
  console.log('任务开始:', task);
  ElMessage.success('课程已开始！');
};

// 任务完成处理
const handleTaskCompleted = (task: any) => {
  console.log('任务完成:', task);
  ElMessage.success('课程已完成！');
};

// 成就点击处理
const handleAchievementClicked = (achievement: any) => {
  console.log('成就点击:', achievement);
};

// 成就完成处理
const handleAchievementCompleted = (achievement: any) => {
  console.log('成就完成:', achievement);
  ElMessage.success(`恭喜获得成就：${achievement.title}！`);
};

// 分享成就处理
const handleShareAchievement = (achievement: any) => {
  console.log('分享成就:', achievement);
};

// 统计数据加载完成处理
const handleStatisticsLoaded = (statistics: any) => {
  console.log('统计数据加载完成:', statistics);
};

// 导出统计数据处理
const handleExportStatistics = (data: any) => {
  console.log('导出统计数据:', data);
};

// 选择任务处理
const handleSelectTask = (task: Task) => {
  selectedTask.value = task;
  ElMessage.success('任务已选择！');
};

// 模拟API调用
const submitApplicationAPI = async (data: any): Promise<ApplicationResponse> => {
  // 模拟API调用
  return new Promise((resolve) => {
    setTimeout(() => {
      resolve({ id: Date.now(), ...data });
    }, 1000);
  });
};

const cancelApplicationAPI = async (applicationId: number) => {
  // 模拟API调用
  return new Promise((resolve) => {
    setTimeout(() => {
      resolve({ success: true });
    }, 500);
  });
};

const confirmCooperationAPI = async (applicationId: number, data: any) => {
  // 模拟API调用
  return new Promise((resolve) => {
    setTimeout(() => {
      resolve({ success: true });
    }, 1000);
  });
};
</script>

<style scoped>
.workflow-container {
  min-height: 100vh;
  background-color: #f5f5f5;
  padding: 20px;
}

.workflow-header {
  text-align: center;
  margin-bottom: 30px;
  padding: 30px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 12px;
  color: white;
}

.workflow-header h2 {
  font-size: 32px;
  font-weight: bold;
  margin: 0 0 15px 0;
}

.workflow-header p {
  font-size: 18px;
  margin: 0;
  opacity: 0.9;
}

.workflow-content {
  background-color: white;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0,0,0,0.1);
  overflow: hidden;
}

.workflow-content :deep(.el-tabs__header) {
  margin: 0;
  background-color: #f8f9fa;
}

.workflow-content :deep(.el-tabs__nav-wrap) {
  padding: 0 20px;
}

.workflow-content :deep(.el-tabs__item) {
  font-size: 16px;
  font-weight: 500;
  padding: 15px 25px;
}

.workflow-content :deep(.el-tabs__content) {
  padding: 30px;
}

.workflow-content :deep(.el-tab-pane) {
  min-height: 500px;
}

.no-application {
  padding: 50px 0;
  text-align: center;
}

@media (max-width: 768px) {
  .workflow-container {
    padding: 15px;
  }
  
  .workflow-header {
    padding: 20px;
    margin-bottom: 20px;
  }
  
  .workflow-header h2 {
    font-size: 24px;
  }
  
  .workflow-header p {
    font-size: 16px;
  }
  
  .workflow-content :deep(.el-tabs__content) {
    padding: 20px;
  }
  
  .workflow-content :deep(.el-tabs__item) {
    font-size: 14px;
    padding: 12px 20px;
  }
}
</style>
