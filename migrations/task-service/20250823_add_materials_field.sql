-- 为任务表添加materials字段
-- 用于存储教学材料信息

ALTER TABLE task_service_tasks 
ADD COLUMN materials VARCHAR(500) COMMENT '教学材料，JSON数组格式';

-- 验证字段添加
DESCRIBE task_service_tasks;
