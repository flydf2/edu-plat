# Etinstitu Service 文档目录

## 概述

本目录包含了 Etinstitu Service 的完整文档，包括API文档、接口概览、Postman集合等。

## 文档列表

### 1. API_Documentation.md
完整的API文档，包含：
- 服务概述和基础信息
- 详细的API接口说明
- 请求/响应示例
- 数据模型定义
- 错误码说明
- 使用示例和注意事项

### 2. API_Overview.md
API接口概览，提供：
- 快速参考表格
- 接口列表汇总
- 通用参数说明
- 快速测试命令

### 3. Etinstitu_Service_API.postman_collection.json
Postman集合文件，包含：
- 所有API接口的预配置请求
- 示例请求体
- 环境变量配置
- 可直接导入Postman使用

## 快速开始

### 1. 查看API概览
```bash
# 查看接口概览
cat API_Overview.md
```

### 2. 导入Postman集合
1. 打开Postman
2. 点击"Import"按钮
3. 选择 `Etinstitu_Service_API.postman_collection.json` 文件
4. 导入完成后即可使用所有预配置的API请求

### 3. 测试API接口
```bash
# 健康检查
curl http://localhost:8098/health

# 获取机构列表
curl "http://localhost:8098/api/v1/institutions?pageNum=1&pageSize=10"
```

## 服务信息

- **服务名称**: Etinstitu Service
- **端口**: 8098
- **基础路径**: `/api/v1`
- **服务描述**: 教育培训机构管理服务

## 主要功能模块

### 1. 机构管理 (Institutions)
- 机构的增删改查
- 机构状态管理
- 热门/推荐机构
- 机构统计数据

### 2. 课程管理 (Courses)
- 课程的增删改查
- 课程状态管理
- 热门/推荐课程
- 课程统计数据

### 3. 课时管理 (Lessons)
- 课时的增删改查
- 课时顺序管理
- 课时状态管理
- 课时统计数据

## 技术特点

- RESTful API设计
- 统一的响应格式
- 支持分页和筛选
- 批量操作支持
- 排序权重管理
- 完整的CRUD操作

## 开发环境

- **语言**: Go (Golang)
- **框架**: Gin
- **数据库**: MySQL
- **ORM**: GORM
- **日志**: Zerolog

## 相关链接

- [完整API文档](./API_Documentation.md)
- [API接口概览](./API_Overview.md)
- [Postman集合](./Etinstitu_Service_API.postman_collection.json)

## 更新日志

- **v1.0.0** (2024-01-01): 初始版本，包含完整的API文档和Postman集合
