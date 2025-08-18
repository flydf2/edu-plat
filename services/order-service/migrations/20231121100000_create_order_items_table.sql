-- 创建订单项目表
CREATE TABLE IF NOT EXISTS order_service_order_items (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    order_id BIGINT NOT NULL,
    course_id BIGINT NOT NULL,
    course_name VARCHAR(255) NOT NULL,
    teacher_id BIGINT NOT NULL,
    teacher_name VARCHAR(100) NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (order_id) REFERENCES order_service_orders(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 创建索引
CREATE INDEX idx_order_items_order_id ON order_service_order_items(order_id);
CREATE INDEX idx_order_items_course_id ON order_service_order_items(course_id);
CREATE INDEX idx_order_items_teacher_id ON order_service_order_items(teacher_id);