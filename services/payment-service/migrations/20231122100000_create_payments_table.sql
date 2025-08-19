-- 创建支付表
CREATE TABLE IF NOT EXISTS payment_service_payments (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    order_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    status ENUM('unpaid', 'paid', 'refunding', 'refunded', 'failed') NOT NULL DEFAULT 'unpaid',
    channel ENUM('wechat', 'alipay', 'card') NOT NULL,
    transaction_id VARCHAR(100) UNIQUE,
    channel_trade_no VARCHAR(100),
    payment_time DATETIME,
    refund_amount DECIMAL(10, 2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    -- 移除跨服务外键引用，改为应用层维护关系
    INDEX idx_payment_service_payments_order_id (order_id),
    INDEX idx_payment_service_payments_user_id (user_id),
    INDEX idx_payment_service_payments_status (status),
    INDEX idx_payment_service_payments_channel (channel),
    INDEX idx_payment_service_payments_transaction_id (transaction_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 创建索引
CREATE INDEX idx_payment_service_payments_order_id ON payment_service_payments(order_id);
CREATE INDEX idx_payment_service_payments_user_id ON payment_service_payments(user_id);
CREATE INDEX idx_payment_service_payments_status ON payment_service_payments(status);
CREATE INDEX idx_payment_service_payments_channel ON payment_service_payments(channel);
CREATE UNIQUE INDEX idx_payment_service_payments_transaction_id ON payment_service_payments(transaction_id);