<template>
  <div class="workflow-navigation">
    <!-- 主导航菜单 -->
    <div class="main-navigation">
      <el-menu 
        :default-active="activeIndex" 
        mode="horizontal" 
        @select="handleMenuSelect"
        class="workflow-menu"
      >
        <el-menu-item index="workflow">
          <el-icon><Document /></el-icon>
          <span>任务全流程</span>
        </el-menu-item>
        <el-menu-item index="workflow-iframe">
          <el-icon><Monitor /></el-icon>
          <span>流程管理</span>
        </el-menu-item>
        <el-menu-item index="tasks">
          <el-icon><List /></el-icon>
          <span>任务广场</span>
        </el-menu-item>
        <el-menu-item index="teacher-workflow">
          <el-icon><User /></el-icon>
          <span>教学流程</span>
        </el-menu-item>
      </el-menu>
    </div>

    <!-- 步骤导航 -->
    <div class="step-navigation">
      <el-steps :active="currentStep" finish-status="success" align-center size="small">
        <el-step 
          v-for="(step, index) in workflowSteps" 
          :key="step.name"
          :title="step.title" 
          :description="step.description"
          @click="goToStep(index + 1)"
          class="clickable-step"
        />
      </el-steps>
    </div>

    <!-- 快速操作 -->
    <div class="quick-actions">
      <el-button-group>
        <el-button 
          :disabled="currentStep <= 1" 
          @click="goToPreviousStep"
          icon="ArrowLeft"
          size="small"
        >
          上一步
        </el-button>
        <el-button 
          type="primary" 
          :disabled="currentStep >= 8" 
          @click="goToNextStep"
          icon="ArrowRight"
          size="small"
        >
          下一步
        </el-button>
      </el-button-group>
      
      <el-button 
        type="success" 
        @click="goToHome"
        icon="House"
        size="small"
      >
        返回首页
      </el-button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { Document, Monitor, List, User, ArrowLeft, ArrowRight, House } from '@element-plus/icons-vue';

// 路由相关
const router = useRouter();
const route = useRoute();

// 当前激活的菜单项
const activeIndex = ref('workflow-iframe');

// 当前步骤
const currentStep = ref(1);

// 工作流步骤配置
const workflowSteps = [
  { name: 'browse', title: '浏览任务', description: '发现机会' },
  { name: 'filter', title: '筛选匹配', description: '找到合适' },
  { name: 'detail', title: '查看详情', description: '了解要求' },
  { name: 'apply', title: '提交申请', description: '表达意向' },
  { name: 'waiting', title: '等待回复', description: '耐心等待' },
  { name: 'confirm', title: '确认合作', description: '达成协议' },
  { name: 'working', title: '开始工作', description: '提供服务' },
  { name: 'evaluation', title: '完成评价', description: '收获反馈' }
];

// 计算属性：当前步骤信息
const currentStepInfo = computed(() => {
  return workflowSteps[currentStep.value - 1];
});

// 处理菜单选择
const handleMenuSelect = (index) => {
  // 检查当前是否在iframe模式下
  const isIframeMode = route.query.iframe === 'Simple'
  
  switch (index) {
    case 'workflow':
      if (isIframeMode) {
        router.push({ path: '/workflow', query: { iframe: 'Simple' } });
      } else {
        router.push('/workflow');
      }
      break;
    case 'workflow-iframe':
      if (isIframeMode) {
        router.push({ path: '/workflow-iframe', query: { iframe: 'Simple' } });
      } else {
        router.push('/workflow-iframe');
      }
      break;
    case 'tasks':
      if (isIframeMode) {
        router.push({ path: '/tasks', query: { iframe: 'Simple' } });
      } else {
        router.push('/tasks');
      }
      break;
    case 'teacher-workflow':
      if (isIframeMode) {
        router.push({ path: '/teacher-workflow', query: { iframe: 'Simple' } });
      } else {
        router.push('/teacher-workflow');
      }
      break;
  }
};

// 跳转到指定步骤
const goToStep = (stepNumber) => {
  if (stepNumber >= 1 && stepNumber <= 8) {
    currentStep.value = stepNumber;
    // 这里可以触发父组件的事件
    emit('step-change', stepNumber);
  }
};

// 上一步
const goToPreviousStep = () => {
  if (currentStep.value > 1) {
    currentStep.value--;
    emit('step-change', currentStep.value);
  }
};

// 下一步
const goToNextStep = () => {
  if (currentStep.value < 8) {
    currentStep.value++;
    emit('step-change', currentStep.value);
  }
};

// 返回首页
const goToHome = () => {
  // 检查当前是否在iframe模式下
  const isIframeMode = route.query.iframe === 'Simple'
  
  if (isIframeMode) {
    router.push({ path: '/', query: { iframe: 'Simple' } });
  } else {
    router.push('/');
  }
};

// 暴露方法给父组件
defineExpose({
  setCurrentStep: (step) => {
    currentStep.value = step;
  },
  getCurrentStep: () => currentStep.value
});

// 定义事件
const emit = defineEmits(['step-change']);

// 监听路由变化，更新当前菜单项
const updateActiveMenu = () => {
  const path = route.path;
  if (path.includes('/workflow-iframe')) {
    activeIndex.value = 'workflow-iframe';
  } else if (path.includes('/workflow')) {
    activeIndex.value = 'workflow';
  } else if (path.includes('/tasks')) {
    activeIndex.value = 'tasks';
  } else if (path.includes('/teacher-workflow')) {
    activeIndex.value = 'teacher-workflow';
  }
};

// 组件挂载时更新菜单状态
import { onMounted, watch } from 'vue';

onMounted(() => {
  updateActiveMenu();
});

// 监听路由变化
watch(() => route.path, () => {
  updateActiveMenu();
});
</script>

<style scoped>
.workflow-navigation {
  background-color: white;
  border-bottom: 1px solid #e9ecef;
  padding: 0 20px;
  position: sticky;
  top: 0;
  z-index: 100;
}

.main-navigation {
  border-bottom: 1px solid #f0f0f0;
}

.workflow-menu {
  border: none;
  background-color: transparent;
}

.workflow-menu .el-menu-item {
  height: 50px;
  line-height: 50px;
  font-size: 14px;
  font-weight: 500;
}

.workflow-menu .el-menu-item:hover {
  background-color: #f5f7fa;
}

.workflow-menu .el-menu-item.is-active {
  color: #409eff;
  border-bottom-color: #409eff;
}

.step-navigation {
  padding: 20px 0;
  background-color: #f8f9fa;
}

.clickable-step {
  cursor: pointer;
}

.clickable-step:hover {
  color: #409eff;
}

.quick-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 0;
  background-color: white;
}

.quick-actions .el-button-group {
  margin-right: 20px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .workflow-navigation {
    padding: 0 10px;
  }
  
  .workflow-menu .el-menu-item {
    padding: 0 10px;
    font-size: 12px;
  }
  
  .step-navigation {
    padding: 15px 0;
  }
  
  .quick-actions {
    flex-direction: column;
    gap: 15px;
    align-items: stretch;
  }
  
  .quick-actions .el-button-group {
    margin-right: 0;
    justify-content: center;
  }
}

/* 步骤指示器样式优化 */
:deep(.el-steps) {
  margin-bottom: 0;
}

:deep(.el-step__title) {
  font-size: 14px;
  font-weight: 500;
}

:deep(.el-step__description) {
  font-size: 12px;
  color: #666;
}

:deep(.el-step__head) {
  cursor: pointer;
}

:deep(.el-step__head:hover) {
  color: #409eff;
}
</style>
