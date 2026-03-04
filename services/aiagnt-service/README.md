# AI Agent 服务

## 概述

AI Agent 服务是一个用于生成课程信息并发布到系统中的微服务。它使用AI API（如OpenAI GPT）生成课程内容，并通过外部API将课程发布到系统中。

## 功能特性

- **AI课程生成**：使用AI API生成完整的课程信息，包括标题、描述、价格等
- **Markdown转换**：将生成的课程信息转换为markdown格式并保存
- **数据同步**：调用外部API将生成的课程发布到系统中
- **配置管理**：通过环境变量管理API密钥和服务配置

## 目录结构

```
services/aiagnt-service/
├── cmd/
│   └── http/
│       └── main.go        # 服务入口
├── internal/
│   ├── config/            # 配置管理
│   ├── ai/                # AI调用模块
│   ├── generator/         # 内容生成模块
│   ├── converter/         # 格式转换模块
│   ├── sync/              # 数据同步模块
│   └── service/           # 服务层
├── pkg/
│   └── utils/             # 工具函数
├── docs/
│   └── generated/         # 生成的markdown文档
├── .env.example           # 环境变量示例
├── go.mod                 # Go模块文件
└── README.md              # 服务文档
```

## 环境要求

- Go 1.18+
- 网络连接（用于访问OpenAI API和课程服务API）

## 配置

### 环境变量

服务使用以下环境变量：

- `OPENAI_API_KEY`：OpenAI API密钥
- `COURSE_SERVICE_URL`：课程服务API地址
- `SERVER_PORT`：服务端口（默认8088）
- `ENV`：环境（development/production）
- `LOG_LEVEL`：日志级别（info/warn/error/debug）

### 配置文件

复制 `.env.example` 文件为 `.env` 并填写相应的配置值：

```bash
cp .env.example .env
```

## 启动服务

### 开发环境

```bash
cd services/aiagnt-service
go run cmd/http/main.go
```

### 生产环境

```bash
cd services/aiagnt-service
go build -o aiagnt-service cmd/http/main.go
./aiagnt-service
```

## API接口

### 生成课程

- **路径**：`/api/v1/ai/courses/generate`
- **方法**：POST
- **请求体**：
  ```json
  {
    "topic": "课程主题",
    "category_id": 1
  }
  ```
- **响应**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "course_id": 123,
      "markdown_path": "docs/generated/course_123.md"
    }
  }
  ```

### 发布课程

- **路径**：`/api/v1/ai/courses/publish`
- **方法**：POST
- **请求体**：
  ```json
  {
    "course_id": 123
  }
  ```
- **响应**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "published_id": 456
    }
  }
  ```

### 获取课程列表

- **路径**：`/api/v1/ai/courses/list`
- **方法**：GET
- **响应**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": [
      {
        "id": 123,
        "title": "课程标题",
        "status": "generated"
      }
    ]
  }
  ```

## 依赖

- `github.com/joho/godotenv`：用于加载环境变量

## 错误处理

服务返回统一的错误响应格式：

```json
{
  "code": 错误码,
  "message": "错误信息",
  "data": {
    "error": "详细错误信息"
  }
}
```

常见错误码：

- 400：请求参数错误
- 500：服务器内部错误
- 503：服务不可用（如AI API或课程服务API不可用）

## 日志

服务使用标准库的 `log` 包进行日志记录，日志级别可通过 `LOG_LEVEL` 环境变量设置。

## 扩展

### 支持的AI服务

当前支持OpenAI GPT API，可通过修改 `internal/ai/client.go` 扩展支持其他AI服务。

### 生成内容模板

可通过修改 `internal/generator/course.go` 中的prompt模板来调整生成内容的格式和质量。

### 发布策略

当前支持单个课程的发布，可通过修改 `internal/sync/client.go` 扩展支持批量发布。

## 注意事项

1. **API密钥安全**：请确保 `OPENAI_API_KEY` 安全存储，不要在代码中硬编码
2. **网络连接**：确保服务能够访问OpenAI API和课程服务API
3. **性能**：AI调用可能耗时较长，建议使用异步处理
4. **错误处理**：实现了重试机制，但仍可能因网络问题或API限制而失败

## 许可证

MIT