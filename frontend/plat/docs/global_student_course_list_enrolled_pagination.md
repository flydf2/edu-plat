# 学生课程列表已报名课程模块分页功能实现

## 功能概述
在CourseList.vue页面的"我已报名的课程"表格中添加了分页功能，支持页码切换和每页条数调整，提升了大量已报名课程情况下的用户体验。

## 技术实现

### 1. 分页状态管理
添加了`enrolledPagination`响应式变量来管理分页状态：
```typescript
const enrolledPagination = ref<{ page: number; pageSize: number; total: number }>({
  page: 1,
  pageSize: 10,
  total: 0
})
```

### 2. 分页参数传递
修改`loadEnrolledCourses`函数，添加分页参数支持：
```typescript
const response = await courseAPI.getEnrolledCourses({
  page: enrolledPagination.value.page,
  pageSize: enrolledPagination.value.pageSize
})
```

### 3. 数据处理
根据API文档调整数据映射逻辑，从`response.data`中获取课程列表，并更新总条数：
```typescript
enrolledPagination.value.total = response.total

enrolledCourses.value = response.data.map((item: any) => ({
  id: item.course.id,
  title: item.course.title,
  teacherName: item.teacher_name || '未知教师',
  progress: item.progress || 0,
  lastStudyTime: item.last_study_time ? new Date(item.last_study_time).toLocaleString() : '未开始学习'
}))
```

### 4. 分页组件添加
在已报名课程表格下方添加分页组件：
```html
<div class="pagination-container" v-if="enrolledPagination.total > 0 && !loadingEnrolledCourses">
  <el-pagination
    v-model:current-page="enrolledPagination.page"
    v-model:page-size="enrolledPagination.pageSize"
    :page-sizes="[5, 10, 20]"
    layout="total, sizes, prev, pager, next, jumper"
    :total="enrolledPagination.total"
    @size-change="handleEnrolledSizeChange"
    @current-change="handleEnrolledCurrentChange"
  />
</div>
```

### 5. 分页事件处理
实现分页事件处理函数：
```typescript
// 已报名课程分页 - 页面大小变化
const handleEnrolledSizeChange = async (size: number) => {
  enrolledPagination.value.pageSize = size
  enrolledPagination.value.page = 1
  await loadEnrolledCourses()
}

// 已报名课程分页 - 当前页码变化
const handleEnrolledCurrentChange = async (current: number) => {
  enrolledPagination.value.page = current
  await loadEnrolledCourses()
}
```

## 使用的API接口
- `courseAPI.getEnrolledCourses({ page, pageSize })`: 获取学员已报名课程，支持分页参数
  - 路径: `/api/v1/courses/user/enrollments`
  - 方法: `GET`
  - 参数: `page`(页码), `pageSize`(每页数量)
  - 响应: 包含`data`(课程列表), `total`(总条数), `page`(当前页码), `pageSize`(每页数量)的对象

## 待改进事项
1. 添加课程筛选功能
2. 优化分页样式
3. 添加排序功能
4. 实现课程搜索功能
5. 增加批量操作功能