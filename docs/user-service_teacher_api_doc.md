# 用户服务 - 教师信息CRUD API文档

## 概述
本文档描述了用户服务中教师信息的完整CRUD接口，包括教师资料管理、认证申请、课程统计等功能。

## 基础信息
- **Base URL**: `http://localhost:8080/api/v1`
- **认证方式**: JWT Token (Bearer)
- **Content-Type**: `application/json`

## 数据模型

### 教师资料 (TeacherProfile)
```json
{
  "id": 1,
  "user_id": 123,
  "real_name": "张三",
  "avatar_url": "https://example.com/avatar.jpg",
  "email": "teacher@example.com",
  "phone": "13800138000",
  "location": "北京，中国",
  "bio": "10年教学经验，专注于编程教育",
  "education": "硕士",
  "major": "计算机科学与技术",
  "university": "北京大学",
  "experience_years": 10,
  "hourly_rate": 200,
  "subjects": ["编程", "数学"],
  "education_details": [
    {
      "degree": "硕士",
      "school": "北京大学",
      "major": "计算机科学与技术",
      "graduation_year": "2018",
      "gpa": "3.8/4.0",
      "honors": ["优秀毕业生"]
    }
  ],
  "certificates": [
    {
      "name": "教师资格证",
      "issuer": "教育部",
      "issue_date": "2019-03-15",
      "expiry_date": null,
      "credential_id": "T2019001234"
    }
  ],
  "awards": [
    {
      "name": "优秀教师奖",
      "issuer": "某教育机构",
      "year": "2022",
      "description": "表彰在教学质量的卓越表现"
    }
  ],
  "teaching_experience": [
    {
      "position": "高级讲师",
      "institution": "某知名在线教育平台",
      "duration": "2019年至今",
      "description": "负责编程课程的设计与教学",
      "achievements": ["课程满意度达95%"]
    }
  ],
  "skills": ["算法设计", "Web开发"],
  "languages": ["中文", "英语"],
  "research_interests": ["人工智能教育应用"],
  "publications": ["《现代编程教学方法论》"],
  "linkedin": "https://linkedin.com/in/zhangsan-teacher",
  "website": "https://teachers-zhangsan.com",
  "wechat": "teacher_wechat",
  "certificate_urls": [],
  "teaching_philosophy": "每个学生都有独特的学习路径",
  "teaching_style": "互动式教学，注重实践",
  "verification_status": "approved",
  "rating": 4.8,
  "total_reviews": 156,
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z"
}
```

### 课程统计 (TeacherCourseStats)
```json
{
  "id": 1,
  "teacher_id": 123,
  "course_name": "JavaScript基础",
  "students": 30,
  "completion_rate": 85,
  "rating": 4.7,
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z"
}
```

## API端点

### 1. 教师认证申请
**POST** `/api/v1/teachers/{id}/certification`

申请成为认证教师。

**请求参数**:
```json
{
  "real_name": "张三",
  "avatar_url": "https://example.com/avatar.jpg",
  "email": "teacher@example.com",
  "phone": "13800138000",
  "location": "北京，中国",
  "bio": "10年教学经验，专注于编程教育",
  "education": "硕士",
  "major": "计算机科学与技术",
  "university": "北京大学",
  "experience_years": 10,
  "hourly_rate": 200,
  "subjects": ["编程", "数学"],
  "education_details": [
    {
      "degree": "硕士",
      "school": "北京大学",
      "major": "计算机科学与技术",
      "graduation_year": "2018",
      "gpa": "3.8/4.0",
      "honors": ["优秀毕业生"]
    }
  ],
  "certificates": [
    {
      "name": "教师资格证",
      "issuer": "教育部",
      "issue_date": "2019-03-15",
      "expiry_date": null,
      "credential_id": "T2019001234"
    }
  ],
  "awards": [
    {
      "name": "优秀教师奖",
      "issuer": "某教育机构",
      "year": "2022",
      "description": "表彰在教学质量的卓越表现"
    }
  ],
  "teaching_experience": [
    {
      "position": "高级讲师",
      "institution": "某知名在线教育平台",
      "duration": "2019年至今",
      "description": "负责编程课程的设计与教学",
      "achievements": ["课程满意度达95%"]
    }
  ],
  "skills": ["算法设计", "Web开发"],
  "languages": ["中文", "英语"],
  "research_interests": ["人工智能教育应用"],
  "publications": ["《现代编程教学方法论》"],
  "linkedin": "https://linkedin.com/in/zhangsan-teacher",
  "website": "https://teachers-zhangsan.com",
  "wechat": "teacher_wechat",
  "certificate_urls": [],
  "teaching_philosophy": "每个学生都有独特的学习路径",
  "teaching_style": "互动式教学，注重实践"
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 123,
    "real_name": "张三",
    ...
    "verification_status": "pending"
  }
}
```

### 2. 获取教师详情
**GET** `/api/v1/teachers/{id}/profile`

获取指定教师的详细资料。

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 123,
    "real_name": "张三",
    "avatar_url": "https://example.com/avatar.jpg",
    "email": "teacher@example.com",
    "phone": "13800138000",
    "location": "北京，中国",
    "bio": "10年教学经验，专注于编程教育",
    "education": "硕士",
    "major": "计算机科学与技术",
    "university": "北京大学",
    "experience_years": 10,
    "hourly_rate": 200,
    "subjects": ["编程", "数学"],
    "education_details": [...],
    "certificates": [...],
    "awards": [...],
    "teaching_experience": [...],
    "skills": ["算法设计", "Web开发"],
    "languages": ["中文", "英语"],
    "research_interests": ["人工智能教育应用"],
    "publications": ["《现代编程教学方法论》"],
    "linkedin": "https://linkedin.com/in/zhangsan-teacher",
    "website": "https://teachers-zhangsan.com",
    "wechat": "teacher_wechat",
    "certificate_urls": [],
    "teaching_philosophy": "每个学生都有独特的学习路径",
    "teaching_style": "互动式教学，注重实践",
    "verification_status": "approved",
    "rating": 4.8,
    "total_reviews": 156,
    "created_at": "2024-01-15T10:00:00Z",
    "updated_at": "2024-01-15T10:00:00Z"
  }
}
```

### 3. 更新教师信息
**PUT** `/api/v1/teachers/{id}/profile`

更新教师的详细资料。

**请求参数**:
```json
{
  "real_name": "张三",
  "avatar_url": "https://example.com/new-avatar.jpg",
  "email": "newemail@example.com",
  "phone": "13900139000",
  "location": "上海，中国",
  "bio": "11年教学经验，专注于编程和数学教育",
  "education": "硕士",
  "major": "计算机科学与技术",
  "university": "北京大学",
  "experience_years": 11,
  "hourly_rate": 220,
  "subjects": ["编程", "数学", "数据科学"],
  "education_details": [...],
  "certificates": [...],
  "awards": [...],
  "teaching_experience": [...],
  "skills": ["算法设计", "Web开发", "机器学习"],
  "languages": ["中文", "英语", "日语"],
  "research_interests": ["人工智能教育应用", "在线教育技术"],
  "publications": ["《现代编程教学方法论》", "《AI驱动的个性化学习系统研究》"],
  "linkedin": "https://linkedin.com/in/zhangsan-teacher",
  "website": "https://teachers-zhangsan.com",
  "wechat": "teacher_wechat",
  "certificate_urls": [],
  "teaching_philosophy": "每个学生都有独特的学习路径",
  "teaching_style": "互动式教学，注重实践"
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 123,
    "real_name": "张三",
    "avatar_url": "https://example.com/new-avatar.jpg",
    ...
    "updated_at": "2024-01-15T11:00:00Z"
  }
}
```

### 4. 教师列表
**GET** `/api/v1/teachers`

获取教师列表，支持分页和筛选。

**查询参数**:
- `page` (int, 可选): 页码，默认为1
- `pageSize` (int, 可选): 每页数量，默认为10
- `subjects` (array, 可选): 教学科目筛选
- `location` (string, 可选): 地理位置筛选
- `min_rating` (float, 可选): 最低评分筛选
- `max_hourly_rate` (float, 可选): 最高时薪筛选

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "user_id": 123,
        "real_name": "张三",
        "avatar_url": "https://example.com/avatar.jpg",
        "location": "北京，中国",
        "subjects": ["编程", "数学"],
        "hourly_rate": 200,
        "rating": 4.8,
        "experience_years": 10,
        "verification_status": "approved"
      }
    ],
    "total": 25,
    "page": 1,
    "size": 10
  }
}
```

### 5. 更新教师认证状态
**PUT** `/api/v1/teachers/{id}/verification`

管理员更新教师的认证状态。

**请求参数**:
```json
{
  "status": "approved",
  "reject_reason": ""
}
```

**状态枚举值**:
- `pending`: 待审核
- `approved`: 已通过
- `rejected`: 已拒绝

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

### 6. 通过ID获取教师
**GET** `/api/v1/teachers/{id}`

根据ID获取教师基本信息。

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 123,
    "real_name": "张三",
    "avatar_url": "https://example.com/avatar.jpg",
    "location": "北京，中国",
    "subjects": ["编程", "数学"],
    "hourly_rate": 200,
    "rating": 4.8,
    "experience_years": 10,
    "verification_status": "approved"
  }
}
```

### 7. 课程统计相关接口

#### 7.1 创建课程统计
**POST** `/api/v1/teachers/{teacher_id}/course-stats`

为教师创建课程统计数据。

**请求参数**:
```json
{
  "course_name": "JavaScript基础",
  "students": 30,
  "completion_rate": 85,
  "rating": 4.7
}
```

**响应示例**:
```json
{
  "code": 201,
  "message": "success",
  "data": {
    "id": 1,
    "teacher_id": 123,
    "course_name": "JavaScript基础",
    "students": 30,
    "completion_rate": 85,
    "rating": 4.7,
    "created_at": "2024-01-15T10:00:00Z",
    "updated_at": "2024-01-15T10:00:00Z"
  }
}
```

#### 7.2 获取教师课程统计
**GET** `/api/v1/teachers/{teacher_id}/course-stats`

获取指定教师的所有课程统计数据。

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 1,
      "teacher_id": 123,
      "course_name": "JavaScript基础",
      "students": 30,
      "completion_rate": 85,
      "rating": 4.7,
      "created_at": "2024-01-15T10:00:00Z",
      "updated_at": "2024-01-15T10:00:00Z"
    },
    {
      "id": 2,
      "teacher_id": 123,
      "course_name": "React实战",
      "students": 25,
      "completion_rate": 78,
      "rating": 4.9,
      "created_at": "2024-01-15T11:00:00Z",
      "updated_at": "2024-01-15T11:00:00Z"
    }
  ]
}
```

#### 7.3 更新课程统计
**PUT** `/api/v1/course-stats/{id}`

更新指定课程统计数据。

**请求参数**:
```json
{
  "course_name": "JavaScript进阶",
  "students": 35,
  "completion_rate": 88,
  "rating": 4.8
}
```

#### 7.4 删除课程统计
**DELETE** `/api/v1/course-stats/{id}`

删除指定课程统计数据。

#### 7.5 获取单个课程统计
**GET** `/api/v1/course-stats/{id}`

获取指定ID的课程统计详情。

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 400    | 参数错误 |
| 401    | 未认证 |
| 403    | 权限不足 |
| 404    | 资源不存在 |
| 500    | 服务器内部错误 |

## 验证规则

### 基本信息验证
- **real_name**: 必填，2-20个字符
- **email**: 必填，有效邮箱格式
- **phone**: 必填，中国大陆手机号格式
- **bio**: 必填，10-500个字符
- **subjects**: 必填，至少选择1个教学领域
- **experience_years**: 必填，0-50之间的数字
- **hourly_rate**: 必填，大于0的数字

### 教育背景验证
- **degree**: 必填
- **school**: 必填
- **major**: 必填
- **graduation_year**: 必填，格式YYYY
- **gpa**: 可选，格式如"3.8/4.0"
- **honors**: 可选，字符串数组

### 证书验证
- **name**: 必填
- **issuer**: 必填
- **issue_date**: 必填，格式YYYY-MM-DD
- **expiry_date**: 可选，格式YYYY-MM-DD或null
- **credential_id**: 可选

### 奖项验证
- **name**: 必填
- **issuer**: 必填
- **year**: 必填，4位年份
- **description**: 可选

### 教学经历验证
- **position**: 必填
- **institution**: 必填
- **duration**: 必填
- **description**: 可选
- **achievements**: 可选，字符串数组

## 使用示例

### 1. 教师认证申请
```bash
curl -X POST "http://localhost:8080/api/v1/teachers/123/certification" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "real_name": "张三",
    "avatar_url": "https://example.com/avatar.jpg",
    "email": "teacher@example.com",
    "phone": "13800138000",
    "location": "北京，中国",
    "bio": "10年教学经验，专注于编程教育",
    "education": "硕士",
    "major": "计算机科学与技术",
    "university": "北京大学",
    "experience_years": 10,
    "hourly_rate": 200,
    "subjects": ["编程", "数学"],
    "education_details": [
      {
        "degree": "硕士",
        "school": "北京大学",
        "major": "计算机科学与技术",
        "graduation_year": "2018",
        "gpa": "3.8/4.0",
        "honors": ["优秀毕业生"]
      }
    ],
    "certificates": [
      {
        "name": "教师资格证",
        "issuer": "教育部",
        "issue_date": "2019-03-15",
        "expiry_date": null,
        "credential_id": "T2019001234"
      }
    ]
  }'
```

### 2. 更新教师信息
```bash
curl -X PUT "http://localhost:8080/api/v1/teachers/123/profile" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "real_name": "张三",
    "email": "newemail@example.com",
    "phone": "13900139000",
    "hourly_rate": 220,
    "subjects": ["编程", "数学", "数据科学"]
  }'
```

### 3. 获取教师列表
```bash
curl -X GET "http://localhost:8080/api/v1/teachers?page=1&pageSize=10&subjects=编程&location=北京&min_rating=4.5" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 4. 创建课程统计
```bash
curl -X POST "http://localhost:8080/api/v1/teachers/123/course-stats" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "course_name": "JavaScript基础",
    "students": 30,
    "completion_rate": 85,
    "rating": 4.7
  }'
```

## 注意事项

1. **认证要求**: 所有教师相关接口都需要JWT认证
2. **角色限制**: 只有教师角色用户才能申请认证和更新教师信息
3. **文件上传**: 头像和证书图片需要上传到文件服务后获取URL
4. **数据格式**: JSON字段需要符合Go的时间格式要求
5. **分页**: 列表接口默认每页10条记录，最大100条
6. **缓存**: 教师列表数据有缓存，更新后可能需要等待缓存刷新

## 更新日志

### v1.0.0 (2024-12-15)
- 初始版本发布
- 支持教师认证申请
- 支持教师资料CRUD操作
- 支持课程统计管理
- 完善的数据验证规则
- 详细的API文档