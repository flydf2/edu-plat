-- 创建教师收入表
CREATE TABLE IF NOT EXISTS teacher_earnings (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    teacher_id BIGINT NOT NULL,
    course_id BIGINT NOT NULL,
    order_id BIGINT NOT NULL,
    amount DECIMAL(12, 2) NOT NULL,
    status TINYINT NOT NULL COMMENT '0:待确认, 1:已确认, 2:已结算, 3:已退款',
    source_type VARCHAR(20) NOT NULL COMMENT '来源类型，如course:课程收入',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_teacher_id (teacher_id),
    INDEX idx_course_id (course_id),
    INDEX idx_order_id (order_id),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='教师收入记录表';

-- 创建教师提现表
CREATE TABLE IF NOT EXISTS teacher_withdrawals (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    teacher_id BIGINT NOT NULL,
    amount DECIMAL(12, 2) NOT NULL,
    method TINYINT NOT NULL COMMENT '提现方式：0:银行卡, 1:支付宝, 2:微信',
    status TINYINT NOT NULL COMMENT '状态：0:待处理, 1:处理中, 2:已完成, 3:已取消, 4:失败',
    account_info TEXT NOT NULL COMMENT '提现账户信息',
    remark VARCHAR(255) DEFAULT NULL,
    failure_reason TEXT DEFAULT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    processed_at TIMESTAMP DEFAULT NULL,
    INDEX idx_teacher_id (teacher_id),
    INDEX idx_status (status),
    INDEX idx_method (method)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='教师提现记录表';

-- 创建教师收入统计快照表
CREATE TABLE IF NOT EXISTS teacher_earnings_stats (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    teacher_id BIGINT NOT NULL,
    total_revenue DECIMAL(12, 2) DEFAULT 0.00,
    available_balance DECIMAL(12, 2) DEFAULT 0.00,
    total_withdrawals DECIMAL(12, 2) DEFAULT 0.00,
    snapshot_date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_teacher_date (teacher_id, snapshot_date),
    INDEX idx_snapshot_date (snapshot_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='教师收入统计快照表';

-- 创建收入明细索引
ALTER TABLE teacher_earnings ADD INDEX idx_teacher_course (teacher_id, course_id);
ALTER TABLE teacher_earnings ADD INDEX idx_created_at (created_at);

-- 创建提现记录索引
ALTER TABLE teacher_withdrawals ADD INDEX idx_teacher_status (teacher_id, status);
ALTER TABLE teacher_withdrawals ADD INDEX idx_processed_at (processed_at);

-- 创建收入统计索引
ALTER TABLE teacher_earnings_stats ADD INDEX idx_teacher_revenue (teacher_id, total_revenue);