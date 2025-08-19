-- 创建日程表
CREATE TABLE IF NOT EXISTS reminder_service_reminders (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255) NOT NULL COMMENT '日程标题',
    description TEXT COMMENT '日程描述',
    start_time DATETIME NOT NULL COMMENT '开始时间',
    end_time DATETIME NOT NULL COMMENT '结束时间',
    all_day BOOLEAN DEFAULT FALSE COMMENT '是否全天事件',
    repeat_type ENUM('none', 'daily', 'weekly', 'monthly', 'yearly') DEFAULT 'none' COMMENT '重复类型',
    repeat_interval INT DEFAULT 1 COMMENT '重复间隔',
    repeat_end_date DATE COMMENT '重复结束日期',
    reminder_time DATETIME COMMENT '提醒时间',
    reminder_type ENUM('none', 'push', 'email', 'sms') DEFAULT 'push' COMMENT '提醒方式',
    status ENUM('active', 'completed', 'cancelled') DEFAULT 'active' COMMENT '状态',
    created_by BIGINT NOT NULL COMMENT '创建者ID',
    location VARCHAR(255) COMMENT '地点',
    color VARCHAR(7) DEFAULT '#3B82F6' COMMENT '颜色标记',
    priority ENUM('low', 'medium', 'high', 'urgent') DEFAULT 'medium' COMMENT '优先级',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    INDEX idx_start_time (start_time),
    INDEX idx_end_time (end_time),
    INDEX idx_created_by (created_by),
    INDEX idx_status (status),
    INDEX idx_priority (priority),
    INDEX idx_repeat_type (repeat_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='日程表';

-- 创建日程参与者表
CREATE TABLE IF NOT EXISTS reminder_service_reminder_participants (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    reminder_id BIGINT NOT NULL COMMENT '日程ID',
    user_id BIGINT NOT NULL COMMENT '参与者用户ID',
    role ENUM('owner', 'organizer', 'attendee', 'optional') DEFAULT 'attendee' COMMENT '参与角色',
    status ENUM('pending', 'accepted', 'declined', 'tentative') DEFAULT 'pending' COMMENT '参与状态',
    response_note TEXT COMMENT '回复备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (reminder_id) REFERENCES reminder_service_reminders(id) ON DELETE CASCADE,
    UNIQUE KEY uk_reminder_user (reminder_id, user_id),
    INDEX idx_user_id (user_id),
    INDEX idx_status (status),
    INDEX idx_role (role)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='日程参与者表';

-- 创建日程附件表
CREATE TABLE IF NOT EXISTS reminder_service_reminder_attachments (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    reminder_id BIGINT NOT NULL COMMENT '日程ID',
    file_name VARCHAR(255) NOT NULL COMMENT '文件名',
    file_url VARCHAR(500) NOT NULL COMMENT '文件URL',
    file_size BIGINT COMMENT '文件大小(字节)',
    file_type VARCHAR(100) COMMENT '文件类型',
    uploaded_by BIGINT NOT NULL COMMENT '上传者ID',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (reminder_id) REFERENCES reminder_service_reminders(id) ON DELETE CASCADE,
    INDEX idx_reminder_id (reminder_id),
    INDEX idx_uploaded_by (uploaded_by),
    INDEX idx_file_type (file_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='日程附件表';

-- 创建日程例外表(用于处理重复日程的特殊情况)
CREATE TABLE IF NOT EXISTS reminder_service_reminder_exceptions (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    reminder_id BIGINT NOT NULL COMMENT '原始日程ID',
    exception_date DATE NOT NULL COMMENT '例外日期',
    is_cancelled BOOLEAN DEFAULT TRUE COMMENT '是否取消',
    new_start_time DATETIME COMMENT '新的开始时间',
    new_end_time DATETIME COMMENT '新的结束时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (reminder_id) REFERENCES reminder_service_reminders(id) ON DELETE CASCADE,
    UNIQUE KEY uk_reminder_date (reminder_id, exception_date),
    INDEX idx_exception_date (exception_date),
    INDEX idx_is_cancelled (is_cancelled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='日程例外表';

-- 插入测试数据
INSERT INTO reminder_service_reminders (title, description, start_time, end_time, created_by, location, priority) VALUES
('团队会议', '每周一团队例会', DATE_ADD(NOW(), INTERVAL 1 DAY), DATE_ADD(NOW(), INTERVAL 1 DAY) + INTERVAL 1 HOUR, 1, '会议室A', 'high'),
('项目评审', '项目进度评审会议', DATE_ADD(NOW(), INTERVAL 2 DAY), DATE_ADD(NOW(), INTERVAL 2 DAY) + INTERVAL 2 HOUR, 1, '会议室B', 'medium'),
('客户演示', '向客户演示产品功能', DATE_ADD(NOW(), INTERVAL 3 DAY), DATE_ADD(NOW(), INTERVAL 3 DAY) + INTERVAL 1.5 HOUR, 1, '演示厅', 'urgent');

-- 插入测试参与者
INSERT INTO reminder_service_reminder_participants (reminder_id, user_id, role, status) VALUES
(1, 2, 'attendee', 'accepted'),
(1, 3, 'attendee', 'pending'),
(2, 2, 'organizer', 'accepted'),
(3, 3, 'attendee', 'accepted');

-- 插入测试附件
INSERT INTO reminder_service_reminder_attachments (reminder_id, file_name, file_url, file_size, file_type, uploaded_by) VALUES
(1, '会议议程.pdf', 'https://example.com/files/meeting-agenda.pdf', 102400, 'application/pdf', 1),
(2, '项目文档.docx', 'https://example.com/files/project-docs.docx', 204800, 'application/docx', 1);