# CommonLayout登录状态判断功能开发记录

## 开发概述

本文档记录了对`CommonLayout.vue`页面的改造开发，实现了根据用户登录状态显示不同内容的功能：如果用户已登录，则显示用户头像和下拉菜单；如果未登录，则显示登录和注册按钮。

## 核心功能实现

### 1. 登录状态判断逻辑

通过集成Pinia的auth store，实现了基于`isAuthenticated`状态的条件渲染：
- 当`authStore.isAuthenticated`为`true`时，显示用户菜单（头像和下拉选项）
- 当`authStore.isAuthenticated`为`false`时，显示登录和注册按钮

### 2. 用户菜单实现

根据`StudentLayout.vue`中的用户菜单样式和功能，在CommonLayout中实现了类似的用户菜单：
- 显示用户头像，支持从auth store中获取头像URL
- 实现点击头像显示/隐藏下拉菜单的交互
- 下拉菜单包含"个人资料"和"退出登录"两个选项
- 个人资料链接动态适配当前用户角色（学生/教师/管理员）

### 3. 交互功能增强

添加了以下交互功能以提升用户体验：
- 点击页面其他区域自动关闭下拉菜单
- 组件卸载时移除事件监听器，避免内存泄漏
- 退出登录功能集成auth store的logout方法，并提供成功/失败的消息提示

## 代码实现细节

### 模板结构改造

```html
<!-- 认证区域：根据登录状态显示不同内容 -->
<div v-if="authStore.isAuthenticated" class="user-menu">
  <div class="avatar" @click="toggleDropdown">
    <img :src="authStore.user?.avatar || 'https://picsum.photos/40/40'" alt="用户头像">
  </div>
  <div class="dropdown-menu" v-if="dropdownOpen">
    <router-link :to="`/${authStore.userRole}/profile`">个人资料</router-link>
    <a href="#" @click="logout">退出登录</a>
  </div>
</div>
<div v-else class="auth-buttons">
  <router-link to="/login" class="login-btn">登录</router-link>
  <router-link to="/register" class="register-btn">注册</router-link>
</div>
```

### 脚本逻辑实现

```javascript
import { ref, onUnmounted } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '@/store/modules/auth';
import { ElMessage } from 'element-plus';

const router = useRouter();
const authStore = useAuthStore();
const dropdownOpen = ref(false);

// 切换下拉菜单
const toggleDropdown = () => {
  dropdownOpen.value = !dropdownOpen.value;
};

// 退出登录
const logout = async () => {
  try {
    await authStore.logout();
    ElMessage.success('退出登录成功');
    router.push('/login');
  } catch (error) {
    console.error('退出登录失败:', error);
    ElMessage.error('退出登录失败，请稍后重试');
  }
};

// 点击其他区域关闭下拉菜单
const handleClickOutside = (event) => {
  const target = event.target;
  if (!target.closest('.user-menu')) {
    dropdownOpen.value = false;
  }
};

document.addEventListener('click', handleClickOutside);

// 组件卸载时移除事件监听
onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside);
});
```

### 样式设计

为用户菜单和认证按钮添加了完整的样式定义：
- 用户菜单：包括头像样式、下拉菜单样式和悬停效果
- 认证按钮：包括登录和注册按钮的不同颜色和交互效果
- 响应式设计：确保在不同屏幕尺寸下的良好显示效果

## API调用说明

主要使用了以下API和状态管理功能：

- `useAuthStore()`：获取Pinia的auth store实例
- `authStore.isAuthenticated`：判断用户是否已登录
- `authStore.user`：获取当前登录用户的详细信息
- `authStore.userRole`：获取当前用户的角色（学生/教师/管理员）
- `authStore.logout()`：调用登出方法清除认证状态
- `ElMessage`：用于显示操作反馈消息

## UI/UX设计改进

1. **视觉一致性**：
   - 保持了与StudentLayout一致的用户菜单样式和交互方式
   - 使用了平台统一的颜色方案和设计语言

2. **用户体验优化**：
   - 添加了平滑的动画过渡效果
   - 提供了明确的操作反馈（如退出登录成功/失败提示）
   - 确保用户菜单在各种场景下的可用性和稳定性

## 开发状态

- 页面改造完成率：100%
- 开发完成时间：2025-08-17

## 未来优化方向

1. 根据用户角色显示不同的菜单选项
2. 添加更多用户信息展示，如用户名或角色标识
3. 优化用户菜单的移动端显示效果
4. 集成用户通知数量显示功能

---

**开发负责人**：AI编程助手
**开发日期**：2025年8月17日