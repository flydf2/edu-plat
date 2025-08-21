# 任务申请管理 - 收到的申请列表功能开发

## 功能概述

基于现有的"我申请的任务列表"功能，开发"我收到的申请列表"功能，实现教师用户查看和管理收到的任务申请。

## 主要修改

### 1. API接口新增
- 在`src/api/application.ts`中添加`getReceivedApplications`方法
- 在`src/api/mock/task-service-mock.ts`中添加相应的Mock数据

### 2. 页面功能完善
- 修复`loadReceivedApplications`函数，使用真实API调用
- 添加关键词搜索支持（任务标题、申请人、申请内容）
- 完善申请处理功能（接受/拒绝）
- 统一类型系统，解决类型冲突

### 3. 类型系统统一
- 统一使用`@/api/application`中的`Application`类型
- 修复属性名称映射（avatar -> avatar_url, display_name -> nickname）

## 核心功能

- ✅ 查看收到的申请列表
- ✅ 搜索和筛选申请
- ✅ 查看申请详情
- ✅ 处理申请（接受/拒绝）
- ✅ 联系申请人
- ✅ 分页显示

## 修改文件

- `src/api/application.ts`
- `src/api/mock/task-service-mock.ts`
- `src/views/task/Applications.vue`

## 开发时间

2024年12月30日
