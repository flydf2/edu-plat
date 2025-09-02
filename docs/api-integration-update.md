# 前端API与后端Golang服务集成修改记录

## 修改概述
将前端etinstitu项目的API接口从模拟数据模式改为真实的后端Golang服务调用，实现前后端完全集成。

## 修改时间
2024年12月19日

## 修改内容

### 1. Vite配置修改
- 文件：`frontend/etinstitu/vite.config.js`
- 修改内容：
  - 将API代理从`http://localhost:8080`改为`http://localhost:8098`（etinstitu-service端口）
  - 修改代理路径重写规则，保持`/api`前缀

### 2. 前端API接口修改

#### 2.1 课时API (`frontend/etinstitu/src/api/lesson.ts`)
- 移除所有模拟数据生成函数
- 移除try-catch中的fallback逻辑
- 直接调用后端API接口
- 统一API路径格式

#### 2.2 课程API (`frontend/etinstitu/src/api/course.ts`)
- 移除所有模拟数据生成函数
- 移除try-catch中的fallback逻辑
- 直接调用后端API接口
- 统一API路径格式

#### 2.3 机构API (`frontend/etinstitu/src/api/institution.ts`)
- 移除所有模拟数据生成函数
- 移除try-catch中的fallback逻辑
- 直接调用后端API接口
- 统一API路径格式

### 3. 后端Handler响应格式统一

#### 3.1 课时Handler (`services/etinstitu-service/internal/handler/lesson_handler.go`)
- 统一所有API响应格式为：
  ```json
  {
    "success": boolean,
    "code": number,
    "message": string,
    "data": any
  }
  ```
- 分页数据格式调整为：
  ```json
  {
    "list": array,
    "total": number,
    "pageNum": number,
    "pageSize": number,
    "pages": number
  }
  ```

#### 3.2 课程Handler (`services/etinstitu-service/internal/handler/course_handler.go`)
- 统一响应格式
- 调整分页数据格式
- 修改热门课程和推荐课程的参数名从`count`改为`limit`

#### 3.3 机构Handler (`services/etinstitu-service/internal/handler/institution_handler.go`)
- 统一响应格式
- 调整分页数据格式
- 修改热门机构和推荐机构的参数名从`count`改为`limit`

## 技术细节

### 前端API调用流程
1. 前端组件调用API函数
2. API函数通过axios发送HTTP请求到后端
3. 后端处理请求并返回统一格式的响应
4. 前端接收响应并处理数据

### 后端响应格式规范
- `success`: 操作是否成功
- `code`: HTTP状态码
- `message`: 操作结果描述
- `data`: 实际数据内容

### 分页数据格式
- `list`: 数据列表
- `total`: 总记录数
- `pageNum`: 当前页码
- `pageSize`: 每页大小
- `pages`: 总页数

## 测试建议

### 1. 启动服务
```bash
# 启动后端服务
cd services/etinstitu-service
go run cmd/main.go

# 启动前端服务
cd frontend/etinstitu
npm run dev
```

### 2. 测试API接口
- 课时管理：`/api/lessons`
- 课程管理：`/api/courses`
- 机构管理：`/api/institutions`

### 3. 验证功能
- 数据列表获取
- 数据创建、更新、删除
- 分页功能
- 搜索和筛选
- 状态更新

## 注意事项

1. 确保后端服务正常运行在8098端口
2. 前端开发服务器运行在3002端口
3. 数据库连接正常
4. 所有必要的依赖服务已启动

## 后续优化建议

1. 添加API请求错误重试机制
2. 实现数据缓存策略
3. 添加API请求日志记录
4. 实现API版本控制
5. 添加API限流和熔断机制
