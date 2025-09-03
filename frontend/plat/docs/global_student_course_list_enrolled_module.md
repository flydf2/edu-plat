# 学生课程列表页面 - 已报名课程模块开发

## 功能概述

在学生课程列表页面中添加了"已报名课程"表格模块，位于搜索框和课程列表之间。该模块展示学生已经报名的课程信息，并提供继续学习和取消报名功能。

## 技术实现

### 1. 组件结构修改

在原有页面结构中添加了已报名课程表格：
```vue
<!-- 已报名课程表格 -->
<div class="enrolled-courses">
  <h2>我已报名的课程</h2>
  <el-table v-loading="loadingEnrolledCourses" :data="enrolledCourses" style="width: 100%">
    <el-table-column prop="title" label="课程名称" width="300" />
    <el-table-column prop="teacherName" label="教师" width="180" />
    <el-table-column label="学习进度" width="180">
      <template #default="scope">
        <el-progress :percentage="scope.row.progress" :status="scope.row.progress === 100 ? 'success' : 'normal'" />
      </template>
    </el-table-column>
    <el-table-column prop="lastStudyTime" label="最后学习时间" width="180" />
    <el-table-column label="操作" width="180" fixed="right">
      <template #default="scope">
        <el-button type="primary" size="small" @click="continueStudy(scope.row.id)">继续学习</el-button>
        <el-button type="danger" size="small" @click="unEnrollCourse(scope.row.id)" v-if="scope.row.progress < 100">取消报名</el-button>
      </template>
    </el-table-column>
  </el-table>
  <div v-if="enrolledCourses.length === 0 && !loadingEnrolledCourses" class="no-data">
    您还没有报名任何课程
  </div>
</div>
```

### 2. 数据结构定义

添加了已报名课程的数据接口：
```typescript
// 已报名课程接口定义
declare interface EnrolledCourse {
  id: number
  title: string
  teacherName: string
  progress: number
  lastStudyTime: string
}
```

### 3. 状态管理

添加了已报名课程相关的状态：
```typescript
// 已报名课程数据
const enrolledCourses = ref<EnrolledCourse[]>([])
const loadingEnrolledCourses = ref(false)
```

### 4. 功能实现

实现了加载已报名课程、继续学习和取消报名的功能：
```typescript
// 加载已报名课程
const loadEnrolledCourses = async () => {
  try {
    loadingEnrolledCourses.value = true
    const response = await userAPI.getEnrolledCourses()
    
    // 格式化最后学习时间
    enrolledCourses.value = response.data.map((course: any) => ({
      id: course.course_id,
      title: course.course_title,
      teacherName: course.teacher_name,
      progress: course.progress || 0,
      lastStudyTime: course.last_study_time ? new Date(course.last_study_time).toLocaleString() : '未开始学习'
    }))
  } catch (error) {
    ElMessage.error('获取已报名课程失败')
    console.error('获取已报名课程失败:', error)
  } finally {
    loadingEnrolledCourses.value = false
  }
}

// 继续学习
const continueStudy = (courseId: number) => {
  router.push(`/student/courses/${courseId}/learn`)
}

// 取消报名
const unEnrollCourse = async (courseId: number) => {
  try {
    await userAPI.unEnrollCourse(courseId)
    ElMessage.success('取消报名成功')
    // 重新加载已报名课程
    await loadEnrolledCourses()
  } catch (error) {
    ElMessage.error('取消报名失败')
    console.error('取消报名失败:', error)
  }
}
```

### 5. 初始化加载

修改了页面初始化加载逻辑，同时加载课程列表和已报名课程：
```typescript
// 初始加载数据
onMounted(async () => {
  await Promise.all([
    loadCourses(),
    loadEnrolledCourses()
  ])
})
```

### 6. 样式设计

添加了已报名课程模块的CSS样式：
```scss
.enrolled-courses {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 30px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);

  h2 {
    font-size: 1.5rem;
    color: #303133;
    margin-bottom: 20px;
    padding-bottom: 10px;
    border-bottom: 1px solid #f0f0f0;
  }

  .no-data {
    text-align: center;
    padding: 30px 0;
    color: #909399;
  }
}
```

## 使用的API接口

1. `userAPI.getEnrolledCourses()` - 获取已报名课程列表
2. `userAPI.unEnrollCourse(courseId)` - 取消课程报名

## 待改进事项

1. 添加已报名课程的分页功能
2. 实现课程搜索和筛选
3. 添加课程分类和难度级别筛选
4. 优化加载状态和错误提示
5. 添加课程完成证书展示功能

## 总结

本次开发在学生课程列表页面成功添加了已报名课程模块，提升了用户体验，使学生能够更方便地管理和继续学习已报名的课程。代码结构清晰，遵循了项目的技术栈和风格规范。