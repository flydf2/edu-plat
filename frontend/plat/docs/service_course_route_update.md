# 课程相关路由配置更新文档

## 概述

本文档记录了课程相关页面路由配置的更新内容。由于课程相关页面已独立放置到 `/views/course/` 目录下，需要更新学生端和教师端的路由配置文件，以确保路由能够正确指向新的文件位置。

## 更新内容

### 学生端路由更新 (student.js)

将以下课程相关页面的组件导入路径从 `../views/student/` 更新为 `../views/course/student/`：

1. **StudentCourseList** (课程列表)
   - 原路径：`../views/student/CourseList.vue`
   - 新路径：`../views/course/student/CourseList.vue`

2. **StudentCourseDetail** (课程详情)
   - 原路径：`../views/student/CourseDetail.vue`
   - 新路径：`../views/course/student/CourseDetail.vue`

3. **StudentCourseLearn** (在线学习)
   - 原路径：`../views/student/CourseLearn.vue`
   - 新路径：`../views/course/student/CourseLearn.vue`

### 教师端路由更新 (teacher.js)

将以下课程相关页面的组件导入路径从 `../views/teacher/` 更新为 `../views/course/teacher/`：

1. **TeacherCourseManagement** (课程管理)
   - 原路径：`../views/teacher/CourseManage.vue`
   - 新路径：`../views/course/teacher/CourseManage.vue`

2. **TeacherCreateCourse** (创建课程)
   - 原路径：`../views/teacher/CreateCourse.vue`
   - 新路径：`../views/course/teacher/CreateCourse.vue`

3. **TeacherEditCourse** (编辑课程)
   - 原路径：`../views/teacher/CreateCourse.vue`
   - 新路径：`../views/course/teacher/CreateCourse.vue`

4. **TeacherCourseDetail** (课程详情)
   - 原路径：`../views/teacher/CourseDetail.vue`
   - 新路径：`../views/course/teacher/CourseDetail.vue`

5. **TeacherCourseContent** (课程内容管理)
   - 原路径：`../views/teacher/CourseContent.vue`
   - 新路径：`../views/course/teacher/CourseContent.vue`

6. **TeacherCreateCourseContent** (创建课程内容)
   - 原路径：`../views/teacher/CourseContent.vue`
   - 新路径：`../views/course/teacher/CourseContent.vue`

## 文件结构变更

更新后的课程相关文件结构如下：

```
/views/course/
├── student/
│   ├── CourseDetail.vue
│   ├── CourseLearn.vue
│   └── CourseList.vue
└── teacher/
    ├── CourseContent.vue
    ├── CourseDetail.vue
    ├── CourseManage.vue
    ├── CreateCourse.vue
    └── CreateTask.vue
```

## 技术实现

所有路由更新都是通过修改 `student.js` 和 `teacher.js` 文件中的组件导入路径实现的。路由的其他配置（如路径、名称、元信息等）保持不变。

## 注意事项

1. 确保所有更新的路由路径都与实际的文件位置一致。
2. 后续添加新的课程相关页面时，应直接使用新的文件结构路径。
3. 如果发现路由无法正常访问，应检查组件导入路径是否正确。
4. 此更新不影响前端页面的功能和用户体验，仅优化了项目文件结构。

## 更新日期

2023年11月