# 课程详情页面开发文档

## 功能概述
CourseDetail.vue 是教师端的课程详情页面，提供了课程信息展示、章节管理、学生列表、评价反馈和数据分析等功能模块。

## 页面结构
1. **课程基本信息**：展示课程标题、封面、价格、学生数、评分等基本信息
2. **统计数据卡片**：展示已报名学生、总收入、平均评分、浏览次数等关键指标
3. **标签页内容**：
   - 课程章节：管理课程的章节和课时
   - 学生列表：查看已报名学生信息和学习进度
   - 评价反馈：查看学生对课程的评价
   - 数据分析：展示学习进度分布和收入趋势图表

## 核心功能实现

### 1. 数据获取与API集成
```typescript
// 并行加载课程数据、学生数据和评价数据
const [courseRes, studentsRes, reviewsRes] = await Promise.all([
  courseAPI.getCourseDetail(courseId),
  courseAPI.getCourseStudents(courseId),
  courseAPI.getCourseReviews(courseId)
])
```

### 2. 数据分析图表
使用ECharts实现了两个图表：
- **学习进度分布**：饼图展示学生的学习进度分布情况
- **收入趋势**：柱状图展示课程的月度收入趋势

```typescript
// 初始化图表
const initCharts = () => {
  // 学习进度分布图表
  if (progressChartRef.value) {
    progressChart.value = echarts.init(progressChartRef.value)
    progressChart.value.setOption({
      // 图表配置...
    })
  }

  // 收入趋势图表
  if (earningsChartRef.value) {
    earningsChart.value = echarts.init(earningsChartRef.value)
    earningsChart.value.setOption({
      // 图表配置...
    })
  }
}
```

### 3. 章节管理功能
实现了章节的添加、编辑和删除功能：
```typescript
// 添加章节
const addChapter = async () => {
  // 实现逻辑...
}

// 编辑章节
const editChapter = async (chapter: any) => {
  // 实现逻辑...
}

// 删除章节
const deleteChapter = async (chapterId: number) => {
  // 实现逻辑...
}
```

### 4. 响应式设计
页面适配不同屏幕尺寸：
```css
@media (max-width: 768px) {
  .course-header {
    flex-direction: column;
  }
  
  .course-image img {
    width: 100%;
    max-width: 300px;
  }
  
  .stats-cards {
    grid-template-columns: 1fr;
  }
  
  .charts-container {
    grid-template-columns: 1fr;
  }
}
```

## 类型定义
```typescript
// 课程类型定义
interface Course {
  id: number
  title: string
  description: string
  cover: string
  price: number
  studentCount: number
  rating: number | null
  status: string
  totalEarnings: number | null
  viewCount: number | null
  chapters: Array<{...}>
}

// 学生类型定义
interface Student {
  id: number
  name: string
  email: string
  enrolledAt: string
  progress: number
  lastActive: string
}

// 评价类型定义
interface Review {
  id: number
  student: {...}
  rating: number
  content: string
  createdAt: string
}
```

## 错误处理
```typescript
const loadCourseData = async () => {
  loading.value = true
  error.value = null
  try {
    // 数据加载逻辑...
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载课程数据失败'
    ElMessage.error(error.value)
  } finally {
    loading.value = false
  }
}
```

## 优化方向
1. **数据缓存**：实现课程数据缓存机制，减少重复请求
2. **图表数据API集成**：替换模拟数据，接入真实的图表数据API
3. **章节拖拽排序**：实现章节和课时的拖拽排序功能
4. **学生学习行为分析**：增加更详细的学生学习行为分析功能
5. **导出功能**：实现学生列表和评价数据的导出功能