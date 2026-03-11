-- 创建老师和学生的关联表
CREATE TABLE IF NOT EXISTS user_service_teacher_student_relations (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    teacher_user_id BIGINT NOT NULL,
    student_user_id BIGINT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_teacher_student (teacher_user_id, student_user_id),
    FOREIGN KEY (teacher_user_id) REFERENCES user_service_users(id) ON DELETE CASCADE,
    FOREIGN KEY (student_user_id) REFERENCES user_service_users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 添加索引优化查询性能
CREATE INDEX idx_teacher_user_id ON user_service_teacher_student_relations(teacher_user_id);
CREATE INDEX idx_student_user_id ON user_service_teacher_student_relations(student_user_id);
CREATE INDEX idx_status ON user_service_teacher_student_relations(status);