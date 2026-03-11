-- 学银在线课程爬虫数据库表结构
-- 创建时间: 2025-08-25
-- 用途: 存储爬取的课程信息

-- 创建数据库（如果不存在）
CREATE DATABASE IF NOT EXISTS xueyin_crawler CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用数据库
USE xueyin_crawler;

-- 1. 课程主表
CREATE TABLE IF NOT EXISTS courses (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
    course_id VARCHAR(100) UNIQUE NOT NULL COMMENT '课程唯一标识',
    course_name VARCHAR(500) NOT NULL COMMENT '课程名称',
    course_type VARCHAR(100) DEFAULT '学银慕课' COMMENT '课程类型',
    level VARCHAR(50) DEFAULT '本科' COMMENT '课程级别',
    subject VARCHAR(200) DEFAULT '公共基础课' COMMENT '学科分类',
    teacher VARCHAR(200) DEFAULT '未知教师' COMMENT '授课教师',
    school VARCHAR(200) DEFAULT '未知学校' COMMENT '开设学校',
    students_count INT DEFAULT 0 COMMENT '学生数量',
    course_url TEXT COMMENT '课程链接',
    cover_image TEXT COMMENT '课程封面图片URL',
    description TEXT COMMENT '课程描述',
    duration VARCHAR(100) COMMENT '课程时长',
    price VARCHAR(100) DEFAULT '免费' COMMENT '课程价格',
    tags JSON COMMENT '课程标签（JSON格式）',
    status ENUM('active', 'inactive', 'deleted') DEFAULT 'active' COMMENT '课程状态',
    crawl_status ENUM('pending', 'crawling', 'completed', 'failed') DEFAULT 'pending' COMMENT '爬取状态',
    crawl_count INT DEFAULT 0 COMMENT '爬取次数',
    last_crawl_time TIMESTAMP NULL COMMENT '最后爬取时间',
    -- 课程详细扩展信息
    course_introduction TEXT COMMENT '课程简介',
    course_chapters JSON COMMENT '课程章节（JSON格式）',
    course_period VARCHAR(100) COMMENT '课程期次',
    course_hours VARCHAR(100) COMMENT '课程学时',
    course_status VARCHAR(100) COMMENT '课程状态（预报名/进行中/已结束）',
    course_start_date VARCHAR(100) COMMENT '课程开始日期',
    course_end_date VARCHAR(100) COMMENT '课程结束日期',
    course_team TEXT COMMENT '教师团队',
    course_views INT DEFAULT 0 COMMENT '页面浏览量',
    course_enrollments INT DEFAULT 0 COMMENT '选课人数',
    course_interactions INT DEFAULT 0 COMMENT '互动次数',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    -- 索引
    INDEX idx_course_id (course_id),
    INDEX idx_course_name (course_name),
    INDEX idx_teacher (teacher),
    INDEX idx_school (school),
    INDEX idx_status (status),
    INDEX idx_crawl_status (crawl_status),
    INDEX idx_created_at (created_at),
    INDEX idx_updated_at (updated_at),
    INDEX idx_course_period (course_period),
    INDEX idx_course_status (course_status),
    INDEX idx_course_team (course_team(100))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='课程信息主表';

-- 2. 课程标签表（可选，用于更好的标签管理）
CREATE TABLE IF NOT EXISTS course_tags (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
    course_id VARCHAR(100) NOT NULL COMMENT '课程ID',
    tag_name VARCHAR(100) NOT NULL COMMENT '标签名称',
    tag_type VARCHAR(50) DEFAULT 'general' COMMENT '标签类型',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    
    -- 索引
    INDEX idx_course_id (course_id),
    INDEX idx_tag_name (tag_name),
    INDEX idx_tag_type (tag_type),
    UNIQUE KEY uk_course_tag (course_id, tag_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='课程标签表';

-- 3. 爬取日志表
CREATE TABLE IF NOT EXISTS crawl_logs (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
    crawl_session_id VARCHAR(100) NOT NULL COMMENT '爬取会话ID',
    page_number INT NOT NULL COMMENT '页码',
    page_url TEXT COMMENT '页面URL',
    courses_found INT DEFAULT 0 COMMENT '发现的课程数量',
    courses_extracted INT DEFAULT 0 COMMENT '成功提取的课程数量',
    status ENUM('success', 'failed', 'partial') DEFAULT 'success' COMMENT '爬取状态',
    error_message TEXT COMMENT '错误信息',
    response_time_ms INT COMMENT '响应时间（毫秒）',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    
    -- 索引
    INDEX idx_crawl_session (crawl_session_id),
    INDEX idx_page_number (page_number),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='爬取日志表';

-- 4. 爬取会话表
CREATE TABLE IF NOT EXISTS crawl_sessions (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
    session_id VARCHAR(100) UNIQUE NOT NULL COMMENT '会话唯一标识',
    start_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '开始时间',
    end_time TIMESTAMP NULL COMMENT '结束时间',
    total_pages INT DEFAULT 0 COMMENT '总页数',
    total_courses INT DEFAULT 0 COMMENT '总课程数',
    success_pages INT DEFAULT 0 COMMENT '成功页数',
    failed_pages INT DEFAULT 0 COMMENT '失败页数',
    status ENUM('running', 'completed', 'failed', 'cancelled') DEFAULT 'running' COMMENT '会话状态',
    config JSON COMMENT '爬取配置（JSON格式）',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    -- 索引
    INDEX idx_session_id (session_id),
    INDEX idx_status (status),
    INDEX idx_start_time (start_time),
    INDEX idx_end_time (end_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='爬取会话表';

-- 5. 数据统计表
CREATE TABLE IF NOT EXISTS crawl_statistics (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
    date DATE NOT NULL COMMENT '统计日期',
    total_courses INT DEFAULT 0 COMMENT '当日总课程数',
    new_courses INT DEFAULT 0 COMMENT '新增课程数',
    updated_courses INT DEFAULT 0 COMMENT '更新课程数',
    crawl_sessions INT DEFAULT 0 COMMENT '爬取会话数',
    success_rate DECIMAL(5,2) DEFAULT 0.00 COMMENT '成功率（百分比）',
    avg_response_time_ms INT DEFAULT 0 COMMENT '平均响应时间（毫秒）',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    -- 索引
    INDEX idx_date (date),
    UNIQUE KEY uk_date (date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='爬取统计表';

-- 6. 学校信息表（可选，用于数据规范化）
CREATE TABLE IF NOT EXISTS schools (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
    school_name VARCHAR(200) UNIQUE NOT NULL COMMENT '学校名称',
    school_type VARCHAR(100) COMMENT '学校类型',
    region VARCHAR(100) COMMENT '所在地区',
    status ENUM('active', 'inactive') DEFAULT 'active' COMMENT '学校状态',
    course_count INT DEFAULT 0 COMMENT '课程数量',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    -- 索引
    INDEX idx_school_name (school_name),
    INDEX idx_school_type (school_type),
    INDEX idx_region (region)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='学校信息表';

-- 7. 教师信息表（可选，用于数据规范化）
CREATE TABLE IF NOT EXISTS teachers (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
    teacher_name VARCHAR(200) NOT NULL COMMENT '教师姓名',
    school_id BIGINT COMMENT '所属学校ID',
    course_count INT DEFAULT 0 COMMENT '课程数量',
    status ENUM('active', 'inactive') DEFAULT 'active' COMMENT '教师状态',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    -- 索引
    INDEX idx_teacher_name (teacher_name),
    INDEX idx_school_id (school_id),
    INDEX idx_status (status),
    FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='教师信息表';

-- 创建视图：课程详细信息视图
CREATE OR REPLACE VIEW course_details AS
SELECT 
    c.*,
    GROUP_CONCAT(ct.tag_name SEPARATOR ', ') as tag_list,
    s.school_name,
    s.school_type,
    s.region,
    t.teacher_name
FROM courses c
LEFT JOIN course_tags ct ON c.course_id = ct.course_id
LEFT JOIN schools s ON c.school = s.school_name
LEFT JOIN teachers t ON c.teacher = t.teacher_name
WHERE c.status = 'active'
GROUP BY c.id;

-- 创建存储过程：更新课程统计信息
DELIMITER //
CREATE PROCEDURE UpdateCourseStatistics()
BEGIN
    DECLARE done INT DEFAULT FALSE;
    DECLARE school_name_val VARCHAR(200);
    DECLARE teacher_name_val VARCHAR(200);
    DECLARE course_count_val INT;
    
    -- 更新学校课程数量
    UPDATE schools s 
    SET course_count = (
        SELECT COUNT(*) 
        FROM courses c 
        WHERE c.school = s.school_name AND c.status = 'active'
    );
    
    -- 更新教师课程数量
    UPDATE teachers t 
    SET course_count = (
        SELECT COUNT(*) 
        FROM courses c 
        WHERE c.teacher = t.teacher_name AND c.status = 'active'
    );
    
    -- 更新每日统计
    INSERT INTO crawl_statistics (date, total_courses, new_courses, updated_courses)
    SELECT 
        CURDATE(),
        COUNT(*) as total_courses,
        COUNT(CASE WHEN DATE(created_at) = CURDATE() THEN 1 END) as new_courses,
        COUNT(CASE WHEN DATE(updated_at) = CURDATE() AND DATE(created_at) != CURDATE() THEN 1 END) as updated_courses
    FROM courses 
    WHERE status = 'active'
    ON DUPLICATE KEY UPDATE
        total_courses = VALUES(total_courses),
        new_courses = VALUES(new_courses),
        updated_courses = VALUES(updated_courses),
        updated_at = CURRENT_TIMESTAMP;
END //
DELIMITER ;

-- 创建触发器：自动更新课程标签表
DELIMITER //
CREATE TRIGGER after_course_insert
AFTER INSERT ON courses
FOR EACH ROW
BEGIN
    -- 如果tags字段不为空，则插入到course_tags表
    IF NEW.tags IS NOT NULL AND JSON_LENGTH(NEW.tags) > 0 THEN
        INSERT INTO course_tags (course_id, tag_name)
        SELECT NEW.course_id, JSON_UNQUOTE(JSON_EXTRACT(tag, '$'))
        FROM JSON_TABLE(NEW.tags, '$[*]' COLUMNS (tag VARCHAR(100) PATH '$')) as tags;
    END IF;
END //
DELIMITER ;

-- 创建触发器：自动更新课程标签表（更新时）
DELIMITER //
CREATE TRIGGER after_course_update
AFTER UPDATE ON courses
FOR EACH ROW
BEGIN
    -- 如果tags字段发生变化，则更新course_tags表
    IF OLD.tags != NEW.tags THEN
        -- 删除旧的标签
        DELETE FROM course_tags WHERE course_id = NEW.course_id;
        
        -- 插入新的标签
        IF NEW.tags IS NOT NULL AND JSON_LENGTH(NEW.tags) > 0 THEN
            INSERT INTO course_tags (course_id, tag_name)
            SELECT NEW.course_id, JSON_UNQUOTE(JSON_EXTRACT(tag, '$'))
            FROM JSON_TABLE(NEW.tags, '$[*]' COLUMNS (tag VARCHAR(100) PATH '$')) as tags;
        END IF;
    END IF;
END //
DELIMITER ;

-- 插入示例数据（可选）
INSERT INTO schools (school_name, school_type, region) VALUES 
('清华大学', '985高校', '北京'),
('北京大学', '985高校', '北京'),
('浙江大学', '985高校', '浙江'),
('复旦大学', '985高校', '上海'),
('上海交通大学', '985高校', '上海');

-- 显示表结构
SHOW TABLES;

-- 显示表信息
SELECT 
    TABLE_NAME as '表名',
    TABLE_ROWS as '行数',
    DATA_LENGTH as '数据大小(B)',
    INDEX_LENGTH as '索引大小(B)',
    (DATA_LENGTH + INDEX_LENGTH) as '总大小(B)'
FROM information_schema.TABLES 
WHERE TABLE_SCHEMA = 'xueyin_crawler'
ORDER BY TABLE_NAME;
