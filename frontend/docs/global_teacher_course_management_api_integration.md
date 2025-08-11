# 教师课程管理页面API集成记录

## 修改概述
将教师课程管理页面(`/src/views/teacher/CourseManagement.vue`)中的模拟数据替换为真实API调用，实现课程列表加载、搜索、分页和课程操作功能。

## 修改详情

### 1. 导入API和类型定义
```typescript
import { ref, reactive, onMounted } from 'vue'
import { courseAPI } from '@/api/course'
import type { Course as ApiCourse, SearchCourseParams } from '@/api/course'
```

### 2. 定义本地接口
```typescript
// 本地课程接口定义，适配页面展示需求
declare interface Course {
  id: number
  title: string
  image: string
  category: string
  students: number
  rating: number
  status: string
  createdAt: string
}

// 分类ID到名称的映射
declare interface CategoryMap {
  [key: number]: string
}
```

### 3. 实现课程数据加载
```typescript
// 加载课程数据
const loadCourses = async () => {
  loading.value = true
  try {
    const params: SearchCourseParams = {
      page: pagination.currentPage,
      page_size: pagination.pageSize,
      teacher_id: 1 // 临时硬编码教师ID，实际应从用户信息获取
    }

    // 添加搜索条件
    if (searchForm.keyword) {
      params.keyword = searchForm.keyword
    }

    if (searchForm.status) {
      params.status = searchForm.status
    }

    // 调用API获取课程列表
    const response = await courseAPI.getCourseList(params)
    courses.value = response.list
    pagination.total = response.total
  } catch (error) {
    ElMessage.error('获取课程数据失败')
    console.error('获取课程数据失败:', error)
  } finally {
    loading.value = false
  }
}
```

### 4. 重构搜索和分页函数
```typescript
// 搜索课程
const searchCourses = async () => {
  // 重置当前页码
  pagination.currentPage = 1
  await loadCourses()
}

// 处理分页大小变化
const handleSizeChange = async (size: number) => {
  pagination.pageSize = size
  await loadCourses()
}

// 处理当前页码变化
const handleCurrentChange = async (current: number) => {
  pagination.currentPage = current
  await loadCourses()
}
```

### 5. 实现课程操作API调用
```typescript
// 发布课程
const publishCourse = async (courseId: number) => {
  ElMessageBox.confirm('确定要发布这门课程吗？', '确认', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      await courseAPI.publishCourse(courseId)
      ElMessage.success('课程发布成功')
      // 重新加载课程数据
      await loadCourses()
    } catch (error) {
      ElMessage.error('课程发布失败')
      console.error('发布课程失败:', error)
    }
  }).catch(() => {
    // 取消操作
  })
}

// 下架课程和删除课程实现类似...
```

### 6. 初始化数据加载
```typescript
// 初始化加载课程数据
onMounted(async () => {
  await loadCourses()
})
```

## 验证结果
- 课程列表能够从API获取并正确显示
- 搜索功能能够根据关键词过滤课程
- 分页功能正常工作
- 课程发布、下架和删除操作能够通过API正确执行并更新界面

## 待完成事项
1. 替换硬编码的教师ID为动态获取的用户信息
2. 添加课程分类筛选功能
3. 完善错误处理和加载状态显示
4. 实现课程详情查看和编辑功能

## 修改日期