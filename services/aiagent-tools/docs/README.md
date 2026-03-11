# AI Agent Tools 项目文档

## 项目概述

AI Agent Tools 是一个基于AI的工具集，提供自然语言处理和智能检索功能，主要包括：

1. **自然语言转JSON数据结构**：将自然语言描述转换为结构化的JSON数据
2. **智能课程检索**：学生输入自然语言需求，返回课程数据列表
3. **智能家教任务检索**：学生输入自然语言需求，返回家教任务数据列表
4. **智能教师任务检索**：老师输入自然语言需求，返回学生找家教任务数据列表

## 技术栈

- **语言**：Go 1.24.7
- **Web框架**：标准库 `net/http`
- **AI服务**：aiagent-talent-spotter
- **配置管理**：godotenv
- **依赖管理**：Go Modules

## 目录结构

```
services/aiagent-tools/
├── cmd/
│   └── http/
│       └── main.go           # 主入口文件
├── internal/
│   ├── config/
│   │   └── config.go         # 配置管理
│   ├── dto/
│   │   ├── course_search.go   # 课程搜索DTO
│   │   ├── natural_language.go # 自然语言转JSON DTO
│   │   └── task_search.go    # 任务搜索DTO
│   ├── handler/
│   │   └── handler.go         # HTTP处理器
│   ├── middleware/
│   │   └── middleware.go      # 中间件
│   └── service/
│       ├── ai_service.go      # AI服务
│       ├── course_service.go  # 课程服务客户端
│       └── task_service.go    # 任务服务客户端
├── pkg/
│   └── logger/
│       └── logger.go          # 日志工具
├── docs/
│   └── README.md              # 项目文档
├── .env                       # 环境变量配置
├── go.mod                     # Go模块文件
└── aiagent-tools              # 编译后的可执行文件
```

## API 接口

### 1. 自然语言转JSON数据结构

**接口**：`POST /api/v1/tools/natural-language-to-json`

**请求体**：
```json
{
  "natural_language": "一个学生信息，姓名是张三，年龄18岁，性别男，学号20230001",
  "expected_schema": "{\"name\": \"\", \"age\": 0, \"gender\": \"\", \"student_id\": \"\"}",
  "model": "qwen3.5:0.8b"  // 可选，支持的模型：qwen3.5:0.8b, qwen3.5:2b, lfm2.5-thinking:latest, Hituzip/gemma3-tools:4b, gemma3:latest, llama3.2:latest
}
```

**响应**：
```json
{
  "code": 200,
  "message": "Success",
  "data": {
    "name": "张三",
    "age": 18,
    "gender": "男",
    "student_id": "20230001"
  }
}
```

### 2. 学生课程检索

**接口**：`POST /api/v1/tools/student-course-search`

**请求体**：
```json
{
  "natural_language": "我想找一门关于Python编程的入门课程，价格在100元以内",
  "model": "qwen3.5:0.8b"  // 可选，支持的模型：qwen3.5:0.8b, qwen3.5:2b, lfm2.5-thinking:latest, Hituzip/gemma3-tools:4b, gemma3:latest, llama3.2:latest
}
```

**响应**：
```json
{
  "code": 200,
  "message": "Success",
  "data": {
    "data": [
      {
        "id": 1,
        "title": "Python基础入门",
        "description": "Python语言入门课程",
        "detail": "本课程将带你从零开始学习Python语言...",
        "cover_image": "https://example.com/cover.jpg",
        "price": 99.00,
        "original_price": 199.00,
        "category_id": 1,
        "teacher_id": 1001,
        "level": "初级",
        "duration": 360,
        "status": "published",
        "created_at": "2023-10-20T10:00:00Z",
        "updated_at": "2023-10-20T10:00:00Z",
        "deleted_at": null
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
}
```

### 3. 学生家教任务检索

**接口**：`POST /api/v1/tools/student-task-search`

**请求体**：
```json
{
  "natural_language": "我需要找一个数学家教，每周两次，价格在150-200元每小时",
  "model": "qwen3.5:0.8b"  // 可选，支持的模型：qwen3.5:0.8b, qwen3.5:2b, lfm2.5-thinking:latest, Hituzip/gemma3-tools:4b, gemma3:latest, llama3.2:latest
}
```

**响应**：
```json
{
  "code": 200,
  "message": "Success",
  "data": {
    "code": 200,
    "message": "获取成功",
    "data": {
      "tasks": [
        {
          "id": 1,
          "title": "初中数学家教",
          "task_type": "tutoring_request",
          "subject": "数学",
          "grade": "初中",
          "price": 180,
          "price_unit": "hour",
          "location": {
            "address": "上海市浦东新区"
          },
          "status": "active",
          "view_count": 15,
          "application_count": 3,
          "created_at": "2024-12-30T10:00:00Z"
        }
      ],
      "total": 1,
      "page": 1,
      "pageSize": 10,
      "totalPages": 1
    }
  }
}
```

### 4. 老师学生找家教任务检索

**接口**：`POST /api/v1/tools/teacher-task-search`

**请求体**：
```json
{
  "natural_language": "我是一名数学老师，想找高中数学家教任务，最好在朝阳区",
  "model": "qwen3.5:0.8b"  // 可选，支持的模型：qwen3.5:0.8b, qwen3.5:2b, lfm2.5-thinking:latest, Hituzip/gemma3-tools:4b, gemma3:latest, llama3.2:latest
}
```

**响应**：
```json
{
  "code": 200,
  "message": "Success",
  "data": {
    "code": 200,
    "message": "获取成功",
    "data": {
      "tasks": [
        {
          "id": 2,
          "title": "高中数学家教",
          "task_type": "tutoring_request",
          "subject": "数学",
          "grade": "高中",
          "price": 200,
          "price_unit": "hour",
          "location": {
            "address": "北京市朝阳区"
          },
          "status": "active",
          "view_count": 10,
          "application_count": 2,
          "created_at": "2024-12-30T10:00:00Z"
        }
      ],
      "total": 1,
      "page": 1,
      "pageSize": 10,
      "totalPages": 1
    }
  }
}
```

### 5. 任务转JSON映射

**接口**：`POST /api/v1/tools/task-to-json`

**请求体**：
```json
{
  "natural_language": "招聘高中数学家教，每周三次，每次2小时，价格200元每小时，地点在北京市海淀区，要求有3年以上教学经验，能够帮助学生提高成绩",
  "model": "qwen3.5:0.8b"  // 可选，支持的模型：qwen3.5:0.8b, qwen3.5:2b, lfm2.5-thinking:latest, Hituzip/gemma3-tools:4b, gemma3:latest, llama3.2:latest
}
```

**响应**：
```json
{
  "code": 200,
  "message": "Success",
  "data": {
    "taskName": "高中数学家教",
    "taskType": "家教",
    "teachingMethod": "面授",
    "courseType": "数学",
    "subject": "数学",
    "grade": "高中",
    "difficulty": "中等",
    "studentCount": 1,
    "rewardAmount": 200,
    "priceUnit": "小时",
    "startDate": "",
    "endDate": "",
    "classDuration": 2,
    "classFrequency": "每周三次",
    "classTime": "",
    "classAddress": "北京市海淀区",
    "taskDescription": "招聘高中数学家教",
    "taskRequirements": "有3年以上教学经验，能够帮助学生提高成绩",
    "paymentMethod": "",
    "teachingGoal": "帮助学生提高成绩",
    "teachingApproach": "",
    "teachingPromise": ""
  }
}
```

## 配置说明

项目使用 `.env` 文件进行配置，主要配置项包括：

```env
# Server Configuration
PORT=8085

# Service URLs
COURSE_SERVICE_URL=http://localhost:8081/api/v1
TASK_SERVICE_URL=http://localhost:8080/api/v1
TALENT_SPOTTER_SERVICE_URL=http://localhost:9680
```

## 部署与运行

### 1. 配置环境变量

在 `.env` 文件中配置服务地址，包括aiagent-talent-spotter服务的地址。

### 2. 构建项目

```bash
go build -o aiagent-tools ./cmd/http
```

### 3. 启动服务

```bash
./aiagent-tools
```

服务将在 `http://localhost:8085` 上运行。

## 核心实现

### 1. AI服务

AI服务负责与aiagent-talent-spotter服务交互，将自然语言转换为结构化数据：

- 使用 `gpt-3.5-turbo` 模型
- 支持指定预期的JSON schema
- 处理API响应和错误

### 2. 服务客户端

- **CourseService**：调用 course-service 的 API 获取课程列表
- **TaskService**：调用 task-service 的 API 获取任务列表

### 3. 处理器

实现了四个主要的HTTP处理函数：
- `naturalLanguageToJSONHandler`：处理自然语言转JSON请求
- `studentCourseSearchHandler`：处理学生课程检索请求
- `studentTaskSearchHandler`：处理学生家教任务检索请求
- `teacherTaskSearchHandler`：处理老师任务检索请求

### 4. 中间件

- **CORS中间件**：支持跨域请求
- **日志中间件**：记录请求和响应

## 错误处理

项目实现了完善的错误处理机制：
- 输入验证错误
- AI API调用错误
- 服务调用错误
- 内部服务器错误

所有错误都会记录到日志中，并返回适当的HTTP状态码和错误信息。

## 扩展与维护

### 扩展新工具

1. 在 `dto` 包中定义新的请求和响应结构
2. 在 `service` 包中实现核心逻辑
3. 在 `handler` 包中添加新的处理函数
4. 在 `RegisterRoutes` 函数中注册新的路由

### 维护建议

- 确保 aiagent-talent-spotter 服务正常运行
- 监控服务调用频率和响应时间
- 根据实际需求调整AI提示词和参数
- 扩展错误处理和日志记录

## 注意事项

1. **服务依赖**：确保 aiagent-talent-spotter、course-service 和 task-service 服务正常运行
2. **API调用限制**：注意 aiagent-talent-spotter 服务的调用频率限制
3. **性能优化**：对于大量请求，考虑添加缓存机制

## 示例调用

### 自然语言转JSON

```bash
curl -X POST http://localhost:8085/api/v1/tools/natural-language-to-json \
  -H "Content-Type: application/json" \
  -d '{"natural_language": "一个学生信息，姓名是张三，年龄18岁，性别男，学号20230001", "model": "qwen3.5:0.8b"}'
```

### 课程检索

```bash
curl -X POST http://localhost:8085/api/v1/tools/student-course-search \
  -H "Content-Type: application/json" \
  -d '{"natural_language": "我想找一门关于Python编程的入门课程，价格在100元以内", "model": "qwen3.5:0.8b"}'
```

### 任务检索

```bash
curl -X POST http://localhost:8085/api/v1/tools/student-task-search \
  -H "Content-Type: application/json" \
  -d '{"natural_language": "我需要找一个数学家教，每周两次，价格在150-200元每小时", "model": "qwen3.5:0.8b"}'
```

## 总结

AI Agent Tools 项目提供了一套基于AI的智能工具，通过自然语言处理简化了用户与系统的交互。项目结构清晰，代码组织合理，功能完整，可以直接部署使用。

未来可以考虑添加更多智能工具，如智能问答、自动摘要等功能，进一步提升系统的智能化水平。