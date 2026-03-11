# MySQL 查询日志记录功能

本文档说明了如何在 etinstitu-service 中启用和使用 MySQL 查询日志记录功能。

## 功能特性

### 1. 完整的SQL查询日志
- 记录所有 SQL 查询语句
- 显示查询执行时间
- 记录影响的行数
- 标识操作类型（SELECT、INSERT、UPDATE、DELETE）

### 2. 性能监控
- 慢查询检测（默认阈值：1秒）
- 查询性能分类（fast/medium/slow）
- 执行时间统计

### 3. 事务监控
- 事务开始和结束记录
- 事务提交和回滚状态
- 错误信息记录

### 4. 详细的上下文信息
- 表名信息
- 操作状态（success/error）
- 查询类型标识

## 配置说明

### 配置文件修改

在 `configs/config.yaml` 中，确保日志级别设置为 debug：

```yaml
# 日志配置
logger:
  level: "debug"  # 设置为debug级别，显示所有日志
  format: "text"
  output: "stdout"
  file_path: "logs/etinstitu-service.log"
  max_size: 100
  max_age: 7
  max_backups: 3
```

### 数据库配置

数据库连接会自动启用查询监控，无需额外配置。

## 日志输出示例

### 普通查询日志
```
{"level":"info","type":"mysql_query_execution","operation":"SELECT","sql":"SELECT * FROM etinstitu_service_institutions WHERE id = ?","duration":0.001234,"rows_affected":1,"table":"etinstitu_service_institutions","status":"success","performance":"fast","time":"2024-01-01T12:00:00Z","message":"MySQL Query executed"}
```

### 慢查询日志
```
{"level":"warn","type":"mysql_slow_query","sql":"SELECT * FROM etinstitu_service_courses WHERE name LIKE '%test%'","duration":1.234567,"rows_affected":100,"table":"etinstitu_service_courses","threshold":1000000000,"time":"2024-01-01T12:00:00Z","message":"MySQL Slow query detected"}
```

### 事务日志
```
{"level":"info","type":"mysql_transaction","operation":"BEGIN","time":"2024-01-01T12:00:00Z","message":"MySQL Transaction started"}
{"level":"info","type":"mysql_transaction","operation":"COMMIT","time":"2024-01-01T12:00:00Z","message":"MySQL Transaction committed"}
```

## 性能影响

### 日志记录开销
- 每个查询增加约 0.1-0.5ms 的延迟
- 内存使用增加约 1-2MB
- 磁盘 I/O 增加（取决于日志输出配置）

### 优化建议
1. 在生产环境中，可以考虑将日志级别调整为 info 或 warn
2. 使用日志轮转和压缩来管理日志文件大小
3. 监控日志文件增长，避免磁盘空间不足

## 故障排除

### 常见问题

1. **日志不显示**
   - 检查配置文件中的日志级别设置
   - 确认数据库连接是否成功建立
   - 检查控制台输出或日志文件

2. **日志信息不完整**
   - 确认 GORM 版本兼容性
   - 检查数据库驱动配置
   - 验证回调函数是否正确注册

3. **性能问题**
   - 调整慢查询阈值
   - 减少日志详细程度
   - 使用异步日志记录

### 调试模式

在开发环境中，可以启用更详细的调试信息：

```go
// 在代码中设置更详细的日志级别
mysqlLogger := NewMySQLQueryLogger()
mysqlLogger.LogLevel = logger.Info
mysqlLogger.EnableSQL = true
mysqlLogger.EnableParams = true
```

## 扩展功能

### 自定义日志格式
可以通过修改 `MySQLQueryLogger` 结构体来自定义日志格式和内容。

### 日志过滤
可以实现基于表名、操作类型或执行时间的日志过滤功能。

### 性能分析
可以集成性能分析工具，提供更详细的查询性能报告。

## 注意事项

1. **安全性**：确保日志中不包含敏感信息（如密码、个人数据等）
2. **存储**：定期清理和归档日志文件
3. **监控**：设置日志文件大小和数量的监控告警
4. **合规性**：根据数据保护法规要求调整日志记录策略

## 相关文件

- `internal/config/database.go` - 数据库连接和日志配置
- `internal/config/mysql_logger.go` - MySQL 日志记录器实现
- `internal/config/mysql_logger_test.go` - 日志记录器测试
- `configs/config.yaml` - 配置文件
