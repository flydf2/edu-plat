# 课程服务 (Course Service)

## 概述
课程服务是教育平台的核心服务之一，负责管理课程、章节、课时信息以及学员报名等功能。

## 功能特性
- 课程管理：创建、更新、删除、查询课程信息
- 章节管理：管理课程下的章节结构
- 课时管理：管理章节下的具体课时内容
- 学员报名：处理学员的课程报名和有效期管理
- 课程搜索：支持按分类、教师、价格等条件搜索课程

## 技术栈
- 编程语言：Go 1.21.0
- Web框架：Gin
- ORM工具：GORM
- 数据库：MySQL
- 缓存：Redis
- 日志：Zap

## 项目结构
```
├── cmd/
│   └── http/              # HTTP入口
├── configs/               # 配置文件
├── docs/                  # 文档
├── internal/
│   ├── config/            # 配置加载
│   ├── handler/           # 请求处理器
│   ├── middleware/        # 中间件
│   ├── model/             # 数据模型
│   ├── repository/        # 数据访问层
│   └── service/           # 业务逻辑层
├── migrations/            # 数据库迁移
├── pkg/                   # 公共包
│   ├── database/          # 数据库连接
│   └── logger/            # 日志工具
└── test/                  # 测试代码
```

## 环境要求
- Go 1.21.0+ 
- MySQL 8.0+ 
- Redis 6.0+ 

## 如何构建和运行
1. 克隆代码库
```bash
git clone <repository-url>
cd service-edt-plat/services/course-service
```

2. 安装依赖
```bash
go mod tidy
```

3. 配置环境
修改 `configs/config.yaml` 文件，配置数据库、Redis等连接信息

4. 运行服务
```bash
go run cmd/http/main.go
```

## API文档
API文档位于 `docs/` 目录下，包含了所有可用API的详细说明。

## 数据库迁移
服务启动时会自动执行数据库迁移，创建必要的表结构和索引。
如需手动执行迁移，请运行：
```bash
go run migrations/20231025100000_create_course_tables.go
```

## 测试
运行单元测试：
```bash
go test -v ./test/unit/...
```

## 贡献指南
1. 提交代码前请确保所有测试通过
2. 代码风格请遵循Go的标准惯例
3. 新增功能请添加相应的测试
4. 提交PR时请详细描述变更内容

## 联系方式
如有问题或建议，请联系：
- 维护团队：edt-platform@example.com
- 项目地址：<repository-url>

---
最后更新时间：2023-10-25