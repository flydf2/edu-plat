-- 更新courses表结构，添加课程详细扩展信息字段
USE xueyin_crawler;

-- 添加课程简介字段
ALTER TABLE courses ADD COLUMN IF NOT EXISTS course_introduction TEXT COMMENT '课程简介';

-- 添加课程章节字段
ALTER TABLE courses ADD COLUMN IF NOT EXISTS course_chapters JSON COMMENT '课程章节（JSON格式）';

-- 添加课程期次字段
ALTER TABLE courses ADD COLUMN IF NOT EXISTS course_period VARCHAR(100) COMMENT '课程期次';

-- 添加课程学时字段
ALTER TABLE courses ADD COLUMN IF NOT EXISTS course_hours VARCHAR(100) COMMENT '课程学时';

-- 添加课程状态字段
ALTER TABLE courses ADD COLUMN IF NOT EXISTS course_status VARCHAR(100) COMMENT '课程状态（预报名/进行中/已结束）';

-- 添加课程开始日期字段
ALTER TABLE courses ADD COLUMN IF NOT EXISTS course_start_date VARCHAR(100) COMMENT '课程开始日期';

-- 添加课程结束日期字段
ALTER TABLE courses ADD COLUMN IF NOT EXISTS course_end_date VARCHAR(100) COMMENT '课程结束日期';

-- 添加教师团队字段
ALTER TABLE courses ADD COLUMN IF NOT EXISTS course_team TEXT COMMENT '教师团队';

-- 添加页面浏览量字段
ALTER TABLE courses ADD COLUMN IF NOT EXISTS course_views INT DEFAULT 0 COMMENT '页面浏览量';

-- 添加选课人数字段
ALTER TABLE courses ADD COLUMN IF NOT EXISTS course_enrollments INT DEFAULT 0 COMMENT '选课人数';

-- 添加互动次数字段
ALTER TABLE courses ADD COLUMN IF NOT EXISTS course_interactions INT DEFAULT 0 COMMENT '互动次数';

-- 显示更新后的表结构
DESCRIBE courses;
