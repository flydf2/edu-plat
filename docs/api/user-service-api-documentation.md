# 用户服务 API 文档

## 概述
用户服务提供了用户管理、学生管理和教师管理的核心功能，包括用户注册、登录、信息查询与更新，以及学生和教师的特定信息管理。

## 基础信息

### 服务URL
- 开发环境: http://localhost:8082
- 生产环境: https://api.edt-platform.com/user

### 认证方式
- JWT认证: 所有受保护的API需要在请求头中携带 `Authorization: Bearer {token}`
- Cookie认证: 登录成功后会自动设置Cookie，包含token信息

## API 接口

### 1. 用户注册

**说明**: 创建新用户账户

**地址**: `POST /api/v1/users/register`

**权限**: 公开

**请求参数**: 
```json
{
  "username": "student123",  // 用户名，必填
  "email": "student@example.com", // 邮箱，必填
  "password": "password123", // 密码，必填
  "phone": "13800138000",    // 手机号，必填
  "role": "student"          // 角色，必填，可选值: student, teacher, admin
}
```

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "student123",
    "email": "student@example.com",
    "phone": "13800138000",
    "role": "student",
    "status": "active",
    "created_at": "2023-11-24T10:00:00Z",
    "updated_at": "2023-11-24T10:00:00Z"
  }
}
```

**错误响应**: 
- 400 Bad Request: 参数错误或用户已存在

### 2. 用户登录

**说明**: 用户登录并获取认证token

**地址**: `POST /api/v1/users/login`

**权限**: 公开

**请求参数**: 
```json
{
  "username": "student123",  // 用户名，必填
  "password": "password123"   // 密码，必填
}
```

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user": {
      "id": 1,
      "username": "student123",
      "email": "student@example.com",
      "phone": "13800138000",
      "role": "student",
      "status": "active"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

**错误响应**: 
- 400 Bad Request: 参数错误
- 401 Unauthorized: 用户名或密码错误

### 3. 获取用户信息

**说明**: 获取指定ID的用户详情

**地址**: `GET /api/v1/users/:id`

**权限**: 已认证用户

**路径参数**: 
- `id`: 用户ID

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "student123",
    "email": "student@example.com",
    "phone": "13800138000",
    "role": "student",
    "status": "active",
    "real_name": "张三",
    "avatar_url": "https://example.com/avatar.jpg",
    "gender": "male",
    "birth_date": "2000-01-01",
    "created_at": "2023-11-24T10:00:00Z",
    "updated_at": "2023-11-24T10:30:00Z"
  }
}
```

**错误响应**: 
- 400 Bad Request: 无效的用户ID
- 401 Unauthorized: 未授权访问
- 404 Not Found: 用户不存在

### 4. 更新用户信息

**说明**: 更新指定ID的用户信息

**地址**: `PUT /api/v1/users/:id`

**权限**: 已认证用户（只能更新自己的信息）

**路径参数**: 
- `id`: 用户ID

**请求参数**: 
```json
{
  "real_name": "张三",           // 真实姓名，可选
  "avatar_url": "https://example.com/avatar.jpg", // 头像URL，可选
  "gender": "male",             // 性别，可选
  "birth_date": "2000-01-01"     // 出生日期，格式：YYYY-MM-DD，可选
}
```

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "student123",
    "email": "student@example.com",
    "phone": "13800138000",
    "role": "student",
    "status": "active",
    "real_name": "张三",
    "avatar_url": "https://example.com/avatar.jpg",
    "gender": "male",
    "birth_date": "2000-01-01",
    "created_at": "2023-11-24T10:00:00Z",
    "updated_at": "2023-11-24T10:30:00Z"
  }
}
```

**错误响应**: 
- 400 Bad Request: 参数错误或无效的出生日期格式
- 401 Unauthorized: 未授权访问
- 500 Internal Server Error: 更新失败

### 5. 上传头像

**说明**: 上传用户头像

**地址**: `POST /api/v1/users/:id/avatar`

**权限**: 已认证用户（只能上传自己的头像）

**路径参数**: 
- `id`: 用户ID

**请求参数**: 
- Form Data: `avatar_url`: 头像URL

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "student123",
    "avatar_url": "https://example.com/new-avatar.jpg"
  }
}
```

**错误响应**: 
- 400 Bad Request: 无效的用户ID或头像URL为空
- 401 Unauthorized: 未授权访问
- 500 Internal Server Error: 上传失败

### 6. 用户列表

**说明**: 获取用户列表（支持分页和筛选）

**地址**: `GET /api/v1/users`

**权限**: 管理员

**查询参数**: 
- `page`: 页码，默认1
- `page_size`: 每页数量，默认10
- `role`: 角色筛选（student, teacher, admin）
- `status`: 状态筛选（active, inactive, locked）

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "username": "student123",
        "email": "student@example.com",
        "phone": "13800138000",
        "role": "student",
        "status": "active"
      },
      {
        "id": 2,
        "username": "teacher456",
        "email": "teacher@example.com",
        "phone": "13900139000",
        "role": "teacher",
        "status": "active"
      }
    ],
    "total": 2,
    "page": 1,
    "size": 10
  }
}
```

**错误响应**: 
- 401 Unauthorized: 未授权访问（非管理员）
- 500 Internal Server Error: 获取失败

### 7. 删除用户

**说明**: 删除指定ID的用户

**地址**: `DELETE /api/v1/users/:id`

**权限**: 管理员

**路径参数**: 
- `id`: 用户ID

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

**错误响应**: 
- 400 Bad Request: 无效的用户ID
- 401 Unauthorized: 未授权访问（非管理员）
- 500 Internal Server Error: 删除失败

## 学生相关接口

### 8. 获取学生详情

**说明**: 获取指定用户ID的学生详情

**地址**: `GET /api/v1/students/:id`

**权限**: 已认证用户（学生本人或管理员）

**路径参数**: 
- `id`: 用户ID

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user_id": 1,
    "name": "张三",
    "age": 20,
    "grade": "大一",
    "school": "北京大学",
    "learning_subjects": ["数学", "英语", "计算机科学"],
    "avatar_url": "https://example.com/avatar.jpg",
    "learning_goals": "提高编程能力"
  }
}
```

**错误响应**: 
- 400 Bad Request: 无效的用户ID
- 401 Unauthorized: 未授权访问
- 404 Not Found: 学生资料不存在

### 9. 更新学生信息

**说明**: 更新指定用户ID的学生信息

**地址**: `PUT /api/v1/students/:id`

**权限**: 已认证用户（学生本人或管理员）

**路径参数**: 
- `id`: 用户ID

**请求参数**: 
```json
{
  "name": "张三",                          // 姓名，可选
  "age": 20,                               // 年龄，可选
  "grade": "大一",                         // 年级，可选
  "school": "北京大学",                     // 学校，可选
  "learning_subjects": ["数学", "英语"],  // 学习科目，可选
  "avatar_url": "https://example.com/avatar.jpg", // 头像URL，可选
  "learning_goals": "提高编程能力"          // 学习目标，可选
}
```

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user_id": 1,
    "name": "张三",
    "age": 20,
    "grade": "大一",
    "school": "北京大学",
    "learning_subjects": ["数学", "英语"],
    "avatar_url": "https://example.com/avatar.jpg",
    "learning_goals": "提高编程能力"
  }
}
```

**错误响应**: 
- 400 Bad Request: 参数错误
- 401 Unauthorized: 未授权访问
- 500 Internal Server Error: 更新失败

### 10. 学生列表

**说明**: 获取学生列表（支持分页和筛选）

**地址**: `GET /api/v1/students`

**权限**: 管理员或教师

**查询参数**: 
- `page`: 页码，默认1
- `page_size`: 每页数量，默认10
- `name`: 姓名筛选
- `age`: 年龄筛选
- `grade`: 年级筛选
- `subject`: 学科筛选

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "user_id": 1,
        "name": "张三",
        "age": 20,
        "grade": "大一",
        "school": "北京大学",
        "learning_subjects": ["数学", "英语"]
      },
      {
        "user_id": 2,
        "name": "李四",
        "age": 21,
        "grade": "大二",
        "school": "清华大学",
        "learning_subjects": ["物理", "化学"]
      }
    ],
    "total": 2,
    "page": 1,
    "size": 10
  }
}
```

**错误响应**: 
- 401 Unauthorized: 未授权访问
- 500 Internal Server Error: 获取失败

## 教师相关接口

### 11. 教师认证申请

**说明**: 提交教师认证申请

**地址**: `POST /api/v1/teachers/:id/certification`

**权限**: 已认证用户（教师角色）

**路径参数**: 
- `id`: 用户ID

**请求参数**: 
```json
{
  "education": "本科",                    // 学历，必填
  "major": "计算机科学",                  // 专业，必填
  "university": "北京大学",               // 毕业院校，必填
  "experience_years": 3,                  // 教学经验年数，必填
  "subjects": ["数学", "英语", "编程"],  // 教授科目，必填
  "certificate_urls": ["https://example.com/cert1.jpg"], // 证书URL，必填
  "introduction": "拥有3年编程教学经验"     // 个人介绍，必填
}
```

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user_id": 2,
    "education": "本科",
    "major": "计算机科学",
    "university": "北京大学",
    "experience_years": 3,
    "subjects": ["数学", "英语", "编程"],
    "certificate_urls": ["https://example.com/cert1.jpg"],
    "introduction": "拥有3年编程教学经验",
    "verification_status": "pending"
  }
}
```

**错误响应**: 
- 400 Bad Request: 参数错误
- 401 Unauthorized: 未授权访问
- 500 Internal Server Error: 认证申请失败

### 12. 更新教师认证状态

**说明**: 更新教师认证状态（仅管理员可用）

**地址**: `PUT /api/v1/teachers/:id/verification`

**权限**: 管理员

**路径参数**: 
- `id`: 用户ID

**请求参数**: 
```json
{
  "status": "approved"  // 认证状态，必填，可选值: pending, approved, rejected
}
```

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

**错误响应**: 
- 400 Bad Request: 参数错误
- 401 Unauthorized: 未授权访问（非管理员）
- 500 Internal Server Error: 更新认证状态失败

### 13. 获取教师详情

**说明**: 获取指定用户ID的教师详情

**地址**: `GET /api/v1/teachers/:id`

**权限**: 已认证用户（教师本人或管理员）

**路径参数**: 
- `id`: 用户ID

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user_id": 2,
    "education": "本科",
    "major": "计算机科学",
    "university": "北京大学",
    "experience_years": 3,
    "subjects": ["数学", "英语", "编程"],
    "certificate_urls": ["https://example.com/cert1.jpg"],
    "introduction": "拥有3年编程教学经验",
    "verification_status": "approved",
    "hourly_rate": 200,
    "location": "北京市"
  }
}
```

**错误响应**: 
- 400 Bad Request: 无效的用户ID
- 401 Unauthorized: 未授权访问
- 404 Not Found: 教师资料不存在

### 14. 通过ID获取教师信息

**说明**: 通过教师ID获取教师信息

**地址**: `GET /api/v1/teachers/id/:id`

**权限**: 已认证用户

**路径参数**: 
- `id`: 教师ID

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 2,
    "education": "本科",
    "major": "计算机科学",
    "university": "北京大学",
    "experience_years": 3,
    "subjects": ["数学", "英语", "编程"],
    "introduction": "拥有3年编程教学经验",
    "verification_status": "approved",
    "hourly_rate": 200,
    "location": "北京市"
  }
}
```

**错误响应**: 
- 400 Bad Request: 无效的教师ID
- 401 Unauthorized: 未授权访问
- 404 Not Found: 教师资料不存在

### 15. 更新教师信息

**说明**: 更新指定用户ID的教师信息

**地址**: `PUT /api/v1/teachers/:id`

**权限**: 已认证用户（教师本人或管理员）

**路径参数**: 
- `id`: 用户ID

**请求参数**: 
```json
{
  "education": "硕士",                    // 学历，可选
  "major": "计算机科学与技术",              // 专业，可选
  "university": "清华大学",               // 毕业院校，可选
  "experience_years": 5,                  // 教学经验年数，可选
  "subjects": ["数学", "编程", "人工智能"], // 教授科目，可选
  "introduction": "拥有5年编程教学经验"     // 个人介绍，可选
  "hourly_rate": 300,                     // 时薪，可选
  "location": "上海市"                    // 地点，可选
}
```

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user_id": 2,
    "education": "硕士",
    "major": "计算机科学与技术",
    "university": "清华大学",
    "experience_years": 5,
    "subjects": ["数学", "编程", "人工智能"],
    "introduction": "拥有5年编程教学经验",
    "verification_status": "approved",
    "hourly_rate": 300,
    "location": "上海市"
  }
}
```

**错误响应**: 
- 400 Bad Request: 参数错误
- 401 Unauthorized: 未授权访问
- 500 Internal Server Error: 更新失败

### 16. 教师列表

**说明**: 获取教师列表（支持分页和筛选）

**地址**: `GET /api/v1/teachers`

**权限**: 已认证用户

**查询参数**: 
- `page`: 页码，默认1
- `page_size`: 每页数量，默认10
- `subjects`: 教授科目筛选（可多选）
- `location`: 地点筛选
- `min_rating`: 最低评分筛选
- `max_hourly_rate`: 最高时薪筛选

**成功响应**: 
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "user_id": 2,
        "name": "王老师",
        "subjects": ["数学", "编程"],
        "experience_years": 5,
        "hourly_rate": 300,
        "location": "上海市",
        "rating": 4.8
      },
      {
        "id": 2,
        "user_id": 3,
        "name": "李老师",
        "subjects": ["英语", "语文"],
        "experience_years": 3,
        "hourly_rate": 260,
        "location": "北京市",
        "rating": 4.6
      }
    ],
    "total": 2,
    "page": 1,
    "size": 10
  }
}
```

**错误响应**: 
- 401 Unauthorized: 未授权访问
- 500 Internal Server Error: 获取失败

## 数据模型

### 响应格式
```go
// 标准成功响应
type StandardSuccessResponse struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data"`
}

// 标准错误响应
type StandardErrorResponse struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Error   interface{} `json:"error"`
}
```

### 用户相关模型
```go
// 注册请求
type RegisterRequest struct {
    Username string `json:"username" binding:"required"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=6"`
    Phone    string `json:"phone" binding:"required"`
    Role     string `json:"role" binding:"required,oneof=student teacher admin"`
}

// 登录请求
type LoginRequest struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
}

// 更新用户请求
type UpdateUserRequest struct {
    RealName  string `json:"real_name"`
    AvatarURL string `json:"avatar_url"`
    Gender    string `json:"gender"`
    BirthDate string `json:"birth_date"`
}
```

### 学生相关模型
```go
// 更新学生资料请求
type UpdateStudentProfileRequest struct {
    Name             string   `json:"name"`
    Age              int      `json:"age"`
    Grade            string   `json:"grade"`
    School           string   `json:"school"`
    LearningSubjects []string `json:"learning_subjects"`
    AvatarURL        string   `json:"avatar_url"`
    LearningGoals    string   `json:"learning_goals"`
}
```

### 教师相关模型
```go
// 教师认证请求
type TeacherCertificationRequest struct {
    Education       string   `json:"education" binding:"required"`
    Major           string   `json:"major" binding:"required"`
    University      string   `json:"university" binding:"required"`
    ExperienceYears int      `json:"experience_years" binding:"required,min=1"`
    Subjects        []string `json:"subjects" binding:"required,min=1"`
    CertificateURLs []string `json:"certificate_urls" binding:"required,min=1"`
    Introduction    string   `json:"introduction" binding:"required,min=10"`
}

// 更新教师认证状态请求
type UpdateTeacherVerificationStatusRequest struct {
    Status string `json:"status" binding:"required,oneof=pending approved rejected"`
}

// 更新教师请求
type UpdateTeacherRequest struct {
    Education       string   `json:"education"`
    Major           string   `json:"major"`
    University      string   `json:"university"`
    ExperienceYears int      `json:"experience_years"`
    Subjects        []string `json:"subjects"`
    Introduction    string   `json:"introduction"`
    HourlyRate      float64  `json:"hourly_rate"`
    Location        string   `json:"location"`
}
```