# 工作流程导航组件使用说明

## 组件概述

`WorkNavigation` 是一个左侧浮窗导航组件，为所有工作流程相关页面提供统一的导航体验。该组件包含可折叠功能，支持响应式设计，并提供丰富的交互功能。

## 组件特性

### 1. 核心功能
- **左侧浮窗设计**：固定在页面左侧，不占用主要内容空间
- **可折叠导航**：支持展开/收起，节省屏幕空间
- **智能路由识别**：自动高亮当前页面，提供视觉反馈
- **响应式设计**：在移动设备上自动调整为全屏导航

### 2. 导航分类
- **学生指南**：找家教上课、线上教学学习、发布找家教需求
- **教师指南**：找到学生并上课、发布线上教学、发布教学任务计划
- **工作流程**：流程概览、步骤详情、教师工作流
- **快速操作**：返回主页、回到顶部

### 3. 交互功能
- **状态记忆**：自动保存导航展开/收起状态到 localStorage
- **键盘快捷键**：支持 Ctrl/Cmd + B 切换导航
- **平滑滚动**：回到顶部功能支持平滑滚动动画

## 使用方法

### 方法一：使用 WorkLayout 包装器（推荐）

```vue
<template>
  <WorkLayout>
    <!-- 你的页面内容 -->
    <div class="your-page">
      <h1>页面标题</h1>
      <p>页面内容...</p>
    </div>
  </WorkLayout>
</template>

<script setup lang="ts">
import WorkLayout from '@/components/WorkLayout.vue'
</script>
```

### 方法二：直接使用 WorkNavigation 组件

```vue
<template>
  <div class="your-page">
    <!-- 左侧导航 -->
    <WorkNavigation />
    
    <!-- 主要内容 -->
    <div class="main-content">
      <h1>页面标题</h1>
      <p>页面内容...</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import WorkNavigation from '@/components/WorkNavigation.vue'
</script>

<style scoped>
.main-content {
  padding-left: 20px; /* 为左侧导航留出空间 */
}
</style>
```

## 组件配置

### 自动功能
- 组件会自动检测当前路由并高亮对应导航项
- 导航状态会自动保存到浏览器本地存储
- 响应式设计会自动适应不同屏幕尺寸

### 自定义配置
如需自定义导航内容，可以修改 `WorkNavigation.vue` 组件：

```vue
<!-- 添加新的导航项 -->
<li class="nav-item">
  <router-link 
    to="/your-new-page" 
    class="nav-link"
    :class="{ active: currentRoute === '/your-new-page' }"
  >
    <span class="link-icon">🎯</span>
    <span class="link-text">新页面</span>
  </router-link>
</li>
```

## 样式定制

### 主题色彩
组件使用渐变色主题，可以通过修改 CSS 变量进行定制：

```css
.work-navigation {
  background: linear-gradient(135deg, #your-color-1 0%, #your-color-2 100%);
}
```

### 尺寸调整
可以通过修改 CSS 类来调整导航尺寸：

```css
.work-navigation:not(.nav-collapsed) {
  width: 320px; /* 调整展开时的宽度 */
}

.work-navigation.nav-collapsed {
  width: 60px; /* 调整收起时的宽度 */
}
```

## 响应式行为

### 桌面端 (>768px)
- 导航固定在左侧中间位置
- 支持展开/收起功能
- 使用圆角设计，提供现代感

### 移动端 (≤768px)
- 导航变为全屏覆盖式
- 收起时只显示切换按钮
- 优化触摸交互体验

## 键盘快捷键

| 快捷键 | 功能 | 说明 |
|--------|------|------|
| `Ctrl/Cmd + B` | 切换导航 | 展开/收起左侧导航 |

## 浏览器兼容性

- Chrome 60+
- Firefox 55+
- Safari 12+
- Edge 79+

## 性能优化

- 使用 Vue 3 的 Composition API
- 组件懒加载支持
- 状态持久化避免重复计算
- CSS 动画使用 GPU 加速

## 故障排除

### 常见问题

1. **导航不显示**
   - 检查组件是否正确导入
   - 确认路由配置是否正确
   - 检查 z-index 是否被其他元素覆盖

2. **样式异常**
   - 检查 CSS 是否被全局样式覆盖
   - 确认 scoped 样式是否正确应用
   - 验证浏览器兼容性

3. **路由跳转失败**
   - 检查目标路由是否存在
   - 确认路由权限配置
   - 验证路由参数是否正确

### 调试技巧

```javascript
// 在浏览器控制台中检查导航状态
console.log('导航状态:', localStorage.getItem('workNavCollapsed'))

// 检查当前路由
console.log('当前路由:', this.$route.path)
```

## 更新日志

### v1.0.0 (2024-12-30)
- 初始版本发布
- 支持基本的导航功能
- 实现响应式设计
- 添加状态持久化

## 贡献指南

如需改进组件功能或修复问题，请：

1. Fork 项目仓库
2. 创建功能分支
3. 提交代码更改
4. 创建 Pull Request

## 技术支持

如有技术问题或建议，请联系开发团队或查看项目文档。
