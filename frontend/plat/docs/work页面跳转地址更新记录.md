# Work页面跳转地址更新记录

## 更新概述
本次更新修复了work页面中的跳转地址，使其与当前路由配置保持一致。

## 更新详情

### 1. TeacherOnlineDetail.vue
- **更新前**: `/course/teacher/create-course` → **更新后**: `/teacher/courses/create`
- **更新前**: `/course/teacher/list` → **更新后**: `/teacher/courses`

### 2. TeacherFindStudentDetail.vue
- **更新前**: `/task/student/requirement-list` → **更新后**: `/student/tasks/apply`
- **保持不变**: `/teacher/profile-setup` (路由正确)

### 3. StudentPublishDetail.vue
- **更新前**: `/task/student/create-requirement` → **更新后**: `/student/tasks/create`
- **更新前**: `/task/student/requirement-list` → **更新后**: `/student/tasks/apply`

### 4. TeacherPublishDetail.vue
- **更新前**: `/course/teacher/create-course` → **更新后**: `/teacher/courses/create`
- **更新前**: `/course/teacher/list` → **更新后**: `/teacher/courses`

### 5. StudentOnlineDetail.vue
- **更新前**: `/course/student/list` → **更新后**: `/student/courses`
- **保持不变**: `/student/progress` (路由正确)

### 6. StudentTutorDetail.vue
- **更新前**: `/task/student/create-requirement` → **更新后**: `/student/tasks/create`
- **更新前**: `/teacher/list` → **更新后**: `/teachers`

## 路由映射关系

### 教师相关路由
- 创建课程: `/teacher/courses/create`
- 课程管理: `/teacher/courses`
- 个人资料设置: `/teacher/profile-setup`

### 学生相关路由
- 发布需求: `/student/tasks/create`
- 需求列表: `/student/tasks/apply`
- 课程列表: `/student/courses`
- 学习进度: `/student/progress`

### 公共路由
- 教师列表: `/teachers`

## 更新原因
1. 原跳转地址使用了不存在的路由路径
2. 需要与当前路由配置保持一致
3. 确保用户点击按钮后能正确跳转到目标页面

## 更新日期
2024年12月30日

## 更新状态
✅ 已完成
