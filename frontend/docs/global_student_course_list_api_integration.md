# 学生课程列表页面API集成修改报告

## 修改概述

本报告记录了对`/src/views/student/CourseList.vue`页面的修改工作。主要将页面中的模拟测试数据替换为真实API接口数据，实现了课程列表的动态加载和搜索功能。

## 修改详情

### 1. 添加必要的API导入
- 导入了`courseAPI`以获取课程数据
- 导入了相应的类型定义：`Course`和`SearchCourseParams`
- 添加了`onMounted`钩子以支持组件挂载时加载数据

```typescript
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Search, User } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { courseAPI } from '@/api/course'
import type { Course as ApiCourse, SearchCourseParams } from '@/api/course'
```

### 2. 调整接口定义
- 定义了`CategoryMap`接口用于分类ID到名称的映射
- 保留了本地`Course`接口定义，适配页面展示需求

```typescript
// 本地课程接口定义，适配页面展示需求
declare interface Course {
  id: number
  title: string
  category: string
  level: string
  image: string
  price: number
  teacherName: string
  teacherAvatar: string
  rating: number
  reviewCount: number
  studentCount: number
}

// 分类ID到名称的映射
declare interface CategoryMap {
  [key: number]: string
}
```

### 3. 实现获取课程分类的功能
- 添加了`loadCategories`函数，用于获取课程分类数据
- 使用`categoryMap`存储分类ID到名称的映射
- 添加了`categoriesLoaded`状态标志，确保分类数据加载完成后再加载课程

```typescript
// 分类名称映射
const categoryMap = ref<CategoryMap>({})
const categoriesLoaded = ref(false)

// 获取课程分类
const loadCategories = async () => {
  try {
    const response = await courseAPI.getCourseCategories()
    const map: CategoryMap = {}
    response.forEach(category => {
      map[category.id] = category.name
    })
    categoryMap.value = map
    categoriesLoaded.value = true
  } catch (error) {
    ElMessage.error('获取课程分类失败')
    console.error('获取课程分类失败:', error)
  }
}
```

### 4. 重构获取课程数据的函数
- 将`loadCourses`函数修改为异步函数
- 等待分类数据加载完成后再加载课程
- 构建API请求参数，包括分页和搜索条件
- 调用`courseAPI.getCourseList`获取课程数据
- 将API返回的数据转换为页面所需的格式

```typescript
// 加载课程数据
const loadCourses = async () => {
  try {
    // 等待分类加载完成
    if (!categoriesLoaded.value) {
      await loadCategories()
    }

    const params: SearchCourseParams = {
      page: pagination.currentPage,
      page_size: pagination.pageSize
    }

    // 添加搜索条件
    if (searchForm.keyword) {
      params.keyword = searchForm.keyword
    }

    // 注意：API使用category_id而不是category
    if (searchForm.category) {
      // 查找分类ID
      const categoryId = Object.keys(categoryMap.value).find(
        key => categoryMap.value[Number(key)] === searchForm.category
      )
      if (categoryId) {
        params.category_id = Number(categoryId)
      }
    }

    // 调用API获取课程列表
    const response = await courseAPI.getCourseList(params)

    // 转换API数据为页面所需格式
    courses.value = response.list.map((apiCourse: ApiCourse) => ({
      id: apiCourse.id,
      title: apiCourse.title,
      category: apiCourse.category_id.toString(),
      level: 'intermediate', // API未提供难度级别，暂时硬编码
      image: apiCourse.cover_image,
      price: apiCourse.price,
      teacherName: '未知教师', // 需通过教师ID获取教师信息
      teacherAvatar: 'https://picsum.photos/id/1005/100/100', // 临时默认头像
      rating: apiCourse.rating || 0,
      reviewCount: 0, // API未提供评价数量
      studentCount: apiCourse.student_count || 0
    }))

    pagination.total = response.total
  } catch (error) {
    ElMessage.error('获取课程数据失败')
    console.error('获取课程数据失败:', error)
  }
}
```

### 5. 修改搜索和分页功能
- 将`searchCourses`、`handleSizeChange`和`handleCurrentChange`函数修改为异步函数
- 移除了模拟数据加载，使用真实API调用
- 添加了错误处理

```typescript
// 搜索课程
const searchCourses = async () => {
  try {
    pagination.currentPage = 1
    await loadCourses()
  } catch (error) {
    ElMessage.error('搜索课程失败')
    console.error('搜索课程失败:', error)
  }
}

// 分页大小变化
const handleSizeChange = async (size: number) => {
  pagination.pageSize = size
  await loadCourses()
}

// 当前页码变化
const handleCurrentChange = async (current: number) => {
  pagination.currentPage = current
  await loadCourses()
}
```

### 6. 调整初始数据加载
- 使用`onMounted`钩子进行初始数据加载
- 确保在组件挂载时异步加载课程数据

```typescript
// 初始加载数据
onMounted(async () => {
  await loadCourses()
})
```

## 验证结果

修改完成后，页面现在能够：
1. 正确获取课程分类数据
2. 正确获取课程列表数据
3. 支持按关键词和分类搜索课程
4. 支持分页功能
5. 显示真实的课程信息

## 待完成事项

1. 实现通过教师ID获取教师信息的功能
2. 完善课程难度级别数据的获取
3. 实现评价数量的获取
4. 优化搜索功能，支持更多搜索条件
5. 添加加载状态指示器
6. 完善错误处理机制

修改日期：