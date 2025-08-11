# 课程服务 - 评论打分功能实现文档

## 功能概述

本文档记录了课程服务中评论打分功能的实现细节。该功能允许用户对课程进行评论和评分，并提供课程评分的汇总统计。

## 实现组件

### 1. 数据模型

- **Comment**: 评论模型，存储用户对课程的评论内容和评分
- **RatingSummary**: 评分汇总模型，存储课程的平均评分、评分数量和各星级评分的分布

### 2. 数据访问层

- **CommentRepository**: 评论仓库接口
- **CommentRepositoryImpl**: 评论仓库实现

### 3. 业务逻辑层

- **CommentService**: 评论服务接口
- **CommentServiceImpl**: 评论服务实现

### 4. API层

- **CommentHandler**: 评论处理器，处理HTTP请求

### 5. 数据库迁移

- **20231115100000_create_comment_tables.go**: 创建评论相关表的迁移文件

## 数据库表结构

### comments表

```sql
CREATE TABLE IF NOT EXISTS comments (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    course_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    content TEXT NOT NULL,
    rating DECIMAL(3,2) NOT NULL CHECK (rating >= 0 AND rating <= 5),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_course_id (course_id),
    INDEX idx_user_id (user_id),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### rating_summaries表

```sql
CREATE TABLE IF NOT EXISTS rating_summaries (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    course_id BIGINT NOT NULL UNIQUE,
    average DECIMAL(3,2) NOT NULL,
    count INT NOT NULL,
    five_star INT NOT NULL DEFAULT 0,
    four_star INT NOT NULL DEFAULT 0,
    three_star INT NOT NULL DEFAULT 0,
    two_star INT NOT NULL DEFAULT 0,
    one_star INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE INDEX idx_course_id (course_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## API接口

### 公开接口

1. **获取课程评论列表**
   - URL: `/api/v1/comments/course/:course_id`
   - 方法: GET
   - 参数: 
     - `course_id`: 课程ID
     - `page`: 页码(默认1)
     - `pageSize`: 每页数量(默认10)
   - 响应: 评论列表及总数

2. **获取课程评分**
   - URL: `/api/v1/comments/rating/:course_id`
   - 方法: GET
   - 参数: `course_id`: 课程ID
   - 响应: 课程评分汇总信息

### 受保护接口(需要JWT认证)

1. **创建评论**
   - URL: `/api/v1/comments`
   - 方法: POST
   - 请求体: 评论内容和评分
   - 响应: 创建的评论信息

2. **更新评论**
   - URL: `/api/v1/comments/:id`
   - 方法: PUT
   - 参数: `id`: 评论ID
   - 请求体: 更新的评论内容和评分
   - 响应: 更新后的评论信息

3. **删除评论**
   - URL: `/api/v1/comments/:id`
   - 方法: DELETE
   - 参数: `id`: 评论ID
   - 响应: 删除成功信息

4. **获取用户评论列表**
   - URL: `/api/v1/comments/user`
   - 方法: GET
   - 参数: 
     - `page`: 页码(默认1)
     - `pageSize`: 每页数量(默认10)
   - 响应: 用户评论列表及总数

## 实现细节

### 1. 评分计算逻辑

- 创建评论时，会自动更新对应课程的评分汇总
- 更新评论时，如果评分发生变化，会重新计算评分汇总
- 删除评论时，会重新计算评分汇总
- 评分汇总包括平均评分、评分总数和各星级评分的分布

### 2. 权限控制

- 用户只能更新或删除自己的评论
- 创建评论和获取用户评论列表需要用户认证

### 3. 错误处理

- 输入验证错误返回400状态码
- 未找到资源返回404状态码
- 未授权访问返回401状态码
- 权限不足返回403状态码
- 服务器错误返回500状态码

## 集成说明

评论服务已集成到课程服务中，通过以下步骤完成集成：

1. 在`main.go`中初始化评论仓库、服务和处理器
2. 注册评论相关路由
3. 添加数据库迁移文件以创建必要的表

## 使用示例

### 创建评论

```bash
curl -X POST -H "Content-Type: application/json" -H "Authorization: Bearer {token}" -d '{
  "course_id": 1,
  "content": "这门课程非常好！",
  "rating": 4.5
}' http://localhost:8080/api/v1/comments
```

### 获取课程评论

```bash
curl -X GET http://localhost:8080/api/v1/comments/course/1?page=1&pageSize=10
```

### 获取课程评分

```bash
curl -X GET http://localhost:8080/api/v1/comments/rating/1
```