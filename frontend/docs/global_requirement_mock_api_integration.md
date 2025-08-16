# 家教需求API模拟实现与集成

## 修改记录概述

- 创建了模拟需求API文件 `/src/api/mock/requirement-mock.ts`
- 更新了 `/src/api/mock/index.ts` 以集成新的需求API
- 实现了发布需求和保存草稿功能

## 详细修改内容

### 1. 创建需求API模拟文件

创建了 `/src/api/mock/requirement-mock.ts` 文件，实现了以下功能：

- 定义了 `Requirement` 接口，包含所有需求相关字段
- 实现了需求的基础模拟数据
- 提供了6个核心API方法：
  - `createRequirement` - 发布新需求
  - `saveDraft` - 保存需求草稿
  - `getRequirementList` - 获取需求列表（可选功能）
  - `getRequirementDetail` - 获取需求详情（可选功能）
  - `updateRequirement` - 更新需求（可选功能）
  - `deleteRequirement` - 删除需求（可选功能）

### 2. 更新API统一管理文件

更新了 `/src/api/mock/index.ts` 文件：

- 添加了 `requirementAPI` 的导入语句
- 将 `requirementAPI` 添加到命名导出列表中
- 在默认导出对象中添加了 `requirement: requirementAPI` 映射

## 技术实现要点

### Requirement 接口设计

接口定义包含以下主要字段：
- 基本信息（标题、科目、难度、年级）
- 教学安排（总课时、课时时长、开始日期）
- 地点信息（地点、位置详情）
- 价格与要求（预算范围、教师性别偏好、教师经验要求）
- 学习目标与难点（学习目标、学习难点）
- 联系方式（联系人姓名、联系电话）
- 状态信息（状态、创建时间、更新时间）

### 模拟数据管理

- 使用内存数组 `mockRequirements` 存储模拟需求数据
- 实现了简单的ID生成机制 `nextId`
- 提供了初始的模拟需求数据（1个已发布需求，1个草稿）

### API实现特点

- 所有API方法均为异步函数，模拟网络延迟
- 使用 `ElMessage` 组件提供操作反馈
- 遵循统一的返回格式，确保与真实API保持一致

## 集成说明

新创建的 `requirementAPI` 已集成到模拟API统一管理系统中，现在可以通过以下两种方式访问：

1. 命名导入方式：`import { requirementAPI } from '@/api/mock'`
2. 默认导入方式：`import mockAPI from '@/api/mock'; mockAPI.requirement`

## 验证状态

修改已完成并集成到项目中，等待开发服务器验证。

## 后续优化方向

1. 可以根据需要扩展更多需求相关API
2. 考虑添加更复杂的过滤和排序功能
3. 增加对文件上传（如学习资料）的支持

修改日期：2024-08-08