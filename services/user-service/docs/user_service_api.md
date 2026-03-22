# 用户服务接口文档

## 1. 服务概述

用户服务是一个提供用户管理、教师管理和学生管理功能的微服务，包含HTTP和gRPC两种接口形式。

## 2. HTTP接口

### 2.1 公共接口（无需认证）

#### 2.1.1 用户注册
- **路径**: `/api/v1/users/register`
- **方法**: `POST`
- **请求体**:
  ```json
  {
    "username": "string",
    "email": "string",
    "password": "string",
    "phone": "string",
    "role": "string" // 1: 学生, 2: 教师, 3: 管理员
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "username": "string",
      "email": "string",
      "phone": "string",
      "role": "string",
      "status": "active",
      "created_at": "2024-01-01T00:00:00Z"
    }
  }
  ```

#### 2.1.2 用户登录
- **路径**: `/api/v1/users/login`
- **方法**: `POST`
- **请求体**:
  ```json
  {
    "username": "string",
    "password": "string"
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "user": {
        "id": 1,
        "username": "string",
        "email": "string",
        "phone": "string",
        "role": "string",
        "status": "active"
      },
      "token": "string"
    }
  }
  ```

#### 2.1.3 教师列表
- **路径**: `/api/v1/teachers`
- **方法**: `GET`
- **查询参数**:
  - `page`: 页码，默认1
  - `pageSize`: 每页数量，默认10
  - `subjects`: 教授科目，可多个
  - `location`: 所在地
  - `min_rating`: 最低评分
  - `max_hourly_rate`: 最高小时费率
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "list": [
        {
          "id": 1,
          "user_id": 2,
          "real_name": "string",
          "email": "string",
          "phone": "string",
          "subjects": ["string"],
          "hourly_rate": 100,
          "verification_status": "approved"
        }
      ],
      "total": 100,
      "page": 1,
      "size": 10
    }
  }
  ```

#### 2.1.4 教师详情
- **路径**: `/api/v1/teachers/:id`
- **方法**: `GET`
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "user_id": 2,
      "real_name": "string",
      "email": "string",
      "phone": "string",
      "subjects": ["string"],
      "hourly_rate": 100,
      "verification_status": "approved"
    }
  }
  ```

#### 2.1.5 教师资料
- **路径**: `/api/v1/teachers/:id/profile`
- **方法**: `GET`
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "user_id": 2,
      "real_name": "string",
      "email": "string",
      "phone": "string",
      "education": "string",
      "major": "string",
      "university": "string",
      "experience_years": 5,
      "subjects": ["string"],
      "introduction": "string",
      "hourly_rate": 100,
      "verification_status": "approved"
    }
  }
  ```

### 2.2 需要认证的接口

#### 2.2.1 获取登录用户信息
- **路径**: `/api/v1/users/profile`
- **方法**: `GET`
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "username": "string",
      "email": "string",
      "phone": "string",
      "role": "string",
      "status": "active"
    }
  }
  ```

#### 2.2.2 获取用户信息
- **路径**: `/api/v1/users/:id`
- **方法**: `GET`
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "username": "string",
      "email": "string",
      "phone": "string",
      "role": "string",
      "status": "active"
    }
  }
  ```

#### 2.2.3 更新用户信息
- **路径**: `/api/v1/users/:id`
- **方法**: `PUT`
- **请求体**:
  ```json
  {
    "real_name": "string",
    "avatar_url": "string",
    "gender": 0, // 0: 未知, 1: 男, 2: 女
    "birth_date": "2000-01-01"
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "username": "string",
      "email": "string",
      "phone": "string",
      "real_name": "string",
      "avatar_url": "string",
      "gender": 0,
      "birth_date": "2000-01-01T00:00:00Z"
    }
  }
  ```

#### 2.2.4 上传头像
- **路径**: `/api/v1/users/:id/avatar`
- **方法**: `POST`
- **请求体**:
  ```
  FormData: {
    "avatar_url": "string"
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "username": "string",
      "avatar_url": "string"
    }
  }
  ```

#### 2.2.5 删除用户
- **路径**: `/api/v1/users/:id`
- **方法**: `DELETE`
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": null
  }
  ```

#### 2.2.6 用户列表
- **路径**: `/api/v1/users`
- **方法**: `GET`
- **查询参数**:
  - `page`: 页码，默认1
  - `pageSize`: 每页数量，默认10
  - `role`: 角色筛选
  - `status`: 状态筛选
  - `ids`: 多个用户ID，逗号分隔
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "list": [
        {
          "id": 1,
          "username": "string",
          "email": "string",
          "phone": "string",
          "role": "string",
          "status": "active"
        }
      ],
      "total": 100,
      "page": 1,
      "size": 10
    }
  }
  ```

#### 2.2.7 教师认证申请
- **路径**: `/api/v1/teachers/certification`
- **方法**: `POST`
- **请求体**:
  ```json
  {
    "real_name": "string",
    "email": "string",
    "phone": "string",
    "education": "string",
    "major": "string",
    "university": "string",
    "experience_years": 5,
    "subjects": ["string"],
    "introduction": "string",
    "hourly_rate": 100,
    "avatar_url": "string",
    "location": "string",
    "linkedin": "string",
    "website": "string",
    "wechat": "string",
    "teaching_philosophy": "string",
    "teaching_style": "string"
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "user_id": 2,
      "real_name": "string",
      "email": "string",
      "phone": "string",
      "education": "string",
      "major": "string",
      "university": "string",
      "experience_years": 5,
      "subjects": ["string"],
      "introduction": "string",
      "hourly_rate": 100,
      "verification_status": "pending"
    }
  }
  ```

#### 2.2.8 更新教师资料
- **路径**: `/api/v1/teachers/:id/profile`
- **方法**: `PUT`
- **请求体**:
  ```json
  {
    "real_name": "string",
    "email": "string",
    "phone": "string",
    "education": "string",
    "major": "string",
    "university": "string",
    "experience_years": 5,
    "subjects": ["string"],
    "introduction": "string",
    "hourly_rate": 100,
    "avatar_url": "string",
    "location": "string",
    "linkedin": "string",
    "website": "string",
    "wechat": "string",
    "teaching_philosophy": "string",
    "teaching_style": "string"
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "user_id": 2,
      "real_name": "string",
      "email": "string",
      "phone": "string",
      "education": "string",
      "major": "string",
      "university": "string",
      "experience_years": 5,
      "subjects": ["string"],
      "introduction": "string",
      "hourly_rate": 100
    }
  }
  ```

#### 2.2.9 更新教师认证状态
- **路径**: `/api/v1/teachers/:id/verification`
- **方法**: `PUT`
- **请求体**:
  ```json
  {
    "status": "approved", // pending, approved, rejected
    "reject_reason": "拒绝原因" // 当status为rejected时可选
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": null
  }
  ```

#### 2.2.10 获取待审核教师认证申请
- **路径**: `/api/v1/teachers/certifications/pending`
- **方法**: `GET`
- **查询参数**:
  - `page`: 页码，默认1
  - `pageSize`: 每页数量，默认10
  - `query`: 搜索关键词
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "items": [
        {
          "id": 1,
          "name": "string",
          "email": "string",
          "phone": "string",
          "subjects": ["string"],
          "applyTime": "2024-01-01T00:00:00Z",
          "status": "pending"
        }
      ],
      "total": 10,
      "page": 1,
      "size": 10
    }
  }
  ```

#### 2.2.11 添加学生到老师
- **路径**: `/api/v1/teachers/:id/students`
- **方法**: `POST`
- **请求体**:
  ```json
  {
    "student_user_id": 1
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": null
  }
  ```

#### 2.2.12 从老师移除学生
- **路径**: `/api/v1/teachers/:id/students/:studentId`
- **方法**: `DELETE`
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": null
  }
  ```

#### 2.2.13 更新师生关联状态
- **路径**: `/api/v1/teachers/:id/students/:studentId/status`
- **方法**: `PUT`
- **请求体**:
  ```json
  {
    "status": "active" // active, inactive
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": null
  }
  ```

#### 2.2.14 获取学生资料
- **路径**: `/api/v1/students/:id/profile`
- **方法**: `GET`
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "user_id": 2,
      "name": "string",
      "age": 15,
      "grade": "高一",
      "school": "string",
      "learning_subjects": ["string"],
      "learning_goals": "string",
      "avatar_url": "string"
    }
  }
  ```

#### 2.2.15 更新学生资料
- **路径**: `/api/v1/students/:id/profile`
- **方法**: `PUT`
- **请求体**:
  ```json
  {
    "name": "string",
    "age": 15,
    "grade": "高一",
    "school": "string",
    "learning_subjects": ["string"],
    "avatar_url": "string",
    "learning_goals": "string"
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "user_id": 2,
      "name": "string",
      "age": 15,
      "grade": "高一",
      "school": "string",
      "learning_subjects": ["string"],
      "learning_goals": "string",
      "avatar_url": "string"
    }
  }
  ```

#### 2.2.16 学生列表
- **路径**: `/api/v1/students`
- **方法**: `GET`
- **查询参数**:
  - `page`: 页码，默认1
  - `pageSize`: 每页数量，默认10
  - `name`: 学生姓名
  - `age`: 学生年龄
  - `grade`: 年级
  - `subject`: 学习科目
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "list": [
        {
          "id": 1,
          "user_id": 2,
          "name": "string",
          "age": 15,
          "grade": "高一",
          "school": "string",
          "learning_subjects": ["string"]
        }
      ],
      "total": 50,
      "page": 1,
      "size": 10
    }
  }
  ```

#### 2.2.17 根据老师ID获取学生列表
- **路径**: `/api/v1/teachers/:id/students`
- **方法**: `GET`
- **查询参数**:
  - `page`: 页码，默认1
  - `pageSize`: 每页数量，默认10
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "list": [
        {
          "id": 1,
          "user_id": 2,
          "name": "string",
          "age": 15,
          "grade": "高一",
          "school": "string",
          "learning_subjects": ["string"]
        }
      ],
      "total": 20,
      "page": 1,
      "size": 10
    }
  }
  ```

## 3. gRPC接口

### 3.1 GetUser
- **方法**: `GetUser`
- **请求**:
  ```protobuf
  message GetUserRequest {
    int64 user_id = 1;
  }
  ```
- **响应**:
  ```protobuf
  message GetUserResponse {
    int32 code = 1;
    string message = 2;
    User data = 3;
  }
  ```

### 3.2 UpdateUser
- **方法**: `UpdateUser`
- **请求**:
  ```protobuf
  message UpdateUserRequest {
    int64 user_id = 1;
    string nickname = 2;
    string avatar = 3;
    string phone = 4;
  }
  ```
- **响应**:
  ```protobuf
  message UpdateUserResponse {
    int32 code = 1;
    string message = 2;
    User data = 3;
  }
  ```

### 3.3 ListUsers
- **方法**: `ListUsers`
- **请求**:
  ```protobuf
  message ListUsersRequest {
    int32 page = 1;
    int32 pageSize = 2;
    int32 role = 3; // 可选，筛选特定角色的用户
    string keyword = 4; // 可选，根据用户名或昵称搜索
  }
  ```
- **响应**:
  ```protobuf
  message ListUsersResponse {
    int32 code = 1;
    string message = 2;
    repeated User data = 3;
    int64 total = 4;
  }
  ```

### 3.4 ListStudentsByTeacher
- **方法**: `ListStudentsByTeacher`
- **请求**:
  ```protobuf
  message ListStudentsByTeacherRequest {
    int64 teacher_user_id = 1;
    int32 page = 2;
    int32 pageSize = 3;
  }
  ```
- **响应**:
  ```protobuf
  message ListStudentsByTeacherResponse {
    int32 code = 1;
    string message = 2;
    repeated Student data = 3;
    int64 total = 4;
  }
  ```

## 4. 管理员功能分析

### 4.1 现有管理员相关功能

根据代码分析，系统中存在角色概念（1: 学生, 2: 教师, 3: 管理员），但目前没有明确的管理员权限控制逻辑。以下是与管理员相关的功能：

1. **教师认证管理**:
   - 获取待审核教师认证申请列表 (`/api/v1/teachers/certifications/pending`)
   - 更新教师认证状态 (`/api/v1/teachers/:id/verification`)

2. **用户管理**:
   - 用户列表查询 (`/api/v1/users`)，支持按角色和状态筛选
   - 删除用户 (`/api/v1/users/:id`)

3. **师生关系管理**:
   - 添加学生到老师 (`/api/v1/teachers/:id/students`)
   - 从老师移除学生 (`/api/v1/teachers/:id/students/:studentId`)
   - 更新师生关联状态 (`/api/v1/teachers/:id/students/:studentId/status`)

### 4.2 批量管理用户状态功能

**现状**:
- 目前系统没有专门的批量管理用户状态的接口
- 用户列表接口 (`/api/v1/users`) 支持通过 `ids` 参数获取多个用户信息
- 但没有批量更新用户状态的接口

**建议实现**:
1. **批量更新用户状态接口**:
   - 路径: `/api/v1/users/batch/status`
   - 方法: `PUT`
   - 请求体: `{"user_ids": [1, 2, 3], "status": "active"}`
   - 响应: 成功/失败状态

2. **批量删除用户接口**:
   - 路径: `/api/v1/users/batch`
   - 方法: `DELETE`
   - 请求体: `{"user_ids": [1, 2, 3]}`
   - 响应: 成功/失败状态

## 5. 数据模型

### 5.1 用户模型
```go
type User struct {
    ID           int64     `json:"id"`
    Username     string    `json:"username"`
    Email        string    `json:"email"`
    Phone        string    `json:"phone"`
    PasswordHash string    `json:"-"`
    Role         string    `json:"role"` // 1: 学生, 2: 教师, 3: 管理员
    Status       string    `json:"status"` // active, inactive
    RealName     string    `json:"real_name"`
    AvatarURL    string    `json:"avatar_url"`
    Gender       int       `json:"gender"` // 0: 未知, 1: 男, 2: 女
    BirthDate    *time.Time `json:"birth_date"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
```

### 5.2 教师资料模型
```go
type TeacherProfile struct {
    ID                 int64     `json:"id"`
    UserID             int64     `json:"user_id"`
    RealName           string    `json:"real_name"`
    Email              string    `json:"email"`
    Phone              string    `json:"phone"`
    Education          string    `json:"education"`
    Major              string    `json:"major"`
    University         string    `json:"university"`
    ExperienceYears    int       `json:"experience_years"`
    Subjects           []string  `json:"subjects"`
    Introduction       string    `json:"introduction"`
    HourlyRate         float64   `json:"hourly_rate"`
    AvatarURL          string    `json:"avatar_url"`
    Location           string    `json:"location"`
    LinkedIn           string    `json:"linkedin"`
    Website            string    `json:"website"`
    WeChat             string    `json:"wechat"`
    TeachingPhilosophy string    `json:"teaching_philosophy"`
    TeachingStyle      string    `json:"teaching_style"`
    VerificationStatus string    `json:"verification_status"` // pending, verified, rejected
    CreatedAt          time.Time `json:"created_at"`
    UpdatedAt          time.Time `json:"updated_at"`
}
```

### 5.3 学生资料模型
```go
type StudentProfile struct {
    ID               int64     `json:"id"`
    UserID           int64     `json:"user_id"`
    Name             string    `json:"name"`
    Age              int       `json:"age"`
    Grade            string    `json:"grade"`
    School           string    `json:"school"`
    LearningSubjects []string  `json:"learning_subjects"`
    LearningGoals    string    `json:"learning_goals"`
    AvatarURL        string    `json:"avatar_url"`
    CreatedAt        time.Time `json:"created_at"`
    UpdatedAt        time.Time `json:"updated_at"`
}
```

## 6. 错误码

| 错误码 | 描述 |
|-------|------|
| 400 | 参数错误 |
| 401 | 未授权访问 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## 7. 认证机制

- 使用JWT进行身份认证
- 登录成功后，token会被设置到Cookie中
- 后续请求通过Authorization header或Cookie携带token
- 认证中间件会验证token的有效性

## 8. 总结

用户服务提供了完整的用户管理、教师管理和学生管理功能，包括：

1. **用户管理**：注册、登录、个人信息管理
2. **教师管理**：教师认证、资料管理、认证状态管理
3. **学生管理**：学生资料管理、学习信息管理
4. **师生关系管理**：关联管理、状态更新

目前系统缺少批量管理用户状态的功能，建议添加相关接口以提高管理员操作效率。