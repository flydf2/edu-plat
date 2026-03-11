# AI Agent 服务架构设计文档

## 1. 整体架构图

```mermaid
flowchart TD
    A[客户端] -->|HTTP请求| B[API层]
    B --> C[服务层]
    C --> D[AI调用模块]
    C --> E[内容生成模块]
    C --> F[格式转换模块]
    C --> G[数据同步模块]
    D --> H[OpenAI API]
    G --> I[课程服务外部API]
    E --> J[课程对象模型]
    F --> K[Markdown文档]
    L[配置管理模块] --> D
    L --> G
```

## 2. 分层设计和核心组件

### 2.1 分层设计

| 分层 | 职责 | 组件 |
|------|------|------|
| **API层** | 处理HTTP请求，参数验证 | `cmd/http/main.go` |
| **服务层** | 业务逻辑处理 | `internal/service/ai_service.go` |
| **AI调用模块** | 与AI API交互 | `internal/ai/client.go` |
| **内容生成模块** | 生成课程信息 | `internal/generator/course.go` |
| **格式转换模块** | 转换为markdown格式 | `internal/converter/markdown.go` |
| **数据同步模块** | 调用外部API发布课程 | `internal/sync/client.go` |
| **配置管理模块** | 管理服务配置 | `internal/config/config.go` |
| **工具包** | 公共工具函数 | `pkg/utils/` |

### 2.2 核心组件

1. **AI Client**
   - 职责：封装OpenAI API调用
   - 功能：发送请求，处理响应，错误处理
   - 接口：`GenerateCourseInfo(prompt string) (string, error)`

2. **Course Generator**
   - 职责：根据AI返回的内容生成课程对象
   - 功能：解析AI响应，构建课程模型
   - 接口：`GenerateCourse(aiResponse string) (*Course, error)`

3. **Markdown Converter**
   - 职责：将课程信息转换为markdown格式
   - 功能：格式化课程信息，生成markdown文档
   - 接口：`ConvertToMarkdown(course *Course) (string, error)`

4. **Sync Client**
   - 职责：调用外部API发布课程
   - 功能：发送HTTP请求，处理响应，错误处理
   - 接口：`PublishCourse(course *Course) (int64, error)`

5. **Config Manager**
   - 职责：管理服务配置
   - 功能：读取环境变量，加载配置文件
   - 接口：`GetConfig() (*Config, error)`

## 3. 模块依赖关系图

```mermaid
graph TD
    A[API层] --> B[服务层]
    B --> C[AI调用模块]
    B --> D[内容生成模块]
    B --> E[格式转换模块]
    B --> F[数据同步模块]
    C --> G[配置管理模块]
    F --> G
    D --> H[课程对象模型]
    E --> H
    F --> H
```

## 4. 接口契约定义

### 4.1 服务API接口

| 接口路径 | 方法 | 功能描述 | 请求体 | 响应格式 |
|---------|------|----------|--------|----------|
| `/api/v1/ai/courses/generate` | POST | 生成课程信息 | `{"topic": "课程主题", "category_id": 1}` | `{"code": 200, "message": "success", "data": {"course_id": 123, "markdown_path": "path/to/markdown.md"}}` |
| `/api/v1/ai/courses/publish` | POST | 发布课程 | `{"course_id": 123}` | `{"code": 200, "message": "success", "data": {"published_id": 456}}` |
| `/api/v1/ai/courses/list` | GET | 获取生成的课程列表 | N/A | `{"code": 200, "message": "success", "data": [{"id": 123, "title": "课程标题", "status": "generated"}]}` |

### 4.2 内部模块接口

#### AI调用模块
```go
// internal/ai/client.go
type AIClient interface {
    GenerateCourseInfo(prompt string) (string, error)
}
```

#### 内容生成模块
```go
// internal/generator/course.go
type CourseGenerator interface {
    GenerateCourse(aiResponse string) (*Course, error)
}
```

#### 格式转换模块
```go
// internal/converter/markdown.go
type MarkdownConverter interface {
    ConvertToMarkdown(course *Course) (string, error)
}
```

#### 数据同步模块
```go
// internal/sync/client.go
type SyncClient interface {
    PublishCourse(course *Course) (int64, error)
    PublishChapter(courseID int64, chapter *Chapter) (int64, error)
    PublishLesson(chapterID int64, lesson *Lesson) (int64, error)
}
```

## 5. 数据流向图

```mermaid
sequenceDiagram
    participant Client as 客户端
    participant API as API层
    participant Service as 服务层
    participant AI as AI调用模块
    participant Generator as 内容生成模块
    participant Converter as 格式转换模块
    participant Sync as 数据同步模块
    participant OpenAI as OpenAI API
    participant CourseAPI as 课程服务API

    Client->>API: POST /api/v1/ai/courses/generate
    API->>Service: GenerateCourse(topic, category_id)
    Service->>AI: GenerateCourseInfo(prompt)
    AI->>OpenAI: 发送生成请求
    OpenAI-->>AI: 返回生成内容
    AI-->>Service: 返回AI响应
    Service->>Generator: GenerateCourse(aiResponse)
    Generator-->>Service: 返回课程对象
    Service->>Converter: ConvertToMarkdown(course)
    Converter-->>Service: 返回markdown内容
    Service->>Service: 保存markdown文件
    Service-->>API: 返回生成结果
    API-->>Client: 200 OK {"course_id": 123, "markdown_path": "..."}

    Client->>API: POST /api/v1/ai/courses/publish
    API->>Service: PublishCourse(course_id)
    Service->>Service: 加载课程对象
    Service->>Sync: PublishCourse(course)
    Sync->>CourseAPI: POST /api/v1/external/courses
    CourseAPI-->>Sync: 返回课程ID
    Sync-->>Service: 返回发布结果
    Service-->>API: 返回发布结果
    API-->>Client: 200 OK {"published_id": 456}
```

## 6. 异常处理策略

### 6.1 错误类型

| 错误类型 | 错误码 | 描述 | 处理策略 |
|---------|--------|------|----------|
| **AI API调用失败** | 503 | AI服务不可用 | 重试3次，记录错误日志 |
| **AI生成内容无效** | 400 | 生成的内容格式错误 | 重新生成，记录错误日志 |
| **外部API调用失败** | 503 | 课程服务不可用 | 重试3次，记录错误日志 |
| **配置错误** | 500 | 配置缺失或无效 | 启动时检查，返回错误 |
| **文件操作失败** | 500 | 保存markdown失败 | 记录错误日志，返回错误 |
| **参数错误** | 400 | 请求参数无效 | 返回错误信息，不重试 |

### 6.2 错误响应格式

```json
{
  "code": 错误码,
  "message": "错误信息",
  "data": {
    "error": "详细错误信息"
  }
}
```

### 6.3 重试机制

- **AI API调用**：最多重试3次，每次间隔1秒
- **外部API调用**：最多重试3次，每次间隔1秒
- **文件操作**：最多重试2次，每次间隔500毫秒

### 6.4 日志策略

- **INFO**：记录正常操作，如生成开始、发布成功等
- **WARN**：记录警告信息，如重试操作
- **ERROR**：记录错误信息，如API调用失败、内容生成失败等
- **DEBUG**：记录详细调试信息，仅在开发环境启用

## 7. 性能优化策略

### 7.1 并发处理
- 使用goroutine处理多个课程生成请求
- 限制并发数量，避免系统过载

### 7.2 缓存策略
- 缓存AI生成的课程模板
- 缓存外部API的响应结果

### 7.3 超时设置
- AI API调用：30秒
- 外部API调用：10秒
- 文件操作：5秒

### 7.4 资源管理
- 合理设置HTTP客户端连接池
- 及时释放资源，避免内存泄漏

## 8. 安全策略

### 8.1 API密钥管理
- 使用环境变量存储API密钥
- 避免在代码中硬编码密钥
- 定期轮换API密钥

### 8.2 输入验证
- 验证所有输入参数
- 防止SQL注入和XSS攻击

### 8.3 访问控制
- 限制API访问权限
- 实现请求频率限制

## 9. 部署策略

### 9.1 依赖管理
- 使用Go Modules管理依赖
- 固定依赖版本，避免版本冲突

### 9.2 环境配置
- 开发环境：`.env`文件
- 生产环境：环境变量

### 9.3 启动方式
- 使用`go run`启动开发环境
- 使用编译后的二进制文件启动生产环境

### 9.4 监控和日志
- 集成现有监控系统
- 配置日志轮转

## 10. 扩展性考虑

### 10.1 模块扩展
- 支持更换AI服务提供商
- 支持添加新的内容生成模板
- 支持扩展其他类型的内容生成

### 10.2 功能扩展
- 支持批量生成课程
- 支持课程更新和删除
- 支持生成课程大纲和教案

### 10.3 性能扩展
- 支持水平扩展
- 支持负载均衡
- 支持异步处理

## 11. 技术实现细节

### 11.1 AI调用实现
- 使用OpenAI的Chat Completions API
- 构建详细的prompt模板，确保生成的内容符合要求
- 处理API响应，提取有用信息

### 11.2 课程生成实现
- 解析AI返回的内容，提取课程各个字段
- 构建Course、Chapter、Lesson对象
- 验证生成的内容，确保数据完整性

### 11.3 Markdown转换实现
- 设计markdown模板，包含课程所有信息
- 格式化课程内容，确保可读性
- 保存markdown文件到指定目录

### 11.4 数据同步实现
- 调用课程服务的外部API
- 按照顺序发布课程、章节、课时
- 处理API响应，确保发布成功

### 11.5 配置管理实现
- 读取环境变量
- 加载配置文件（可选）
- 提供默认配置值

## 12. 总结

本架构设计文档详细描述了AI Agent服务的架构设计，包括整体架构、分层设计、核心组件、模块依赖关系、接口契约定义、数据流向图和异常处理策略。该设计遵循现有项目的架构模式，模块化设计，易于扩展和维护。

通过此架构设计，AI Agent服务将能够：
1. 成功调用AI API生成课程信息
2. 将生成的信息转换为markdown格式并保存
3. 调用外部API将课程发布到系统中
4. 处理各种异常情况，确保服务可靠性
5. 与现有系统良好集成

该设计为后续的开发和实现提供了详细的指导，确保服务能够满足需求并达到预期的性能和可靠性要求。