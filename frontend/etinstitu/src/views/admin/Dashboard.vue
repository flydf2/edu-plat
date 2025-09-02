<template>
  <div class="admin-dashboard">
    <div class="dashboard-header">
      <h1 class="dashboard-title">管理仪表盘</h1>
      <p class="dashboard-subtitle">系统概览和关键指标</p>
    </div>
    
    <div class="stats-grid">
      <div class="stat-card">
        <div class="stat-icon users-icon">👥</div>
        <div class="stat-content">
          <h3 class="stat-number">{{ stats.totalUsers }}</h3>
          <p class="stat-label">总用户数</p>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon institutions-icon">🏢</div>
        <div class="stat-content">
          <h3 class="stat-number">{{ stats.totalInstitutions }}</h3>
          <p class="stat-label">总机构数</p>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon courses-icon">📚</div>
        <div class="stat-content">
          <h3 class="stat-number">{{ stats.totalCourses }}</h3>
          <p class="stat-label">总课程数</p>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon lessons-icon">🎯</div>
        <div class="stat-content">
          <h3 class="stat-number">{{ stats.totalLessons }}</h3>
          <p class="stat-label">总课时数</p>
        </div>
      </div>
    </div>
    
    <div class="dashboard-content">
      <div class="content-section">
        <h2 class="section-title">最近活动</h2>
        <div class="activity-list">
          <div v-for="activity in recentActivities" :key="activity.id" class="activity-item">
            <div class="activity-icon">{{ activity.icon }}</div>
            <div class="activity-content">
              <p class="activity-text">{{ activity.text }}</p>
              <span class="activity-time">{{ activity.time }}</span>
            </div>
          </div>
        </div>
      </div>
      
      <div class="content-section">
        <h2 class="section-title">快速操作</h2>
        <div class="quick-actions">
          <router-link to="/admin/users" class="action-btn">
            <span class="action-icon">👥</span>
            <span>用户管理</span>
          </router-link>
          <router-link to="/admin/all-institutions" class="action-btn">
            <span class="action-icon">🏢</span>
            <span>机构管理</span>
          </router-link>
          <router-link to="/admin/settings" class="action-btn">
            <span class="action-icon">⚙️</span>
            <span>系统设置</span>
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

const stats = ref({
  totalUsers: 0,
  totalInstitutions: 0,
  totalCourses: 0,
  totalLessons: 0
})

const recentActivities = ref([
  {
    id: 1,
    icon: '👤',
    text: '新用户注册：张三',
    time: '2分钟前'
  },
  {
    id: 2,
    icon: '🏢',
    text: '新机构申请：ABC教育',
    time: '15分钟前'
  },
  {
    id: 3,
    icon: '📚',
    text: '新课程发布：数学基础',
    time: '1小时前'
  },
  {
    id: 4,
    icon: '🎯',
    text: '新课时创建：第一章',
    time: '2小时前'
  }
])

onMounted(() => {
  // 模拟加载数据
  setTimeout(() => {
    stats.value = {
      totalUsers: 1250,
      totalInstitutions: 89,
      totalCourses: 456,
      totalLessons: 2340
    }
  }, 500)
})
</script>

<style scoped>
.admin-dashboard {
  padding: 24px;
  max-width: 1200px;
  margin: 0 auto;
}

.dashboard-header {
  margin-bottom: 32px;
  text-align: center;
}

.dashboard-title {
  font-size: 32px;
  font-weight: 700;
  color: #1a202c;
  margin: 0 0 8px 0;
}

.dashboard-subtitle {
  font-size: 18px;
  color: #6b7280;
  margin: 0;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 24px;
  margin-bottom: 40px;
}

.stat-card {
  background: white;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.05);
  display: flex;
  align-items: center;
  gap: 20px;
  transition: transform 0.2s;
}

.stat-card:hover {
  transform: translateY(-2px);
}

.stat-icon {
  font-size: 48px;
  width: 80px;
  height: 80px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: #f7fafc;
}

.stat-content {
  flex: 1;
}

.stat-number {
  font-size: 32px;
  font-weight: 700;
  color: #1a202c;
  margin: 0 0 4px 0;
}

.stat-label {
  font-size: 16px;
  color: #6b7280;
  margin: 0;
}

.dashboard-content {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 32px;
}

.content-section {
  background: white;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.05);
}

.section-title {
  font-size: 20px;
  font-weight: 600;
  color: #1a202c;
  margin: 0 0 20px 0;
}

.activity-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.activity-item {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px;
  background: #f9fafb;
  border-radius: 8px;
}

.activity-icon {
  font-size: 24px;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: white;
  border-radius: 50%;
}

.activity-content {
  flex: 1;
}

.activity-text {
  font-size: 14px;
  color: #374151;
  margin: 0 0 4px 0;
}

.activity-time {
  font-size: 12px;
  color: #9ca3af;
}

.quick-actions {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.action-btn {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px;
  background: #f9fafb;
  border-radius: 8px;
  text-decoration: none;
  color: #374151;
  font-weight: 500;
  transition: all 0.2s;
}

.action-btn:hover {
  background: #f3f4f6;
  transform: translateX(4px);
}

.action-icon {
  font-size: 20px;
}

@media (max-width: 768px) {
  .dashboard-content {
    grid-template-columns: 1fr;
  }
  
  .stats-grid {
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  }
}
</style>
