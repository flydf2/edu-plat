# 学生课程详情页面 API 集成记录

## 概述
本文档记录了 `/src/views/student/CourseDetail.vue` 文件从模拟数据到真实 API 数据的集成过程，包括所使用的 API 接口、实现细节和待改进事项。

## API 集成内容

### 1. 导入 API 和类型定义
在文件开头导入了必要的 API 和类型：
```typescript
import { courseAPI } from '@/api/course'
import { userAPI } from '@/api/user'
```

### 2. 课程详情加载
重构了 `loadCourseDetail` 函数，从模拟数据实现更新为调用真实 API：
- 使用 `courseAPI.getCourseDetail(courseId)` 获取课程详情
- 实现了 API 响应数据到前端模型的映射
- 添加了错误处理逻辑
- 增加了对课程章节和课时的加载

```typescript
const loadCourseDetail = async () => {
  try {
    const courseId = Number(route.params.id)
    // 调用API获取课程详情
    const courseDetail = await courseAPI.getCourseDetail(courseId)

    // 映射API数据到课程对象
    course.value = {
      id: courseDetail.id,
      title: courseDetail.title,
      category: courseDetail.category_id.toString(),
      image: courseDetail.cover_image,
      price: courseDetail.price,
      originalPrice: courseDetail.original_price,
      teacherId: courseDetail.teacher_id,
      teacherName: '',
      teacherAvatar: '',
      teacherTitle: '',
      rating: courseDetail.rating || 0,
      reviewCount: 0,
      studentCount: courseDetail.student_count || 0,
      description: courseDetail.description,
      outline: [],
      reviews: []
    }

    // 获取用户报名状态
    await checkEnrollmentStatus(courseId)

    // 获取教师信息
    try {
      const teacherInfo = await userAPI.getTeacherInfo(courseDetail.teacher_id)
      course.value.teacherName = teacherInfo.real_name
      course.value.teacherAvatar = teacherInfo.avatar_url || DEFAULT_STUDENT_AVATAR
      course.value.teacherTitle = teacherInfo.specialty || '教师'
    } catch (error) {
      console.error('获取教师信息失败:', error)
      // 使用默认值
      course.value.teacherName = '未知教师'
      course.value.teacherAvatar = DEFAULT_STUDENT_AVATAR
      course.value.teacherTitle = '教师'
    }

    // 获取课程章节和课时
    await loadCourseChapters(courseId)
  } catch (error) {
    ElMessage.error('获取课程详情失败')
    console.error('加载课程详情失败:', error)
  }
}
```

### 3. 课程章节和课时加载
新增了 `loadCourseChapters` 函数，用于获取和处理课程章节和课时数据：
- 使用 `courseAPI.getCourseChapters(courseId)` 获取章节数据
- 实现了章节和课时数据的映射和格式化
- 添加了时长格式化功能

```typescript
// 加载课程章节和课时
const loadCourseChapters = async (courseId: number) => {
  try {
    const chapters = await courseAPI.getCourseChapters(courseId)

    // 映射章节数据
    course.value.outline = chapters.map(chapter => ({
      title: chapter.title,
      lessons: chapter.lessons?.map(lesson => ({
        title: lesson.title,
        duration: formatDuration(lesson.duration)
      })) || []
    }))
  } catch (error) {
    console.error('获取课程章节失败:', error)
    ElMessage.error('获取课程大纲失败')
  }
}

// 格式化时长（秒转分:秒）
const formatDuration = (seconds: number) => {
  const mins = Math.floor(seconds / 60)
  const secs = seconds % 60
  return `${mins}:${secs < 10 ? '0' : ''}${secs}`
}
```

### 4. 报名课程
更新了 `enrollCourse` 函数，从模拟实现更新为调用真实 API：
- 使用 `userAPI.enrollCourse(courseId)` 提交报名
- 实现了成功/失败回调处理
- 添加了报名成功后学生数量的更新

```typescript
const enrollCourse = async () => {
  try {
    const courseId = Number(route.params.id)
    await userAPI.enrollCourse(courseId)
    ElMessage.success('报名成功！')
    isEnrolled.value = true
    // 更新学生数量
    course.value.studentCount += 1
  } catch (error) {
    console.error('报名课程失败:', error)
    ElMessage.error('报名课程失败，请重试')
  }
}
```

### 5. 添加收藏
更新了 `addToFavorite` 函数，从模拟实现更新为调用真实 API：
- 使用 `userAPI.addToFavorite(courseId)` 添加收藏
- 实现了成功/失败回调处理

```typescript
const addToFavorite = async () => {
  try {
    const courseId = Number(route.params.id)
    await userAPI.addToFavorite(courseId)
    ElMessage.success('收藏成功！')
  } catch (error) {
    console.error('添加收藏失败:', error)
    ElMessage.error('添加收藏失败，请重试')
  }
}
```

## 使用的 API 接口

1. `courseAPI.getCourseDetail(courseId)`: 获取课程详情
2. `courseAPI.getCourseChapters(courseId)`: 获取课程章节和课时
3. `userAPI.getTeacherInfo(teacherId)`: 获取教师信息
4. `userAPI.checkEnrollment(courseId)`: 检查课程报名状态
5. `userAPI.enrollCourse(courseId)`: 报名课程
6. `userAPI.addToFavorite(courseId)`: 添加课程到收藏夹

## 待改进事项

1. 实现课程评价功能的 API 集成
2. 添加课程评价筛选和分页功能
3. 实现学习进度跟踪
4. 添加课程分享功能
5. 优化加载状态和错误处理

## 总结
通过本次开发，CourseDetail.vue 页面已成功从模拟数据迁移到真实 API 数据，实现了课程详情展示、章节浏览、教师信息展示、课程报名和收藏等功能。代码结构更加清晰，错误处理更加完善，用户体验得到提升。后续将继续完善课程评价等功能的 API 集成。