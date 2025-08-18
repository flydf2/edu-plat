-- 为数据表添加服务名称前缀的迁移脚本
-- 创建时间：2024-04-15

-- ==================================================
-- 备份所有表名映射，用于回滚
-- ==================================================
DROP TABLE IF EXISTS table_name_mapping;
CREATE TABLE table_name_mapping (
    old_name VARCHAR(100) PRIMARY KEY,
    new_name VARCHAR(100) NOT NULL
);

-- ==================================================
-- user-service 相关表
-- ==================================================
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('users', 'user_users');
RENAME TABLE users TO user_users;

-- ==================================================
-- auth-service 相关表
-- ==================================================
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('auth_tokens', 'auth_tokens');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('login_logs', 'auth_login_logs');
RENAME TABLE login_logs TO auth_login_logs;

-- ==================================================
-- course-service 相关表
-- ==================================================
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('courses', 'course_courses');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('categories', 'course_categories');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('score_records', 'course_score_records');
RENAME TABLE courses TO course_courses;
RENAME TABLE categories TO course_categories;
RENAME TABLE score_records TO course_score_records;

-- ==================================================
-- order-service 相关表
-- ==================================================
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('order_items', 'order_items');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('orders', 'order_orders');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('refunds', 'order_refunds');
RENAME TABLE orders TO order_orders;
RENAME TABLE refunds TO order_refunds;

-- ==================================================
-- reminder-service 相关表
-- ==================================================
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('reminders', 'reminder_reminders');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('reminder_attachments', 'reminder_attachments');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('reminder_exceptions', 'reminder_exceptions');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('reminder_participants', 'reminder_participants');
RENAME TABLE reminders TO reminder_reminders;

-- ==================================================
-- collect-service 相关表
-- ==================================================
-- collect-service 没有直接对应的表在数据库中找到

-- ==================================================
-- 交易和任务相关表
-- ==================================================
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('tasks', 'task_tasks');
RENAME TABLE tasks TO task_tasks;

-- ==================================================
-- 未确定服务的表 - 使用通用前缀
-- ==================================================
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('alerts', 'system_alerts');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('backtest_results', 'system_backtest_results');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('hot_stocks', 'system_hot_stocks');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('positions', 'system_positions');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('price_data', 'system_price_data');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('risk_events', 'system_risk_events');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('stock_history_prices', 'system_stock_history_prices');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('stocks', 'system_stocks');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('strategies', 'system_strategies');
INSERT INTO table_name_mapping (old_name, new_name) VALUES ('trading_logs', 'system_trading_logs');

RENAME TABLE alerts TO system_alerts;
RENAME TABLE backtest_results TO system_backtest_results;
RENAME TABLE hot_stocks TO system_hot_stocks;
RENAME TABLE positions TO system_positions;
RENAME TABLE price_data TO system_price_data;
RENAME TABLE risk_events TO system_risk_events;
RENAME TABLE stock_history_prices TO system_stock_history_prices;
RENAME TABLE stocks TO system_stocks;
RENAME TABLE strategies TO system_strategies;
RENAME TABLE trading_logs TO system_trading_logs;

-- ==================================================
-- 输出结果
-- ==================================================
SELECT '数据表前缀添加完成' AS message;
SELECT old_name, new_name FROM table_name_mapping ORDER BY old_name;