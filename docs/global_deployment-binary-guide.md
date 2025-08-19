# 家教平台二进制部署方案

## 概述
本方案提供了家教平台微服务的二进制部署完整流程，包括环境配置、构建、部署、启动和维护等环节。通过使用二进制文件部署，可以提高服务的启动速度和运行效率。

## 环境要求
- Linux 系统
- Go 1.21+（用于构建）
- MySQL 8.0+（数据库）
- Redis 6.0+（缓存）

## 部署脚本列表
已创建以下核心部署脚本，位于 `scripts/` 目录下：

1. **环境配置脚本**
   - `env.sh` - 设置全局环境变量

2. **构建脚本**
   - `build-all.sh` - 批量构建所有服务的二进制文件
   - `generate-start-scripts.sh` - 生成各服务专用的启动和停止脚本

3. **服务管理脚本**
   - `start-service.sh` - 启动单个服务
   - `stop-service.sh` - 停止单个服务
   - `check-service.sh` - 检查服务运行状态
   - `start-all-services.sh` (原有) - 启动所有服务
   - `stop-all-services.sh` (原有) - 停止所有服务

4. **数据库脚本**
   - `migrate-all.sh` - 批量执行所有服务的数据库迁移

## 使用步骤

### 1. 设置环境变量
首先，修改 `scripts/env.sh` 文件，根据实际环境配置以下变量：
- 数据库连接信息（主机、端口、用户名、密码、数据库名）
- Redis连接信息（主机、端口、密码）
- JWT密钥等其他必要配置

### 2. 设置脚本可执行权限
在执行脚本前，需要为所有脚本设置可执行权限：
```bash
cd /System/Volumes/Data/webcode/service-edt-plat
chmod +x scripts/*.sh
```

### 3. 构建二进制文件
运行以下命令构建所有服务的二进制文件：
```bash
bash scripts/build-all.sh
```

### 4. 配置文件调整
构建完成后，所有服务的配置文件将被收集到 `configs/` 目录下。根据目标环境修改各服务的配置文件：
```bash
# 示例：修改auth-service配置
vi configs/auth-service/config.yaml
```

### 5. 执行数据库迁移
运行以下命令执行所有服务的数据库迁移：
```bash
bash scripts/migrate-all.sh
```

### 6. 启动服务
使用以下命令启动所有服务：
```bash
bash scripts/start-all-services.sh
```

也可以启动单个服务：
```bash
bash scripts/start-service.sh <service_name> <service_type> [--daemon]
# 示例：以后台模式启动auth-service的http服务
bash scripts/start-service.sh auth-service http --daemon
```

### 7. 检查服务状态
使用以下命令检查所有服务的运行状态：
```bash
bash scripts/start-all-services.sh status
```

检查单个服务状态：
```bash
bash scripts/check-service.sh <service_name> <service_type>
```

### 8. 停止服务
使用以下命令停止所有服务：
```bash
bash scripts/stop-all-services.sh
```

也可以停止单个服务：
```bash
bash scripts/stop-service.sh <service_name> <service_type>
```

## 日志管理
所有服务的日志默认存储在 `logs/` 目录下，文件名格式为 `<service_name>-<service_type>.log`。可以使用以下命令查看日志：
```bash
tail -f logs/<service_name>-<service_type>.log
```

## 部署策略建议

### 蓝绿部署
1. 部署新版本服务到空闲环境
2. 验证新版本服务正常运行
3. 切换流量到新版本
4. 保留旧版本一段时间，确认无问题后下线

### 滚动部署
对于多实例部署，可以使用滚动部署：
1. 每次只更新少量实例
2. 验证更新后实例正常运行
3. 继续更新其他实例
4. 直到所有实例更新完成

## 回滚策略
当新版本出现问题时，应能够快速回滚到旧版本：
1. 停止新版本服务
2. 启动旧版本服务
3. 监控服务状态，确保正常运行

## 安全措施
1. 确保所有服务的配置文件权限正确(如 `chmod 600 config.yaml`)
2. 敏感信息(如密码、密钥)应通过环境变量或密钥管理系统提供
3. 定期更新依赖库，修复安全漏洞
4. 启用访问日志，记录异常访问
5. 实施网络隔离，限制服务间通信

## 维护与更新
1. 制定定期维护计划
2. 记录所有配置更改
3. 定期备份数据库和重要数据
4. 更新服务时，先在测试环境验证
5. 建立服务文档，记录架构、依赖和关键流程

---
**注意**：本部署方案提供了一个完整的二进制部署框架，可根据实际环境和需求进行调整和优化。