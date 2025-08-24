<template>
  <div class="work-navigation" :class="{ 'nav-collapsed': isCollapsed }">
    <!-- 导航切换按钮 -->
    <div class="nav-toggle" @click="toggleNav">
      <span class="toggle-icon">{{ isCollapsed ? '→' : '←' }}</span>
    </div>

    <!-- 导航内容 -->
    <div class="nav-content" v-if="!isCollapsed">
      <!-- 导航头部 -->
      <div class="nav-header">
        <h3 class="nav-title">工作流程导航</h3>
        <p class="nav-subtitle">快速访问相关页面</p>
      </div>

      <!-- 学生相关导航 -->
      <div class="nav-section">
        <h4 class="section-title">
          <span class="section-icon">👨‍🎓</span>
          学生指南
        </h4>
        <ul class="nav-list">
          <li class="nav-item">
            <router-link 
              to="/work/student-tutor-detail" 
              class="nav-link"
              :class="{ active: isActiveRoute('/work/student-tutor-detail') }"
            >
              <span class="link-icon">🎯</span>
              <span class="link-text">找家教上课</span>
            </router-link>
          </li>
          <li class="nav-item">
            <router-link 
              to="/work/student-online-detail" 
              class="nav-link"
              :class="{ active: isActiveRoute('/work/student-online-detail') }"
            >
              <span class="link-icon">💻</span>
              <span class="link-text">线上教学学习</span>
            </router-link>
          </li>
          <li class="nav-item">
            <router-link 
              to="/work/student-publish-detail" 
              class="nav-link"
              :class="{ active: isActiveRoute('/work/student-publish-detail') }"
            >
              <span class="link-icon">📝</span>
              <span class="link-text">发布找家教需求</span>
            </router-link>
          </li>
        </ul>
      </div>

      <!-- 教师相关导航 -->
      <div class="nav-section">
        <h4 class="section-title">
          <span class="section-icon">👨‍🏫</span>
          教师指南
        </h4>
        <ul class="nav-list">
          <li class="nav-item">
            <router-link 
              to="/work/teacher-find-student-detail" 
              class="nav-link"
              :class="{ active: isActiveRoute('/work/teacher-find-student-detail') }"
            >
              <span class="link-icon">🔍</span>
              <span class="link-text">找到学生并上课</span>
            </router-link>
          </li>
          <li class="nav-item">
            <router-link 
              to="/work/teacher-online-detail" 
              class="nav-link"
              :class="{ active: isActiveRoute('/work/teacher-online-detail') }"
            >
              <span class="link-icon">🎬</span>
              <span class="link-text">发布线上教学</span>
            </router-link>
          </li>
          <li class="nav-item">
            <router-link 
              to="/work/teacher-publish-detail" 
              class="nav-link"
              :class="{ active: isActiveRoute('/work/teacher-publish-detail') }"
            >
              <span class="link-icon">📋</span>
              <span class="link-text">发布教学任务计划</span>
            </router-link>
          </li>
        </ul>
      </div>

      <!-- 工作流程导航 -->
      <div class="nav-section">
        <h4 class="section-title">
          <span class="section-icon">⚙️</span>
          工作流程
        </h4>
        <ul class="nav-list">
          <li class="nav-item">
            <router-link 
              to="/workflow-iframe" 
              class="nav-link"
              :class="{ active: isActiveRoute('/workflow-iframe') }"
            >
              <span class="link-icon">🔄</span>
              <span class="link-text">任务全流程</span>
            </router-link>
          </li>
          <li class="nav-item">
            <router-link 
              to="/workflow/overview" 
              class="nav-link"
              :class="{ active: isActiveRoute('/workflow/overview') }"
            >
              <span class="link-icon">📊</span>
              <span class="link-text">工作流步骤</span>
            </router-link>
          </li>
          <li class="nav-item">
            <router-link 
              to="/teacher-workflow" 
              class="nav-link"
              :class="{ active: isActiveRoute('/teacher-workflow') }"
            >
              <span class="link-icon">👨‍🏫</span>
              <span class="link-text">教学全流程</span>
            </router-link>
          </li>
        </ul>
      </div>

      <!-- 快速操作 -->
      <div class="nav-section">
        <h4 class="section-title">
          <span class="section-icon">🚀</span>
          快速操作
        </h4>
        <ul class="nav-list">
          <li class="nav-item">
            <a href="#" class="nav-link" @click="scrollToTop">
              <span class="link-icon">⬆️</span>
              <span class="link-text">回到顶部</span>
            </a>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const isCollapsed = ref(false)

// 当前路由
const currentRoute = computed(() => route.path)

// 切换导航显示/隐藏
const toggleNav = () => {
  isCollapsed.value = !isCollapsed.value
  // 不再保存状态到 localStorage，因为每次都要默认显示
}

// 回到顶部
const scrollToTop = () => {
  window.scrollTo({
    top: 0,
    behavior: 'smooth'
  })
}

// 判断路由是否匹配
const isActiveRoute = (path: string) => {
  return currentRoute.value === path
}

// 组件挂载时设置导航状态
onMounted(() => {
  // 每次进入页面都默认展开导航
  isCollapsed.value = false
  
  // 添加键盘事件监听
  document.addEventListener('keydown', handleKeydown)
})

// 键盘快捷键支持
const handleKeydown = (event: KeyboardEvent) => {
  // Ctrl/Cmd + B 切换导航
  if ((event.ctrlKey || event.metaKey) && event.key === 'b') {
    event.preventDefault()
    toggleNav()
  }
}

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeydown)
})
</script>

<style scoped>
.work-navigation {
  position: fixed;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border-radius: 0 16px 16px 0;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
  z-index: 9999; /* 增加 z-index 确保在最上层 */
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  max-height: 80vh;
  overflow: hidden;
  /* 确保组件可见 */
  display: block !important;
  visibility: visible !important;
}

.work-navigation.nav-collapsed {
  width: 50px;
  /* 收起状态下确保切换按钮可见 */
  overflow: visible;
}

.work-navigation:not(.nav-collapsed) {
  width: 280px;
  overflow: hidden;
}

/* 导航切换按钮 */
.nav-toggle {
  position: absolute;
  right: -20px; /* 修改：让按钮突出到导航外部 */
  top: 20px;
  width: 40px;
  height: 40px;
  background: white;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.2);
  transition: all 0.3s ease;
  z-index: 1001;
}

.nav-toggle:hover {
  transform: scale(1.1);
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.3);
}

.toggle-icon {
  color: #667eea;
  font-size: 18px;
  font-weight: bold;
}

/* 导航内容 */
.nav-content {
  padding: 20px;
  height: 100%;
  overflow-y: auto;
}

/* 自定义滚动条 */
.nav-content::-webkit-scrollbar {
  width: 6px;
}

.nav-content::-webkit-scrollbar-track {
  background: rgba(255, 255, 255, 0.1);
  border-radius: 3px;
}

.nav-content::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.3);
  border-radius: 3px;
}

.nav-content::-webkit-scrollbar-thumb:hover {
  background: rgba(255, 255, 255, 0.5);
}

/* 导航头部 */
.nav-header {
  text-align: center;
  margin-bottom: 30px;
  padding-bottom: 20px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.2);
}

.nav-title {
  font-size: 1.3rem;
  font-weight: 600;
  margin: 0 0 8px 0;
  color: white;
}

.nav-subtitle {
  font-size: 0.9rem;
  margin: 0;
  opacity: 0.8;
}

/* 导航章节 */
.nav-section {
  margin-bottom: 25px;
}

.section-title {
  display: flex;
  align-items: center;
  font-size: 1rem;
  font-weight: 600;
  margin: 0 0 15px 0;
  color: white;
  padding: 8px 12px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 8px;
}

.section-icon {
  font-size: 1.2rem;
  margin-right: 8px;
}

/* 导航列表 */
.nav-list {
  list-style: none;
  padding: 0;
  margin: 0;
}

.nav-item {
  margin-bottom: 8px;
}

.nav-link {
  display: flex;
  align-items: center;
  padding: 10px 12px;
  color: white;
  text-decoration: none;
  border-radius: 8px;
  transition: all 0.3s ease;
  background: rgba(255, 255, 255, 0.05);
  position: relative;
  border: 2px solid transparent;
}

.nav-link:hover {
  background: rgba(255, 255, 255, 0.15);
  transform: translateX(5px);
  border-color: rgba(255, 255, 255, 0.3);
}

.nav-link.active {
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.25) 0%, rgba(255, 255, 255, 0.15) 100%);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.3);
  border-color: rgba(255, 255, 255, 0.6);
  transform: translateX(8px);
  font-weight: 600;
}

.nav-link.active::before {
  content: '';
  position: absolute;
  left: -2px;
  top: 50%;
  transform: translateY(-50%);
  width: 6px;
  height: 24px;
  background: linear-gradient(135deg, #fff 0%, rgba(255, 255, 255, 0.8) 100%);
  border-radius: 0 3px 3px 0;
  box-shadow: 0 2px 8px rgba(255, 255, 255, 0.4);
}

.nav-link.active .link-icon {
  transform: scale(1.2);
  color: #fff;
  text-shadow: 0 0 10px rgba(255, 255, 255, 0.8);
}

.nav-link.active .link-text {
  font-weight: 600;
  text-shadow: 0 0 8px rgba(255, 255, 255, 0.6);
}

.link-icon {
  font-size: 1.1rem;
  margin-right: 10px;
  width: 20px;
  text-align: center;
}

.link-text {
  font-size: 0.9rem;
  font-weight: 500;
}

/* 导航底部 */
.nav-footer {
  text-align: center;
  margin-top: 30px;
  padding-top: 20px;
  border-top: 1px solid rgba(255, 255, 255, 0.2);
}

.footer-text {
  font-size: 0.8rem;
  margin: 0 0 5px 0;
  opacity: 0.8;
}

.footer-version {
  font-size: 0.7rem;
  margin: 0;
  opacity: 0.6;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .work-navigation {
    position: fixed;
    left: 0;
    top: 0;
    bottom: 0;
    transform: none;
    border-radius: 0;
    max-height: none;
    height: 100vh;
  }

  .work-navigation.nav-collapsed {
    width: 60px;
    overflow: visible; /* 确保收起状态下切换按钮可见 */
  }

  .work-navigation:not(.nav-collapsed) {
    width: 280px;
    overflow: hidden;
  }

  .nav-toggle {
    right: -25px;
    top: 50%;
    transform: translateY(-50%);
  }
}

/* 动画效果 */
.nav-content {
  animation: slideIn 0.3s ease-out;
}

@keyframes slideIn {
  from {
    opacity: 0;
    transform: translateX(-20px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
}

/* 悬停效果 */
.nav-link:hover .link-icon {
  transform: scale(1.1);
  transition: transform 0.2s ease;
}

/* 活跃状态动画 */
.nav-link.active {
  animation: activePulse 2s ease-in-out infinite;
}

@keyframes activePulse {
  0%, 100% {
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.3);
  }
  50% {
    box-shadow: 0 6px 20px rgba(255, 255, 255, 0.2);
  }
}

/* 链接图标动画 */
.link-icon {
  font-size: 1.1rem;
  margin-right: 10px;
  width: 20px;
  text-align: center;
  transition: all 0.3s ease;
}

/* 链接文本动画 */
.link-text {
  font-size: 0.9rem;
  font-weight: 500;
  transition: all 0.3s ease;
}

/* 导航项悬停效果 */
.nav-item {
  margin-bottom: 8px;
  transition: all 0.3s ease;
}

.nav-item:hover {
  transform: translateX(5px);
}

/* 活跃导航项特殊效果 */
.nav-item:has(.nav-link.active) {
  transform: translateX(8px);
}

/* 活跃状态指示器 */
.nav-link.active::before {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 4px;
  height: 20px;
  background: #fff;
  border-radius: 0 2px 2px 0;
}
</style>
