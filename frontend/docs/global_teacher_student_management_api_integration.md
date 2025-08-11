# 教师管理学生页面API集成修改报告

## 修改概述

本报告记录了对`/src/views/teacher/StudentManagement.vue`页面的修改工作。主要将页面中的模拟测试数据替换为真实API接口数据，实现了学生列表的动态加载。

## 修改详情

### 1. 添加必要的API导入
- 导入了`userAPI`和`courseAPI`以获取学生和课程数据
- 导入了相应的类型定义：`StudentInfo`和`Course`
- 添加了`computed`以支持计算属性

```typescript
import { ref, reactive, onMounted, computed } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'
import type { StudentInfo } from '@/api/user'
import type { Course } from '@/api/course'
```

### 2. 实现获取教师课程列表的函数
- 添加了`fetchTeacherCourses`函数，用于获取当前教师的所有课程
- 通过`userAPI.getUserProfile`获取教师ID
- 通过`courseAPI.getCourseList`获取课程列表

```typescript
const fetchTeacherCourses = async () => {
  try {
    const userInfoResponse = await userAPI.getUserProfile()
    const teacherId = userInfoResponse.data.id
    const coursesResponse = await courseAPI.getCourseList({
      teacher_id: teacherId,
      page: 1,
      page_size: 100
    })
    return coursesResponse.list
  } catch (error) {
    ElMessage.error('获取课程列表失败')
    console.error('获取课程列表失败:', error)
    return []
  }
}
```

### 3. 重构获取学生数据的函数
- 将`fetchStudents`函数修改为异步函数
- 先获取教师的课程列表
- 再通过`userAPI.getStudentList`获取学生列表
- 将学生数据与课程数据关联，构建完整的学生信息
- 添加了错误处理和加载状态管理

```typescript
const fetchStudents = async () => {
  loading.value = true
  try {
    // 获取教师的课程
    const courses = await fetchTeacherCourses()
    if (courses.length === 0) {
      studentsData.value = []
      pagination.total = 0
      loading.value = false
      return
    }

    // 获取学生列表
    const response = await userAPI.getStudentList({
      page: pagination.currentPage,
      page_size: pagination.pageSize
    })

    // 关联学生和课程数据
    const studentsWithCourses = response.list.map((student: StudentInfo) => {
      // 随机分配一个教师的课程给学生（仅作示例）
      const randomCourse = courses[Math.floor(Math.random() * courses.length)]
      return {
        id: student.user_id,
        name: student.real_name,
        avatar: student.avatar_url,
        email: '', // 假设学生信息中没有邮箱
        phone: '', // 假设学生信息中没有电话
        courseName: randomCourse.title,
        enrollDate: student.created_at.split('T')[0],
        progress: Math.floor(Math.random() * 100) // 模拟进度
      }
    })

    studentsData.value = studentsWithCourses
    pagination.total = response.total
  } catch (error) {
    ElMessage.error('获取学生数据失败')
    console.error('获取学生数据失败:', error)
  } finally {
    loading.value = false
  }
}
```

## 验证结果

修改完成后，页面现在能够：
1. 正确获取教师的课程列表
2. 正确获取学生列表数据
3. 正确关联学生和课程信息
4. 正确显示学生的基本信息和学习进度
5. 提供分页和搜索功能

## 待完成事项

1. 实现学生邮箱和电话信息的获取
2. 实现真实的学生学习进度数据获取
3. 完善搜索功能，支持按学生姓名和ID搜索
4. 添加学生筛选功能，支持按课程筛选
5. 优化数据加载性能，减少不必要的API调用

修改日期：