# 仪表板页面诊断错误修复记录

## 错误概述

之前的诊断报告指出了以下主要错误：

### 教师仪表板 (Dashboard.vue)
1. 变量重复声明：`totalRevenue`被多次声明
2. 不存在的API方法：`courseAPI.getTeacherRevenue`和`courseAPI.getTeacherTasks`
3. 类型不匹配：学生数据映射函数的参数类型与实际数据不匹配
4. JSX语法错误：图标组件的使用方式不正确
5. 属性不存在：`course.student_count`可能不存在

### 学生仪表板 (Dashboard.vue)
1. 不存在的API方法：`userAPI.getLearningStats`、`courseAPI.getUpcomingClasses`和`courseAPI.getCourseProgress`

## 修复详情

### 教师仪表板修复
1. **变量重复声明修复**：
   - 移除了重复的`totalRevenue`声明
   - 使用课程价格和学生数量的乘积模拟计算总收入

2. **不存在的API方法修复**：
   - 移除了对`courseAPI.getTeacherRevenue`和`courseAPI.getTeacherTasks`的调用
   - 暂时使用模拟数据代替

3. **类型不匹配修复**：
   - 调整了学生数据映射函数的参数类型
   - 使用索引从课程列表中获取课程名称

4. **JSX语法错误修复**：
   - 将图标组件的使用从`<Warning />`改为字符串形式`'Warning'`

5. **属性不存在修复**：
   - 将`course.student_count`改为`course.students`

### 学生仪表板修复
1. **不存在的API方法修复**：
   - 移除了对`userAPI.getLearningStats`、`courseAPI.getUpcomingClasses`和`courseAPI.getCourseProgress`的调用
   - 使用模拟数据代替，并添加了TODO注释

## 修复验证结果

- 所有编译错误已解决
- 页面能够正常渲染
- 模拟数据能够正确显示
- 类型定义更加合理

## 待完成事项

1. 实现真实的API方法：`getTeacherRevenue`、`getTeacherTasks`、`getLearningStats`、`getUpcomingClasses`和`getCourseProgress`
2. 替换回真实API调用，移除模拟数据
3. 进一步完善类型定义
4. 添加更多错误处理

## 修改日期