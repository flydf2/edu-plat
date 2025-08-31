# WorkFlowComponents API 使用示例

## 概述

本文档提供了 WorkFlowComponents 基础展示组件的实际 API 使用示例，包括如何集成真实的后端 API 和数据流。

## 组件使用示例

### 1. PageHeader 组件

#### 基础用法
```vue
<template>
  <PageHeader
    title="任务全流程"
    subtitle="从浏览到完成，一站式任务管理体验"
    description="清晰了解每个环节，高效完成任务流程"
    :show-stats="true"
    task-type="tutoring_request"
  />
</template>

<script setup lang="ts">
import { PageHeader } from '@/views/work/WorkFlowComponents';
</script>
```

#### 自定义面包屑
```vue
<template>
  <PageHeader
    title="任务详情"
    subtitle="查看任务详细信息"
    :breadcrumb-items="[
      { title: '首页', path: '/' },
      { title: '任务广场', path: '/tasks' },
      { title: '任务详情' }
    ]"
    :show-stats="false"
  />
</template>
```

### 2. ProcessOverview 组件

#### 基础用法
```vue
<template>
  <ProcessOverview
    :active-step="currentWorkflowStep"
    :show-stats="true"
    :task-id="taskId"
  />
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { ProcessOverview, WorkflowStatus } from '@/views/work/WorkFlowComponents';

const currentWorkflowStep = ref<WorkflowStatus>(WorkflowStatus.BROWSE);
const taskId = ref(123);

onMounted(() => {
  // 根据实际业务逻辑设置当前步骤
  currentWorkflowStep.value = WorkflowStatus.APPLY;
});
</script>
```

#### 动态步骤更新
```vue
<template>
  <ProcessOverview
    :active-step="workflowData.current_step"
    :show-stats="true"
    :task-id="workflowData.task_id"
  />
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { ProcessOverview, workflowAPI } from '@/views/work/WorkFlowComponents';

const workflowData = ref({
  task_id: 123,
  current_step: 'browse'
});

const updateWorkflowStep = async (newStep: string) => {
  try {
    await workflowAPI.updateWorkflowStep(workflowData.value.task_id, newStep);
    workflowData.value.current_step = newStep;
  } catch (error) {
    console.error('更新工作流程步骤失败:', error);
  }
};

onMounted(async () => {
  try {
    const response = await workflowAPI.getTaskWorkflow(workflowData.value.task_id);
    workflowData.value = response.data;
  } catch (error) {
    console.error('获取工作流程数据失败:', error);
  }
});
</script>
```

### 3. NotificationsSection 组件

#### 基础用法
```vue
<template>
  <NotificationsSection
    :auto-refresh="true"
    :refresh-interval="60000"
    @remove="handleNotificationRemove"
  />
</template>

<script setup lang="ts">
import { NotificationsSection } from '@/views/work/WorkFlowComponents';

const handleNotificationRemove = (notificationId: string | number) => {
  console.log('删除通知:', notificationId);
  // 处理通知删除逻辑
};
</script>
```

#### 自定义通知数据
```vue
<template>
  <NotificationsSection
    :notifications="customNotifications"
    :auto-refresh="false"
    @remove="handleNotificationRemove"
  />
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { NotificationsSection } from '@/views/work/WorkFlowComponents';

const customNotifications = ref([
  {
    id: 1,
    title: '任务申请已提交',
    message: '您的任务申请已成功提交，请等待回复。',
    type: 'success',
    is_read: false,
    created_at: new Date().toISOString(),
    related_task_id: 123
  }
]);

const handleNotificationRemove = (notificationId: string | number) => {
  customNotifications.value = customNotifications.value.filter(
    n => n.id !== notificationId
  );
};
</script>
```

### 4. TaskEvaluation 组件

#### 基础用法
```vue
<template>
  <TaskEvaluation
    :task-id="123"
    @submit-evaluation="handleSubmitEvaluation"
    @save-evaluation-draft="handleSaveDraft"
  />
</template>

<script setup lang="ts">
import { TaskEvaluation } from '@/views/work/WorkFlowComponents';

const handleSubmitEvaluation = (evaluationData: any) => {
  console.log('评价提交:', evaluationData);
  // 处理评价提交逻辑
};

const handleSaveDraft = (draftData: any) => {
  console.log('草稿保存:', draftData);
  // 处理草稿保存逻辑
};
</script>
```

#### 完整的工作流程集成
```vue
<template>
  <div class="workflow-container">
    <!-- 页面头部 -->
    <PageHeader
      title="任务评价"
      subtitle="完成任务的最后一步"
      :show-stats="true"
      task-type="tutoring_request"
    />
    
    <!-- 流程进度 -->
    <ProcessOverview
      :active-step="WorkflowStatus.EVALUATION"
      :show-stats="true"
      :task-id="taskId"
    />
    
    <!-- 通知区域 -->
    <NotificationsSection
      :auto-refresh="true"
      :refresh-interval="30000"
    />
    
    <!-- 任务评价 -->
    <TaskEvaluation
      :task-id="taskId"
      @submit-evaluation="handleSubmitEvaluation"
      @save-evaluation-draft="handleSaveDraft"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { 
  PageHeader, 
  ProcessOverview, 
  NotificationsSection, 
  TaskEvaluation,
  WorkflowStatus,
  workflowAPI 
} from '@/views/work/WorkFlowComponents';

const taskId = ref(123);

const handleSubmitEvaluation = async (evaluationData: any) => {
  try {
    // 更新工作流程步骤
    await workflowAPI.updateWorkflowStep(taskId.value, WorkflowStatus.EVALUATION);
    
    // 显示成功消息
    ElMessage.success('评价提交成功！');
    
    // 跳转到下一个页面或刷新数据
    // ...
  } catch (error) {
    console.error('评价提交失败:', error);
    ElMessage.error('评价提交失败，请重试！');
  }
};

const handleSaveDraft = (draftData: any) => {
  ElMessage.success('草稿保存成功！');
};

onMounted(async () => {
  try {
    // 获取工作流程统计
    const statsResponse = await workflowAPI.getWorkflowStats();
    console.log('工作流程统计:', statsResponse.data);
  } catch (error) {
    console.error('获取统计信息失败:', error);
  }
});
</script>
```

## API 数据流

### 1. 数据获取流程

```typescript
// 1. 获取工作流程统计
const stats = await workflowAPI.getWorkflowStats({
  task_type: 'tutoring_request'
});

// 2. 获取工作流程步骤
const steps = await workflowAPI.getWorkflowSteps();

// 3. 获取任务工作流程状态
const workflow = await workflowAPI.getTaskWorkflow(taskId);

// 4. 获取任务完成状态
const completion = await workflowAPI.getTaskCompletionStatus(taskId);

// 5. 获取任务成就
const achievements = await workflowAPI.getTaskAchievements(taskId);

// 6. 获取工作流程通知
const notifications = await workflowAPI.getWorkflowNotifications({
  page: 1,
  pageSize: 10
});
```

### 2. 数据更新流程

```typescript
// 1. 更新工作流程步骤
await workflowAPI.updateWorkflowStep(taskId, WorkflowStatus.EVALUATION);

// 2. 创建任务评价
await workflowAPI.createTaskEvaluation({
  task_id: taskId,
  overall_rating: 5,
  teaching_quality: 5,
  communication: 5,
  punctuality: 5,
  comment: '很好的教学体验',
  suggestions: '希望继续保持'
});

// 3. 更新任务评价
await workflowAPI.updateTaskEvaluation(evaluationId, {
  comment: '更新后的评价内容'
});

// 4. 标记通知为已读
await workflowAPI.markNotificationRead(notificationId);

// 5. 删除通知
await workflowAPI.deleteNotification(notificationId);
```

## 错误处理

### 1. API 错误处理
```typescript
const fetchData = async () => {
  try {
    const response = await workflowAPI.getWorkflowStats();
    return response.data;
  } catch (error: any) {
    if (error.response?.status === 404) {
      ElMessage.warning('数据不存在');
    } else if (error.response?.status === 500) {
      ElMessage.error('服务器错误，请稍后重试');
    } else {
      ElMessage.error('获取数据失败，请检查网络连接');
    }
    return null;
  }
};
```

### 2. 网络错误处理
```typescript
const handleNetworkError = (error: any) => {
  if (!navigator.onLine) {
    ElMessage.error('网络连接已断开，请检查网络设置');
  } else if (error.code === 'ECONNABORTED') {
    ElMessage.error('请求超时，请重试');
  } else {
    ElMessage.error('网络错误，请重试');
  }
};
```

## 性能优化

### 1. 数据缓存
```typescript
// 使用 Vue 的 ref 缓存数据
const cachedStats = ref(null);
const statsCacheTime = ref(0);
const CACHE_DURATION = 5 * 60 * 1000; // 5分钟

const getCachedStats = async () => {
  const now = Date.now();
  if (cachedStats.value && (now - statsCacheTime.value) < CACHE_DURATION) {
    return cachedStats.value;
  }
  
  const stats = await workflowAPI.getWorkflowStats();
  cachedStats.value = stats.data;
  statsCacheTime.value = now;
  return stats.data;
};
```

### 2. 防抖处理
```typescript
import { debounce } from 'lodash-es';

const debouncedFetch = debounce(async (params: any) => {
  await workflowAPI.getWorkflowNotifications(params);
}, 300);
```

### 3. 虚拟滚动（大量数据）
```vue
<template>
  <el-virtual-list
    :items="notifications"
    :item-size="80"
    height="400"
  >
    <template #default="{ item }">
      <NotificationItem :notification="item" />
    </template>
  </el-virtual-list>
</template>
```

## 测试

### 1. 单元测试
```typescript
import { mount } from '@vue/test-utils';
import { describe, it, expect, vi } from 'vitest';
import PageHeader from '@/views/work/WorkFlowComponents/PageHeader.vue';

describe('PageHeader', () => {
  it('should render with props', () => {
    const wrapper = mount(PageHeader, {
      props: {
        title: '测试标题',
        subtitle: '测试副标题',
        showStats: true
      }
    });
    
    expect(wrapper.find('.page-title').text()).toBe('测试标题');
    expect(wrapper.find('.page-subtitle').text()).toBe('测试副标题');
  });
});
```

### 2. 集成测试
```typescript
import { mount } from '@vue/test-utils';
import { describe, it, expect, vi } from 'vitest';
import TaskEvaluation from '@/views/work/WorkFlowComponents/TaskEvaluation.vue';

// Mock API
vi.mock('@/api/workflow', () => ({
  workflowAPI: {
    getTaskCompletionStatus: vi.fn(),
    getTaskAchievements: vi.fn(),
    getTaskEvaluation: vi.fn()
  }
}));

describe('TaskEvaluation Integration', () => {
  it('should fetch data on mount', async () => {
    const wrapper = mount(TaskEvaluation, {
      props: { taskId: 123 }
    });
    
    await wrapper.vm.$nextTick();
    
    // 验证 API 调用
    expect(workflowAPI.getTaskCompletionStatus).toHaveBeenCalledWith(123);
  });
});
```

## 总结

通过以上示例，您可以看到 WorkFlowComponents 组件如何与实际的 API 服务集成。这些组件提供了：

1. **类型安全**: 完整的 TypeScript 类型定义
2. **API 集成**: 与后端服务的无缝集成
3. **错误处理**: 完善的错误处理和用户反馈
4. **性能优化**: 数据缓存和防抖处理
5. **可测试性**: 易于进行单元测试和集成测试

使用这些组件可以快速构建功能完整的工作流程管理界面，同时保持良好的代码质量和用户体验。
