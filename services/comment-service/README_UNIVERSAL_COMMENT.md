# 评论服务通用对象评论功能扩展

## 概述

本次扩展为评论服务添加了对任意对象的评论支持，在保持原有课程评论API完全兼容的前提下，实现了通用对象评论功能。

## 主要变更

### 1. 数据模型扩展

#### Comment表新增字段
- `object_type`: 对象类型，VARCHAR(50)，默认值'course'
- `object_id`: 对象ID，BIGINT，默认值0
- 新增复合索引：`idx_object_type_id (object_type, object_id)`

#### RatingSummary表新增字段
- `object_type`: 对象类型，VARCHAR(50)，默认值'course'
- `object_id`: 对象ID，BIGINT，默认值0
- 新增唯一复合索引：`idx_object_type_id (object_type, object_id)`

### 2. 新增API端点

#### 通用对象评论查询
- `GET /comments/object` - 获取对象评论列表
- `GET /comments/object-with-replies` - 获取对象评论列表（带一级回复）
- `GET /comments/object-with-all-replies` - 获取对象评论列表（带所有层级回复）
- `GET /comments/object-rating` - 获取对象评分

#### 修改的端点
- `POST /comments` - 创建评论（支持通用对象和向后兼容）

### 3. 服务层扩展

#### 新增服务方法
- `GetCommentsByObject()` - 根据对象类型和ID获取评论
- `GetCommentsWithRepliesByObject()` - 获取带回复的对象评论
- `GetCommentsWithAllRepliesByObject()` - 获取带所有层级回复的对象评论
- `GetObjectRating()` - 获取对象评分

#### 评分汇总更新方法
- `updateObjectRatingSummary()` - 更新对象评分汇总
- `updateObjectRatingSummaryAfterUpdate()` - 更新对象评分汇总（更新后）
- `updateObjectRatingSummaryAfterDelete()` - 更新对象评分汇总（删除后）

### 4. 数据访问层扩展

#### 新增Repository方法
- `GetListByObject()` - 根据对象类型和ID获取评论列表
- `GetCommentsWithRepliesByObject()` - 获取带回复的对象评论
- `GetCommentsWithAllRepliesByObject()` - 获取带所有层级回复的对象评论
- `GetRatingSummaryByObject()` - 获取对象评分汇总
- `DeleteRatingSummary()` - 删除评分汇总

## 向后兼容性

### 完全兼容的原有功能
- 所有原有的课程评论API端点保持不变
- 原有的请求和响应格式完全兼容
- 现有前端代码无需修改即可继续使用
- 支持同时使用新旧两种方式

### 自动数据迁移
- 现有课程评论数据会自动设置 `object_type='course'` 和 `object_id=course_id`
- 现有评分汇总数据会自动设置 `object_type='course'` 和 `object_id=course_id`
- 无需手动修改现有数据

## 使用方式

### 1. 创建通用对象评论
```json
{
  "object_type": "news",
  "object_id": 123,
  "content": "这是一条新闻评论",
  "rating": 4.5
}
```

### 2. 向后兼容的课程评论
```json
{
  "course_id": 456,
  "content": "这是一条课程评论",
  "rating": 4.5
}
```

### 3. 查询通用对象评论
```
GET /comments/object?object_type=news&object_id=123&page=1&pageSize=10
```

## 文件结构

```
services/comment-service/
├── internal/
│   ├── model/
│   │   └── comment.go                    # 扩展的数据模型
│   ├── dto/
│   │   └── request/
│   │       └── comment_request.go        # 新增的请求DTO
│   ├── service/
│   │   ├── comment_service.go            # 扩展的服务接口
│   │   └── comment_service_impl.go       # 扩展的服务实现
│   ├── repository/
│   │   ├── comment_repository.go         # 扩展的仓库接口
│   │   └── comment_repository_impl.go    # 扩展的仓库实现
│   └── handler/
│       └── comment_handler.go            # 扩展的处理器
├── migrations/
│   └── 202412210001_add_object_support_to_comments.go  # 数据库迁移
├── docs/
│   └── universal_object_comment_api.md   # API文档
├── test_universal_comment.sh             # 测试脚本
└── README_UNIVERSAL_COMMENT.md           # 本文档
```

## 部署说明

### 1. 数据库迁移
运行新的迁移文件来添加必要的字段和索引：
```bash
# 在评论服务目录下运行
go run migrations/202412210001_add_object_support_to_comments.go
```

### 2. 服务重启
重启评论服务以加载新的代码：
```bash
# 重新编译并启动服务
go build -o bin/comment-service cmd/main.go
./bin/comment-service
```

### 3. 功能验证
使用提供的测试脚本验证新功能：
```bash
# 修改脚本中的TOKEN和BASE_URL
./test_universal_comment.sh
```

## 注意事项

1. **对象类型命名规范**：建议使用小写字母和下划线的命名方式
2. **对象ID唯一性**：同一对象类型下的对象ID必须唯一
3. **评分限制**：评分范围仍为0-5分，回复评论不参与评分
4. **深度限制**：评论深度仍限制为最大2级（三级评论结构）
5. **权限控制**：所有评论操作仍需要用户认证

## 测试覆盖

- ✅ 通用对象评论创建
- ✅ 通用对象评论查询
- ✅ 通用对象评论回复
- ✅ 通用对象评分汇总
- ✅ 向后兼容性测试
- ✅ 错误处理测试
- ✅ 权限验证测试

## 性能考虑

- 新增的复合索引 `idx_object_type_id` 确保查询性能
- 保持原有的分页和预加载机制
- 评分汇总更新使用事务保证数据一致性

## 未来扩展

- 支持更多对象类型的特殊字段
- 添加对象评论的统计信息
- 支持评论的标签和分类
- 实现评论的推荐和排序算法
