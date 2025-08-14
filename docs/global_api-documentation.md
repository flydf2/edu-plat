# 家教平台 API 文档

## 1. 文档简介

本文档提供了家教平台用户服务的API接口说明，包括用户注册、登录、信息管理以及教师和学生相关的功能接口。

## 2. 基础信息

### 2.1 服务URL列表
| 服务名称 | 开发环境 | 生产环境 |
|----------|----------|----------|
| user-service | `http://localhost:8080` | `https://api.edt-platform.com/user-service` |
| comment-service | `http://localhost:8083` | `https://api.edt-platform.com/comment-service` |
| course-service | `http://localhost:8081` | `https://api.edt-platform.com/course-service` |
| auth-service | `http://localhost:8082` | `https://api.edt-platform.com/auth-service` |
| file-service | `http://localhost:8084` | `https://api.edt-platform.com/file-service` |
| payment-service | `http://localhost:8085` | `https://api.edt-platform.com/payment-service` |
| order-service | `http://localhost:8086` | `https://api.edt-platform.com/order-service` |
| reminder-service | `http://localhost:8087` | `https://api.edt-platform.com/reminder-service` |

### 2.2 通用响应格式

### 2.2 通用响应格式

```json
{
  "code": 200,
  "message": "success",
  "data": {},
  "errors": null,
  "timestamp": "2023-07-10T10:15:30+08:00"
}
```

- `code`: HTTP状态码
- `message`: 响应信息
- `data`: 响应数据
- `errors`: 错误信息
- `timestamp`: 响应时间

## 3. 公共API（无需认证）

### 3.1 用户注册

**描述**: 注册新用户

**URL**: `/users/register`

**方法**: `POST`

**请求参数**:

```json
{
  "username": "string", // 用户名，必填，3-50个字符
  "email": "string",    // 邮箱，必填，符合邮箱格式
  "password": "string", // 密码，必填，6-20个字符
  "phone": "string",    // 手机号，选填，符合E.164格式
  "role": "string"      // 角色，选填，可选值: student, teacher, admin
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "student1",
    "email": "student1@example.com",
    "phone": "13800138000",
    "role": "student",
    "status": "active",
    "created_at": "2023-07-10T10:15:30+08:00"
  },
  "errors": null,
  "timestamp": "2023-07-10T10:15:30+08:00"
}
```

### 3.2 用户登录

**描述**: 用户登录获取token

**URL**: `/users/login`

**方法**: `POST`

**请求参数**:

```json
{
  "username": "string", // 用户名，必填
  "password": "string"  // 密码，必填
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user": {
      "id": 1,
      "username": "student1",
      "email": "student1@example.com",
      "role": "student"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  },
  "errors": null,
  "timestamp": "2023-07-10T10:20:30+08:00"
}
```

## 4. 认证API（需要token）

> 认证方式: 在请求头中添加 `Authorization: Bearer {token}`

### 4.1 用户管理

#### 4.1.1 获取用户信息

**描述**: 根据ID获取用户信息

**URL**: `/users/{id}`

**方法**: `GET`

**路径参数**:
- `id`: 用户ID，必填

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "student1",
    "email": "student1@example.com",
    "phone": "13800138000",
    "role": "student",
    "real_name": "张三",
    "avatar_url": "https://example.com/avatar.jpg",
    "gender": 1,
    "birth_date": "2005-01-01",
    "status": "active",
    "created_at": "2023-07-10T10:15:30+08:00"
  },
  "errors": null,
  "timestamp": "2023-07-10T10:25:30+08:00"
}
```

#### 4.1.2 更新用户信息

**描述**: 更新用户信息

**URL**: `/users/{id}`

**方法**: `PUT`

**路径参数**:
- `id`: 用户ID，必填

**请求参数**:

```json
{
  "real_name": "string",  // 真实姓名，选填，最多50个字符
  "avatar_url": "string", // 头像URL，选填，符合URL格式
  "gender": 1,             // 性别，选填，可选值: 1(男), 2(女)
  "birth_date": "string"  // 出生日期，选填，格式: YYYY-MM-DD
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "student1",
    "real_name": "张三",
    "avatar_url": "https://example.com/avatar.jpg",
    "gender": 1,
    "birth_date": "2005-01-01"
  },
  "errors": null,
  "timestamp": "2023-07-10T10:30:30+08:00"
}
```

#### 4.1.3 上传头像

**描述**: 上传用户头像

**URL**: `/users/{id}/avatar`

**方法**: `POST`

**路径参数**:
- `id`: 用户ID，必填

**请求参数**:
- `avatar_url`: 头像URL，必填

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "student1",
    "avatar_url": "https://example.com/new-avatar.jpg"
  },
  "errors": null,
  "timestamp": "2023-07-10T10:35:30+08:00"
}
```

#### 4.1.4 删除用户

**描述**: 删除用户

**URL**: `/users/{id}`

**方法**: `DELETE`

**路径参数**:
- `id`: 用户ID，必填

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null,
  "errors": null,
  "timestamp": "2023-07-10T10:40:30+08:00"
}
```

#### 4.1.5 获取用户列表

**描述**: 获取用户列表

**URL**: `/users`

**方法**: `GET`

**查询参数**:
- `page`: 页码，选填，默认为1
- `pageSize`: 每页数量，选填，默认为10
- `role`: 角色，选填，可选值: student, teacher, admin
- `status`: 状态，选填

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "username": "student1",
        "email": "student1@example.com",
        "role": "student",
        "status": "active"
      },
      {
        "id": 2,
        "username": "student2",
        "email": "student2@example.com",
        "role": "student",
        "status": "active"
      }
    ],
    "total": 2,
    "page": 1,
    "size": 10
  },
  "errors": null,
  "timestamp": "2023-07-10T10:45:30+08:00"
}
```

### 4.2 教师管理

#### 4.2.1 教师认证申请

**描述**: 提交教师认证申请

**URL**: `/teachers/{id}/certification`

**方法**: `POST`

**路径参数**:
- `id`: 用户ID，必填

**请求参数**:

```json
{
  "education": "string",        // 学历，必填，最多100个字符
  "major": "string",            // 专业，必填，最多50个字符
  "university": "string",       // 大学，必填，最多100个字符
  "experience_years": 3,         // 教学经验年数，必填，最小0
  "subjects": ["math", "english"], // 教授科目，必填，至少1个
  "certificate_urls": ["https://example.com/cert.jpg"], // 证书URL，选填
  "introduction": "string"      // 个人介绍，必填，最多500个字符
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 3,
    "education": "本科",
    "major": "数学",
    "university": "北京大学",
    "experience_years": 3,
    "subjects": ["math", "english"],
    "certificate_urls": ["https://example.com/cert.jpg"],
    "introduction": "数学专业教师，3年教学经验...",
    "verification_status": "pending",
    "created_at": "2023-07-10T11:00:30+08:00"
  },
  "errors": null,
  "timestamp": "2023-07-10T11:00:30+08:00"
}
```

#### 4.2.2 获取教师详情

**描述**: 获取教师详细信息

**URL**: `/teachers/{id}/profile`

**方法**: `GET`

**路径参数**:
- `id`: 用户ID，必填

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 3,
    "education": "本科",
    "major": "数学",
    "university": "北京大学",
    "experience_years": 3,
    "subjects": ["math", "english"],
    "certificate_urls": ["https://example.com/cert.jpg"],
    "introduction": "数学专业教师，3年教学经验...",
    "verification_status": "approved",
    "hourly_rate": 200.0,
    "location": "北京市",
    "created_at": "2023-07-10T11:00:30+08:00",
    "updated_at": "2023-07-10T11:30:30+08:00"
  },
  "errors": null,
  "timestamp": "2023-07-10T11:15:30+08:00"
}
```

#### 4.2.3 更新教师信息

**描述**: 更新教师信息

**URL**: `/teachers/{id}/profile`

**方法**: `PUT`

**路径参数**:
- `id`: 用户ID，必填

**请求参数**:

```json
{
  "education": "string",        // 学历，选填，最多100个字符
  "major": "string",            // 专业，选填，最多50个字符
  "university": "string",       // 大学，选填，最多100个字符
  "experience_years": 5,         // 教学经验年数，选填，最小0，最大50
  "subjects": ["math", "physics"], // 教授科目，选填，至少1个
  "introduction": "string",     // 个人介绍，选填，最多500个字符
  "hourly_rate": 250.0,          // 小时费率，选填，最小0
  "location": "string"          // 地点，选填，最多100个字符
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 3,
    "education": "硕士",
    "major": "数学",
    "university": "北京大学",
    "experience_years": 5,
    "subjects": ["math", "physics"],
    "introduction": "数学专业教师，5年教学经验...",
    "hourly_rate": 250.0,
    "location": "北京市",
    "updated_at": "2023-07-10T11:30:30+08:00"
  },
  "errors": null,
  "timestamp": "2023-07-10T11:30:30+08:00"
}
```

#### 4.2.4 获取教师列表

**描述**: 获取教师列表

**URL**: `/teachers`

**方法**: `GET`

**查询参数**:
- `page`: 页码，选填，默认为1
- `pageSize`: 每页数量，选填，默认为10
- `subject`: 科目，选填
- `status`: 认证状态，选填
- `location`: 地点，选填

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "user_id": 3,
        "name": "李老师",
        "subjects": ["math", "english"],
        "hourly_rate": 200.0,
        "location": "北京市",
        "verification_status": "approved"
      },
      {
        "id": 2,
        "user_id": 4,
        "name": "王老师",
        "subjects": ["physics", "chemistry"],
        "hourly_rate": 220.0,
        "location": "上海市",
        "verification_status": "approved"
      }
    ],
    "total": 2,
    "page": 1,
    "size": 10
  },
  "errors": null,
  "timestamp": "2023-07-10T11:45:30+08:00"
}
```

#### 4.2.5 更新教师认证状态

**描述**: 更新教师认证状态（管理员权限）

**URL**: `/teachers/{id}/verification`

**方法**: `PUT`

**路径参数**:
- `id`: 用户ID，必填

**请求参数**:

```json
{
  "status": "approved", // 认证状态，必填，可选值: pending, approved, rejected
  "reject_reason": "string" // 拒绝原因，选填，最多500个字符（仅当status为rejected时有效）
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null,
  "errors": null,
  "timestamp": "2023-07-10T12:00:30+08:00"
}
```

#### 4.2.6 通过ID获取教师信息

**描述**: 通过教师ID获取教师信息

**URL**: `/teachers/{id}`

**方法**: `GET`

**路径参数**:
- `id`: 教师ID，必填

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 3,
    "education": "本科",
    "major": "数学",
    "university": "北京大学",
    "experience_years": 3,
    "subjects": ["math", "english"],
    "introduction": "数学专业教师，3年教学经验...",
    "verification_status": "approved",
    "hourly_rate": 200.0,
    "location": "北京市"
  },
  "errors": null,
  "timestamp": "2023-07-10T12:15:30+08:00"
}
```

### 4.3 学生管理

#### 4.3.1 获取学生详情

**描述**: 获取学生详细信息

**URL**: `/students/{id}/profile`

**方法**: `GET`

**路径参数**:
- `id`: 用户ID，必填

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 1,
    "name": "张三",
    "age": 16,
    "grade": "高一",
    "school": "北京四中",
    "learning_subjects": ["math", "english"],
    "avatar_url": "https://example.com/avatar.jpg",
    "learning_goals": "提高数学和英语成绩...",
    "created_at": "2023-07-10T14:00:30+08:00"
  },
  "errors": null,
  "timestamp": "2023-07-10T14:00:30+08:00"
}
```

#### 4.3.2 更新学生信息

**描述**: 更新学生信息

**URL**: `/students/{id}/profile`

**方法**: `PUT`

**路径参数**:
- `id`: 用户ID，必填

**请求参数**:

```json
{
  "name": "string",          // 姓名，必填，最多50个字符
  "age": 16,                  // 年龄，必填，5-22岁
  "grade": "string",         // 年级，必填，最多20个字符
  "school": "string",        // 学校，必填，最多100个字符
  "learning_subjects": ["math", "english"], // 学习科目，必填，至少1个
  "avatar_url": "string",    // 头像URL，选填，符合URL格式
  "learning_goals": "string" // 学习目标，选填，最多500个字符
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 1,
    "name": "张三",
    "age": 16,
    "grade": "高一",
    "school": "北京四中",
    "learning_subjects": ["math", "english", "physics"],
    "avatar_url": "https://example.com/new-avatar.jpg",
    "learning_goals": "提高数学、英语和物理成绩...",
    "updated_at": "2023-07-10T14:30:30+08:00"
  },
  "errors": null,
  "timestamp": "2023-07-10T14:30:30+08:00"
}
```

#### 4.3.3 获取学生列表

**描述**: 获取学生列表

**URL**: `/students`

**方法**: `GET`

**查询参数**:
- `page`: 页码，选填，默认为1
- `pageSize`: 每页数量，选填，默认为10
- `name`: 姓名，选填
- `age`: 年龄，选填
- `grade`: 年级，选填
- `subject`: 学习科目，选填

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "user_id": 1,
        "name": "张三",
        "age": 16,
        "grade": "高一",
        "school": "北京四中",
        "learning_subjects": ["math", "english"]
      },
      {
        "id": 2,
        "user_id": 2,
        "name": "李四",
        "age": 15,
        "grade": "初三",
        "school": "上海中学",
        "learning_subjects": ["math", "physics"]
      }
    ],
    "total": 2,
    "page": 1,
    "size": 10
  },
  "errors": null,
  "timestamp": "2023-07-10T15:00:30+08:00"
}
```

## 5. 评论服务 API

### 5.1 服务概述
评论服务提供课程评论、评分、回复等功能，支持用户发表、修改、删除评论，以及查看课程评分统计。

### 5.2 基础信息
- **服务名称**: comment-service
- **基础路径**: `/api/v1`
- **端口**: 8083
- **认证方式**: JWT Token (Bearer)

### 5.3 公开接口 (无需认证)

#### 5.3.1 获取课程评论列表
**描述**: 获取指定课程的所有评论列表，包含分页和评分统计

**URL**: `/comments/course/{course_id}`

**方法**: `GET`

**路径参数**:
- `course_id`: 课程ID，必填

**查询参数**:
- `page`: 页码，默认1
- `pageSize`: 每页数量，默认10

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [...],
    "total": 25,
    "stat": {
      "average": 4.5,
      "count": 25,
      "five_star": 15,
      "four_star": 8,
      "three_star": 2,
      "two_star": 0,
      "one_star": 0
    },
    "rating": 4
  }
}
```

#### 5.3.2 获取课程评分统计
**描述**: 获取指定课程的评分统计数据

**URL**: `/comments/rating/{course_id}`

**方法**: `GET`

**路径参数**:
- `course_id`: 课程ID，必填

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "average": 4.5,
    "count": 25,
    "five_star": 15,
    "four_star": 8,
    "three_star": 2,
    "two_star": 0,
    "one_star": 0
  }
}
```

### 5.4 受保护接口 (需要认证)

#### 5.4.1 创建评论
**描述**: 创建新的课程评论

**URL**: `/comments`

**方法**: `POST`

**请求头**:
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**请求体**:
```json
{
  "course_id": 101,
  "content": "这门课程非常实用",
  "rating": 5.0
}
```

#### 5.4.2 创建回复
**描述**: 回复指定评论

**URL**: `/comments/replies`

**方法**: `POST`

**请求体**:
```json
{
  "course_id": 101,
  "parent_id": 1,
  "content": "完全同意你的观点"
}
```

#### 5.4.3 更新评论
**描述**: 更新用户自己的评论

**URL**: `/comments/{id}`

**方法**: `PUT`

**路径参数**:
- `id`: 评论ID，必填

#### 5.4.4 删除评论
**描述**: 删除用户自己的评论

**URL**: `/comments/{id}`

**方法**: `DELETE`

#### 5.4.5 获取用户评论
**描述**: 获取当前用户的所有评论

**URL**: `/comments/user`

**方法**: `GET`

**查询参数**:
- `page`: 页码，默认1
- `pageSize`: 每页数量，默认10

### 5.5 健康检查接口

#### 5.5.1 服务健康检查
**描述**: 检查评论服务运行状态

**URL**: `/health`

**方法**: `GET`

**响应示例**:
```json
{
  "status": "UP",
  "message": "Comment service is running normally"
}
```

## 6. 错误码说明

| 错误码 | 说明 |
|--------|------|
| 400    | 参数错误 |
| 401    | 未授权 |
| 403    | 权限不足 |
| 404    | 资源不存在 |
| 500    | 服务器内部错误 |