# 课程管理相关未开发API

## 1. 学生课程相关

### 1.1 获取学生已报名课程
- **接口描述**：获取学生已报名的所有课程
- **前端调用位置**：`/frontend/src/views/student/Dashboard.vue`
- **状态**：未实现（当前使用模拟数据）
- **建议接口路径**：`/api/student/courses`
- **请求方法**：GET
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "成功",
    "data": {
      "enrolledCourses": 3,
      "learningHours": 12.5,
      "completedLessons": 8,
      "averageScore": 92
    }
  }
  ```

### 1.2 获取近期课程
- **接口描述**：获取学生近期要上的课程
- **前端调用位置**：`/frontend/src/views/student/Dashboard.vue`
- **状态**：未实现（当前使用模拟数据）
- **建议接口路径**：`/api/student/courses/upcoming`
- **请求方法**：GET
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "成功",
    "data": [
      {
        "id": 1,
        "courseName": "高等数学",
        "teacherName": "李老师",
        "date": "2024-07-15",
        "time": "14:00-16:00"
      }
    ]
  }
  ```

### 1.3 获取课程进度
- **接口描述**：获取学生各课程的学习进度
- **前端调用位置**：`/frontend/src/views/student/Dashboard.vue`
- **状态**：未实现（当前使用模拟数据）
- **建议接口路径**：`/api/student/courses/progress`
- **请求方法**：GET
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "成功",
    "data": [
      {
        "id": 1,
        "name": "高等数学",
        "teacher": "李老师",
        "progress": 65
      }
    ]
  }
  ```

## 2. 教师课程相关

### 2.1 获取教师课程列表
- **接口描述**：获取教师创建的所有课程
- **前端调用位置**：`/frontend/src/views/teacher/Dashboard.vue`
- **状态**：未实现（当前使用模拟数据）
- **建议接口路径**：`/api/teacher/courses`
- **请求方法**：GET
- **请求参数**：
  - page: 页码
  - pageSize: 每页数量
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "成功",
    "data": {
      "list": [
        {
          "id": 1,
          "title": "高等数学",
          "students": 30,
          "rating": 4.8
        }
      ],
      "total": 5
    }
  }
  ```

### 2.2 获取课程表现统计
- **接口描述**：获取各课程的学生数量和评分统计
- **前端调用位置**：`/frontend/src/views/teacher/Dashboard.vue`
- **状态**：未实现（当前使用模拟数据）
- **建议接口路径**：`/api/teacher/courses/performance`
- **请求方法**：GET
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "成功",
    "data": [
      {
        "name": "高等数学",
        "students": 30,
        "rating": 4.8
      }
    ]
  }
  ```

### 2.3 获取教师收入
- **接口描述**：获取教师的总收入统计
- **前端调用位置**：`/frontend/src/views/teacher/Dashboard.vue`
- **状态**：未实现（当前使用模拟数据）
- **建议接口路径**：`/api/teacher/revenue`
- **请求方法**：GET
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "成功",
    "data": {
      "total_revenue": 15000
    }
  }
  ```