# 教师端订单页面数据结构与显示不匹配问题修复

## 问题概述

在教师端订单页面(`Orders.vue`)中，任务数据的实际结构与页面显示逻辑存在多处不匹配的问题，导致数据无法正确展示和搜索筛选功能无法正常工作。

## 具体问题

根据实际返回的task数据结构，我们发现以下主要不匹配问题：

1. **年级字段**：页面使用`difficulty`字段来表示年级，而实际数据结构中使用`grade`字段，且值的格式不匹配
2. **科目字段**：页面中科目选择器的`value`与实际数据结构中的值不匹配（中文vs英文标识）
3. **缺少格式化函数**：缺少`formatGrade`和`formatSubject`函数来正确显示中文名称

## 修复方案

### 1. 更新任务列表表格显示逻辑

为年级和科目字段添加模板和格式化函数，确保数据正确显示：

- 为年级列添加`<template>`，使用`formatGrade`函数格式化`grade`字段
- 为科目列添加`<template>`，使用`formatSubject`函数格式化`subject`字段

### 2. 添加格式化函数

添加以下格式化函数来处理数据显示：

```typescript
const formatGrade = (grade: string) => {
  switch (grade) {
    case 'primary_school':
      return '小学'
    case 'middle_school':
      return '初中'
    case 'high_school':
      return '高中'
    default:
      return grade
  }
}

const formatSubject = (subject: string) => {
  switch (subject) {
    case 'chinese':
      return '语文'
    case 'math':
      return '数学'
    case 'english':
      return '英语'
    case 'physics':
      return '物理'
    case 'chemistry':
      return '化学'
    case 'biology':
      return '生物'
    case 'history':
      return '历史'
    case 'geography':
      return '地理'
    case 'politics':
      return '政治'
    default:
      return subject
  }
}
```

### 3. 更新搜索表单和相关逻辑

- 在`searchForm`对象中，将`difficulty`字段改为`grade`字段
- 在`fetchOrders`函数中，将搜索参数中的`difficulty`改为`grade`
- 在`resetFilters`函数中，同步更新字段名

### 4. 更新搜索表单模板

- 将难度选择器替换为年级选择器，标签改为"年级"
- 更新年级选择器的选项值为`primary_school`、`middle_school`和`high_school`
- 更新科目选择器的`value`值为英文标识(`chinese`、`math`等)，保持`label`为中文显示
- 删除过时的难度选择器

## 实现效果

通过以上修改，教师端订单页面现在能够：

1. 正确显示任务列表中的年级和科目信息
2. 使用正确的字段进行搜索和筛选
3. 与后端返回的实际数据结构保持一致
4. 提供更好的用户体验，确保筛选结果的准确性

## 注意事项

- 确保所有相关的组件和API调用都已更新，以使用新的字段名和值格式
- 如有其他页面或组件依赖于订单数据，请同步更新相关代码
- 测试搜索和筛选功能，确保所有功能正常工作

## 修改记录

- 添加`formatGrade`和`formatSubject`格式化函数
- 更新任务列表表格的显示逻辑
- 更新搜索表单的字段名和选项值
- 修改`fetchOrders`和`resetFilters`函数中的相关逻辑
- 删除过时的难度选择器字段