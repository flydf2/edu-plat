# 服务仪表盘页面 Process 未定义错误修复记录

## 问题概述
Dashboard.vue 文件出现 "Uncaught (in promise) TypeError: _ctx.process is undefined" 错误，导致页面无法正常加载和渲染。

## 问题原因
1. 在 Vue 3 的模板（template）部分直接使用了全局对象 `process.env.NODE_ENV` 作为条件判断：
```html
<el-card class="debug-card" v-if="process.env.NODE_ENV === 'development'">
```

2. 在 Vue 3 的组合式 API（特别是使用 `<script setup>`）中，模板无法直接访问全局对象，包括 `process`。这是因为 Vue 3 模板只能访问在 script 部分明确定义并暴露的变量和引用。

3. 此外，在 Vite 项目中，应该使用 `import.meta.env` 替代 `process.env` 来访问环境变量，否则会导致 TypeScript 编译错误。

## 修复方案
1. 在 script 部分添加一个响应式引用（ref）来存储环境信息
2. 修改模板中的条件判断，使用新创建的响应式引用

### 代码变更

**修改前**：
```typescript
// script 部分
const loading = ref(false);
const startTime = ref(0);
const endTime = ref(0);
const pvUvMetric = ref('pv');

// template 部分
<el-card class="debug-card" v-if="process.env.NODE_ENV === 'development'">
```

**修改后**：
```typescript
// script 部分
const loading = ref(false);
const startTime = ref(0);
const endTime = ref(0);
const pvUvMetric = ref('pv');
// 环境变量状态 - 使用Vite提供的import.meta.env替代process.env以避免TypeScript错误
const isDevelopment = ref(import.meta.env.MODE === 'development');

// template 部分
<el-card class="debug-card" v-if="isDevelopment">
```

## 修复说明
1. 添加了 `isDevelopment` 响应式引用，用于存储当前环境是否为开发环境的判断结果
2. 修改了模板中的条件判断，从直接使用 `process.env.NODE_ENV` 改为使用新创建的 `isDevelopment` 引用
3. 使用 `import.meta.env.MODE` 替代 `process.env.NODE_ENV`，这是 Vite 项目中推荐的环境变量访问方式，可以避免 TypeScript 编译错误
4. 这样可以确保在 Vue 3 的模板中正确访问环境信息，避免全局对象未定义的错误

## 验证结果
开发服务器已成功启动，运行在 http://localhost:4001/，没有出现之前的 "_ctx.process is undefined" 错误。页面可以正常加载和渲染，调试卡片也能根据当前环境正确显示或隐藏。

## 后续建议
1. 在 Vue 3 项目中，避免在模板中直接使用全局对象，应通过 script 部分明确定义的变量或引用进行访问
2. 在 Vite 项目中，始终使用 `import.meta.env` 替代 `process.env` 来访问环境变量
3. 对于环境变量的使用，建议在项目中创建统一的环境变量处理工具函数或模块
4. 在进行条件渲染时，优先使用响应式状态而不是直接访问全局对象

修复时间：2023-11-15T10:00:00+08:00