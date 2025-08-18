-- 更新教师资料表结构，增加丰富信息字段
-- +migrate Up

-- 添加基础信息字段
ALTER TABLE user_service_teacher_profiles 
ADD COLUMN real_name VARCHAR(50) AFTER user_id,
ADD COLUMN avatar_url VARCHAR(500) AFTER real_name,
ADD COLUMN email VARCHAR(100) AFTER avatar_url,
ADD COLUMN phone VARCHAR(20) AFTER email;

-- 添加丰富信息字段
ALTER TABLE user_service_teacher_profiles 
ADD COLUMN education_details JSON AFTER total_hours,
ADD COLUMN certificates JSON AFTER education_details,
ADD COLUMN awards JSON AFTER certificates,
ADD COLUMN teaching_history JSON AFTER awards,
ADD COLUMN skills JSON AFTER teaching_history,
ADD COLUMN languages JSON AFTER skills,
ADD COLUMN research_interests JSON AFTER languages,
ADD COLUMN publications JSON AFTER research_interests,
ADD COLUMN linkedin VARCHAR(200) AFTER publications,
ADD COLUMN website VARCHAR(200) AFTER linkedin,
ADD COLUMN wechat VARCHAR(50) AFTER website,
ADD COLUMN teaching_philosophy TEXT AFTER wechat,
ADD COLUMN teaching_style TEXT AFTER teaching_philosophy;

-- 添加索引优化查询性能
CREATE INDEX idx_teacher_real_name ON user_service_teacher_profiles(real_name);
CREATE INDEX idx_teacher_email ON user_service_teacher_profiles(email);
CREATE INDEX idx_teacher_phone ON user_service_teacher_profiles(phone);
CREATE INDEX idx_teacher_location ON user_service_teacher_profiles(location);

-- +migrate Down

-- 删除索引
DROP INDEX idx_teacher_real_name ON user_service_teacher_profiles;
DROP INDEX idx_teacher_email ON user_service_teacher_profiles;
DROP INDEX idx_teacher_phone ON user_service_teacher_profiles;
DROP INDEX idx_teacher_location ON user_service_teacher_profiles;

-- 删除新增字段
ALTER TABLE user_service_teacher_profiles 
DROP COLUMN real_name,
DROP COLUMN avatar_url,
DROP COLUMN email,
DROP COLUMN phone,
DROP COLUMN education_details,
DROP COLUMN certificates,
DROP COLUMN awards,
DROP_COLUMN teaching_history,
DROP COLUMN skills,
DROP COLUMN languages,
DROP COLUMN research_interests,
DROP COLUMN publications,
DROP COLUMN linkedin,
DROP COLUMN website,
DROP COLUMN wechat,
DROP COLUMN teaching_philosophy,
DROP COLUMN teaching_style;