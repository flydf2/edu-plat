# 管理员课程管理页面更新记录

## 更新目的
将管理员课程管理页面从使用硬编码测试数据迁移到使用真实API数据，并添加分页、搜索和删除功能，同时将Options API迁移到Composition API。

## 更新内容

### 1. API集成
- 导入并使用`courseAPI`获取课程列表数据
- 导入并使用`userAPI`获取教师信息
- 添加了`fetchCourses`函数用于获取课程数据
- 添加了`getTeacherInfo`函数用于获取教师信息并缓存

### 2. 功能增强
- 添加了搜索功能，支持关键词搜索
- 添加了分页功能，支持调整每页显示数量和页码导航
- 添加了删除课程功能，包含确认对话框
- 更新了表格列名以匹配API响应数据
- 添加了路由导航功能，支持查看和编辑课程

### 3. 代码重构
- 将Options API迁移到Composition API (script setup)
- 使用TypeScript增强类型安全性
- 定义了`Course`、`TeacherInfo`等类型接口
- 添加了响应式状态管理

### 4. UI更新
- 添加了分页控件
- 添加了删除按钮
- 更新了表格数据字段
- 添加了加载状态提示

## 使用的API接口
- `courseAPI.getCourseList`: 获取课程列表，支持分页和关键词搜索
- `userAPI.getTeacherInfo`: 获取教师信息
- `courseAPI.deleteCourse`: 删除课程

## 代码变更
```vue
// 从Options API迁移到Composition API
<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import { courseAPI } from '@/api/course'
import { Course, SearchCourseParams } from '@/api/course'
import { userAPI } from '@/api/user'
import { TeacherInfo } from '@/api/user'

// 搜索关键词
const searchKeyword = ref('')
// 课程列表数据
const courses = ref<Course[]>([])
// 教师信息映射
const teacherMap = ref<Record<number, TeacherInfo>>({})
// 分页数据
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
// 路由
const router = useRouter()

// 获取教师信息
const getTeacherInfo = async (teacherId: number) => {
  if (!teacherMap.value[teacherId]) {
    try {
      const response = await userAPI.getTeacherInfo(teacherId)
      teacherMap.value[teacherId] = response.data
    } catch (error) {
      console.error(`获取教师${teacherId}信息失败`, error)
      teacherMap.value[teacherId] = { id: teacherId, real_name: '未知教师' } as TeacherInfo
    }
  }
  return teacherMap.value[teacherId]
}

// 获取课程列表
const fetchCourses = async () => {
  try {
    const params: SearchCourseParams = {
      keyword: searchKeyword.value,
      page: currentPage.value,
      page_size: pageSize.value
    }

    const response = await courseAPI.getCourseList(params)
    const courseList = response.data.list

    // 获取每个课程的教师信息
    for (const course of courseList) {
      const teacher = await getTeacherInfo(course.teacher_id)
      course.teacher_name = teacher.real_name || '未知教师'
    }

    courses.value = courseList
    total.value = response.data.total
  } catch (error) {
    ElMessage.error('获取课程列表失败')
    console.error('Failed to fetch courses:', error)
  }
}

// 其他函数定义...
</script>
```

## 实现效果
- 课程数据通过API动态获取
- 支持分页浏览和关键词搜索
- 支持删除课程操作
- 教师信息正确显示
- 表格数据实时更新

## 待改进事项
1. 添加课程创建功能
2. 完善课程编辑页面
3. 添加课程详情页面
4. 优化教师信息获取的性能
5. 添加更多筛选条件
6. 实现课程状态切换功能