# 收藏服务架构文档

## 概述

收藏服务是一个用于管理用户收藏内容的微服务，支持创建收藏、取消收藏、检查收藏状态、获取收藏列表和获取收藏数量等功能。

## 技术栈

- 语言: Go
- Web框架: Gin
- ORM框架: GORM
- 数据库: MySQL
- 缓存: Redis
- 认证: JWT

## 架构分层

收藏服务采用经典的分层架构，包括：

1. **API层**：处理HTTP请求，负责参数验证、身份认证和响应格式化
2. **服务层**：实现业务逻辑，协调多个仓库之间的交互
3. **仓库层**：数据访问层，负责与数据库交互
4. **模型层**：定义数据模型和接口
5. **工具层**：提供通用功能，如上下文处理、错误处理等

## 目录结构

```
collect-service/
├── cmd/
│   └── http/
│       └── main.go         # 应用入口
├── configs/
│   └── config.yaml         # 配置文件
├── docs/
│   ├── collect-service_api_documentation.md   # API文档
│   └── collect-service_architecture.md        # 架构文档
├── internal/
│   ├── handler/
│   │   └── collect_handler.go  # 处理器层
│   ├── model/
│   │   └── collect.go          # 数据模型
│   ├── repository/
│   │   └── collect_repository.go  # 仓库层
│   ├── service/
│   │   └── collect_service.go    # 服务层
│   ├── di/
│   │   └── collect_di.go         # 依赖注入
│   └── dto/
│       └── response/
│           └── standard_response.go  # 标准响应
├── migrations/
│   └── 202412210001_create_collect_tables.go  # 数据库迁移
└── pkg/
    └── utils/
        └── global.go          # 工具函数
```

## 核心组件

### 1. 数据模型

`Collect`模型定义了收藏的数据结构，包含以下字段：
- `ID`: 收藏ID
- `UserID`: 用户ID
- `ContentID`: 内容ID
- `ContentType`: 内容类型
- `CreatedAt`: 创建时间
- `UpdatedAt`: 更新时间

### 2. 仓库层

`CollectRepository`接口定义了数据访问操作，包括：
- `Create`: 创建收藏
- `Delete`: 取消收藏
- `GetByUserIDAndContent`: 检查收藏状态
- `GetListByUserID`: 获取收藏列表
- `CountByUserIDAndContentType`: 获取收藏数量

### 3. 服务层

`CollectService`接口定义了业务逻辑操作，包括：
- `CreateCollect`: 创建收藏
- `CancelCollect`: 取消收藏
- `CheckCollectStatus`: 检查收藏状态
- `GetCollectList`: 获取收藏列表
- `GetCollectCount`: 获取收藏数量

### 4. 处理器层

`CollectHandler`处理HTTP请求，实现了以下路由：
- `POST /api/v1/collects`: 创建收藏
- `DELETE /api/v1/collects/{content_type}/{content_id}`: 取消收藏
- `GET /api/v1/collects/status/{content_type}/{content_id}`: 检查收藏状态
- `GET /api/v1/collects`: 获取收藏列表
- `GET /api/v1/collects/count`: 获取收藏数量

## 依赖注入

使用依赖注入模式，按以下顺序创建依赖：
1. 数据库连接
2. 仓库层实例
3. 服务层实例
4. 处理器层实例

## 数据库设计

收藏服务使用一个`collects`表，结构如下：

```sql
CREATE TABLE `collects` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `user_id` bigint(20) NOT NULL,
  `content_id` bigint(20) NOT NULL,
  `content_type` varchar(50) NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_content` (`user_id`,`content_id`,`content_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 认证与授权

使用JWT进行身份认证，所有API都需要认证，通过中间件验证token有效性并解析用户ID。

## 部署与扩展

收藏服务可以独立部署，支持水平扩展。建议根据用户量和访问量调整实例数量和数据库配置。