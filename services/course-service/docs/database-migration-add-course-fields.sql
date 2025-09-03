-- Course Service 数据库迁移脚本
-- 日期: 2024年
-- 描述: 为课程表添加8个新字段

-- 使用数据库
USE course_service;

-- =====================================================
-- 为 course_service_courses 表添加新字段
-- =====================================================

-- 1. 适合人群 (targetStudents)
ALTER TABLE course_service_courses 
ADD COLUMN target_students TEXT NULL COMMENT '适合学习本课程的人群，最大长度500字符';

-- 2. 课程要求 (requirements)
ALTER TABLE course_service_courses 
ADD COLUMN requirements TEXT NULL COMMENT '学习本课程的前置要求，最大长度500字符';

-- 3. 学习目标 (learningObjectives)
ALTER TABLE course_service_courses 
ADD COLUMN learning_objectives TEXT NULL COMMENT '学习完本课程后能够达到的目标，最大长度500字符';

-- 4. 课程亮点 (courseHighlights)
ALTER TABLE course_service_courses 
ADD COLUMN course_highlights JSON NULL COMMENT '课程亮点，JSON数组格式';

-- 5. 教学方法 (teachingMethods)
ALTER TABLE course_service_courses 
ADD COLUMN teaching_methods JSON NULL COMMENT '教学方法，JSON数组格式';

-- 6. 学习证书 (certificate)
ALTER TABLE course_service_courses 
ADD COLUMN certificate VARCHAR(200) NULL COMMENT '完成课程后可获得的证书信息，最大长度200字符';

-- 7. 学习支持 (supportServices)
ALTER TABLE course_service_courses 
ADD COLUMN support_services JSON NULL COMMENT '学习支持服务，JSON数组格式';

-- 8. 职业前景 (careerProspects)
ALTER TABLE course_service_courses 
ADD COLUMN career_prospects JSON NULL COMMENT '职业发展前景，JSON数组格式';

-- =====================================================
-- 验证表结构
-- =====================================================

-- 查看course_service_courses表的新字段
SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, COLUMN_DEFAULT, COLUMN_KEY, EXTRA 
FROM information_schema.COLUMNS 
WHERE TABLE_SCHEMA = 'course_service' 
AND TABLE_NAME = 'course_service_courses' 
AND COLUMN_NAME IN (
  'target_students',
  'requirements',
  'learning_objectives',
  'course_highlights',
  'teaching_methods',
  'certificate',
  'support_services',
  'career_prospects'
) 
ORDER BY ORDINAL_POSITION;