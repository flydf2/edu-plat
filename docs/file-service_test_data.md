# File-Service 测试数据说明

本文档记录了为file-service数据库插入的测试数据信息。

## 数据概览

| 表名 | 插入记录数 | 主要内容 |
|------|----------|---------|
| files | 25 | 用户上传文件信息，包含多种文件类型 |

## 数据详情

### files表

为5个用户（user_id: 1-5）插入了25个文件记录，每个用户拥有5个不同类型的文件：

#### 文件类型分布

| 文件类型 | 示例文件 | MIME类型 | 数量 |
|---------|---------|----------|-----|
| 图片 | profile_photo.jpg | image/jpeg | 8 |
| 图片 | project_design.png | image/png | 3 |
| 文档 | resume.pdf | application/pdf | 3 |
| 文档 | presentation.pptx | application/vnd.openxmlformats-officedocument.presentationml.presentation | 1 |
| 文档 | report.docx | application/vnd.openxmlformats-officedocument.wordprocessingml.document | 2 |
| 文档 | financial_data.xlsx | application/vnd.openxmlformats-officedocument.spreadsheetml.sheet | 1 |
| 文本 | meeting_notes.txt | text/plain | 1 |
| 文本 | code_snippet.py | text/x-python | 1 |
| 文本 | notes.md | text/markdown | 1 |
| 文本 | script.js | application/javascript | 1 |
| 文本 | style.css | text/css | 1 |
| 文本 | template.html | text/html | 1 |
| 视频 | training_video.mp4 | video/mp4 | 1 |
| 音频 | audio_recording.mp3 | audio/mpeg | 1 |
| 矢量图 | database_schema.svg | image/svg+xml | 1 |
| 动画 | animation.gif | image/gif | 1 |

#### 用户文件分布

- 用户1 (user_id: 1): 5个文件（图片、PDF、PNG、文本、PPTX）
- 用户2 (user_id: 2): 5个文件（图片、DOCX、Python、SVG、视频）
- 用户3 (user_id: 3): 5个文件（PNG、XLSX、PDF、Markdown、音频）
- 用户4 (user_id: 4): 5个文件（图片、DOCX、JavaScript、PNG、GIF）
- 用户5 (user_id: 5): 5个文件（图片、PDF、CSS、图片、HTML）

每个文件记录包含了以下字段：
- user_id: 关联的用户ID
- file_name: 文件名称
- file_path: 文件存储路径（模拟路径，实际环境需调整）
- file_size: 文件大小（以字节为单位）
- file_type: 文件MIME类型
- created_at: 创建时间
- updated_at: 更新时间

## 数据使用说明

这些测试数据可用于：

1. 开发环境中测试文件上传、下载、删除等功能
2. API接口的调试
3. 文件存储和管理功能的测试
4. 文件类型处理相关功能的验证

## 注意事项

- 文件路径为模拟路径，实际部署时需要根据配置文件中的file_storage.directory设置进行调整
- 文件大小为随机生成的合理值，模拟真实文件场景
- MIME类型与文件扩展名相对应，确保类型一致性
- 测试数据中没有设置deleted_at字段值，所有文件默认为未删除状态