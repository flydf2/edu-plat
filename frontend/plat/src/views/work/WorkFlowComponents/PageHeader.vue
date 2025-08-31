<template>
  <div class="page-header">
    <!-- 面包屑导航 -->
    <div class="breadcrumb-section" v-if="showBreadcrumb">
      <el-breadcrumb separator="/">
        <el-breadcrumb-item 
          v-for="(item, index) in breadcrumbItems" 
          :key="index"
          :to="item.path"
        >
          {{ item.title }}
        </el-breadcrumb-item>
      </el-breadcrumb>
    </div>

    <!-- 页面标题 -->
    <div class="hero-section">
      <div class="header-content">
        <h1 class="page-title">{{ title }}</h1>
        <p v-if="subtitle" class="page-subtitle">{{ subtitle }}</p>
        <div v-if="description" class="header-brief">{{ description }}</div>
        
        <!-- 动态统计信息 -->
        <div v-if="showStats && taskStats" class="stats-section">
          <div class="stat-item">
            <div class="stat-number">{{ taskStats.total_tasks }}</div>
            <div class="stat-label">总任务数</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">{{ taskStats.active_tasks }}</div>
            <div class="stat-label">活跃任务</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">{{ taskStats.completed_tasks }}</div>
            <div class="stat-label">已完成</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import { taskAPI } from '@/api/task';

interface BreadcrumbItem {
  title: string;
  path?: string;
}

interface Props {
  title: string;
  subtitle?: string;
  description?: string;
  showBreadcrumb?: boolean;
  breadcrumbItems?: BreadcrumbItem[];
  showStats?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  showBreadcrumb: true,
  showStats: false,
  breadcrumbItems: () => [
    { title: '首页', path: '/' },
    { title: '任务广场', path: '/tasks' },
    { title: '任务全流程' }
  ]
});

// 响应式数据
const taskStats = ref<{
  total_tasks: number;
  active_tasks: number;
  completed_tasks: number;
  applications_received: number;
  success_rate: number;
} | null>(null);
const loading = ref(false);

// 方法
const fetchTaskStats = async () => {
  if (!props.showStats) return;
  
  try {
    loading.value = true;
    const response = await taskAPI.getTaskStats();
    taskStats.value = response.data;
  } catch (error) {
    console.error('获取任务统计失败:', error);
    // 可以添加错误处理，比如显示默认数据
    taskStats.value = {
      total_tasks: 0,
      active_tasks: 0,
      completed_tasks: 0,
      applications_received: 0,
      success_rate: 0
    };
  } finally {
    loading.value = false;
  }
};

// 生命周期
onMounted(() => {
  fetchTaskStats();
});
</script>

<style scoped>
.page-header {
  margin-bottom: 30px;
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

.stats-section {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  gap: 20px;
  margin-top: 30px;
  max-width: 600px;
  margin-left: auto;
  margin-right: auto;
}

.stat-item {
  text-align: center;
  padding: 15px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  backdrop-filter: blur(10px);
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.stat-number {
  font-size: 28px;
  font-weight: bold;
  margin-bottom: 5px;
  color: #fff;
}

.stat-label {
  font-size: 14px;
  color: rgba(255, 255, 255, 0.8);
}

@media (max-width: 768px) {
  .hero-section {
    padding: 40px 20px;
  }
  
  .page-title {
    font-size: 32px;
  }
  
  .page-subtitle {
    font-size: 18px;
  }
  
  .header-brief {
    font-size: 14px;
  }
  
  .stats-section {
    grid-template-columns: repeat(2, 1fr);
    gap: 15px;
    margin-top: 25px;
  }
  
  .stat-item {
    padding: 12px;
  }
  
  .stat-number {
    font-size: 24px;
  }
  
  .stat-label {
    font-size: 12px;
  }
}
</style>
