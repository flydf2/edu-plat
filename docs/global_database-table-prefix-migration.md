# 数据库表服务名称前缀迁移指南

## 概述

为了提高数据库表的可识别性和维护性，本指南提供了为所有数据表添加服务名称前缀的详细迁移步骤。通过添加服务名称前缀，可以清晰地标识每个表所属的服务模块，便于数据库管理和问题排查。

## 迁移背景

当前项目中的数据库表命名没有统一的服务前缀，随着项目规模扩大，表数量增多，可能会导致以下问题：

1. 难以快速识别表所属的服务模块
2. 跨服务表名可能产生冲突
3. 数据库维护和问题排查难度增加
4. 不利于后续的分库分表和微服务架构演进

## 命名规则

采用以下命名规则为表添加服务名称前缀：

- 格式：`服务名称_表名`
- 服务名称采用小写字母，简短明了
- 表名保持原有名称不变

## 已识别的表与服务对应关系

根据代码库分析，已确定以下表与服务的对应关系：

| 原始表名 | 新表名 | 所属服务 |
|---------|-------|---------|---------|
| users | user_users | user-service |
| auth_tokens | auth_tokens | auth-service |
| login_logs | auth_login_logs | auth-service |
| courses | course_courses | course-service |
| categories | course_categories | course-service |
| score_records | course_score_records | course-service |
| order_items | order_items | order-service |
| orders | order_orders | order-service |
| refunds | order_refunds | order-service |
| reminders | reminder_reminders | reminder-service |
| reminder_attachments | reminder_attachments | reminder-service |
| reminder_exceptions | reminder_exceptions | reminder-service |
| reminder_participants | reminder_participants | reminder-service |
| tasks | task_tasks | task-service |

## 未明确归属的表

对于未明确归属的表，暂时使用 `system_` 前缀：

| 原始表名 | 新表名 |
|---------|-------|---------|
| alerts | system_alerts |
| backtest_results | system_backtest_results |
| hot_stocks | system_hot_stocks |
| positions | system_positions |
| price_data | system_price_data |
| risk_events | system_risk_events |
| stock_history_prices | system_stock_history_prices |
| stocks | system_stocks |
| strategies | system_strategies |
| trading_logs | system_trading_logs |

## 迁移准备

在执行迁移前，请确保完成以下准备工作：

1. 备份整个数据库
2. 确保所有服务都已停止或处于维护模式
3. 通知相关团队和人员
4. 准备好回滚脚本

## 迁移步骤

1. 进入项目根目录

2. 执行迁移脚本：

```bash
mysql -u [用户名] -p [数据库名] < migrations/20240415_add_service_prefixes.sql
```

3. 验证迁移结果：

```sql
-- 登录MySQL后执行
USE [数据库名];
SHOW TABLES;
SELECT old_name, new_name FROM table_name_mapping ORDER BY old_name;
```

4. 更新所有服务中的数据库模型定义，将 `TableName()` 方法返回的表名改为带前缀的新表名

5. 重启所有服务并进行功能测试

## 代码修改指南

对于每个服务，需要修改其模型定义中的 `TableName()` 方法，例如：

原始代码：
```go
// TableName 设置表名
func (User) TableName() string {
    return "users"
}
```

修改为：
```go
// TableName 设置表名
func (User) TableName() string {
    return "user_users"
}
```

## 回滚步骤

如果迁移过程中出现问题，可通过以下步骤回滚：

1. 确保所有服务都已停止

2. 执行回滚脚本：

```bash
mysql -u [用户名] -p [数据库名] < migrations/20240415_rollback_service_prefixes.sql
```

3. 恢复服务中的数据库模型定义为原始表名

4. 重启所有服务并进行功能测试

## 注意事项

1. 迁移过程可能会导致服务暂时不可用，请选择合适的维护窗口执行
2. 确保所有依赖数据库的应用程序都已更新表名引用
3. 迁移后需要进行全面的功能测试，确保所有功能正常
4. 对于未明确归属的表，后续确定服务归属后可以再次迁移
5. 考虑到外键约束，迁移脚本中没有修改外键引用，需要手动处理

## 迁移后工作

1. 记录迁移过程和结果
2. 更新数据库设计文档
3. 通知相关团队和人员迁移完成
4. 监控系统运行状态

## 维护建议

1. 新创建的表应遵循服务名称前缀命名规范
2. 定期检查数据库表命名规范的遵守情况
3. 随着项目演进，及时更新未明确归属表的服务归属

---
创建日期：2024-04-15
文档版本：1.0