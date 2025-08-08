# 课程服务 API 实现记录

## 创建日期
2023-10-15

## 创建目的
实现课程服务相关的前端API接口，包括课程管理、章节管理、课时管理等功能，为前端页面提供数据交互支持。

## 实现的API接口列表

### 1. 课程管理
- `createCourse`: 创建课程
- `getCourseList`: 获取课程列表
- `getCourseDetail`: 获取课程详情
- `updateCourse`: 更新课程
- `deleteCourse`: 删除课程
- `publishCourse`: 发布课程
- `unpublishCourse`: 下架课程
- `searchCourses`: 搜索课程
- `getRecommendedCourses`: 获取推荐课程
- `getCourseCategories`: 获取课程分类
- `getHotCourses`: 获取热门课程

### 2. 章节管理
- `getCourseChapters`: 获取课程章节
- `createChapter`: 创建课程章节
- `updateChapter`: 更新课程章节
- `deleteChapter`: 删除课程章节

### 3. 课时管理
- `createLesson`: 创建课时
- `updateLesson`: 更新课时
- `deleteLesson`: 删除课时

## 数据类型定义

### Course
```typescript
interface Course {
  id: number
  title: string
  description: string
  price: number
  original_price?: number
  teacher_id: number
  cover_image: string
  status: string
  category_id: number
  tags: string[]
  created_at: string
  updated_at: string
  student_count?: number
  rating?: number
}
```

### CreateCourseParams
```typescript
interface CreateCourseParams {
  title: string
  description: string
  price: number
  original_price?: number
  teacher_id: number
  cover_image: string
  category_id: number
  tags?: string[]
}
```

### UpdateCourseParams
```typescript
interface UpdateCourseParams extends Partial<CreateCourseParams> {
  id: number
}
```

### Chapter
```typescript
interface Chapter {
  id: number
  course_id: number
  title: string
  sort_order: number
  created_at: string
  updated_at: string
  lessons?: Lesson[]
}
```

### Lesson
```typescript
interface Lesson {
  id: number
  chapter_id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  sort_order: number
  created_at: string
  updated_at: string
}
```

### CreateChapterParams
```typescript
interface CreateChapterParams {
  course_id: number
  title: string
  sort_order: number
}
```

### UpdateChapterParams
```typescript
interface UpdateChapterParams extends Partial<CreateChapterParams> {
  id: number
}
```

### CreateLessonParams
```typescript
interface CreateLessonParams {
  chapter_id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  sort_order: number
}
```

### UpdateLessonParams
```typescript
interface UpdateLessonParams extends Partial<CreateLessonParams> {
  id: number
}
```

### SearchCourseParams
```typescript
interface SearchCourseParams {
  keyword?: string
  category_id?: number
  teacher_id?: number
  min_price?: number
  max_price?: number
  status?: string
  page: number
  page_size: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}
```

## 接口实现说明
所有API接口均使用封装的`request`函数发送HTTP请求，并根据后端API文档定义了相应的请求参数和返回类型。接口遵循RESTful设计风格，使用不同的HTTP方法表示不同的操作类型。

## 使用示例
```typescript
// 获取课程列表示例
import { courseAPI } from '@/api/course'

async function fetchCourses() {
  try {
    const response = await courseAPI.getCourseList({
      page: 1,
      page_size: 10
    })
    console.log('课程列表:', response.data.list)
    return response.data.list
  } catch (error) {
    console.error('获取课程列表失败:', error)
    throw error
  }
}
```

## 后续建议
1. 根据实际需求补充更多课程服务相关的API接口
2. 实现课程评价和评分相关功能
3. 添加课程收藏和分享功能
4. 实现课程内容的在线播放功能
5. 完善权限控制，确保只有教师可以创建和管理课程
6. 考虑添加批量操作功能，提高管理效率
7. 完善单元测试和集成测试