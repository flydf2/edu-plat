# WorkFlowComponents 更新后 API 使用示例

## 概述

本文档提供了根据新的 workflow API 结构更新后的 WorkFlowComponents 基础展示组件的使用示例。新的 API 结构更加专注于任务管理和工作流程，移除了评价相关的功能，增加了工作安排和统计功能。

## 新的 API 结构变化

### 主要变化
1. **移除了评价系统**: 不再包含任务评价相关的 API
2. **简化了工作流程**: 从 8 个步骤简化为 6 个步骤
3. **增加了工作安排**: 新增工作安排管理功能
4. **优化了统计接口**: 重新设计了统计数据的获取方式

### 新的工作流程步骤
```typescript
export enum WorkflowStatus {
  BROWSE = 'browse',           // 浏览任务
  APPLY = 'apply',             // 申请任务
  WAITING = 'waiting',         // 等待回复
  CONFIRM = 'confirm',         // 确认合作
  WORKING = 'working',         // 开始工作
  COMPLETED = 'completed'      // 完成任务
}
```

## 组件使用示例

### 1. PageHeader 组件（更新后）

#### 基础用法
```vue
<template>
  <PageHeader
    title="任务全流程"
    subtitle="从浏览到完成，一站式任务管理体验"
    description="清晰了解每个环节，高效完成任务流程"
    :show-stats="true"
  />
</template>

<script setup lang="ts">
import { PageHeader } from '@/views/work/WorkFlowComponents';
</script>
```

#### 显示任务统计
```vue
<template>
  <PageHeader
    title="任务管理"
    subtitle="高效管理您的教学任务"
    :show-stats="true"
  />
</template>
```

**新的统计数据显示：**
- 总任务数
- 活跃任务数
- 今日新增任务数

### 2. ProcessOverview 组件（更新后）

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

**新的统计数据显示：**
- 进行中任务数
- 总收益
- 总工时

### 3. NotificationsSection 组件（更新后）

由于新的 API 中没有通知相关的接口，该组件现在使用模拟数据：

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
};
</script>
```

**模拟通知类型：**
- 任务申请状态更新
- 合作确认提醒
- 工作安排提醒

### 4. TaskEvaluation 组件（更新后）

现在改名为任务完成总结，显示工作安排和成就：

```vue
<template>
  <TaskEvaluation
    :task-id="123"
  />
</template>

<script setup lang="ts">
import { TaskEvaluation } from '@/views/work/WorkFlowComponents';
</script>
```

**新的功能：**
- 工作安排总结
- 工时统计
- 成就展示

## 新增组件

### WorkScheduleSummary 组件

显示工作安排的详细信息和统计：

```vue
<template>
  <WorkScheduleSummary
    :work-schedules="workSchedules"
    :total-hours="totalHours"
  />
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { WorkScheduleSummary } from '@/views/work/WorkFlowComponents';

const workSchedules = ref([
  {
    id: 1,
    task_id: 123,
    application_id: 456,
    date: '2024-12-30',
    start_time: '09:00',
    end_time: '11:00',
    duration: 2,
    status: 'completed',
    notes: '数学辅导课程'
  }
]);

const totalHours = ref(2);
</script>
```

## 完整的工作流程集成示例

```vue
<template>
  <div class="workflow-container">
    <!-- 页面头部 -->
    <PageHeader
      title="任务工作流程"
      subtitle="从申请到完成的完整流程"
      :show-stats="true"
    />
    
    <!-- 流程进度 -->
    <ProcessOverview
      :active-step="currentStep"
      :show-stats="true"
      :task-id="taskId"
    />
    
    <!-- 通知区域 -->
    <NotificationsSection
      :auto-refresh="true"
      :refresh-interval="30000"
    />
    
    <!-- 任务完成总结 -->
    <TaskEvaluation
      :task-id="taskId"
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
const currentStep = ref<WorkflowStatus>(WorkflowStatus.BROWSE);

onMounted(async () => {
  try {
    // 获取任务统计
    const statsResponse = await workflowAPI.getTaskStats();
    console.log('任务统计:', statsResponse.data);
    
    // 获取推荐任务
    const recommendedResponse = await workflowAPI.getRecommendedTasks({
      teacher_id: 1,
      subject: '数学',
      grade: '高中'
    });
    console.log('推荐任务:', recommendedResponse.data);
    
  } catch (error) {
    console.error('获取数据失败:', error);
  }
});
</script>
```

## 新的 API 数据流

### 1. 任务管理流程

```typescript
// 1. 获取任务统计
const stats = await workflowAPI.getTaskStats();

// 2. 获取推荐任务
const recommended = await workflowAPI.getRecommendedTasks({
  teacher_id: 1,
  subject: '数学',
  grade: '高中'
});

// 3. 筛选任务
const filtered = await workflowAPI.filterTasks({
  keyword: '数学',
  task_type: 'tutoring_request',
  page: 1,
  pageSize: 10
});

// 4. 提交申请
const application = await workflowAPI.submitApplication({
  task_id: 123,
  message: '我有丰富的教学经验',
  experience: '5年高中数学教学经验',
  plan: '每周2次，每次2小时',
  price_offer: '200',
  contact: '13800138000'
});

// 5. 获取申请状态
const status = await workflowAPI.getApplicationStatus(applicationId);

// 6. 确认合作
const cooperation = await workflowAPI.confirmCooperation({
  application_id: 456,
  start_date: '2024-01-01',
  end_date: '2024-06-30',
  class_time: '周六下午',
  frequency: '每周',
  duration: '2小时',
  location: '线上',
  final_price: '200',
  special_requirements: '无',
  agreement_accepted: true
});
```

### 2. 工作安排管理

```typescript
// 1. 获取工作安排
const schedule = await workflowAPI.getWorkSchedule({
  start_date: '2024-01-01',
  end_date: '2024-01-31'
});

// 2. 获取今日任务
const todayTasks = await workflowAPI.getTodayTasks();

// 3. 更新任务状态
const updatedSchedule = await workflowAPI.updateTaskStatus(
  scheduleId,
  'completed',
  '课程顺利完成，学生反馈良好'
);

// 4. 获取工作统计
const workStats = await workflowAPI.getWorkStats({
  start_date: '2024-01-01',
  end_date: '2024-01-31'
});
```

### 3. 任务收藏和分享

```typescript
// 1. 添加收藏任务
const favorite = await workflowAPI.addFavoriteTask(taskId);

// 2. 获取收藏任务
const favorites = await workflowAPI.getFavoriteTasks({
  page: 1,
  pageSize: 10
});

// 3. 移除收藏任务
await workflowAPI.removeFavoriteTask(taskId);

// 4. 分享任务
const share = await workflowAPI.shareTask(taskId, 'wechat');
```

## 错误处理示例

### API 错误处理
```typescript
const handleAPIError = (error: any) => {
  if (error.response?.status === 404) {
    ElMessage.warning('数据不存在');
  } else if (error.response?.status === 422) {
    ElMessage.error('数据验证失败，请检查输入');
  } else if (error.response?.status === 500) {
    ElMessage.error('服务器错误，请稍后重试');
  } else {
    ElMessage.error('操作失败，请重试');
  }
};

const submitApplication = async (data: any) => {
  try {
    const response = await workflowAPI.submitApplication(data);
    ElMessage.success('申请提交成功！');
    return response.data;
  } catch (error) {
    handleAPIError(error);
    throw error;
  }
};
```

## 性能优化建议

### 1. 数据缓存
```typescript
// 缓存任务统计数据
const cachedStats = ref(null);
const statsCacheTime = ref(0);
const CACHE_DURATION = 5 * 60 * 1000; // 5分钟

const getCachedTaskStats = async () => {
  const now = Date.now();
  if (cachedStats.value && (now - statsCacheTime.value) < CACHE_DURATION) {
    return cachedStats.value;
  }
  
  const stats = await workflowAPI.getTaskStats();
  cachedStats.value = stats.data;
  statsCacheTime.value = now;
  return stats.data;
};
```

### 2. 分页优化
```typescript
// 使用虚拟滚动处理大量数据
const handlePageChange = async (page: number) => {
  try {
    const response = await workflowAPI.filterTasks({
      page,
      pageSize: 20,
      // 其他筛选条件
    });
    
    // 更新数据
    taskList.value = response.data.list;
    total.value = response.data.total;
  } catch (error) {
    console.error('获取任务列表失败:', error);
  }
};
```

## 测试示例

### 单元测试
```typescript
import { mount } from '@vue/test-utils';
import { describe, it, expect, vi } from 'vitest';
import ProcessOverview from '@/views/work/WorkFlowComponents/ProcessOverview.vue';

describe('ProcessOverview', () => {
  it('should display correct workflow steps', () => {
    const wrapper = mount(ProcessOverview, {
      props: {
        activeStep: 'browse',
        showStats: true
      }
    });
    
    expect(wrapper.find('.process-header h3').text()).toBe('任务流程进度');
    expect(wrapper.findAll('.el-step')).toHaveLength(6);
  });
});
```

## 总结

更新后的 WorkFlowComponents 组件提供了：

1. **简化的流程**: 从 8 步简化为 6 步，更加清晰
2. **工作安排管理**: 新增工作安排总结和统计
3. **任务管理**: 完整的任务申请、筛选、收藏功能
4. **统计优化**: 重新设计的统计数据显示
5. **类型安全**: 完整的 TypeScript 类型定义

这些组件现在更加专注于任务管理的核心功能，提供了更好的用户体验和开发体验。
