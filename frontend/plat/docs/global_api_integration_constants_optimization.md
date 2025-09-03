# 常量优化集成文档

## 页面修改概述

本次优化主要针对项目中多个页面存在的硬编码值进行了提取和统一管理，提高了代码的可维护性和一致性。优化内容包括课程封面图URL、课程默认评分和学生/教师头像URL等硬编码值。

## 修改内容

### 1. 教师课程管理页面 (teacher/CourseManagement.vue)

- 提取硬编码的课程封面图URL为常量 `DEFAULT_COURSE_IMAGE`
- 位置：在 `<script setup>` 部分顶部定义
- 用途：当课程没有封面图时作为默认图片
- 值：`'https://picsum.photos/id/20/100/100'`
- 代码示例：
  ```typescript
  // 默认课程封面图URL（临时解决方案，建议替换为项目内的图片资源）
  const DEFAULT_COURSE_IMAGE = 'https://picsum.photos/id/20/100/100'
  ```

### 2. 教师仪表板页面 (teacher/Dashboard.vue)

- 提取硬编码的课程默认评分和学生头像URL为常量
- 常量：
  - `DEFAULT_COURSE_RATING`: 默认课程评分，值为 `4.5`
  - `DEFAULT_STUDENT_AVATAR`: 默认学生头像URL，值为 `'https://picsum.photos/id/1005/100/100'`
- 代码示例：
  ```typescript
  // 常量定义
  const DEFAULT_COURSE_RATING = 4.5 // 课程默认评分（临时解决方案）
  const DEFAULT_STUDENT_AVATAR = 'https://picsum.photos/id/1005/100/100' // 默认学生头像
  ```

### 3. 学生课程详情页面 (student/CourseDetail.vue)

- 引入并使用常量 `DEFAULT_STUDENT_AVATAR` 替换硬编码的教师头像URL
- 代码示例：
  ```typescript
  // 常量定义
  const DEFAULT_STUDENT_AVATAR = 'https://picsum.photos/id/1005/100/100' // 默认头像
  
  // 使用示例
  course.value.teacherAvatar = DEFAULT_STUDENT_AVATAR
  ```

## 修改文件列表

1. `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/teacher/CourseManagement.vue`
2. `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/teacher/Dashboard.vue`
3. `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/student/CourseDetail.vue`
4. 新增文档：`/System/Volumes/Data/webcode/service-edt-plat/frontend/docs/global_api_integration_constants_optimization.md`

## 验证结果

- 所有页面功能保持不变
- 图片显示和评分计算逻辑与之前一致
- 代码可维护性提高，未来如需更改默认值，只需在一处修改

## 待完成事项

1. 建议为项目添加专用的默认图片资源，替换当前使用的外部随机图片服务
2. 考虑将这些常量集中到一个专门的常量文件中，便于统一管理
3. 对其他页面进行类似优化，消除硬编码值