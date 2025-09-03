-- 迁移文件：为课程表添加报名人数字段
-- 创建时间：2024-12-19
-- 描述：添加enrollment_count字段用于记录课程报名人数

-- 为课程表添加报名人数字段
ALTER TABLE etinstitu_service_courses 
ADD COLUMN enrollment_count INT DEFAULT 0 COMMENT '报名人数';

-- 添加索引优化查询
CREATE INDEX idx_enrollment_count ON etinstitu_service_courses (enrollment_count);

-- 为机构表添加地理位置复合索引，优化附近机构查询
CREATE INDEX idx_location_status ON etinstitu_service_institutions (longitude, latitude, status);

-- 验证字段添加成功
-- SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, COLUMN_DEFAULT, COLUMN_COMMENT 
-- FROM INFORMATION_SCHEMA.COLUMNS 
-- WHERE TABLE_SCHEMA = 'etinstitu_service' AND TABLE_NAME = 'etinstitu_service_courses' 
-- AND COLUMN_NAME = 'enrollment_count';
