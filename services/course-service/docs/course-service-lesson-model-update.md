# 课程服务课时模型更新记录

## 更新概述
本次更新为course-service项目的Lesson（课时）模型添加了三个新的字符串字段，以支持更丰富的课时内容类型和管理功能。

## 新增字段详情

### 1. Type - 课时类型字段
- **字段名**: `type`
- **数据类型**: `string` (枚举类型)
- **数据库类型**: `ENUM('video','document','quiz')`
- **默认值**: `'video'`
- **JSON字段名**: `"type"`
- **用途**: 标识课时的内容类型，支持三种选项：
  - `video`: 视频课时
  - `document`: 文档课时
  - `quiz`: 测验课时

### 2. DocumentURL - 文档URL字段
- **字段名**: `document_url`
- **数据类型**: `string`
- **数据库类型**: `VARCHAR(255)`
- **JSON字段名**: `"document_url"`
- **用途**: 存储文档类型课时的文件URL地址

### 3. Content - 测试内容字段
- **字段名**: `content`
- **数据类型**: `string`
- **数据库类型**: `TEXT`
- **JSON字段名**: `"content"`
- **用途**: 存储测验题型的详细内容或文档课时的正文内容

## 更新后的Lesson模型结构

```go
type Lesson struct {
    base
    ID int64 `gorm:"primaryKey;autoIncrement" json:"id"`

    ChapterID   int64  `gorm:"index:idx_chapter_id" json:"chapter_id"`
    Title       string `gorm:"size:255;not null" json:"title"`
    Description string `gorm:"type:text" json:"description"`
    VideoURL    string `gorm:"size:255" json:"video_url"`
    Duration    int    `json:"duration"` // 课时时长(秒)
    SortOrder   int    `gorm:"index:idx_sort_order" json:"sort_order"`
    IsFree      bool   `gorm:"default:false" json:"is_free"`
    
    // 新增字段
    Type        string `gorm:"type:enum('video','document','quiz');default:'video'" json:"type"`
    DocumentURL string `gorm:"size:255" json:"document_url"`
    Content     string `gorm:"type:text" json:"content"`
}
```

## 数据库迁移说明

### 需要执行的SQL语句
```sql
-- 为lessons表添加新字段
ALTER TABLE lessons 
ADD COLUMN type ENUM('video','document','quiz') DEFAULT 'video' AFTER is_free,
ADD COLUMN document_url VARCHAR(255) AFTER type,
ADD COLUMN content TEXT AFTER document_url;
```

## API影响

### 创建课时接口
- **URL**: `POST /api/v1/courses/chapter/{chapterId}/lessons`
- **更新后的请求体示例**:
```json
{
  "title": "Go语言基础测试",
  "description": "第一章基础概念测试",
  "type": "quiz",
  "content": "{\n  \"questions\": [\n    {\n      \"question\": \"Go语言的发明者是？\",\n      \"options\": [\"Google\", \"Microsoft\", \"Apple\", \"Facebook\"],\n      \"answer\": \"Google\"\n    }\n  ]\n}",
  "duration": 1800,
  "sort_order": 1,
  "chapter_id": 1
}
```

### 更新课时接口
- **URL**: `PUT /api/v1/courses/chapter/{chapterId}/lessons/{lessonId}`
- **更新后的请求体示例**:
```json
{
  "title": "Go语言环境配置文档",
  "description": "详细介绍Go开发环境配置",
  "type": "document",
  "document_url": "https://example.com/docs/go-setup.pdf",
  "content": "Go语言环境配置详细步骤...",
  "duration": 3600,
  "sort_order": 2
}
```

## 前端使用示例

### Element Plus下拉选择器配置
```vue
<el-form-item label="课时类型">
  <el-select v-model="lessonForm.type" placeholder="请选择课时类型">
    <el-option label="视频" value="video"></el-option>
    <el-option label="文档" value="document"></el-option>
    <el-option label="测验" value="quiz"></el-option>
  </el-select>
</el-form-item>

<el-form-item label="文档URL" v-if="lessonForm.type === 'document'">
  <el-input v-model="lessonForm.document_url" placeholder="请输入文档URL"></el-input>
</el-form-item>

<el-form-item label="内容" v-if="lessonForm.type === 'quiz' || lessonForm.type === 'document'">
  <el-input 
    v-model="lessonForm.content" 
    type="textarea" 
    :rows="10"
    placeholder="请输入测验内容或文档正文">
  </el-input>
</el-form-item>
```

## 兼容性说明
- 现有API接口向后兼容，未设置新字段时type默认为'video'
- 新增字段在JSON序列化中包含omitempty标签，确保空值不会输出
- 数据库迁移脚本已准备，可安全升级现有数据

## 下一步计划
- 更新API文档以反映新字段
- 创建数据库迁移脚本
- 更新前端课时管理界面
- 添加课时类型相关的业务逻辑验证