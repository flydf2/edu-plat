-- 创建订单表
CREATE TABLE IF NOT EXISTS order_service_orders (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    course_id BIGINT NOT NULL,
    total_amount DECIMAL(10, 2) NOT NULL,
    status ENUM('pending', 'paid', 'cancelled', 'confirmed', 'completed', 'refunding', 'refunded') NOT NULL DEFAULT 'pending',
    payment_status ENUM('unpaid', 'paid', 'refunding', 'refunded') NOT NULL DEFAULT 'unpaid',
    payment_method VARCHAR(50),
    transaction_id VARCHAR(100),
    start_time DATETIME NOT NULL,
    end_time DATETIME NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    -- 移除跨服务外键引用，改为应用层维护关系
    INDEX idx_orders_user_id (user_id),
    INDEX idx_orders_course_id (course_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 创建索引
CREATE INDEX idx_orders_user_id ON order_service_orders(user_id);
CREATE INDEX idx_orders_course_id ON order_service_orders(course_id);
CREATE INDEX idx_orders_status ON order_service_orders(status);
CREATE INDEX idx_orders_payment_status ON order_service_orders(payment_status);
CREATE INDEX idx_orders_created_at ON order_service_orders(created_at);