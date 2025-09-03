# Etinstitu Service API 文档

## 概述

Etinstitu Service 是一个教育培训机构管理服务，提供机构、课程、课时的完整管理功能。

- **服务名称**: Etinstitu Service
- **版本**: 1.0.0
- **端口**: 8098
- **基础路径**: `/api/v1`
- **服务描述**: 教育培训机构服务API，包含机构管理、课程管理、课时管理等功能

## 基础信息

### 响应格式

所有API都使用统一的响应格式：

```json
{
  "success": true,
  "code": 200,
  "message": "操作成功",
  "data": {}
}
```

### 状态码说明

- `200`: 成功
- `201`: 创建成功
- `400`: 请求参数错误
- `404`: 资源不存在
- `500`: 服务器内部错误

### 分页参数

支持分页的接口使用以下参数：

- `pageNum`: 页码，从1开始
- `pageSize`: 每页大小，默认20

## API 接口

### 1. 机构管理 (Institutions)

#### 1.1 创建机构

- **接口**: `POST /api/v1/institutions`
- **描述**: 创建新的教育培训机构
- **请求体**:

```json
{
  "name": "示例培训机构",
  "shortName": "示例机构",
  "type": "training",
  "level": "intermediate",
  "phone": "13800138000",
  "email": "contact@example.com",
  "website": "https://example.com",
  "establishmentYear": 2020,
  "scale": "medium",
  "status": "normal",
  "province": "广东省",
  "city": "深圳市",
  "district": "南山区",
  "street": "科技园路",
  "address": "广东省深圳市南山区科技园路123号",
  "longitude": 114.0579,
  "latitude": 22.5431,
  "description": "专业的培训机构",
  "advantages": "师资力量雄厚，教学经验丰富",
  "recruitmentScope": "面向全国招生",
  "businessLicense": "营业执照号",
  "legalPerson": "张三",
  "contactPersonPhone": "13900139000",
  "businessHours": "周一至周五 9:00-18:00",
  "coverImage": "cover.jpg",
  "logo": "logo.png",
  "isHot": false,
  "isRecommended": false,
  "rating": 4.5,
  "sortWeight": 50
}
```

- **响应示例**:

```json
{
  "success": true,
  "code": 201,
  "message": "创建成功",
  "data": {
    "id": 1,
    "name": "示例培训机构",
    "createdAt": "2024-01-01T00:00:00Z"
  }
}
```

#### 1.2 获取机构详情

- **接口**: `GET /api/v1/institutions/{id}`
- **描述**: 根据ID获取机构详细信息
- **路径参数**:
  - `id`: 机构ID
- **响应示例**:

```json
{
  "success": true,
  "code": 200,
  "message": "获取成功",
  "data": {
    "id": 1,
    "name": "示例培训机构",
    "shortName": "示例机构",
    "type": "training",
    "level": "intermediate",
    "phone": "13800138000",
    "email": "contact@example.com",
    "website": "https://example.com",
    "establishmentYear": 2020,
    "scale": "medium",
    "status": "normal",
    "province": "广东省",
    "city": "深圳市",
    "district": "南山区",
    "street": "科技园路",
    "address": "广东省深圳市南山区科技园路123号",
    "longitude": 114.0579,
    "latitude": 22.5431,
    "description": "专业的培训机构",
    "advantages": "师资力量雄厚，教学经验丰富",
    "recruitmentScope": "面向全国招生",
    "businessLicense": "营业执照号",
    "legalPerson": "张三",
    "contactPersonPhone": "13900139000",
    "businessHours": "周一至周五 9:00-18:00",
    "coverImage": "cover.jpg",
    "logo": "logo.png",
    "isHot": false,
    "isRecommended": false,
    "rating": 4.5,
    "sortWeight": 50,
    "courseCount": 0,
    "reviewCount": 0,
    "teacherCount": 0,
    "studentCount": 0,
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  }
}
```

#### 1.3 获取机构列表

- **接口**: `GET /api/v1/institutions`
- **描述**: 获取机构列表，支持分页和筛选
- **查询参数**:
  - `pageNum`: 页码
  - `pageSize`: 每页大小
  - `name`: 机构名称（模糊搜索）
  - `type`: 机构类型
  - `status`: 机构状态
  - `minRating`: 最低评分
  - `province`: 省份
  - `city`: 城市
  - `district`: 区县
  - `isHot`: 是否热门
  - `isRecommended`: 是否推荐
  - `sortBy`: 排序字段
  - `sortOrder`: 排序方向（asc/desc）

- **响应示例**:

```json
{
  "success": true,
  "code": 200,
  "message": "获取成功",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "示例培训机构",
        "shortName": "示例机构",
        "type": "training",
        "level": "intermediate",
        "phone": "13800138000",
        "email": "contact@example.com",
        "coverImage": "cover.jpg",
        "logo": "logo.png",
        "isHot": false,
        "isRecommended": false,
        "rating": 4.5,
        "province": "广东省",
        "city": "深圳市",
        "district": "南山区",
        "courseCount": 5,
        "reviewCount": 20,
        "teacherCount": 10,
        "studentCount": 200
      }
    ],
    "total": 1,
    "pageNum": 1,
    "pageSize": 20,
    "totalPages": 1
  }
}
```

#### 1.4 更新机构

- **接口**: `PUT /api/v1/institutions/{id}`
- **描述**: 更新机构信息
- **路径参数**:
  - `id`: 机构ID
- **请求体**: 同创建机构，字段可选

#### 1.5 删除机构

- **接口**: `DELETE /api/v1/institutions/{id}`
- **描述**: 删除指定机构
- **路径参数**:
  - `id`: 机构ID

#### 1.6 批量删除机构

- **接口**: `DELETE /api/v1/institutions/batch`
- **描述**: 批量删除机构
- **请求体**:

```json
{
  "ids": [1, 2, 3]
}
```

#### 1.7 更新机构状态

- **接口**: `PUT /api/v1/institutions/status`
- **描述**: 批量更新机构状态
- **请求体**:

```json
{
  "ids": [1, 2, 3],
  "status": "active"
}
```

#### 1.8 更新机构排序权重

- **接口**: `PUT /api/v1/institutions/{id}/sort-weight`
- **描述**: 更新机构排序权重
- **路径参数**:
  - `id`: 机构ID
- **请求体**:

```json
{
  "sortWeight": 80
}
```

#### 1.9 获取热门机构

- **接口**: `GET /api/v1/institutions/hot`
- **描述**: 获取热门机构列表
- **查询参数**:
  - `limit`: 返回数量限制

#### 1.10 获取推荐机构

- **接口**: `GET /api/v1/institutions/recommended`
- **描述**: 获取推荐机构列表
- **查询参数**:
  - `limit`: 返回数量限制

#### 1.11 获取机构统计数据

- **接口**: `GET /api/v1/institutions/statistics`
- **描述**: 获取机构统计数据
- **响应示例**:

```json
{
  "success": true,
  "code": 200,
  "message": "获取成功",
  "data": {
    "totalInstitutions": 100,
    "activeInstitutions": 85,
    "totalCourses": 500,
    "totalStudents": 5000,
    "totalTeachers": 200,
    "averageRating": 4.2
  }
}
```

### 2. 课程管理 (Courses)

#### 2.1 创建课程

- **接口**: `POST /api/v1/courses`
- **描述**: 创建新课程
- **请求体**:

```json
{
  "name": "Python编程基础",
  "institutionId": 1,
  "description": "Python编程入门课程",
  "coverImage": "python.jpg",
  "images": ["image1.jpg", "image2.jpg"],
  "price": 299.00,
  "originalPrice": 399.00,
  "subject": "编程",
  "type": "offline",
  "duration": 12,
  "lessonHours": 2,
  "difficulty": "beginner",
  "teachingMethod": "in-person",
  "location": "深圳市南山区",
  "startDate": "2024-02-01",
  "endDate": "2024-05-01",
  "schedule": "每周六 14:00-16:00",
  "maxStudents": 30,
  "syllabus": "课程大纲内容",
  "materials": ["教材1", "教材2"],
  "refundPolicy": "7天内可退款",
  "discountRules": "早鸟价8折",
  "tags": ["Python", "编程", "入门"]
}
```

#### 2.2 获取课程详情

- **接口**: `GET /api/v1/courses/{id}`
- **描述**: 根据ID获取课程详细信息
- **路径参数**:
  - `id`: 课程ID

#### 2.3 获取课程列表

- **接口**: `GET /api/v1/courses`
- **描述**: 获取课程列表，支持分页和筛选
- **查询参数**:
  - `pageNum`: 页码
  - `pageSize`: 每页大小
  - `name`: 课程名称（模糊搜索）
  - `institutionId`: 机构ID
  - `type`: 课程类型
  - `status`: 课程状态
  - `subject`: 学科
  - `minPrice`: 最低价格
  - `maxPrice`: 最高价格
  - `startDate`: 开始日期
  - `endDate`: 结束日期
  - `sortBy`: 排序字段
  - `sortOrder`: 排序方向

#### 2.4 更新课程

- **接口**: `PUT /api/v1/courses/{id}`
- **描述**: 更新课程信息
- **路径参数**:
  - `id`: 课程ID

#### 2.5 删除课程

- **接口**: `DELETE /api/v1/courses/{id}`
- **描述**: 删除指定课程
- **路径参数**:
  - `id`: 课程ID

#### 2.6 批量删除课程

- **接口**: `DELETE /api/v1/courses/batch`
- **描述**: 批量删除课程
- **请求体**:

```json
{
  "ids": [1, 2, 3]
}
```

#### 2.7 更新课程状态

- **接口**: `PUT /api/v1/courses/status`
- **描述**: 批量更新课程状态
- **请求体**:

```json
{
  "ids": [1, 2, 3],
  "status": "active"
}
```

#### 2.8 更新课程排序权重

- **接口**: `PUT /api/v1/courses/{id}/sort`
- **描述**: 更新课程排序权重
- **路径参数**:
  - `id`: 课程ID
- **请求体**:

```json
{
  "sortWeight": 80
}
```

#### 2.9 获取热门课程

- **接口**: `GET /api/v1/courses/hot`
- **描述**: 获取热门课程列表
- **查询参数**:
  - `limit`: 返回数量限制

#### 2.10 获取推荐课程

- **接口**: `GET /api/v1/courses/recommended`
- **描述**: 获取推荐课程列表
- **查询参数**:
  - `limit`: 返回数量限制

#### 2.11 获取课程统计数据

- **接口**: `GET /api/v1/courses/statistics`
- **描述**: 获取课程统计数据

### 3. 课时管理 (Lessons)

#### 3.1 创建课时

- **接口**: `POST /api/v1/lessons`
- **描述**: 创建新课时
- **请求体**:

```json
{
  "courseId": 1,
  "name": "第一课：Python环境搭建",
  "description": "学习如何搭建Python开发环境",
  "content": "课时详细内容",
  "duration": 120,
  "lessonOrder": 1,
  "videoUrl": "https://example.com/video1.mp4",
  "materials": ["课件1.pdf", "代码示例.zip"],
  "teachingMethod": "in-person",
  "location": "教室A",
  "startTime": "2024-02-01 14:00:00",
  "endTime": "2024-02-01 16:00:00",
  "status": "draft",
  "isFree": false,
  "previewUrl": "https://example.com/preview1.mp4"
}
```

#### 3.2 获取课时详情

- **接口**: `GET /api/v1/lessons/{id}`
- **描述**: 根据ID获取课时详细信息
- **路径参数**:
  - `id`: 课时ID

#### 3.3 获取课时列表

- **接口**: `GET /api/v1/lessons`
- **描述**: 获取课时列表，支持分页和筛选
- **查询参数**:
  - `pageNum`: 页码
  - `pageSize`: 每页大小
  - `courseId`: 课程ID
  - `name`: 课时名称
  - `status`: 课时状态
  - `isFree`: 是否免费
  - `startDate`: 开始日期
  - `endDate`: 结束日期
  - `sortBy`: 排序字段
  - `sortOrder`: 排序方向

#### 3.4 根据课程ID获取课时列表

- **接口**: `GET /api/v1/lessons/course/{courseId}`
- **描述**: 获取指定课程的所有课时
- **路径参数**:
  - `courseId`: 课程ID

#### 3.5 更新课时

- **接口**: `PUT /api/v1/lessons/{id}`
- **描述**: 更新课时信息
- **路径参数**:
  - `id`: 课时ID

#### 3.6 删除课时

- **接口**: `DELETE /api/v1/lessons/{id}`
- **描述**: 删除指定课时
- **路径参数**:
  - `id`: 课时ID

#### 3.7 批量删除课时

- **接口**: `DELETE /api/v1/lessons/batch`
- **描述**: 批量删除课时
- **请求体**:

```json
{
  "ids": [1, 2, 3]
}
```

#### 3.8 更新课时状态

- **接口**: `PUT /api/v1/lessons/status`
- **描述**: 批量更新课时状态
- **请求体**:

```json
{
  "ids": [1, 2, 3],
  "status": "active"
}
```

#### 3.9 更新课时排序权重

- **接口**: `PUT /api/v1/lessons/{id}/sort`
- **描述**: 更新课时排序权重
- **路径参数**:
  - `id`: 课时ID
- **请求体**:

```json
{
  "sortWeight": 80
}
```

#### 3.10 更新课时顺序

- **接口**: `PUT /api/v1/lessons/orders`
- **描述**: 批量更新课时顺序
- **请求体**:

```json
{
  "courseId": 1,
  "lessons": [
    {
      "id": 1,
      "lessonOrder": 1
    },
    {
      "id": 2,
      "lessonOrder": 2
    }
  ]
}
```

#### 3.11 获取课时统计数据

- **接口**: `GET /api/v1/lessons/statistics`
- **描述**: 获取课时统计数据

### 4. 健康检查

#### 4.1 健康检查

- **接口**: `GET /health`
- **描述**: 服务健康状态检查
- **响应示例**:

```json
{
  "status": "ok",
  "timestamp": "2024-01-01T00:00:00Z",
  "version": "1.0.0",
  "service": "etinstitu-service"
}
```

## 数据模型

### Institution（机构）

| 字段 | 类型 | 说明 | 必填 |
|------|------|------|------|
| id | uint | 主键ID | 是 |
| name | string | 机构名称 | 是 |
| shortName | string | 机构简称 | 否 |
| type | string | 机构类型 | 是 |
| level | string | 机构等级 | 是 |
| phone | string | 联系电话 | 是 |
| email | string | 邮箱地址 | 是 |
| website | string | 网站地址 | 否 |
| establishmentYear | int | 成立年份 | 否 |
| scale | string | 机构规模 | 是 |
| status | string | 机构状态 | 是 |
| province | string | 省份 | 是 |
| city | string | 城市 | 是 |
| district | string | 区县 | 是 |
| street | string | 街道 | 是 |
| address | string | 详细地址 | 是 |
| longitude | float64 | 经度 | 否 |
| latitude | float64 | 纬度 | 否 |
| description | string | 机构描述 | 是 |
| advantages | string | 机构优势 | 否 |
| recruitmentScope | string | 招生范围 | 否 |
| businessLicense | string | 营业执照 | 是 |
| legalPerson | string | 法人代表 | 是 |
| contactPersonPhone | string | 联系人电话 | 是 |
| businessHours | string | 营业时间 | 否 |
| coverImage | string | 封面图片 | 是 |
| logo | string | 机构Logo | 否 |
| isHot | bool | 是否热门 | 否 |
| isRecommended | bool | 是否推荐 | 否 |
| rating | float64 | 评分 | 否 |
| sortWeight | int | 排序权重 | 否 |

### Course（课程）

| 字段 | 类型 | 说明 | 必填 |
|------|------|------|------|
| id | uint | 主键ID | 是 |
| name | string | 课程名称 | 是 |
| institutionId | uint | 机构ID | 是 |
| description | string | 课程描述 | 是 |
| coverImage | string | 封面图片 | 是 |
| images | []string | 课程图片 | 否 |
| price | float64 | 课程价格 | 是 |
| originalPrice | float64 | 原价 | 否 |
| subject | string | 学科 | 是 |
| type | string | 课程类型 | 是 |
| duration | int | 课程时长（周） | 是 |
| lessonHours | int | 每课时长（小时） | 是 |
| difficulty | string | 难度等级 | 是 |
| teachingMethod | string | 教学方式 | 是 |
| location | string | 上课地点 | 否 |
| startDate | string | 开课日期 | 否 |
| endDate | string | 结课日期 | 否 |
| schedule | string | 上课时间 | 否 |
| maxStudents | int | 最大学生数 | 是 |
| syllabus | string | 课程大纲 | 否 |
| materials | []string | 教材资料 | 否 |
| refundPolicy | string | 退款政策 | 否 |
| discountRules | string | 优惠规则 | 否 |
| tags | []string | 课程标签 | 否 |

### Lesson（课时）

| 字段 | 类型 | 说明 | 必填 |
|------|------|------|------|
| id | uint | 主键ID | 是 |
| courseId | uint | 课程ID | 是 |
| name | string | 课时名称 | 是 |
| description | string | 课时描述 | 是 |
| content | string | 课时内容 | 否 |
| duration | int | 课时时长（分钟） | 是 |
| lessonOrder | int | 课时顺序 | 是 |
| videoUrl | string | 视频链接 | 否 |
| materials | []string | 教学资料 | 否 |
| teachingMethod | string | 教学方式 | 是 |
| location | string | 上课地点 | 否 |
| startTime | string | 开始时间 | 否 |
| endTime | string | 结束时间 | 否 |
| status | string | 课时状态 | 是 |
| isFree | bool | 是否免费 | 否 |
| previewUrl | string | 预览链接 | 否 |

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 200 | 请求成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 403 | 禁止访问 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## 使用示例

### 创建机构示例

```bash
curl -X POST http://localhost:8098/api/v1/institutions \
  -H "Content-Type: application/json" \
  -d '{
    "name": "示例培训机构",
    "type": "training",
    "phone": "13800138000",
    "email": "contact@example.com",
    "province": "广东省",
    "city": "深圳市",
    "district": "南山区",
    "address": "科技园路123号",
    "description": "专业的培训机构"
  }'
```

### 获取机构列表示例

```bash
curl "http://localhost:8098/api/v1/institutions?pageNum=1&pageSize=10&city=深圳市"
```

### 创建课程示例

```bash
curl -X POST http://localhost:8098/api/v1/courses \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Python编程基础",
    "institutionId": 1,
    "description": "Python编程入门课程",
    "coverImage": "python.jpg",
    "price": 299.00,
    "subject": "编程",
    "type": "offline",
    "duration": 12,
    "lessonHours": 2,
    "difficulty": "beginner",
    "teachingMethod": "in-person",
    "maxStudents": 30
  }'
```

## 注意事项

1. 所有时间字段使用ISO 8601格式
2. 图片字段存储图片的URL路径
3. 分页参数从1开始计数
4. 批量操作建议单次不超过100条记录
5. 排序权重越大，排序越靠前
6. 状态字段使用预定义的值，如：normal、active、inactive等

## 更新日志

- **v1.0.0** (2024-01-01): 初始版本，包含机构、课程、课时管理功能
