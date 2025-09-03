# 教师统计API接口文档

## 创建日期
2024-01-15

## 创建目的
为前端教师列表和教师详情页面提供统计数据支持，包括教师整体统计、个人详细统计和相似教师推荐功能。

## API接口列表

### 1. 获取教师统计信息

**接口地址：** `GET /api/v1/courses/teachers/stats`

**功能描述：** 获取教师整体统计数据，支持按条件筛选

**请求参数：**
- `subjects[]` (可选): 学科数组，如 `subjects=数学&subjects=物理`
- `grades[]` (可选): 年级数组，如 `grades=高中&grades=初中`
- `price_min` (可选): 最低价格，如 `price_min=100`
- `price_max` (可选): 最高价格，如 `price_max=300`
- `rating_min` (可选): 最低评分，如 `rating_min=4.5`
- `experience_min` (可选): 最低经验年限，如 `experience_min=3`

**响应示例：**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_teachers": 156,
    "average_rating": 4.7,
    "average_price": 245.5,
    "average_experience": 5.2,
    "total_courses": 892,
    "total_students": 3245,
    "total_hours": 15680,
    "subject_distribution": [
      {
        "subject": "数学",
        "count": 45,
        "percentage": 28.8
      },
      {
        "subject": "英语",
        "count": 32,
        "percentage": 20.5
      }
    ],
    "experience_distribution": [
      {
        "range": "3-5年",
        "count": 58,
        "percentage": 37.2
      },
      {
        "range": "5-10年",
        "count": 45,
        "percentage": 28.8
      }
    ],
    "rating_distribution": [
      {
        "range": "4.5-4.8分",
        "count": 67,
        "percentage": 42.9
      },
      {
        "range": "4.8分以上",
        "count": 45,
        "percentage": 28.8
      }
    ]
  },
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### 2. 获取教师详细统计

**接口地址：** `GET /api/v1/courses/teachers/{teacher_id}/stats`

**功能描述：** 获取指定教师的详细统计数据

**路径参数：**
- `teacher_id`: 教师ID

**请求参数：**
- 无

**响应示例：**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_courses": 12,
    "total_students": 156,
    "total_hours": 892,
    "total_revenue": 45600.0,
    "completion_rate": 85.5,
    "average_rating": 4.8,
    "rating_count": 89,
    "response_time": 2.5,
    "recent_courses": [
      {
        "id": 123,
        "title": "高中数学基础课程",
        "status": "active",
        "student_count": 25,
        "created_at": "2024-01-10T08:00:00Z"
      }
    ],
    "recent_reviews": [
      {
        "id": 456,
        "reviewer_name": "学生家长王先生",
        "rating": 5,
        "comment": "老师教学非常认真负责，对孩子的学习帮助很大。",
        "created_at": "2023-11-20T14:30:00Z"
      }
    ]
  },
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### 3. 获取相似教师推荐

**接口地址：** `GET /api/v1/courses/teachers/{teacher_id}/similar`

**功能描述：** 基于当前教师的学科、经验和价格范围，推荐相似的教师

**路径参数：**
- `teacher_id`: 教师ID

**请求参数：**
- `limit` (可选): 推荐数量，默认3个，如 `limit=5`

**响应示例：**
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 124,
      "user_id": 1024,
      "real_name": "刘老师",
      "avatar_url": "https://example.com/avatar1.jpg",
      "subjects": ["数学", "物理"],
      "grades": ["高中"],
      "experience_years": 6,
      "university": "清华大学",
      "major": "数学",
      "hourly_rate": 220,
      "rating": 4.8
    },
    {
      "id": 125,
      "user_id": 1025,
      "real_name": "陈老师",
      "avatar_url": "https://example.com/avatar2.jpg",
      "subjects": ["数学", "化学"],
      "grades": ["高中"],
      "experience_years": 7,
      "university": "复旦大学",
      "major": "数学",
      "hourly_rate": 190,
      "rating": 4.7
    }
  ],
  "timestamp": "2024-01-15T10:30:00Z"
}
```

## 数据模型说明

### TeacherStats (教师统计信息)
- `total_teachers`: 教师总数
- `average_rating`: 平均评分
- `average_price`: 平均价格（元/小时）
- `average_experience`: 平均经验年限
- `total_courses`: 课程总数
- `total_students`: 学生总数
- `total_hours`: 授课总时长
- `subject_distribution`: 学科分布统计
- `experience_distribution`: 经验分布统计
- `rating_distribution`: 评分分布统计

### TeacherDetailStats (教师详细统计)
- `total_courses`: 该教师的课程总数
- `total_students`: 该教师的学生总数
- `total_hours`: 该教师的授课总时长
- `total_revenue`: 该教师的总收入
- `completion_rate`: 课程完成率（%）
- `average_rating`: 平均评分
- `rating_count`: 评价数量
- `response_time`: 平均响应时间（小时）
- `recent_courses`: 最近课程列表
- `recent_reviews`: 最近评价列表

### SimilarTeacher (相似教师)
- `id`: 教师ID
- `user_id`: 用户ID
- `real_name`: 真实姓名
- `avatar_url`: 头像URL
- `subjects`: 教学科目数组
- `grades`: 教学年级数组
- `experience_years`: 教学经验年限
- `university`: 毕业院校
- `major`: 专业
- `hourly_rate`: 小时费率
- `rating`: 评分

## 业务逻辑说明

### 相似教师推荐算法
1. **学科匹配**: 优先匹配相同或相近学科
2. **经验范围**: 在±2年经验范围内
3. **价格范围**: 在±30%价格范围内
4. **评分排序**: 按评分从高到低排序
5. **认证状态**: 只推荐已认证的教师

### 统计数据计算
1. **学科分布**: 基于教师的第一学科进行统计
2. **经验分布**: 按年限区间分组统计
3. **评分分布**: 按评分区间分组统计
4. **价格统计**: 基于hourly_rate字段计算

## 注意事项

1. 所有接口都支持跨域访问
2. 统计数据基于实时数据库查询，可能存在轻微延迟
3. 相似教师推荐基于当前教师信息，如果信息不完整可能影响推荐效果
4. 价格和评分统计仅包含已认证的教师
5. 收入统计需要连接order_service数据库

## 错误码说明

- `200`: 成功
- `400`: 请求参数错误
- `500`: 服务器内部错误

## 更新记录

- 2024-01-15: 创建文档，添加三个教师统计相关接口
