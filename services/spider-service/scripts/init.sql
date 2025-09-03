-- 爬虫服务数据库初始化脚本

-- 创建数据库（如果不存在）
CREATE DATABASE IF NOT EXISTS spider_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用数据库
USE spider_service;

-- 创建教师信息表
CREATE TABLE IF NOT EXISTS teachers (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    platform_id VARCHAR(100) NOT NULL COMMENT '平台ID',
    platform VARCHAR(50) NOT NULL COMMENT '平台名称',
    name VARCHAR(100) COMMENT '姓名',
    gender VARCHAR(10) COMMENT '性别',
    university VARCHAR(200) COMMENT '毕业院校',
    major VARCHAR(200) COMMENT '专业',
    teacher_type VARCHAR(100) COMMENT '教师类型',
    subjects TEXT COMMENT '教授科目',
    experience TEXT COMMENT '教学经验',
    salary VARCHAR(200) COMMENT '薪资要求',
    location VARCHAR(500) COMMENT '授课地点',
    description TEXT COMMENT '详细描述',
    contact VARCHAR(200) COMMENT '联系方式',
    url VARCHAR(500) NOT NULL COMMENT '详情页URL',
    created_at BIGINT NOT NULL COMMENT '创建时间',
    updated_at BIGINT NOT NULL COMMENT '更新时间',
    
    -- 索引
    UNIQUE KEY uk_platform_url (platform, url),
    UNIQUE KEY uk_platform_id (platform, platform_id),
    KEY idx_platform (platform),
    KEY idx_name (name),
    KEY idx_university (university),
    KEY idx_location (location),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='教师信息表';

-- 创建爬取日志表
CREATE TABLE IF NOT EXISTS crawl_logs (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    platform VARCHAR(50) NOT NULL COMMENT '平台名称',
    url VARCHAR(500) NOT NULL COMMENT '爬取URL',
    status ENUM('success', 'failed', 'skipped') NOT NULL COMMENT '爬取状态',
    error_message TEXT COMMENT '错误信息',
    response_time INT COMMENT '响应时间(毫秒)',
    created_at BIGINT NOT NULL COMMENT '创建时间',
    
    -- 索引
    KEY idx_platform (platform),
    KEY idx_status (status),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='爬取日志表';

-- 创建平台配置表
CREATE TABLE IF NOT EXISTS platform_configs (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    platform_name VARCHAR(50) NOT NULL COMMENT '平台名称',
    base_url VARCHAR(500) NOT NULL COMMENT '基础URL',
    list_url_pattern VARCHAR(500) COMMENT '列表页URL模式',
    detail_url_pattern VARCHAR(500) COMMENT '详情页URL模式',
    selectors JSON COMMENT 'CSS选择器配置',
    is_active BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    created_at BIGINT NOT NULL COMMENT '创建时间',
    updated_at BIGINT NOT NULL COMMENT '更新时间',
    
    -- 索引
    UNIQUE KEY uk_platform_name (platform_name),
    KEY idx_is_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='平台配置表';

-- 插入易教网平台配置
INSERT INTO platform_configs (platform_name, base_url, list_url_pattern, detail_url_pattern, selectors, is_active, created_at, updated_at) VALUES
('eduease', 'https://www.eduease.com/jiajiao.php', '&nowpage={page}', 'teacher_info-id-{id}.htm', 
'{
    "list": {
        "teacher_links": "a[href*=\"teacher_info-id-\"]",
        "next_page": ".pagination a[href*=\"nowpage=\"]"
    },
    "detail": {
        "name": "h1, .teacher-name, .name",
        "gender": ".gender, .sex",
        "university": ".university, .school, .college",
        "major": ".major, .specialty",
        "teacher_type": ".teacher-type, .type",
        "subjects": ".subjects, .courses, .subjects-list li",
        "experience": ".experience, .teaching-experience",
        "salary": ".salary, .wage, .price",
        "location": ".location, .teaching-location, .area",
        "description": ".description, .intro, .profile",
        "contact": ".contact, .phone, .email"
    }
}', 
TRUE, UNIX_TIMESTAMP(), UNIX_TIMESTAMP())
ON DUPLICATE KEY UPDATE
    base_url = VALUES(base_url),
    list_url_pattern = VALUES(list_url_pattern),
    detail_url_pattern = VALUES(detail_url_pattern),
    selectors = VALUES(selectors),
    updated_at = UNIX_TIMESTAMP();

-- 创建统计视图
CREATE OR REPLACE VIEW teacher_stats AS
SELECT 
    platform,
    COUNT(*) as total_teachers,
    COUNT(CASE WHEN gender = '男' THEN 1 END) as male_count,
    COUNT(CASE WHEN gender = '女' THEN 1 END) as female_count,
    COUNT(CASE WHEN university IS NOT NULL AND university != '' THEN 1 END) as with_university,
    COUNT(CASE WHEN salary IS NOT NULL AND salary != '' THEN 1 END) as with_salary,
    COUNT(CASE WHEN location IS NOT NULL AND location != '' THEN 1 END) as with_location,
    MAX(created_at) as last_updated
FROM teachers 
GROUP BY platform;

-- 显示表结构
SHOW TABLES;
DESCRIBE teachers;
DESCRIBE crawl_logs;
DESCRIBE platform_configs;
