-- 创建教师课程统计表
CREATE TABLE IF NOT EXISTS user_service_teacher_course_stats (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    teacher_id BIGINT NOT NULL,
    course_name VARCHAR(100) NOT NULL,
    students INT NOT NULL DEFAULT 0,
    completion_rate DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    rating DECIMAL(3,2) NOT NULL DEFAULT 0.00,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_teacher_id (teacher_id),
    INDEX idx_course_name (course_name),
    FOREIGN KEY (teacher_id) REFERENCES user_service_teacher_profiles(user_id) ON DELETE CASCADE
);

-- 回滚脚本
-- DROP TABLE IF EXISTS user_service_teacher_course_stats;