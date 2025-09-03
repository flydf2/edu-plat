# 管理员课程详情页面开发记录

## 开发概述

本文件记录了管理员课程详情页面（CourseDetail.vue）的开发过程和实现细节。该页面从简单的占位页面被开发为功能完整的课程详情展示和管理界面。

## 开发内容

### 1. 页面结构重构
- 将原有的简单占位页面重构为包含多个功能区块的完整页面
- 实现响应式布局，适配不同屏幕尺寸
- 添加加载状态和错误处理界面

### 2. 数据获取与集成
- 集成`courseAPI`获取课程详情、章节列表等数据
- 集成`userAPI`获取教师信息
- 实现异步数据加载与状态管理
- 添加错误处理和重试机制

### 3. 功能实现
- 课程基本信息展示（标题、封面、描述、价格等）
- 教师信息展示
- 课程状态管理（发布/下架功能）
- 章节和课时管理（查看、删除功能）
- 编辑课程功能（跳转到编辑页面）
- 日期格式化处理

### 4. UI/UX 优化
- 添加卡片式布局和视觉层次
- 实现折叠面板展示章节内容
- 添加状态标签和视觉反馈
- 优化按钮和操作区域布局

## 技术实现

### 核心代码结构
```vue
<template>
  <!-- 页面模板内容 -->
</template>

<script setup lang="ts">
// 导入必要的依赖
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Reading, WarningFilled, Document, Star } from '@element-plus/icons-vue'
import { courseAPI } from '@/api/course'
import type { Course, Chapter, Lesson } from '@/api/course'
import { userAPI } from '@/api/user'
import type { TeacherInfo } from '@/api/user'

// 响应式状态管理
// 数据获取函数
// 业务逻辑处理
// 生命周期钩子
</script>

<style scoped>
/* 样式定义 */
</style>
```

### 关键功能实现

#### 1. 课程详情获取
```typescript
const fetchCourseDetail = async () => {
  try {
    loading.value = true
    error.value = ''

    // 获取课程基本信息
    const courseResponse = await courseAPI.getCourseDetail(courseId)
    course.value = courseResponse.data

    // 获取教师信息
    if (course.value.teacher_id) {
      const teacherResponse = await userAPI.getTeacherInfo(course.value.teacher_id)
      teacherInfo.value = teacherResponse.data
    }

    // 获取课程章节
    const chaptersResponse = await courseAPI.getCourseChapters(courseId)
    chapters.value = chaptersResponse.data

    // 展开第一个章节
    if (chapters.value.length > 0) {
      activeChapter.value = chapters.value[0].id.toString()
    }
  } catch (err) {
    error.value = '获取课程详情失败，请重试'
    console.error('Failed to fetch course detail:', err)
  } finally {
    loading.value = false
  }
}
```

#### 2. 课程发布状态切换
```typescript
const togglePublishStatus = async () => {
  try {
    const action = course.value.status === 'published' ? 'unpublish' : 'publish'
    const actionText = course.value.status === 'published' ? '下架' : '发布'

    ElMessageBox.confirm(
      `确定要${actionText}课程《${course.value.title}》吗？`,
      `${actionText}确认`,
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: action === 'publish' ? 'success' : 'warning'
      }
    )
    .then(async () => {
      if (action === 'publish') {
        await courseAPI.publishCourse(courseId)
      } else {
        await courseAPI.unpublishCourse(courseId)
      }

      ElMessage.success(`课程${actionText}成功`)
      // 重新获取课程详情
      fetchCourseDetail()
    })
    .catch(() => {
      // 取消操作
    })
  } catch (err) {
    ElMessage.error(`课程${action === 'publish' ? '发布' : '下架'}失败`)
    console.error(`Failed to ${action} course:`, err)
  }
}
```

#### 3. 章节和课时删除功能
```typescript
// 删除章节
const deleteChapter = async (chapter: Chapter) => {
  try {
    ElMessageBox.confirm(
      `确定要删除章节《${chapter.title}》吗？`,
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    .then(async () => {
      await courseAPI.deleteChapter(courseId, chapter.id)
      ElMessage.success('章节删除成功')
      // 重新获取章节列表
      const chaptersResponse = await courseAPI.getCourseChapters(courseId)
      chapters.value = chaptersResponse.data
    })
    .catch(() => {
      // 取消操作
    })
  } catch (err) {
    ElMessage.error('章节删除失败')
    console.error('Failed to delete chapter:', err)
  }
}

// 删除课时
const deleteLesson = async (chapterId: number, lessonId: number) => {
  // 实现逻辑类似删除章节
}
```

## 使用的API接口

1. `courseAPI.getCourseDetail(courseId)` - 获取课程详情
2. `courseAPI.getCourseChapters(courseId)` - 获取课程章节列表
3. `courseAPI.publishCourse(courseId)` - 发布课程
4. `courseAPI.unpublishCourse(courseId)` - 下架课程
5. `courseAPI.deleteChapter(courseId, chapterId)` - 删除章节
6. `courseAPI.deleteLesson(chapterId, lessonId)` - 删除课时
7. `userAPI.getTeacherInfo(teacherId)` - 获取教师信息

## 待实现功能

1. 章节添加功能
2. 课时添加功能
3. 章节编辑功能
4. 课时编辑功能
5. 课程内容预览功能
6. 学生评论管理功能
7. 课程数据统计图表

## 开发日期