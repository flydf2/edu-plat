<template>
  <div class="work-layout">
    <!-- 左侧导航 -->
    <WorkNavigation />
    
    <!-- 主要内容区域 -->
    <div class="work-content">
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
import WorkNavigation from './WorkNavigation.vue'
</script>

<style scoped>
.work-layout {
  min-height: 100vh;
  position: relative;
}

.work-content {
  /* padding-left: 300px; 为左侧导航留出足够空间 */
  min-height: 100vh;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .work-content {
    padding-left: 60px; /* 移动端为折叠的导航留出空间 */
  }
}
</style>
