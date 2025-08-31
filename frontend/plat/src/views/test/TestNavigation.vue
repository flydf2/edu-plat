<template>
  <WorkLayout>
    <div class="test-navigation">
      <h1>导航测试页面</h1>
      <p>这个页面用于测试左侧导航组件是否正常工作</p>
      
      <div class="test-content">
        <h2>测试内容</h2>
        <p>如果你能看到左侧的蓝色导航栏，说明导航组件工作正常。</p>
        <p>导航应该显示在页面左侧，包含学生指南、教师指南等分类。</p>
        
        <div class="test-info">
          <h3>导航功能说明：</h3>
          <ul>
            <li>左侧应该有一个蓝色的导航栏</li>
            <li>导航栏右上角有一个白色的切换按钮</li>
            <li>点击切换按钮可以折叠/展开导航</li>
            <li>导航包含多个分类和链接</li>
            <li>支持键盘快捷键 Ctrl/Cmd + B</li>
            <li><strong>每次进入页面都默认展开</strong></li>
            <li><strong>当前页面应该有明显的选中状态</strong></li>
            <li><strong>收起状态下切换按钮应该始终可见</strong></li>
          </ul>
        </div>
        
        <div class="test-actions">
          <button @click="testNavigation">测试导航功能</button>
          <button @click="refreshPage">刷新页面测试</button>
          <button @click="clearStorage">清除本地存储</button>
          <button @click="testActiveState">测试选中状态</button>
          <button @click="testToggleButton">测试切换按钮</button>
        </div>
        
        <div class="debug-info">
          <h3>调试信息：</h3>
          <p>当前时间: {{ currentTime }}</p>
          <p>页面加载次数: {{ loadCount }}</p>
          <p>localStorage 状态: {{ localStorageStatus }}</p>
          <p>当前路由: {{ currentRoute }}</p>
          <p>导航状态: {{ navigationStatus }}</p>
        </div>
        
        <div class="route-testing">
          <h3>路由测试：</h3>
          <p>点击以下链接测试导航的选中状态：</p>
          <div class="route-links">
            <router-link to="/work/student-tutor-detail" class="route-link">学生找家教</router-link>
            <router-link to="/work/student-online-detail" class="route-link">学生线上学习</router-link>
            <router-link to="/work/teacher-find-student-detail" class="route-link">教师找学生</router-link>
            <router-link to="/work/teacher-online-detail" class="route-link">教师线上教学</router-link>
          </div>
        </div>
      </div>
    </div>
  </WorkLayout>
</template>

<script setup lang="ts">
import WorkLayout from '@/components/WorkLayout.vue'
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const currentTime = ref('')
const loadCount = ref(0)
const localStorageStatus = ref('')
const navigationStatus = ref('')

const currentRoute = computed(() => route.path)

const testNavigation = () => {
  alert('导航测试：请检查左侧是否有蓝色导航栏，以及切换按钮是否正常工作')
}

const refreshPage = () => {
  window.location.reload()
}

const clearStorage = () => {
  localStorage.removeItem('workNavCollapsed')
  localStorageStatus.value = '已清除 workNavCollapsed'
  alert('已清除本地存储，请刷新页面测试')
}

const testActiveState = () => {
  alert('选中状态测试：当前页面应该在导航中有明显的选中状态，包括：\n1. 背景色变化\n2. 左侧白色指示条\n3. 图标放大和发光效果\n4. 文字加粗和发光效果')
}

const testToggleButton = () => {
  alert('切换按钮测试：请点击导航栏右上角的白色切换按钮，观察导航栏是否折叠/展开。')
}

onMounted(() => {
  currentTime.value = new Date().toLocaleString()
  loadCount.value = parseInt(localStorage.getItem('pageLoadCount') || '0') + 1
  localStorage.setItem('pageLoadCount', loadCount.value.toString())
  
  const navState = localStorage.getItem('workNavCollapsed')
  localStorageStatus.value = navState ? `workNavCollapsed: ${navState}` : 'workNavCollapsed: 未设置'
  
  navigationStatus.value = '导航组件已加载，应该显示在左侧'
})
</script>

<style scoped>
.test-navigation {
  padding: 20px;
  max-width: 800px;
  margin: 0 auto;
}

.test-content {
  background: #f5f5f5;
  padding: 20px;
  border-radius: 8px;
  margin-top: 20px;
}

.test-info {
  background: white;
  padding: 15px;
  border-radius: 6px;
  margin: 20px 0;
}

.test-info ul {
  margin: 10px 0;
  padding-left: 20px;
}

.test-info li {
  margin: 5px 0;
}

.test-actions {
  margin-top: 20px;
}

.test-actions button {
  margin-right: 10px;
  padding: 10px 20px;
  background: #007bff;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.test-actions button:hover {
  background: #0056b3;
}

.debug-info {
  background: #e9ecef;
  padding: 15px;
  border-radius: 6px;
  margin-top: 20px;
  font-family: monospace;
}

.debug-info h3 {
  margin-top: 0;
  color: #495057;
}

.debug-info p {
  margin: 5px 0;
  color: #6c757d;
}

.route-testing {
  background: white;
  padding: 15px;
  border-radius: 6px;
  margin-top: 20px;
}

.route-testing h3 {
  margin-top: 0;
  color: #333;
}

.route-links {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 10px;
}

.route-link {
  padding: 8px 16px;
  background: #007bff;
  color: white;
  text-decoration: none;
  border-radius: 20px;
  font-size: 0.9rem;
  transition: all 0.3s ease;
}

.route-link:hover {
  background: #0056b3;
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 123, 255, 0.4);
}
</style>
