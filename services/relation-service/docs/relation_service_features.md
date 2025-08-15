# 关系服务（Relation Service）功能文档

## 概述
关系服务提供用户之间的关联关系管理功能，包括关注和黑名单系统。

## 功能列表

### 关注功能
1. 关注用户
2. 取消关注
3. 获取我的关注列表
4. 获取我的粉丝列表
5. 检查是否关注某用户
6. 检查是否与某用户互相关注

### 黑名单功能
1. 添加用户到黑名单
2. 从黑名单移除用户
3. 获取我的黑名单列表
4. 检查某用户是否在我的黑名单中

## 数据模型

### 关注模型（Follow）
- UserID: 关注者ID
- FollowID: 被关注者ID
- CreatedAt: 创建时间
- UpdatedAt: 更新时间

### 黑名单模型（Blacklist）
- UserID: 黑名单所有者ID
- BlockedID: 被拉黑用户ID
- CreatedAt: 创建时间
- UpdatedAt: 更新时间

## 数据库表
- follows: 存储用户关注关系
- blacklists: 存储用户黑名单关系

## API接口

### 关注相关接口
- POST /api/v1/follows/:id: 关注用户
- DELETE /api/v1/follows/:id: 取消关注
- GET /api/v1/follows/my: 获取我的关注列表
- GET /api/v1/follows/followers/my: 获取我的粉丝列表
- GET /api/v1/follows/check/:id: 检查是否关注某用户
- GET /api/v1/follows/mutual/:id: 检查是否与某用户互相关注

### 黑名单相关接口
- POST /api/v1/blacklists/:id: 添加用户到黑名单
- DELETE /api/v1/blacklists/:id: 从黑名单移除用户
- GET /api/v1/blacklists/my: 获取我的黑名单列表
- GET /api/v1/blacklists/check/:id: 检查某用户是否在我的黑名单中

## 项目结构变更
1. 创建了模型文件:
   - internal/model/follow.go
   - internal/model/blacklist.go

2. 创建了迁移文件:
   - migrations/202412220001_create_follow_and_blacklist_tables.go
   - 更新了migrations/migrations.go

3. 创建了仓库文件:
   - internal/repository/follow_repository.go
   - internal/repository/blacklist_repository.go

4. 创建了服务文件:
   - internal/service/follow_service.go
   - internal/service/blacklist_service.go

5. 创建了处理器文件:
   - internal/handler/follow_handler.go
   - internal/handler/blacklist_handler.go

6. 更新了依赖注入和主程序:
   - internal/di/di.go
   - cmd/http/main.go

## 依赖项
- gin-gonic/gin: HTTP框架
- gorm.io/gorm: ORM框架
- gorm.io/driver/mysql: MySQL驱动
- golang-jwt/jwt: JWT认证
- go-redis/redis: Redis客户端
- spf13/viper: 配置管理
- uber-go/zap: 日志系统
- stretchr/testify: 测试框架