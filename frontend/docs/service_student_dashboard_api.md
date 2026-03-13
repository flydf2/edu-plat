# 学生仪表板接口文档

## 接口信息
- **接口路径**: `/dashboard/student`
- **请求方法**: GET
- **认证方式**: Bearer Token

## 请求参数
无查询参数

## 请求头
| 字段名 | 类型 | 必须 | 描述 |
|-------|------|------|------|
| Authorization | string | 是 | Bearer Token |
| Content-Type | string | 是 | application/json;charset=UTF-8 |

## 响应数据结构

### 成功响应
```json
{
  "data": {
    "username": "张三",
    "stats": {
      "enrolledCourses": 3,
      "learningHours": 12,
      "completedLessons": 8,
      "averageScore": 85,
      "upcomingClassesCount": 2,
      "progressRate": 65
    },
    "upcoming_classes": [
      {
        "id": 1,
        "courseName": "高等数学基础",
        "teacherName": "李教授",
        "date": "2023-11-15",
        "time": "19:00-21:00"
      },
      {
        "id": 2,
        "courseName": "英语口语进阶",
        "teacherName": "王老师",
        "date": "2023-11-16",
        "time": "15:00-17:00"
      }
    ],
    "course_progress": [
      {
        "id": 1,
        "name": "高等数学基础",
        "teacher": "李教授",
        "progress": 75
      },
      {
        "id": 2,
        "name": "英语口语进阶",
        "teacher": "王老师",
        "progress": 45
      },
      {
        "id": 3,
        "name": "数据结构与算法",
        "teacher": "张老师",
        "progress": 20
      }
    ]
  }
}
```

### 数据字段说明

#### 根级字段
| 字段名 | 类型 | 描述 |
|-------|------|------|
| username | string | 学生姓名 |
| stats | object | 统计数据 |
| upcoming_classes | array | 即将到来的课程列表 |
| course_progress | array | 课程进度列表 | [数据结构](#course-progress-数据结构) |

#### Stats 数据结构
| 字段名 | 类型 | 描述 |
|-------|------|------|
| enrolledCourses | number | 已报名课程数 |
| learningHours | number | 学习时长（小时） |
| completedLessons | number | 已完成课时数 |
| averageScore | number | 平均分数 |
| upcomingClassesCount | number | 即将到来的课程数 |
| progressRate | number | 总体进度率（百分比） |

#### Upcoming Class 数据结构
| 字段名 | 类型 | 描述 |
|-------|------|------|
| id | number | 课程ID |
| courseName | string | 课程名称 |
| teacherName | string | 教师姓名 |
| date | string | 课程日期（YYYY-MM-DD） |
| time | string | 课程时间 |

#### Course Progress 数据结构
| 字段名 | 类型 | 描述 |
|-------|------|------|
| id | number | 课程ID |
| name | string | 课程名称 |
| teacher | string | 教师姓名 |
| progress | number | 课程进度（百分比） |

## 错误响应
| 状态码 | 描述 |
|-------|------|
| 401 | 未授权，请重新登录 |
| 403 | 权限不足 |
| 404 | 请求资源不存在 |
| 500 | 服务器内部错误 |

## 前端调用示例
```javascript
// 加载仪表板数据
const loadDashboardData = async () => {
  try {
    // 使用统一的dashboardAPI加载所有仪表板数据
    const response = await dashboardAPI.getStudentDashboardData()
    const result = response.data || response
    stats.value = result.stats
    username.value = result.username
    upcomingClasses.value = result.upcoming_classes
    progressCourses.value = result.course_progress
  } catch (error) {
    ElMessage.error('加载仪表板数据失败')
    console.error('加载仪表板数据失败:', error)
  }
}
```

## 接口说明
- 接口返回的是完整的响应对象，前端需要从`response.data`中获取实际数据
- 当API服务不可用时，前端会返回mock数据，格式与正常响应保持一致
- 所有数值型字段均为非负整数
- 日期格式统一为YYYY-MM-DD
- 时间格式为HH:MM-HH:MM

---

# 教师仪表板接口文档

## 接口信息
- **接口路径**: `/dashboard/teacher`
- **请求方法**: GET
- **认证方式**: Bearer Token

## 请求参数
无查询参数

## 请求头
| 字段名 | 类型 | 必须 | 描述 |
|-------|------|------|------|
| Authorization | string | 是 | Bearer Token |
| Content-Type | string | 是 | application/json;charset=UTF-8 |

## 响应数据结构

### 成功响应
```json
{
  "data": {
    "stats": {
      "total_students": 120,
      "total_courses": 8,
      "total_lessons": 45,
      "total_revenue": 50000,
      "average_rating": 4.8
    },
    "recent_students": [
      {
        "id": 1,
        "name": "张三",
        "avatar": "https://example.com/avatar1.jpg",
        "enrolled_date": "2023-11-01",
        "progress": 75
      },
      {
        "id": 2,
        "name": "李四",
        "enrolled_date": "2023-11-02",
        "progress": 45
      }
    ],
    "upcoming_classes": [
      {
        "id": 1,
        "course_id": 101,
        "course_title": "高等数学基础",
        "student_id": 1,
        "student_name": "张三",
        "start_time": "2023-11-15 19:00:00",
        "status": "scheduled"
      },
      {
        "id": 2,
        "course_id": 102,
        "course_title": "英语口语进阶",
        "student_id": 2,
        "student_name": "李四",
        "start_time": "2023-11-16 15:00:00",
        "status": "scheduled"
      }
    ]
  }
}
```

### 数据字段说明

#### 根级字段
| 字段名 | 类型 | 描述 |
|-------|------|------|
| stats | object | 统计数据 |
| recent_students | array | 最近学生列表 |
| upcoming_classes | array | 即将到来的课程列表 |

#### Stats 数据结构
| 字段名 | 类型 | 描述 |
|-------|------|------|
| total_students | number | 总学生数 |
| total_courses | number | 总课程数 |
| total_lessons | number | 总课时数 |
| total_revenue | number | 总收入 |
| average_rating | number | 平均评分 |

#### Recent Student 数据结构
| 字段名 | 类型 | 描述 |
|-------|------|------|
| id | number | 学生ID |
| name | string | 学生姓名 |
| avatar | string | 学生头像（可选） |
| enrolled_date | string | 报名日期（YYYY-MM-DD） |
| progress | number | 学习进度（百分比） |

#### Upcoming Class 数据结构
| 字段名 | 类型 | 描述 |
|-------|------|------|
| id | number | 课程ID |
| course_id | number | 课程编号 |
| course_title | string | 课程标题 |
| student_id | number | 学生ID |
| student_name | string | 学生姓名 |
| start_time | string | 开始时间（YYYY-MM-DD HH:MM:SS） |
| status | string | 课程状态 |

## 错误响应
| 状态码 | 描述 |
|-------|------|
| 401 | 未授权，请重新登录 |
| 403 | 权限不足 |
| 404 | 请求资源不存在 |
| 500 | 服务器内部错误 |

## 前端调用示例
```javascript
// 加载教师仪表板数据
const loadTeacherDashboardData = async () => {
  try {
    const response = await dashboardAPI.getTeacherDashboardData()
    const result = response.data || response
    teacherStats.value = result.stats
    recentStudents.value = result.recent_students
    upcomingClasses.value = result.upcoming_classes
  } catch (error) {
    ElMessage.error('加载教师仪表板数据失败')
    console.error('加载教师仪表板数据失败:', error)
  }
}
```

## 接口说明
- 接口返回的是完整的响应对象，前端需要从`response.data`中获取实际数据
- 当API服务不可用时，前端会返回mock数据，格式与正常响应保持一致
- 所有数值型字段均为非负整数
- 日期格式统一为YYYY-MM-DD
- 时间格式为YYYY-MM-DD HH:MM:SS
- status字段可能的值：scheduled（已安排）、completed（已完成）、cancelled（已取消）