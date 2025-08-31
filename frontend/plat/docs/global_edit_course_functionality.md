# 编辑课程功能实现记录

## 功能概述
将原有的创建课程页面修改为支持编辑课程功能，实现了同一页面既能创建新课程，也能编辑已有课程的需求。

## 实现细节

### 1. 路由参数获取
- 使用`useRoute`钩子从路由中获取课程ID
- 使用`computed`属性确保ID变化时能及时响应

```typescript
const route = useRoute()
const courseId = computed(() => route.params.id as string | undefined)
```

### 2. 动态页面标题
- 根据是否存在课程ID动态显示页面标题和描述

```vue
<h1>{{ courseId ? '编辑课程' : '创建新课程' }}</h1>
<p>{{ courseId ? '修改课程信息' : '填写课程信息并发布' }}</p>
```

### 3. 课程数据加载
- 添加`fetchCourseData`函数用于加载课程数据
- 从API获取课程详情并填充表单
- 处理课程大纲数据格式转换
- 设置文件列表显示现有封面图

```typescript
const fetchCourseData = async () => {
  if (!courseId.value) return

  loading.value = true
  try {
    const response = await courseAPI.getCourseDetail(Number(courseId.value))
    const course = response.data

    // 填充课程基本信息
    courseForm.title = course.title
    courseForm.category = course.category_id.toString()
    courseForm.level = course.level
    courseForm.price = course.price
    courseForm.image = course.cover_image
    courseForm.description = course.description
    courseForm.detail = course.detail
    courseForm.status = course.status

    // 处理课程大纲
    if (course.outline && Array.isArray(course.outline)) {
      courseForm.outline = course.outline.map(section => ({
        title: section.title,
        lessons: section.lessons.map(lesson => ({
          title: lesson.title
        }))
      }))
    }

    // 设置文件列表
    if (courseForm.image) {
      fileList.value = [{
        uid: Date.now().toString(),
        name: 'cover.jpg',
        url: courseForm.image
      }]
    }
  } catch (error) {
    console.error('获取课程数据失败:', error)
    errorMessage.value = '获取课程数据失败，请刷新页面重试'
  } finally {
    loading.value = false
  }
}
```

### 4. 表单提交逻辑修改
- 修改`submitCourseForm`函数，根据是否存在课程ID决定调用创建或更新API
- 修正了`updateCourse`方法的参数传递方式

```typescript
// 调用API提交或更新课程
if (courseId.value) {
  await courseAPI.updateCourse({
    id: Number(courseId.value),
    ...submitData
  })
  ElMessage.success('课程更新成功')
} else {
  await courseAPI.createCourseExt(submitData)
  ElMessage.success('课程创建成功')
}
```

### 5. 组件挂载逻辑
- 在组件挂载时，根据是否存在课程ID决定是否加载课程数据

```typescript
onMounted(() => {
  fetchCategories()
  if (courseId.value) {
    fetchCourseData()
  }
})
```

## 接口调用
- 使用`getCourseDetail`接口获取课程详情
- 使用`updateCourse`接口更新课程信息
- 使用`createCourseExt`接口创建新课程
- 使用`getCourseCategories`接口获取课程分类

## 问题与解决方案
- **问题**：`updateCourse`方法调用方式错误
- **解决方案**：修正参数传递方式，将ID和数据合并为一个对象传递

```typescript
// 错误方式
await courseAPI.updateCourse(Number(courseId.value), submitData)

// 正确方式
await courseAPI.updateCourse({
  id: Number(courseId.value),
  ...submitData
})
```

## 验证结果
- 通过浏览器预览验证，页面能够正确加载和显示课程数据
- 创建和编辑功能均正常工作
- 表单验证和错误提示功能正常

## 后续优化
- 添加课程数据本地缓存，防止页面刷新数据丢失
- 实现课程大纲的拖拽排序功能
- 添加课程编辑成功后的跳转和提示
- 优化大文件上传的体验，添加进度条