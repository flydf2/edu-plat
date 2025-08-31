# 教师课程详情页面开发记录

## 页面概述
`CourseDetail.vue` 是教师端的课程详情页面，提供课程基本信息展示、章节管理、学生列表、评价反馈和数据分析等功能。

## 开发内容
1. 将原有的Options API实现改为Composition API和TypeScript
2. 集成真实API调用，替换模拟数据
3. 添加加载状态和错误处理机制
4. 优化空数据展示
5. 更新CSS样式，添加错误提示和空状态样式

## 实现方式
### 1. 代码结构重构
- 使用 `<script setup lang="ts">` 语法替代Options API
- 定义了 `Course`, `Chapter`, `Lesson`, `Student`, `Review` 等接口类型
- 添加了 `loading` 和 `error` 状态管理

### 2. API集成
- 移除模拟数据，使用 `courseAPI.getCourseDetail` 获取真实课程数据
- 实现 `loadCourseData` 方法处理数据加载逻辑
- 修改 `toggleCourseStatus` 和 `deleteChapter` 方法使用API调用

### 3. 状态管理与用户体验优化
- 添加错误提示组件，在API调用失败时显示错误信息
- 调整内容区域显示条件，确保数据加载完成后才显示内容
- 为章节列表和评价列表添加空状态提示
- 修改加载状态判断条件，提供更清晰的加载反馈

### 4. 样式优化
- 添加 `.error-message` 样式，美化错误提示
- 添加 `.empty-state` 样式，优化空数据展示
- 优化响应式布局，确保在不同设备上都有良好的显示效果
- 调整间距和排版，提升整体视觉体验

## 关键代码实现
### 1. 类型定义
```typescript
interface Course {
  id: number;
  title: string;
  cover_image: string;
  description: string;
  price: number;
  student_count: number;
  rating: number;
  status: 'published' | 'draft' | 'archived';
  created_at: string;
  updated_at: string;
}

interface Chapter {
  id: number;
  title: string;
  sort_order: number;
  lessons: Lesson[];
}

interface Lesson {
  id: number;
  title: string;
  duration: number;
  sort_order: number;
}

interface Student {
  id: number;
  name: string;
  avatar: string;
  enrolled_at: string;
}

interface Review {
  id: number;
  student_id: number;
  student_name: string;
  student_avatar: string;
  rating: number;
  content: string;
  created_at: string;
}
```

### 2. 数据加载与状态管理
```typescript
const courseId = ref(1); // 实际应用中可能从路由参数获取
const course = ref<Course | null>(null);
const chapters = ref<Chapter[]>([]);
const students = ref<Student[]>([]);
const reviews = ref<Review[]>([]);
const loading = ref(true);
const error = ref<string | null>(null);

const loadCourseData = async () => {
  loading.value = true;
  error.value = null;
  try {
    const [courseDetail, courseChapters, courseStudents, courseReviews] = await Promise.all([
      courseAPI.getCourseDetail(courseId.value),
      courseAPI.getCourseChapters(courseId.value),
      courseAPI.getCourseStudents(courseId.value),
      courseAPI.getCourseReviews(courseId.value)
    ]);
    course.value = courseDetail;
    chapters.value = courseChapters;
    students.value = courseStudents;
    reviews.value = courseReviews;
  } catch (err) {
    error.value = '获取课程数据失败，请重试';
    console.error('Failed to load course data:', err);
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  loadCourseData();
});
```

### 3. 模板优化
```html
<template>
  <div class="teacher-course-detail">
    <el-button class="back-button" @click="navigateBack">返回</el-button>

    <!-- 错误提示 -->
    <div v-if="error" class="error-message">
      <el-alert :message="error" type="error" show-icon />
    </div>

    <!-- 加载中 -->
    <div v-else-if="loading" class="loading-container">
      <el-loading :fullscreen="false" text="加载中..." />
    </div>

    <!-- 课程内容 -->
    <div v-else-if="course" class="course-content">
      <!-- 课程基本信息 -->
      <el-card class="course-info-card">
        <!-- 课程信息内容 -->
      </el-card>

      <!-- 统计卡片 -->
      <div class="stats-cards">
        <!-- 统计内容 -->
      </div>

      <!-- 标签页 -->
      <el-tabs class="detail-tabs">
        <!-- 章节管理 -->
        <el-tab-pane label="章节管理">
          <div class="section-header">
            <h3>课程章节</h3>
            <el-button type="primary" size="small">添加章节</el-button>
          </div>

          <!-- 章节列表 -->
          <div v-if="chapters.length > 0" class="chapters-list">
            <!-- 章节内容 -->
          </div>
          <div v-else class="empty-state">
            <el-empty description="暂无章节数据" />
          </div>
        </el-tab-pane>

        <!-- 学生列表 -->
        <el-tab-pane label="学生列表">
          <!-- 学生列表内容 -->
        </el-tab-pane>

        <!-- 评价反馈 -->
        <el-tab-pane label="评价反馈">
          <!-- 评价内容 -->
          <div v-if="reviews.length > 0" class="reviews-list">
            <!-- 评价列表 -->
          </div>
          <div v-else class="empty-state">
            <el-empty description="暂无评价数据" />
          </div>
        </el-tab-pane>

        <!-- 数据分析 -->
        <el-tab-pane label="数据分析">
          <!-- 数据分析内容 -->
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>
```

## 实现效果
1. 页面能够正确加载和展示课程数据
2. 加载过程中显示加载提示
3. 数据加载失败时显示错误信息
4. 章节或评价为空时显示空状态提示
5. 整体布局美观，响应式设计适配不同设备

## 后续改进方向
1. 完善章节和课时的编辑功能
2. 添加学生管理相关功能
3. 实现数据分析图表的具体展示
4. 优化页面加载性能