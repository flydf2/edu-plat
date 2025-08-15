# 通知服务开发说明

## 服务概述
通知服务是一个独立的微服务，负责处理系统中的各类通知消息，包括系统通知、活动通知、消息通知等，支持通知的创建、获取、标记已读和删除等功能。

## 技术栈
- 编程语言: Go
- Web框架: Gin
- 数据库: MySQL
- ORM框架: GORM
- 缓存: Redis
- 认证: JWT

## 项目结构
```
/services/notice-service
├── cmd/                  # 入口文件
│   └── http/             # HTTP服务入口
│       └── main.go       # 主程序
├── configs/              # 配置文件
│   └── config.yaml       # 配置文件
├── docs/                 # 文档
│   ├── notice_api.md     # API文档
│   └── global_notice_service.md  # 全局文档
├── internal/             # 内部包
│   ├── config/           # 配置处理
│   ├── di/               # 依赖注入
│   │   ├── notice_di.go # 消息服务依赖注入
│   │   └── notification_di.go  # 通知服务依赖注入
│   ├── handler/          # HTTP处理器
│   │   ├── health_handler.go  # 健康检查处理器
│   │   ├── notice_handler.go # 消息处理器
│   │   └── notification_handler.go  # 通知处理器
│   ├── middleware/       # 中间件
│   ├── model/            # 数据模型
│   │   ├── notice.go    # 消息模型
│   │   └── notification.go  # 通知模型
│   ├── repository/       # 数据访问层
│   │   ├── notice_repository.go  # 消息仓库
│   │   └── notification_repository.go  # 通知仓库
│   └── service/          # 业务逻辑层
│       ├── notice_service.go  # 消息服务
│       └── notification_service.go  # 通知服务
├── migrations/           # 数据库迁移
│   ├── migrations.go     # 迁移入口
│   └── 202412210001_create_notification_tables.go  # 通知表迁移
├── pkg/                  # 公共包
│   ├── database/         # 数据库工具
│   └── logger/           # 日志工具
├── go.mod                # 模块定义
└── go.sum                # 依赖列表
```

## 数据模型
主要数据模型包括：
1. **Notification**: 通知模型，包含通知ID、用户ID、标题、内容、类型等字段
2. **notice**: 消息模型，包含消息ID、发送者ID、接收者ID等字段
3. **Chat**: 聊天室模型
4. **ChatMember**: 聊天成员模型
5. **noticeReadReceipt**: 消息已读回执模型

## 核心功能
1. **通知管理**
   - 创建通知
   - 获取用户通知列表
   - 获取通知详情
   - 标记通知为已读
   - 标记所有通知为已读
   - 删除通知

2. **消息管理**
   - 发送消息
   - 获取消息列表
   - 创建聊天室
   - 加入聊天室

## 接口设计
详见API文档: `notice_api.md`

## 部署说明
1. 确保已安装Go 1.18+和MySQL 8.0+
2. 克隆代码仓库
3. 配置`configs/config.yaml`文件
4. 执行数据库迁移
5. 启动服务: `go run cmd/http/main.go`

## 扩展建议
1. 添加通知推送功能(WebSocket)
2. 实现通知模板功能
3. 添加多语言支持
4. 优化通知存储和查询性能