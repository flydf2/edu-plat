# 学生管理页面 API 集成记录

## 页面修改概述

本文档记录了对教师端学生管理页面(`/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/teacher/StudentManagement.vue`)的修改，将测试数据替换为真实API数据。

## 修改内容

### 1. 导入API和类型

添加了`enrollmentAPI`和`StudentCourseInfo`类型的导入，用于获取学生报名信息：

```typescript
import { enrollmentAPI } from '@/api/enrollment'
import type { StudentCourseInfo } from '@/api/enrollment'
```

### 2. 替换学生数据获取逻辑

重写了`fetchStudents`函数，使用以下步骤获取真实数据：

1. 获取教师信息以获取教师ID
2. 使用`enrollmentAPI.getTeacherStudentEnrollments`获取教师的学生报名信息
3. 对每个报名记录，使用`userAPI.getUserInfo`获取学生详细信息
4. 构建包含真实课程名称、报名日期和进度的学生数据

```typescript
// 获取学生数据
const fetchStudents = async () => {
  loading.value = true
  try {
    // 获取教师信息
    const userInfoResponse = await userAPI.getUserProfile()
    const teacherId = userInfoResponse.data.id

    // 获取教师的学生报名信息
    const enrollmentsResponse = await enrollmentAPI.getTeacherStudentEnrollments(teacherId, {
      page: pagination.currentPage,
      page_size: pagination.pageSize
    })

    // 处理学生报名数据
    const studentsWithCourses = []
    for (const enrollment of enrollmentsResponse.data.list) {
      // 获取学生信息
      const studentInfoResponse = await userAPI.getUserInfo(enrollment.student_id)
      const studentInfo = studentInfoResponse.data

      studentsWithCourses.push({
        id: studentInfo.id,
        name: studentInfo.real_name || studentInfo.username,
        avatar: studentInfo.avatar_url || 'https://picsum.photos/40/40',
        email: studentInfo.email || '',
        phone: studentInfo.phone || '',
        courseName: enrollment.course_name,
        enrollDate: enrollment.enroll_date.split('T')[0],
        progress: enrollment.progress
      })
    }

    studentsData.value = studentsWithCourses
    pagination.total = enrollmentsResponse.data.total
  } catch (error) {
    ElMessage.error('获取学生数据失败')
    console.error('获取学生数据失败:', error)
  } finally {
    loading.value = false
  }
}
```

### 3. 保留原课程列表函数

保留了`fetchTeacherCourses`函数定义以避免错误，但不再使用。

## 修改文件列表

- `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/teacher/StudentManagement.vue`
- `/System/Volumes/Data/webcode/service-edt-plat/frontend/docs/global_api_integration_student_management.md` (新增)

## 验证结果

修改后，学生管理页面将：
1. 显示真实的学生信息（姓名、头像、邮箱、电话）
2. 显示学生实际报名的课程名称
3. 显示真实的课程报名日期
4. 显示准确的学习进度

此外，修复了代码中的重复函数声明错误，删除了原始的`fetchTeacherCourses`函数定义，只保留了一个不再使用但为避免错误而保留的版本。

## 待完成事项

1. 添加加载状态优化，避免重复请求
2. 实现搜索功能的真实数据过滤
3. 添加错误处理和重试机制
4. 优化性能，减少循环中的API调用
5. 添加分页加载的动画效果