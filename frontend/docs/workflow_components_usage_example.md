# WorkFlow组件使用示例

## 概述
本文档提供了WorkFlowComponents中四个交互表单组件的使用示例，包括如何集成到父组件中，如何处理事件和数据流。

## 组件集成示例

### 1. 父组件集成

```vue
<template>
  <div class="workflow-container">
    <el-tabs v-model="activeTab" @tab-change="handleTabChange">
      <el-tab-pane label="提交申请" name="submit">
        <SubmitApplication
          :selected-task="selectedTask"
          :submitting="submitting"
          @submit-application="handleSubmitApplication"
          @save-draft="handleSaveDraft"
          @go-back-to-detail="handleGoBackToDetail"
          @application-submitted="handleApplicationSubmitted"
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
          :application-id="currentApplicationId"
          :submitting="submitting"
          @confirm-cooperation="handleConfirmCooperation"
          @negotiate-terms="handleNegotiateTerms"
          @cooperation-confirmed="handleCooperationConfirmed"
        />
      </el-tab-pane>
      
      <el-tab-pane label="开始工作" name="working">
        <StartWorking
          :application-id="currentApplicationId"
          @open-course-record="handleOpenCourseRecord"
          @track-progress="handleTrackProgress"
          @open-chat="handleOpenChat"
          @manage-schedule="handleManageSchedule"
          @task-started="handleTaskStarted"
          @task-completed="handleTaskCompleted"
        />
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue';
import { ElMessage } from 'element-plus';
import SubmitApplication from './WorkFlowComponents/SubmitApplication.vue';
import WaitingResponse from './WorkFlowComponents/WaitingResponse.vue';
import ConfirmCooperation from './WorkFlowComponents/ConfirmCooperation.vue';
import StartWorking from './WorkFlowComponents/StartWorking.vue';

// 响应式数据
const activeTab = ref('submit');
const submitting = ref(false);
const selectedTask = ref({});
const currentApplicationId = ref(null);
const applicationSubmitTime = ref(new Date());

// 处理标签页切换
const handleTabChange = (tabName) => {
  console.log('切换到标签页:', tabName);
  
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
  }
};

// 提交申请处理
const handleSubmitApplication = async (data) => {
  try {
    submitting.value = true;
    
    // 调用API提交申请
    const response = await submitApplicationAPI(data);
    
    ElMessage.success('申请提交成功！');
    
    // 切换到等待回复标签页
    activeTab.value = 'waiting';
    
    // 更新申请ID和时间
    currentApplicationId.value = response.id;
    applicationSubmitTime.value = new Date();
    
  } catch (error) {
    console.error('提交申请失败:', error);
    ElMessage.error('提交申请失败，请重试');
  } finally {
    submitting.value = false;
  }
};

// 保存草稿处理
const handleSaveDraft = (draft) => {
  console.log('保存草稿:', draft);
  ElMessage.success('草稿保存成功！');
};

// 返回任务详情
const handleGoBackToDetail = () => {
  // 返回任务详情页面
  console.log('返回任务详情');
};

// 申请提交成功处理
const handleApplicationSubmitted = (response) => {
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
const handleViewApplicationDetail = (application) => {
  console.log('查看申请详情:', application);
  // 可以打开详情对话框或跳转到详情页面
};

// 取消申请
const handleCancelApplication = async (applicationId) => {
  try {
    // 调用API取消申请
    await cancelApplicationAPI(applicationId);
    
    ElMessage.success('申请已取消');
    
    // 刷新申请列表
    // 这里可以触发子组件刷新
    
  } catch (error) {
    console.error('取消申请失败:', error);
    ElMessage.error('取消申请失败，请重试');
  }
};

// 确认合作处理
const handleConfirmCooperation = async (data) => {
  try {
    submitting.value = true;
    
    // 调用API确认合作
    await confirmCooperationAPI(currentApplicationId.value, data);
    
    ElMessage.success('合作确认成功！');
    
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
const handleCooperationConfirmed = (data) => {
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
const handleTaskStarted = (task) => {
  console.log('任务开始:', task);
  ElMessage.success('课程已开始！');
};

// 任务完成处理
const handleTaskCompleted = (task) => {
  console.log('任务完成:', task);
  ElMessage.success('课程已完成！');
};

// 模拟API调用
const submitApplicationAPI = async (data) => {
  // 模拟API调用
  return new Promise((resolve) => {
    setTimeout(() => {
      resolve({ id: Date.now(), ...data });
    }, 1000);
  });
};

const cancelApplicationAPI = async (applicationId) => {
  // 模拟API调用
  return new Promise((resolve) => {
    setTimeout(() => {
      resolve({ success: true });
    }, 500);
  });
};

const confirmCooperationAPI = async (applicationId, data) => {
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
  padding: 20px;
  background-color: #f5f5f5;
  min-height: 100vh;
}

.el-tabs {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
}
</style>

## 2. 路由配置示例

```javascript
// router/index.js
import { createRouter, createWebHistory } from 'vue-router';

const routes = [
  {
    path: '/workflow',
    name: 'Workflow',
    component: () => import('@/views/work/WorkFlow.vue'),
    meta: {
      title: '工作流程',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  {
    path: '/workflow/:applicationId',
    name: 'WorkflowDetail',
    component: () => import('@/views/work/WorkFlow.vue'),
    props: true,
    meta: {
      title: '工作流程详情',
      requiresAuth: true,
      roles: ['teacher']
    }
  }
];

const router = createRouter({
  history: createWebHistory(),
  routes
});

export default router;
```

## 3. 状态管理示例

```javascript
// store/modules/workflow.js
import { defineStore } from 'pinia';
import { workflowAPI } from '@/api/workflow';

export const useWorkflowStore = defineStore('workflow', {
  state: () => ({
    currentApplication: null,
    applications: [],
    workSchedule: [],
    workProgress: null,
    loading: false,
    error: null
  }),

  getters: {
    currentApplicationId: (state) => state.currentApplication?.id,
    hasActiveApplication: (state) => !!state.currentApplication,
    applicationStats: (state) => {
      const stats = {
        total: state.applications.length,
        pending: 0,
        accepted: 0,
        rejected: 0,
        cancelled: 0
      };
      
      state.applications.forEach(app => {
        if (stats[app.status] !== undefined) {
          stats[app.status]++;
        }
      });
      
      return stats;
    }
  },

  actions: {
    // 获取申请列表
    async fetchApplications(params = {}) {
      try {
        this.loading = true;
        const response = await workflowAPI.getMyWorkflowApplications(params);
        this.applications = response.list;
        return response;
      } catch (error) {
        this.error = error.message;
        throw error;
      } finally {
        this.loading = false;
      }
    },

    // 提交申请
    async submitApplication(data) {
      try {
        this.loading = true;
        const response = await workflowAPI.submitApplication(data);
        
        // 添加到申请列表
        this.applications.unshift(response);
        
        return response;
      } catch (error) {
        this.error = error.message;
        throw error;
      } finally {
        this.loading = false;
      }
    },

    // 确认合作
    async confirmCooperation(applicationId, data) {
      try {
        this.loading = true;
        const response = await workflowAPI.confirmCooperation(applicationId, data);
        
        // 更新申请状态
        const application = this.applications.find(app => app.id === applicationId);
        if (application) {
          application.workflow_status = 'confirmed';
        }
        
        return response;
      } catch (error) {
        this.error = error.message;
        throw error;
      } finally {
        this.loading = false;
      }
    },

    // 获取工作安排
    async fetchWorkSchedule(applicationId, params = {}) {
      try {
        this.loading = true;
        const response = await workflowAPI.getWorkSchedule(applicationId, params);
        this.workSchedule = response.list;
        return response;
      } catch (error) {
        this.error = error.message;
        throw error;
      } finally {
        this.loading = false;
      }
    },

    // 获取工作进度
    async fetchWorkProgress(applicationId) {
      try {
        this.loading = true;
        const response = await workflowAPI.getWorkProgress(applicationId);
        this.workProgress = response;
        return response;
      } catch (error) {
        this.error = error.message;
        throw error;
      } finally {
        this.loading = false;
      }
    },

    // 设置当前申请
    setCurrentApplication(application) {
      this.currentApplication = application;
    },

    // 清除错误
    clearError() {
      this.error = null;
    }
  }
});
```

## 4. 使用注意事项

### 4.1 组件依赖
- 确保已安装Element Plus
- 确保已配置Vue 3 Composition API
- 确保已配置TypeScript（推荐）

### 4.2 数据流管理
- 父组件负责管理全局状态
- 子组件通过props接收数据
- 子组件通过emit发送事件
- 使用Pinia或Vuex管理复杂状态

### 4.3 错误处理
- 所有API调用都应该有错误处理
- 使用try-catch包装异步操作
- 提供用户友好的错误提示
- 记录错误日志用于调试

### 4.4 性能优化
- 使用v-if控制组件渲染
- 合理使用computed和watch
- 避免不必要的API调用
- 使用防抖处理搜索输入

### 4.5 移动端适配
- 所有组件都支持响应式设计
- 使用CSS Grid和Flexbox布局
- 提供触摸友好的交互
- 测试不同屏幕尺寸

## 5. 扩展功能建议

### 5.1 实时通知
- 集成WebSocket实现实时状态更新
- 支持推送通知
- 显示未读消息数量

### 5.2 离线支持
- 使用Service Worker缓存数据
- 支持离线表单填写
- 网络恢复后自动同步

### 5.3 数据导出
- 支持多种格式导出（Excel、PDF、CSV）
- 自定义导出字段
- 批量导出功能

### 5.4 多语言支持
- 使用vue-i18n实现国际化
- 支持中英文切换
- 动态加载语言包

### 5.5 主题切换
- 支持明暗主题切换
- 自定义主题色彩
- 跟随系统主题设置

## 总结

这四个WorkFlow组件提供了完整的任务工作流程管理功能，通过合理的组件设计和API集成，可以实现高效的工作流程管理。组件间通过清晰的事件接口进行通信，保持了良好的解耦性和可维护性。建议在实际使用时根据具体业务需求进行适当的定制和扩展。
