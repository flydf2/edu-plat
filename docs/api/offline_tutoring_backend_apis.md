# 线下家教平台后端API接口设计文档

## 📋 概述

本文档详细描述了线下家教平台需要开发的后端API接口。基于现有系统的RESTful API设计风格，新增7个核心模块，共计65个接口。

## 🏗️ API设计原则

### 统一的响应格式
```json
{
  "code": 200,
  "message": "success",
  "data": {},
  "timestamp": "2024-12-30T10:00:00Z"
}
```

### 错误响应格式
```json
{
  "code": 400,
  "message": "参数错误",
  "error": "详细错误信息",
  "timestamp": "2024-12-30T10:00:00Z"
}
```

### 认证方式
- **Bearer Token**: `Authorization: Bearer {token}`
- **权限控制**: 基于用户角色 (student/teacher/admin)

---

## 🎯 1. 任务管理API模块

### 基础URL: `/api/v1/tasks`

#### 1.1 数据模型

```typescript
interface Task {
  id: number
  user_id: number
  task_type: 'tutoring_request' | 'teaching_offer'
  title: string
  description: string
  subject: string
  grade: string
  location: {
    address: string
    latitude: number
    longitude: number
    radius?: number
  }
  schedule: {
    start_date: string
    end_date: string
    duration: number
    frequency: string
    preferred_times: string[]
  }
  price: {
    amount: number
    unit: 'per_hour' | 'per_session' | 'total'
  }
  student_count: number
  requirements: string
  status: 'active' | 'paused' | 'completed' | 'cancelled'
  applications_count: number
  created_at: string
  updated_at: string
  user: UserInfo
}
```

#### 1.2 接口列表

##### POST /api/v1/tasks
**创建任务**

请求参数：
```json
{
  "task_type": "tutoring_request",
  "title": "高中数学辅导",
  "description": "需要高中数学辅导，重点是函数和导数",
  "subject": "数学",
  "grade": "高二",
  "location": {
    "address": "北京市朝阳区",
    "latitude": 39.9042,
    "longitude": 116.4074
  },
  "schedule": {
    "start_date": "2024-01-01",
    "end_date": "2024-06-30",
    "duration": 120,
    "frequency": "weekly",
    "preferred_times": ["周六下午", "周日上午"]
  },
  "price": {
    "amount": 200,
    "unit": "per_hour"
  },
  "student_count": 1,
  "requirements": "有高中数学教学经验"
}
```

响应：
```json
{
  "code": 200,
  "message": "任务创建成功",
  "data": {
    "id": 1,
    // ... 完整的Task对象
  }
}
```

##### GET /api/v1/tasks
**获取任务列表**

查询参数：
- `page`: 页码 (默认: 1)
- `pageSize`: 每页大小 (默认: 20)
- `task_type`: 任务类型 (可选)
- `subject`: 学科 (可选)
- `grade`: 年级 (可选)
- `price_min`: 最低价格 (可选)
- `price_max`: 最高价格 (可选)
- `location`: 地理位置筛选 `lat,lng,radius` (可选)
- `status`: 状态 (可选)
- `user_id`: 用户ID (可选)

响应：
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "list": [
      // Task对象数组
    ],
    "total": 100,
    "page": 1,
    "pageSize": 20
  }
}
```

##### GET /api/v1/tasks/{id}
**获取任务详情**

响应：
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    // 完整的Task对象，包含用户信息
  }
}
```

##### PUT /api/v1/tasks/{id}
**更新任务**

请求参数：与创建任务相同的数据结构

##### DELETE /api/v1/tasks/{id}
**删除任务**

##### POST /api/v1/tasks/{id}/status
**切换任务状态**

请求参数：
```json
{
  "status": "paused",
  "reason": "暂时不需要"
}
```

##### GET /api/v1/tasks/my
**获取我发布的任务**

查询参数：
- `page`: 页码
- `pageSize`: 每页大小
- `status`: 状态筛选

##### GET /api/v1/tasks/stats
**获取任务统计**

响应：
```json
{
  "code": 200,
  "data": {
    "total_tasks": 150,
    "active_tasks": 45,
    "completed_tasks": 80,
    "applications_received": 320,
    "success_rate": 0.75
  }
}
```

##### GET /api/v1/tasks/search
**搜索任务**

查询参数：
- `keyword`: 搜索关键词
- `task_type`: 任务类型
- `location`: 地理位置 `lat,lng,radius`

##### GET /api/v1/tasks/recommend
**获取推荐任务**

基于用户历史行为和偏好推荐任务

##### GET /api/v1/tasks/popular
**获取热门任务**

基于申请数量和活跃度排序

##### POST /api/v1/tasks/batch
**批量操作任务**

请求参数：
```json
{
  "task_ids": [1, 2, 3],
  "action": "pause",
  "reason": "批量暂停"
}
```

---

## 🤝 2. 申请接单API模块

### 基础URL: `/api/v1/applications`

#### 2.1 数据模型

```typescript
interface Application {
  id: number
  task_id: number
  applicant_id: number
  applicant_type: 'teacher' | 'student'
  message: string
  price_offer?: number
  status: 'pending' | 'accepted' | 'rejected' | 'cancelled'
  contact_count: number
  max_contact_count: number
  created_at: string
  updated_at: string
  task: Task
  applicant: UserInfo
}
```

#### 2.2 接口列表

##### POST /api/v1/applications
**申请接单**

请求参数：
```json
{
  "task_id": 1,
  "message": "我有5年高中数学教学经验，擅长函数和导数教学",
  "price_offer": 180
}
```

##### GET /api/v1/applications/my
**获取我的申请列表**

查询参数：
- `page`: 页码
- `pageSize`: 每页大小
- `status`: 状态筛选
- `task_type`: 任务类型筛选

##### GET /api/v1/tasks/{taskId}/applications
**获取任务的申请列表**

查询参数：
- `page`: 页码
- `pageSize`: 每页大小
- `status`: 状态筛选

##### POST /api/v1/applications/{id}/handle
**处理申请**

请求参数：
```json
{
  "action": "accept",
  "message": "接受您的申请，请联系我确认上课时间"
}
```

##### POST /api/v1/applications/{id}/cancel
**取消申请**

请求参数：
```json
{
  "reason": "找到其他合适的老师"
}
```

##### POST /api/v1/applications/{id}/contact
**联系申请人**

请求参数：
```json
{
  "message": "您好，想了解一下您的具体教学方案",
  "contact_type": "message"
}
```

##### GET /api/v1/applications/{id}
**获取申请详情**

##### GET /api/v1/applications/{applicationId}/contacts
**获取联系记录**

##### GET /api/v1/tasks/{taskId}/eligibility
**检查接单资格**

检查用户是否可以申请某个任务

##### POST /api/v1/applications/batch
**批量处理申请**

---

## 💼 3. 交易管理API模块

### 基础URL: `/api/v1/transactions`

#### 3.1 数据模型

```typescript
interface Transaction {
  id: number
  task_id: number
  teacher_id: number
  student_id: number
  status: 'confirmed' | 'interview_pending' | 'interview_completed' | 
          'in_progress' | 'completed' | 'cancelled'
  interview_required: boolean
  interview_id?: number
  schedule: {
    start_time: string
    end_time: string
    location: {
      address: string
      latitude: number
      longitude: number
    }
  }
  price: {
    amount: number
    payment_status: 'pending' | 'paid' | 'refunded'
  }
  verification_code?: string
  checkin_records: CheckinRecord[]
  created_at: string
  updated_at: string
  task: Task
  teacher: UserInfo
  student: UserInfo
}

interface CheckinRecord {
  id: number
  transaction_id: number
  user_id: number
  user_type: 'teacher' | 'student'
  checkin_time: string
  location: { latitude: number, longitude: number }
  status: 'success' | 'failed'
}
```

#### 3.2 接口列表

##### POST /api/v1/transactions
**创建交易**

请求参数：
```json
{
  "task_id": 1,
  "partner_id": 2,
  "interview_required": true,
  "schedule": {
    "start_time": "2024-01-15T14:00:00Z",
    "end_time": "2024-01-15T16:00:00Z",
    "location": {
      "address": "北京市朝阳区某咖啡厅",
      "latitude": 39.9042,
      "longitude": 116.4074
    }
  }
}
```

##### GET /api/v1/transactions/my
**获取我的交易列表**

查询参数：
- `page`: 页码
- `pageSize`: 每页大小
- `status`: 状态筛选
- `role`: 角色筛选 (teacher/student)

##### GET /api/v1/transactions/{id}
**获取交易详情**

##### PUT /api/v1/transactions/{id}/status
**更新交易状态**

请求参数：
```json
{
  "status": "in_progress",
  "note": "开始上课"
}
```

##### POST /api/v1/transactions/{id}/checkin
**签到**

请求参数：
```json
{
  "location": {
    "latitude": 39.9042,
    "longitude": 116.4074
  },
  "note": "已到达上课地点"
}
```

##### POST /api/v1/transactions/{id}/verification-code
**生成验证码**

教师生成课程结束验证码

响应：
```json
{
  "code": 200,
  "data": {
    "verification_code": "ABC123",
    "expires_at": "2024-01-15T18:00:00Z"
  }
}
```

##### POST /api/v1/transactions/{id}/verify-completion
**验证课程完成**

学生输入验证码确认课程结束

请求参数：
```json
{
  "verification_code": "ABC123"
}
```

##### POST /api/v1/transactions/{id}/cancel
**取消交易**

请求参数：
```json
{
  "reason": "时间冲突",
  "cancellation_fee": 50
}
```

##### GET /api/v1/transactions/{transactionId}/checkins
**获取签到记录**

##### POST /api/v1/transactions/{id}/review
**提交评价**

请求参数：
```json
{
  "rating": 5,
  "comment": "老师很负责，教学效果很好",
  "anonymous": false
}
```

##### GET /api/v1/transactions/stats
**获取交易统计**

查询参数：
- `role`: 角色 (teacher/student)
- `period`: 时间段 (week/month/year)

##### GET /api/v1/transactions/teacher-eligibility
**检查教师发布资格**

检查教师是否有未完成的交易，是否可以发布新任务

##### GET /api/v1/transactions/earnings
**获取收入记录**

查询参数：
- `page`: 页码
- `pageSize`: 每页大小
- `start_date`: 开始日期
- `end_date`: 结束日期

##### POST /api/v1/transactions/withdrawal
**申请提现**

请求参数：
```json
{
  "amount": 1000,
  "bank_account": "6222000000000000"
}
```

##### GET /api/v1/transactions/{transactionId}/history
**获取交易历史记录**

---

## 📹 4. 面试管理API模块

### 基础URL: `/api/v1/interviews`

#### 4.1 数据模型

```typescript
interface Interview {
  id: number
  transaction_id: number
  interviewer_id: number
  interviewee_id: number
  meeting_info: {
    meeting_id: string
    meeting_url: string
    meeting_password?: string
    platform: 'tencent_meeting' | 'zoom' | 'other'
  }
  scheduled_time: string
  duration: number
  status: 'scheduled' | 'in_progress' | 'completed' | 'cancelled' | 'no_show'
  result: 'passed' | 'failed' | 'pending'
  notes: string
  created_at: string
  updated_at: string
  interviewer: UserInfo
  interviewee: UserInfo
  transaction: Transaction
}
```

#### 4.2 接口列表

##### POST /api/v1/interviews
**创建面试安排**

请求参数：
```json
{
  "transaction_id": 1,
  "scheduled_time": "2024-01-10T19:00:00Z",
  "duration": 30,
  "platform": "tencent_meeting",
  "notes": "简单了解教学方案和学习需求"
}
```

响应：
```json
{
  "code": 200,
  "data": {
    "id": 1,
    "meeting_info": {
      "meeting_id": "123456789",
      "meeting_url": "https://meeting.tencent.com/dm/abc123",
      "meeting_password": "654321",
      "platform": "tencent_meeting"
    },
    // ... 其他字段
  }
}
```

##### GET /api/v1/interviews/my
**获取我的面试列表**

查询参数：
- `page`: 页码
- `pageSize`: 每页大小
- `status`: 状态筛选
- `role`: 角色 (interviewer/interviewee)

##### GET /api/v1/interviews/{id}
**获取面试详情**

##### PUT /api/v1/interviews/{id}/schedule
**更新面试时间**

请求参数：
```json
{
  "scheduled_time": "2024-01-11T19:00:00Z",
  "reason": "时间冲突，需要调整"
}
```

##### POST /api/v1/interviews/{id}/start
**开始面试**

更新面试状态为进行中

##### POST /api/v1/interviews/{id}/complete
**完成面试**

请求参数：
```json
{
  "result": "passed",
  "notes": "学生学习态度认真，可以开始正式上课",
  "rating": 4
}
```

##### POST /api/v1/interviews/{id}/cancel
**取消面试**

请求参数：
```json
{
  "reason": "时间安排冲突"
}
```

##### GET /api/v1/interviews/tencent-token
**获取腾讯会议Token**

用于客户端直接调用腾讯会议API

---

## 📍 5. 地理位置API模块

### 基础URL: `/api/v1/location`

#### 5.1 数据模型

```typescript
interface LocationInfo {
  address: string
  latitude: number
  longitude: number
  district?: string
  city: string
  province: string
}

interface DistanceInfo {
  distance: number  // 米
  duration: number  // 分钟
  route?: any[]
}
```

#### 5.2 接口列表

##### GET /api/v1/location/geocode
**地址解析为坐标**

查询参数：
- `address`: 地址字符串

响应：
```json
{
  "code": 200,
  "data": {
    "address": "北京市朝阳区",
    "latitude": 39.9042,
    "longitude": 116.4074,
    "district": "朝阳区",
    "city": "北京市",
    "province": "北京市"
  }
}
```

##### GET /api/v1/location/reverse-geocode
**坐标解析为地址**

查询参数：
- `lat`: 纬度
- `lng`: 经度

##### POST /api/v1/location/distance
**计算距离**

请求参数：
```json
{
  "origin": {
    "lat": 39.9042,
    "lng": 116.4074
  },
  "destination": {
    "lat": 39.9128,
    "lng": 116.3977
  },
  "mode": "driving"
}
```

响应：
```json
{
  "code": 200,
  "data": {
    "distance": 5420,
    "duration": 25,
    "route": []
  }
}
```

##### POST /api/v1/location/validate-checkin
**验证签到位置**

请求参数：
```json
{
  "current_location": {
    "lat": 39.9042,
    "lng": 116.4074
  },
  "target_location": {
    "lat": 39.9040,
    "lng": 116.4070
  },
  "tolerance": 100
}
```

响应：
```json
{
  "code": 200,
  "data": {
    "is_valid": true,
    "distance": 50,
    "message": "位置验证成功"
  }
}
```

##### GET /api/v1/location/nearby
**搜索附近的任务/教师**

查询参数：
- `lat`: 纬度
- `lng`: 经度
- `radius`: 搜索半径 (米)
- `type`: 类型 (tasks/teachers)
- `page`: 页码
- `pageSize`: 每页大小

##### GET /api/v1/location/popular-areas
**获取热门地区**

返回任务/教师密集的热门地区

---

## 👨‍🏫 6. 教师展示API模块

### 基础URL: `/api/v1/teachers`

#### 6.1 数据模型

```typescript
interface TeacherProfile {
  id: number
  user_id: number
  display_name: string
  avatar: string
  subjects: string[]
  grades: string[]
  experience_years: number
  education_background: string
  certifications: string[]
  teaching_style: string
  introduction: string
  price_range: {
    min: number
    max: number
    unit: 'per_hour' | 'per_session'
  }
  service_areas: LocationInfo[]
  available_times: {
    weekday: string[]
    weekend: string[]
  }
  rating: {
    average: number
    count: number
  }
  reviews: Review[]
  status: 'active' | 'inactive'
  is_verified: boolean
  created_at: string
  updated_at: string
}
```

#### 6.2 接口列表

##### GET /api/v1/teachers
**获取教师列表**

查询参数：
- `page`: 页码
- `pageSize`: 每页大小
- `subjects`: 学科筛选 (数组)
- `grades`: 年级筛选 (数组)
- `price_min`: 最低价格
- `price_max`: 最高价格
- `location`: 地理位置 `lat,lng,radius`
- `rating_min`: 最低评分
- `sort_by`: 排序字段 (rating/price/distance/experience)
- `sort_order`: 排序方向 (asc/desc)

##### GET /api/v1/teachers/{id}
**获取教师详情**

##### GET /api/v1/teachers/search
**搜索教师**

查询参数：
- `keyword`: 搜索关键词
- `subjects`: 学科筛选
- `location`: 地理位置

##### GET /api/v1/teachers/recommend
**获取推荐教师**

查询参数：
- `page`: 页码
- `pageSize`: 每页大小
- `based_on`: 推荐依据 (location/subject/history)

##### GET /api/v1/teachers/{teacherId}/reviews
**获取教师评价**

查询参数：
- `page`: 页码
- `pageSize`: 每页大小
- `rating`: 评分筛选

##### GET /api/v1/teachers/{teacherId}/stats
**获取教师统计信息**

响应：
```json
{
  "code": 200,
  "data": {
    "total_students": 50,
    "total_hours": 500,
    "success_rate": 0.95,
    "average_rating": 4.8,
    "response_rate": 0.98,
    "recent_activity": "3小时前"
  }
}
```

##### POST /api/v1/teachers/{teacherId}/contact
**联系教师**

请求参数：
```json
{
  "message": "想了解一下您的数学教学方案",
  "contact_type": "inquiry",
  "subject": "数学"
}
```

##### POST /api/v1/teachers/{teacherId}/favorite
**收藏/取消收藏教师**

---

## 🔔 7. 通知推送API模块

### 基础URL: `/api/v1/notifications`

#### 7.1 数据模型

```typescript
interface Notification {
  id: number
  user_id: number
  type: 'task_application' | 'application_accepted' | 'interview_scheduled' | 
        'interview_reminder' | 'transaction_created' | 'checkin_reminder' | 
        'transaction_completed' | 'payment_received'
  title: string
  content: string
  data: any
  is_read: boolean
  created_at: string
}
```

#### 7.2 接口列表

##### GET /api/v1/notifications
**获取通知列表**

查询参数：
- `page`: 页码
- `pageSize`: 每页大小
- `type`: 通知类型
- `is_read`: 是否已读

##### PUT /api/v1/notifications/{id}/read
**标记通知为已读**

##### PUT /api/v1/notifications/read-all
**批量标记为已读**

##### DELETE /api/v1/notifications/{id}
**删除通知**

##### GET /api/v1/notifications/unread-count
**获取未读通知数量**

响应：
```json
{
  "code": 200,
  "data": {
    "unread_count": 5
  }
}
```

##### PUT /api/v1/notifications/settings
**更新推送设置**

请求参数：
```json
{
  "email_enabled": true,
  "sms_enabled": false,
  "push_enabled": true,
  "notification_types": [
    "task_application",
    "interview_scheduled",
    "transaction_completed"
  ]
}
```

---

## 🔧 技术实现要点

### 数据库设计

#### 新增数据表

1. **tasks** - 任务表
2. **applications** - 申请表
3. **transactions** - 交易表
4. **interviews** - 面试表
5. **checkin_records** - 签到记录表
6. **location_cache** - 地理位置缓存表
7. **teacher_profiles** - 教师展示资料表

#### 关键索引

```sql
-- 地理位置索引（支持空间查询）
CREATE INDEX idx_location_geo ON tasks USING GIST (location);
CREATE INDEX idx_teacher_location ON teacher_profiles USING GIST (service_area);

-- 时间索引
CREATE INDEX idx_tasks_created_at ON tasks (created_at);
CREATE INDEX idx_schedule_time ON transactions (schedule_start_time);

-- 状态索引
CREATE INDEX idx_task_status ON tasks (status, task_type);
CREATE INDEX idx_application_status ON applications (status);
```

### 第三方服务集成

#### 腾讯地图API
```go
// 地理位置服务配置
type LocationService struct {
    APIKey string
    Secret string
    BaseURL string
}

func (ls *LocationService) Geocode(address string) (*LocationInfo, error)
func (ls *LocationService) ReverseGeocode(lat, lng float64) (*LocationInfo, error)
func (ls *LocationService) CalculateDistance(origin, dest *Point) (*DistanceInfo, error)
```

#### 腾讯会议API
```go
// 腾讯会议服务配置
type MeetingService struct {
    AppID string
    SecretID string
    SecretKey string
}

func (ms *MeetingService) CreateMeeting(req *CreateMeetingRequest) (*MeetingInfo, error)
func (ms *MeetingService) CancelMeeting(meetingID string) error
```

### 安全控制

#### 权限验证中间件
```go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.JSON(401, gin.H{"error": "未授权"})
            c.Abort()
            return
        }
        
        userInfo, err := validateToken(token)
        if err != nil {
            c.JSON(401, gin.H{"error": "token无效"})
            c.Abort()
            return
        }
        
        c.Set("user", userInfo)
        c.Next()
    }
}
```

#### 角色权限控制
```go
func RequireRole(roles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        user := c.MustGet("user").(*UserInfo)
        for _, role := range roles {
            if user.Role == role {
                c.Next()
                return
            }
        }
        c.JSON(403, gin.H{"error": "权限不足"})
        c.Abort()
    }
}
```

### 性能优化

#### 缓存策略
```go
// Redis缓存配置
func CacheMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        if c.Request.Method == "GET" {
            key := generateCacheKey(c.Request.URL.Path, c.Request.URL.RawQuery)
            cached := redisClient.Get(key)
            if cached != "" {
                c.Header("X-Cache", "HIT")
                c.Data(200, "application/json", []byte(cached))
                c.Abort()
                return
            }
        }
        c.Next()
    }
}
```

#### 数据库连接池
```go
// 数据库配置
db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
    Logger: logger.Default.LogMode(logger.Info),
})

sqlDB, err := db.DB()
sqlDB.SetMaxIdleConns(10)
sqlDB.SetMaxOpenConns(100)
sqlDB.SetConnMaxLifetime(time.Hour)
```

---

## 📋 开发计划

### 第一阶段 (1-2周)
- **任务管理API** - 核心功能实现
- **申请接单API** - 基础撮合功能
- **数据库表结构设计**

### 第二阶段 (2-3周)
- **交易管理API** - 签到和验证功能
- **地理位置API** - 地图服务集成
- **基础测试和调试**

### 第三阶段 (1-2周)
- **面试管理API** - 腾讯会议集成
- **教师展示API** - 展示页面支持
- **通知推送API** - 实时通知功能

### 第四阶段 (1周)
- **性能优化** - 缓存和索引优化
- **安全加固** - 权限和数据验证
- **文档完善** - API文档和部署文档

---

**文档版本**: v1.0  
**创建时间**: 2024-12-30  
**更新时间**: 2024-12-30
