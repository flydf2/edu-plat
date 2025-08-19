-- 回滚数据表服务名称前缀的迁移脚本
-- 创建时间：2024-04-15

-- 检查表名映射表是否存在
DROP TABLE IF EXISTS table_name_mapping;

-- ==================================================
-- 手动回滚所有表名
-- ==================================================
-- user-service 相关表
RENAME TABLE user_users TO users;

-- auth-service 相关表
RENAME TABLE auth_login_logs TO login_logs;
-- auth_tokens 表名已经包含服务前缀，不需要修改

-- course-service 相关表
RENAME TABLE course_courses TO courses;
RENAME TABLE course_categories TO categories;
RENAME TABLE course_score_records TO score_records;

-- order-service 相关表
RENAME TABLE order_orders TO orders;
RENAME TABLE order_refunds TO refunds;
-- order_items 表名已经包含服务前缀，不需要修改

-- reminder-service 相关表
RENAME TABLE reminder_reminders TO reminders;
-- reminder_attachments, reminder_exceptions, reminder_participants 表名已经包含服务前缀，不需要修改

-- 交易和任务相关表
RENAME TABLE task_tasks TO tasks;

-- 系统通用表
RENAME TABLE system_alerts TO alerts;
RENAME TABLE system_backtest_results TO backtest_results;
RENAME TABLE system_hot_stocks TO hot_stocks;
RENAME TABLE system_positions TO positions;
RENAME TABLE system_price_data TO price_data;
RENAME TABLE system_risk_events TO risk_events;
RENAME TABLE system_stock_history_prices TO stock_history_prices;
RENAME TABLE system_stocks TO stocks;
RENAME TABLE system_strategies TO strategies;
RENAME TABLE system_trading_logs TO trading_logs;

-- ==================================================
-- 输出结果
-- ==================================================
SELECT '数据表前缀回滚完成' AS message;