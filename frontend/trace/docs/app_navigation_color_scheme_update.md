# App.vue 导航颜色方案更新

## 修改概述

将应用导航的颜色方案从蓝色主题改为黑灰白配色，提供更现代、简洁的视觉效果。

## 修改内容

### 1. 侧边栏菜单颜色

**文件**: `src/App.vue`

#### **修改前（蓝色主题）**
```vue
<el-menu
  background-color="#001529"
  text-color="#fff"
  active-text-color="#1890ff"
>
```

#### **修改后（黑灰白主题）**
```vue
<el-menu
  background-color="#1a1a1a"
  text-color="#e0e0e0"
  active-text-color="#ffffff"
>
```

### 2. CSS 样式颜色

#### **侧边栏背景和边框**
```scss
.app-aside {
  background-color: #1a1a1a;  // 深灰色背景
  color: #e0e0e0;             // 浅灰色文字
  
  .logo {
    border-bottom: 1px solid #333333;  // 深灰色边框
    
    h2 {
      color: #ffffff;  // 纯白色标题
    }
  }
}
```

#### **菜单项交互状态**
```scss
.app-menu {
  .el-menu-item {
    &:hover {
      background-color: #333333 !important;  // 悬停时深灰色
    }
    
    &.is-active {
      background-color: #404040 !important;  // 激活时中灰色
    }
  }
}
```

### 3. 深色主题颜色

#### **修改前**
```scss
.dark {
  .app-header {
    background-color: #1f1f1f;
    border-bottom-color: #2f2f2f;
    color: #fff;
  }
  
  .app-content {
    background-color: #141414;
    color: #fff;
  }
}
```

#### **修改后**
```scss
.dark {
  .app-header {
    background-color: #1a1a1a;      // 深灰色
    border-bottom-color: #333333;    // 中灰色
    color: #e0e0e0;                 // 浅灰色
  }
  
  .app-content {
    background-color: #0f0f0f;      // 深黑色
    color: #e0e0e0;                 // 浅灰色
  }
}
```

## 颜色方案说明

### **主要颜色**
- **#1a1a1a** - 深灰色（侧边栏背景、深色主题头部）
- **#333333** - 中灰色（边框、悬停状态）
- **#404040** - 中深灰色（激活状态）
- **#e0e0e0** - 浅灰色（普通文字、深色主题文字）
- **#ffffff** - 纯白色（标题、激活状态文字）
- **#0f0f0f** - 深黑色（深色主题内容区）

### **设计理念**
1. **层次分明**：使用不同深度的灰色创建视觉层次
2. **对比适中**：确保文字在背景上有足够的可读性
3. **现代简洁**：黑灰白配色符合现代设计趋势
4. **一致性**：深色主题和浅色主题保持色彩协调

## 视觉效果

- **侧边栏**：深灰色背景，白色标题，浅灰色菜单项
- **悬停状态**：中灰色背景，提供清晰的交互反馈
- **激活状态**：中深灰色背景，白色文字，突出当前页面
- **深色主题**：统一的黑灰白配色，保持视觉一致性

## 修改日期

2024年12月
