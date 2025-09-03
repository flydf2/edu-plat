<template>
  <div class="simple-layout">
    <!-- 主内容区域 - 纯净无头无脚 -->
    <main class="content">
      <router-view />
    </main>
  </div>
</template>

<script setup>
// 简单布局组件 - 专为iframe嵌入设计
// 无头部、无脚部、无侧边栏，只保留核心内容区域
</script>


<style lang="scss" scoped>
.simple-layout {
  width: 100%;
  height: 100%;
  min-height: 100vh;
}

.content {
  width: 100%;
  height: 100%;
  min-height: 100vh;
  padding: 0;
  margin: 0;
  background-color: #fff;
  
  /* 确保内容区域完全占满父容器 */
  display: flex;
  flex-direction: column;
  
  /* 为iframe设计的样式 */
  box-sizing: border-box;
  
  /* 移除任何可能的默认样式 */
  border: none;
  outline: none;
}

/* 确保子组件也能正确继承样式 */
:deep(.workflow-container),
:deep(.workflow-step-container),
:deep(.task-detail-container) {
  padding: 20px;
  background-color: #fff;
}

/* 为特定iframe场景优化的样式 */
.content :deep(.page-header),
.content :deep(.breadcrumb-section) {
  display: none; /* 在简单布局中隐藏页面头部 */
}

/* 确保内容区域的滚动行为 */
.content {
  overflow-y: auto;
}

/* 移除任何可能的边距和填充 */
* {
  box-sizing: border-box;
}

/* 响应式设计 - 保持简洁 */
@media (max-width: 768px) {
  .content {
    padding: 10px;
  }
  
  .content :deep(.workflow-container),
  .content :deep(.workflow-step-container),
  .content :deep(.task-detail-container) {
    padding: 10px;
  }
}
</style>