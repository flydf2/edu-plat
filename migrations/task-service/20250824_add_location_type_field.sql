-- 为任务表添加location_type字段
-- 用于存储位置类型信息

ALTER TABLE task_service_tasks 
ADD COLUMN location_type VARCHAR(50) COMMENT '位置类型';

-- 验证字段添加
DESCRIBE task_service_tasks;