<template>
  <WorkLayout>
    <div class="workflow-container">
      <!-- 工作流导航组件 -->
      <WorkflowNavigation 
        ref="navigationRef"
        @step-change="handleStepChange"
      />

      <!-- 面包屑导航 -->
      <div v-if="!iframeState.shouldUseSimpleLayout" class="breadcrumb-section">
        <el-breadcrumb separator="/">
          <el-breadcrumb-item :to="createIframeLink('/')">首页</el-breadcrumb-item>
          <el-breadcrumb-item :to="createIframeLink('/tasks')">任务广场</el-breadcrumb-item>
          <el-breadcrumb-item>任务全流程</el-breadcrumb-item>
        </el-breadcrumb>
      </div>

      <!-- 页面标题 -->
      <div v-if="!iframeState.shouldUseSimpleLayout" class="hero-section">
        <div class="header-content">
          <h1 class="page-title">任务全流程</h1>
          <p class="page-subtitle">从浏览到完成，一站式任务管理体验</p>
          <div class="header-brief">清晰了解每个环节，高效完成任务流程</div>
        </div>
      </div>

      <!-- 流程步骤指示器 -->
      <div v-if="!iframeState.shouldUseSimpleLayout" class="process-overview">
        <el-steps :active="activeStep" finish-status="success" align-center size="large">
          <el-step title="浏览任务" description="发现机会" />
          <el-step title="筛选匹配" description="找到合适" />
          <el-step title="查看详情" description="了解要求" />
          <el-step title="提交申请" description="表达意向" />
          <el-step title="等待回复" description="耐心等待" />
          <el-step title="确认合作" description="达成协议" />
          <el-step title="开始工作" description="提供服务" />
          <el-step title="完成评价" description="收获反馈" />
        </el-steps>
      </div>

      <!-- iframe模式下的步骤标题 -->
      <div v-if="iframeState.shouldUseSimpleLayout" class="iframe-step-title">
        <h2>{{ currentStepInfo.title }}</h2>
        <p>{{ currentStepInfo.description }}</p>
      </div>

      <!-- 步骤标签页 -->
      <div class="steps-tabs">
        <el-tabs v-model="activeTab" type="border-card" class="workflow-steps-tabs" @tab-click="handleTabClick">
          <!-- 浏览任务标签页 -->
          <el-tab-pane label="浏览任务" name="browse">
            <div class="tab-content">
              <div class="content-header">
                <h3>📋 任务浏览</h3>
                <p>浏览任务广场，发现适合的教学机会</p>
              </div>
              
              <div class="iframe-container" :class="{ 'iframe-mode': iframeState.shouldUseSimpleLayout }">
                <iframe 
                  :src="getStepUrl('browse')" 
                  frameborder="0"
                  class="step-iframe"
                  @load="handleIframeLoad"
                ></iframe>
              </div>
            </div>
          </el-tab-pane>

          <!-- 筛选匹配标签页 -->
          <el-tab-pane label="筛选匹配" name="filter">
            <div class="tab-content">
              <div class="content-header">
                <h3>🔍 智能筛选</h3>
                <p>使用多种筛选条件，找到最适合的任务</p>
              </div>
              
              <div class="iframe-container" :class="{ 'iframe-mode': iframeState.shouldUseSimpleLayout }">
                <iframe 
                  :src="getStepUrl('filter')" 
                  frameborder="0"
                  class="step-iframe"
                  @load="handleIframeLoad"
                ></iframe>
              </div>
            </div>
          </el-tab-pane>

          <!-- 查看详情标签页 -->
          <el-tab-pane label="查看详情" name="detail">
            <div class="tab-content">
              <div class="content-header">
                <h3>📖 任务详情</h3>
                <p>仔细阅读任务要求，确保完全理解</p>
              </div>
              
              <div class="iframe-container" :class="{ 'iframe-mode': iframeState.shouldUseSimpleLayout }">
                <iframe 
                  :src="getStepUrl('detail')" 
                  frameborder="0"
                  class="step-iframe"
                  @load="handleIframeLoad"
                ></iframe>
              </div>
            </div>
          </el-tab-pane>

          <!-- 提交申请标签页 -->
          <el-tab-pane label="提交申请" name="apply">
            <div class="tab-content">
              <div class="content-header">
                <h3>📝 申请提交</h3>
                <p>填写申请信息，展示您的优势和诚意</p>
              </div>
              
              <div class="iframe-container" :class="{ 'iframe-mode': iframeState.shouldUseSimpleLayout }">
                <iframe 
                  :src="getStepUrl('apply')" 
                  frameborder="0"
                  class="step-iframe"
                  @load="handleIframeLoad"
                ></iframe>
              </div>
            </div>
          </el-tab-pane>

          <!-- 等待回复标签页 -->
          <el-tab-pane label="等待回复" name="waiting">
            <div class="tab-content">
              <div class="content-header">
                <h3>⏳ 等待回复</h3>
                <p>耐心等待任务发布者的回复和决定</p>
              </div>
              
              <div class="iframe-container" :class="{ 'iframe-mode': iframeState.shouldUseSimpleLayout }">
                <iframe 
                  :src="getStepUrl('waiting')" 
                  frameborder="0"
                  class="step-iframe"
                  @load="handleIframeLoad"
                ></iframe>
              </div>
            </div>
          </el-tab-pane>

          <!-- 确认合作标签页 -->
          <el-tab-pane label="确认合作" name="confirm">
            <div class="tab-content">
              <div class="content-header">
                <h3>🤝 合作确认</h3>
                <p>双方确认合作细节，达成最终协议</p>
              </div>
              
              <div class="iframe-container" :class="{ 'iframe-mode': iframeState.shouldUseSimpleLayout }">
                <iframe 
                  :src="getStepUrl('confirm')" 
                  frameborder="0"
                  class="step-iframe"
                  @load="handleIframeLoad"
                ></iframe>
              </div>
            </div>
          </el-tab-pane>

          <!-- 开始工作标签页 -->
          <el-tab-pane label="开始工作" name="working">
            <div class="tab-content">
              <div class="content-header">
                <h3>🚀 开始工作</h3>
                <p>按约定开始提供优质的教学服务</p>
              </div>
              
              <div class="iframe-container" :class="{ 'iframe-mode': iframeState.shouldUseSimpleLayout }">
                <iframe 
                  :src="getStepUrl('working')" 
                  frameborder="0"
                  class="step-iframe"
                  @load="handleIframeLoad"
                ></iframe>
              </div>
            </div>
          </el-tab-pane>

          <!-- 完成评价标签页 -->
          <el-tab-pane label="完成评价" name="evaluation">
            <div class="tab-content">
              <div class="content-header">
                <h3>⭐ 完成评价</h3>
                <p>任务完成后的评价和反馈</p>
              </div>
              
              <div class="iframe-container" :class="{ 'iframe-mode': iframeState.shouldUseSimpleLayout }">
                <iframe 
                  :src="getStepUrl('evaluation')" 
                  frameborder="0"
                  class="step-iframe"
                  @load="handleIframeLoad"
                ></iframe>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>

      <!-- 流程导航控制 -->
      <div v-if="!iframeState.shouldUseSimpleLayout" class="flow-navigation">
        <div class="nav-buttons">
          <el-button 
            :disabled="activeStep <= 1" 
            @click="goToPreviousStep"
            icon="ArrowLeft"
          >
            上一步
          </el-button>
          
          <el-button 
            type="primary"
            :disabled="activeStep >= 8" 
            @click="goToNextStep"
            icon="ArrowRight"
          >
            下一步
          </el-button>
        </div>
        
        <div class="step-progress">
          <span class="current-step">第 {{ activeStep }} 步</span>
          <span class="total-steps">共 8 步</span>
          <el-progress 
            :percentage="(activeStep / 8) * 100" 
            :stroke-width="8"
            color="#409eff"
          />
        </div>
      </div>

      <!-- 快速跳转 -->
      <div v-if="!iframeState.shouldUseSimpleLayout" class="quick-navigation">
        <h4>快速跳转</h4>
        <div class="quick-links">
          <el-button 
            v-for="(step, index) in workflowSteps" 
            :key="step.name"
            :type="activeStep === index + 1 ? 'primary' : 'default'"
            size="small"
            @click="jumpToStep(index + 1)"
          >
            {{ step.title }}
          </el-button>
        </div>
      </div>
    </div>
  </WorkLayout>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue';
import { useRoute } from 'vue-router';
import { ElMessage } from 'element-plus';
import WorkflowNavigation from '@/components/Common/WorkflowNavigation.vue';
import WorkLayout from '@/components/WorkLayout.vue';

// 路由相关
const route = useRoute();

// 当前激活的标签页和步骤
const activeTab = ref('browse');
const activeStep = ref(1);

// 导航组件引用
const navigationRef = ref();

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

// 步骤URL映射
const stepUrls = {
  browse: '/workflow/browse',
  filter: '/workflow/filter', 
  detail: '/workflow/detail',
  apply: '/workflow/apply',
  waiting: '/workflow/waiting',
  confirm: '/workflow/confirm',
  working: '/workflow/working',
  evaluation: '/workflow/evaluation'
};

// 获取当前iframe模式状态
const isIframeMode = computed(() => {
  return route.query.iframe === 'Simple'
});

// 检测是否在iframe中运行
const isInIframe = computed(() => {
  return window !== window.top;
});

// 综合iframe状态
const iframeState = computed(() => ({
  isIframeMode: isIframeMode.value,
  isInIframe: isInIframe.value,
  shouldUseSimpleLayout: isIframeMode.value || isInIframe.value
}));

// 计算属性：当前步骤信息
const currentStepInfo = computed(() => {
  return workflowSteps[activeStep.value - 1];
});

// 获取步骤URL
const getStepUrl = (stepName) => {
  // 这里可以根据实际需求返回不同的URL
  // 可以是内部路由、外部链接或静态页面
  const baseUrl = window.location.origin;
  
  // 如果当前页面在iframe模式下，为步骤URL添加iframe参数
  if (isIframeMode.value) {
    return `${baseUrl}${stepUrls[stepName]}?iframe=Simple`;
  } else {
    return `${baseUrl}${stepUrls[stepName]}`;
  }
};

// 工具函数：为URL添加iframe参数
const addIframeParam = (url) => {
  if (isIframeMode.value) {
    const separator = url.includes('?') ? '&' : '?';
    return `${url}${separator}iframe=Simple`;
  }
  return url;
};

// 工具函数：生成带有iframe参数的内部链接
const createIframeLink = (path) => {
  if (isIframeMode.value) {
    return { path, query: { iframe: 'Simple' } };
  }
  return { path };
};

// 处理标签页点击
const handleTabClick = (tab) => {
  const stepIndex = workflowSteps.findIndex(step => step.name === tab.name);
  if (stepIndex !== -1) {
    activeStep.value = stepIndex + 1;
    // 同步导航组件的步骤
    if (navigationRef.value) {
      navigationRef.value.setCurrentStep(activeStep.value);
    }
  }
};

// 处理iframe加载完成
const handleIframeLoad = (event) => {
  console.log('Iframe loaded:', event.target.src);
  // 可以在这里添加iframe加载完成后的逻辑
};

// 处理步骤变化事件
const handleStepChange = (stepNumber) => {
  activeStep.value = stepNumber;
  const stepName = workflowSteps[stepNumber - 1].name;
  activeTab.value = stepName;
  
  // 滚动到页面顶部
  window.scrollTo({ top: 0, behavior: 'smooth' });
  
  ElMessage.success(`已跳转到第 ${stepNumber} 步：${workflowSteps[stepNumber - 1].title}`);
};

// 跳转到指定步骤
const jumpToStep = (stepNumber) => {
  if (stepNumber >= 1 && stepNumber <= 8) {
    activeStep.value = stepNumber;
    const stepName = workflowSteps[stepNumber - 1].name;
    activeTab.value = stepName;
    
    // 同步导航组件的步骤
    if (navigationRef.value) {
      navigationRef.value.setCurrentStep(activeStep.value);
    }
    
    // 滚动到页面顶部
    window.scrollTo({ top: 0, behavior: 'smooth' });
    
    ElMessage.success(`已跳转到第 ${stepNumber} 步：${workflowSteps[stepNumber - 1].title}`);
  }
};

// 上一步
const goToPreviousStep = () => {
  if (activeStep.value > 1) {
    activeStep.value--;
    const stepName = workflowSteps[activeStep.value - 1].name;
    activeTab.value = stepName;
    
    // 同步导航组件的步骤
    if (navigationRef.value) {
      navigationRef.value.setCurrentStep(activeStep.value);
    }
    
    ElMessage.info(`当前步骤：${workflowSteps[activeStep.value - 1].title}`);
  }
};

// 下一步
const goToNextStep = () => {
  if (activeStep.value < 8) {
    activeStep.value++;
    const stepName = workflowSteps[activeStep.value - 1].name;
    activeTab.value = stepName;
    
    // 同步导航组件的步骤
    if (navigationRef.value) {
      navigationRef.value.setCurrentStep(activeStep.value);
    }
    
    ElMessage.success(`已进入第 ${activeStep.value} 步：${workflowSteps[activeStep.value - 1].title}`);
  }
};

// 监听标签页变化，更新步骤
const updateStep = (tabName) => {
  const stepMap = {
    'browse': 1,
    'filter': 2,
    'detail': 3,
    'apply': 4,
    'waiting': 5,
    'confirm': 6,
    'working': 7,
    'evaluation': 8
  };
  activeStep.value = stepMap[tabName] || 1;
};

// 监听标签页变化
watch(activeTab, (newTab) => {
  updateStep(newTab);
  // 同步导航组件的步骤
  if (navigationRef.value) {
    navigationRef.value.setCurrentStep(activeStep.value);
  }
});

// 监听步骤变化，同步标签页
watch(activeStep, (newStep) => {
  const stepName = workflowSteps[newStep - 1].name;
  activeTab.value = stepName;
});

onMounted(async () => {
  // 初始化：设置默认步骤
  activeStep.value = 1;
  activeTab.value = 'browse';
  
  // 可以在这里加载用户进度信息
  loadUserProgress();
});

// 加载用户进度
const loadUserProgress = () => {
  // 从本地存储或API获取用户当前进度
  const savedProgress = localStorage.getItem('workflow_progress');
  if (savedProgress) {
    try {
      const progress = JSON.parse(savedProgress);
      if (progress.currentStep && progress.currentStep >= 1 && progress.currentStep <= 8) {
        activeStep.value = progress.currentStep;
        const stepName = workflowSteps[progress.currentStep - 1].name;
        activeTab.value = stepName;
        
        // 同步导航组件的步骤
        if (navigationRef.value) {
          navigationRef.value.setCurrentStep(activeStep.value);
        }
        
        ElMessage.info(`欢迎回来！您上次停留在第 ${progress.currentStep} 步`);
      }
    } catch (error) {
      console.error('加载用户进度失败:', error);
    }
  }
};

// 保存用户进度
const saveUserProgress = () => {
  const progress = {
    currentStep: activeStep.value,
    lastUpdated: new Date().toISOString()
  };
  localStorage.setItem('workflow_progress', JSON.stringify(progress));
};

// 监听步骤变化，自动保存进度
watch(activeStep, () => {
  saveUserProgress();
});
</script>

<style scoped>
.workflow-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.breadcrumb-section {
  margin-bottom: 20px;
  padding: 15px 0;
  border-bottom: 1px solid #f0f0f0;
}

.hero-section {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 60px 20px;
  border-radius: 12px;
  margin-bottom: 30px;
  color: white;
  text-align: center;
  position: relative;
  overflow: hidden;
}

.hero-section::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: radial-gradient(circle at 25% 25%, rgba(255,255,255,0.15) 0%, transparent 50%);
  z-index: 1;
}

.header-content {
  position: relative;
  z-index: 2;
}

.page-title {
  font-size: 42px;
  font-weight: bold;
  margin-bottom: 15px;
  text-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.page-subtitle {
  font-size: 20px;
  color: rgba(255, 255, 255, 0.9);
  margin-bottom: 10px;
}

.header-brief {
  font-size: 16px;
  color: rgba(255, 255, 255, 0.8);
  margin-top: 5px;
  font-weight: 500;
}

.process-overview {
  background-color: #f8f9fa;
  padding: 30px;
  border-radius: 12px;
  margin-bottom: 30px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}

.steps-tabs {
  background-color: white;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
  overflow: hidden;
  margin-bottom: 30px;
}

.workflow-steps-tabs {
  border: none;
}

.tab-content {
  padding: 20px;
}

.content-header {
  text-align: center;
  margin-bottom: 20px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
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

.iframe-container {
  position: relative;
  width: 100%;
  height: 600px;
  border: 1px solid #e9ecef;
  border-radius: 8px;
  overflow: hidden;
  background-color: #f8f9fa;
  
  /* iframe模式下的高度调整 */
  &.iframe-mode {
    height: 80vh;
    min-height: 500px;
  }
}

/* iframe模式下的样式调整 */
.iframe-container.iframe-mode {
  height: 800px;
  border: none;
  border-radius: 0;
  background-color: transparent;
}

.step-iframe {
  width: 100%;
  height: 100%;
  border: none;
  background-color: white;
}

.flow-navigation {
  background-color: #f8f9fa;
  padding: 25px;
  border-radius: 12px;
  margin-bottom: 30px;
  text-align: center;
}

.nav-buttons {
  display: flex;
  justify-content: center;
  gap: 20px;
  margin-bottom: 20px;
}

.step-progress {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}

.current-step {
  font-size: 18px;
  font-weight: bold;
  color: #409eff;
}

.total-steps {
  font-size: 14px;
  color: #666;
}

.quick-navigation {
  background-color: #f8f9fa;
  padding: 25px;
  border-radius: 12px;
  text-align: center;
}

.quick-navigation h4 {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.quick-links {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 10px;
}

/* iframe模式下的步骤标题样式 */
.iframe-step-title {
  text-align: center;
  padding: 20px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border-radius: 8px;
  margin-bottom: 20px;
  
  h2 {
    font-size: 28px;
    font-weight: bold;
    margin-bottom: 8px;
    text-shadow: 0 2px 4px rgba(0,0,0,0.1);
  }
  
  p {
    font-size: 16px;
    color: rgba(255, 255, 255, 0.9);
    margin: 0;
  }
}

/* 响应式设计 */
@media (max-width: 768px) {
  .hero-section {
    padding: 40px 20px;
  }
  
  .page-title {
    font-size: 32px;
  }
  
  .process-overview {
    padding: 20px;
  }
  
  .tab-content {
    padding: 15px;
  }
  
  .iframe-container {
    height: 400px;
    
    &.iframe-mode {
      height: 70vh;
      min-height: 400px;
    }
  }
  
  .nav-buttons {
    flex-direction: column;
    gap: 15px;
  }
  
  .quick-links {
    flex-direction: column;
    align-items: center;
  }
  
  .iframe-step-title {
    padding: 15px;
    
    h2 {
      font-size: 24px;
    }
    
    p {
      font-size: 14px;
    }
  }
}

/* 加载状态样式 */
.iframe-container::before {
  content: '加载中...';
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  color: #999;
  font-size: 16px;
  z-index: 1;
}

.iframe-container.loaded::before {
  display: none;
}

/* 步骤指示器样式优化 */
:deep(.el-steps) {
  margin-bottom: 0;
}

:deep(.el-step__title) {
  font-size: 16px;
  font-weight: 600;
}

:deep(.el-step__description) {
  font-size: 14px;
  color: #666;
}

/* 标签页样式优化 */
:deep(.el-tabs__header) {
  margin-bottom: 0;
  background-color: #f8f9fa;
}

:deep(.el-tabs__nav-wrap) {
  padding: 0 20px;
}

:deep(.el-tabs__item) {
  font-size: 16px;
  font-weight: 500;
  padding: 15px 20px;
}

:deep(.el-tabs__item.is-active) {
  color: #409eff;
  font-weight: 600;
}

/* iframe模式下隐藏标签页头部 */
.iframe-mode :deep(.el-tabs__header) {
  display: none;
}

/* iframe模式下调整标签页内容样式 */
.iframe-mode :deep(.el-tabs__content) {
  padding: 0;
}

.iframe-mode .tab-content {
  padding: 0;
}

.iframe-mode .content-header {
  display: none;
}
</style>
