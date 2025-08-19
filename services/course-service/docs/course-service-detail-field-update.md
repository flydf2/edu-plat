# Course Service Detail字段更新记录

## 更新概述
本次更新确认Course模型中的Detail字段已经存在，并更新了相关的API文档以体现该字段。

## 字段信息
- **字段名**: Detail
- **类型**: string
- **数据库类型**: text
- **用途**: 课程详细信息，包含完整的课程介绍、学习目标、适合人群等详细内容

## 模型结构
```go
type Course struct {
    ID            int64     `gorm:"primaryKey;autoIncrement" json:"id"`
    Title         string    `gorm:"size:255;not null" json:"title"`
    Description   string    `gorm:"type:text" json:"description"`
    Detail        string    `gorm:"type:text" json:"detail"`  // 课程详细信息
    CoverImage    string    `gorm:"size:255" json:"cover_image"`
    Price         float64   `gorm:"type:decimal(10,2)" json:"price"`
    OriginalPrice float64   `gorm:"type:decimal(10,2)" json:"original_price"`
    CategoryID    int64     `gorm:"index:idx_category_id" json:"category_id"`
    TeacherID     int64     `gorm:"index:idx_teacher_id" json:"teacher_id"`
    Level         string    `gorm:"size:50" json:"level"`
    Duration      int       `json:"duration"`
    Status        string    `gorm:"type:enum('draft','published','archived')" json:"status"`
    StartDate     time.Time `gorm:"index:idx_start_date" json:"start_date"`
    EndDate       time.Time `gorm:"index:idx_end_date" json:"end_date"`
}
```

## API文档更新

### 1. 获取课程列表
- 响应数据中新增`detail`字段
- 包含完整的课程详细信息

### 2. 获取课程详情
- 响应数据中新增`detail`字段
- 提供更丰富的课程介绍内容

### 3. 创建课程
- 请求体支持`detail`字段
- 允许在创建时提供详细课程介绍

### 4. 更新课程
- 请求体支持`detail`字段
- 允许更新课程详细信息

## 使用示例

### 请求示例
```json
{
  "title": "Go语言基础",
  "description": "Go语言入门课程",
  "detail": "本课程将带你从零开始学习Go语言，包括：\n\n1. Go语言基础语法\n2. 并发编程概念\n3. Web开发实战\n4. 项目部署与优化\n\n适合人群：\n- 编程初学者\n- 想要学习Go语言的开发者\n- 后端开发工程师\n\n课程特色：\n- 实战项目驱动\n- 代码示例丰富\n- 讲师答疑支持",
  "cover_image": "https://example.com/cover.jpg",
  "price": 99.00,
  "original_price": 199.00,
  "category_id": 1,
  "teacher_id": 1001,
  "level": "初级",
  "duration": 360,
  "status": "published"
}
```

### 响应示例
```json
{
  "data": {
    "id": 1,
    "title": "Go语言基础",
    "description": "Go语言入门课程",
    "detail": "本课程将带你从零开始学习Go语言...",
    "cover_image": "https://example.com/cover.jpg",
    "price": 99.00,
    "original_price": 199.00,
    "category_id": 1,
    "teacher_id": 1001,
    "level": "初级",
    "duration": 360,
    "status": "published",
    "created_at": "2023-10-20T10:00:00Z",
    "updated_at": "2023-10-20T10:00:00Z"
  }
}
```

## 数据库迁移
无需数据库迁移，Detail字段已存在于courses表中。

## 注意事项
1. Detail字段支持长文本内容，适合存放详细的课程介绍
2. 与Description字段的区别：
   - Description：简短描述，用于列表展示
   - Detail：详细内容，用于详情页展示
3. 支持Markdown格式内容
4. 字段长度无限制，适合存放大量文本内容

## 相关文件
- 模型文件：`/internal/model/course.go`
- API文档：`/docs/course-service-api-documentation.md`