-- Course Service 数据库迁移脚本
-- 日期: 2024年
-- 描述: 为新增的API接口添加必要的数据库表和字段

-- 使用数据库
USE course_service;

-- =====================================================
-- 1. 为 course_service_enrollments 表添加新字段
-- =====================================================

-- 添加学习进度字段
ALTER TABLE course_service_enrollments 
ADD COLUMN progress INT DEFAULT 0 COMMENT '学习进度(0-100)';

-- 添加当前课时ID字段
ALTER TABLE course_service_enrollments 
ADD COLUMN current_lesson_id BIGINT NULL COMMENT '当前学习的课时ID';

-- 添加最后学习时间字段
ALTER TABLE course_service_enrollments 
ADD COLUMN last_study_time DATETIME NULL COMMENT '最后学习时间';

-- 为新字段添加索引
ALTER TABLE course_service_enrollments 
ADD INDEX idx_current_lesson_id (current_lesson_id);

ALTER TABLE course_service_enrollments 
ADD INDEX idx_last_study_time (last_study_time);

-- =====================================================
-- 2. 创建课时进度表
-- =====================================================

CREATE TABLE course_service_lesson_progress (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
  user_id BIGINT NOT NULL COMMENT '用户ID',
  course_id BIGINT NOT NULL COMMENT '课程ID',
  lesson_id BIGINT NOT NULL COMMENT '课时ID',
  completed BOOLEAN DEFAULT FALSE COMMENT '是否完成',
  progress INT DEFAULT 0 COMMENT '进度(0-100)',
  completed_at DATETIME NULL COMMENT '完成时间',
  study_time INT DEFAULT 0 COMMENT '学习时长(秒)',
  created_at DATETIME NULL COMMENT '创建时间',
  updated_at DATETIME NULL COMMENT '更新时间',
  deleted_at DATETIME NULL COMMENT '删除时间',
  
  -- 索引
  INDEX idx_user_id (user_id),
  INDEX idx_course_id (course_id),
  INDEX idx_lesson_id (lesson_id),
  INDEX idx_completed (completed),
  INDEX idx_completed_at (completed_at)
) COMMENT='课时进度表';

-- =====================================================
-- 3. 创建学习笔记表
-- =====================================================

CREATE TABLE course_service_learning_notes (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
  user_id BIGINT NOT NULL COMMENT '用户ID',
  course_id BIGINT NOT NULL COMMENT '课程ID',
  lesson_id BIGINT NOT NULL COMMENT '课时ID',
  notes TEXT COMMENT '笔记内容',
  created_at DATETIME NULL COMMENT '创建时间',
  updated_at DATETIME NULL COMMENT '更新时间',
  deleted_at DATETIME NULL COMMENT '删除时间',
  
  -- 索引
  INDEX idx_user_id (user_id),
  INDEX idx_course_id (course_id),
  INDEX idx_lesson_id (lesson_id),
  INDEX idx_created_at (created_at),
  INDEX idx_updated_at (updated_at)
) COMMENT='学习笔记表';

-- =====================================================
-- 4. 创建学习记录表
-- =====================================================

CREATE TABLE course_service_study_records (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
  user_id BIGINT NOT NULL COMMENT '用户ID',
  course_id BIGINT NOT NULL COMMENT '课程ID',
  lesson_id BIGINT NOT NULL COMMENT '课时ID',
  duration INT DEFAULT 0 COMMENT '学习时长(秒)',
  recorded_at DATETIME NULL COMMENT '记录时间',
  created_at DATETIME NULL COMMENT '创建时间',
  updated_at DATETIME NULL COMMENT '更新时间',
  deleted_at DATETIME NULL COMMENT '删除时间',
  
  -- 索引
  INDEX idx_user_id (user_id),
  INDEX idx_course_id (course_id),
  INDEX idx_lesson_id (lesson_id),
  INDEX idx_recorded_at (recorded_at)
) COMMENT='学习记录表';

-- =====================================================
-- 5. 创建测验结果表
-- =====================================================

CREATE TABLE course_service_quiz_results (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
  user_id BIGINT NOT NULL COMMENT '用户ID',
  course_id BIGINT NOT NULL COMMENT '课程ID',
  lesson_id BIGINT NOT NULL COMMENT '课时ID',
  score INT DEFAULT 0 COMMENT '得分',
  answers JSON COMMENT '答案数组',
  submitted_at DATETIME NULL COMMENT '提交时间',
  created_at DATETIME NULL COMMENT '创建时间',
  updated_at DATETIME NULL COMMENT '更新时间',
  deleted_at DATETIME NULL COMMENT '删除时间',
  
  -- 索引
  INDEX idx_user_id (user_id),
  INDEX idx_course_id (course_id),
  INDEX idx_lesson_id (lesson_id),
  INDEX idx_submitted_at (submitted_at)
) COMMENT='测验结果表';

-- =====================================================
-- 6. 验证表结构
-- =====================================================

-- 查看所有表
SELECT TABLE_NAME, TABLE_COMMENT 
FROM information_schema.TABLES 
WHERE TABLE_SCHEMA = 'course_service' 
ORDER BY TABLE_NAME;

-- 查看enrollments表的新字段
SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, COLUMN_DEFAULT, COLUMN_KEY, EXTRA 
FROM information_schema.COLUMNS 
WHERE TABLE_SCHEMA = 'course_service' 
AND TABLE_NAME = 'course_service_enrollments' 
ORDER BY ORDINAL_POSITION;

-- 查看新创建的表结构
SELECT TABLE_NAME, COLUMN_NAME, DATA_TYPE, IS_NULLABLE, COLUMN_DEFAULT 
FROM information_schema.COLUMNS 
WHERE TABLE_SCHEMA = 'course_service' 
AND TABLE_NAME IN (
  'course_service_lesson_progress',
  'course_service_learning_notes', 
  'course_service_study_records',
  'course_service_quiz_results'
) 
ORDER BY TABLE_NAME, ORDINAL_POSITION;
