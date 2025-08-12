# 支付服务数据表创建记录

## 概述
本文档记录了在`payment_service`数据库中创建`payments`表的相关信息。

## 创建时间
"+"2023-11-15 10:30:00"+"

## 表结构
表结构与`/System/Volumes/Data/webcode/service-edt-plat/services/payment-service/internal/model/payment.go`文件定义的模型一致，包含以下字段：

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | BIGINT | PRIMARY KEY, AUTO_INCREMENT | 主键 |
| order_id | BIGINT | NOT NULL, INDEX | 订单ID |
| user_id | BIGINT | NOT NULL, INDEX | 用户ID |
| amount | DECIMAL(10,2) | NOT NULL | 支付金额 |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'unpaid', INDEX | 支付状态 |
| channel | VARCHAR(20) | NOT NULL, INDEX | 支付渠道 |
| transaction_id | VARCHAR(100) | UNIQUE | 交易ID |
| channel_trade_no | VARCHAR(100) |  | 渠道交易号 |
| payment_time | DATETIME |  | 支付时间 |
| refund_amount | DECIMAL(10,2) | DEFAULT 0 | 退款金额 |
| created_at | DATETIME | NOT NULL | 创建时间 |
| updated_at | DATETIME | NOT NULL | 更新时间 |

## 索引信息
- idx_payments_order_id: 订单ID索引
- idx_payments_user_id: 用户ID索引
- idx_payments_status: 支付状态索引
- idx_payments_channel: 支付渠道索引
- idx_payments_transaction_id: 交易ID唯一索引

## 创建SQL
```sql
CREATE TABLE IF NOT EXISTS payment_service.payments (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    order_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'unpaid',
    channel VARCHAR(20) NOT NULL,
    transaction_id VARCHAR(100) UNIQUE,
    channel_trade_no VARCHAR(100),
    payment_time DATETIME,
    refund_amount DECIMAL(10,2) DEFAULT 0,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    INDEX idx_payments_order_id (order_id),
    INDEX idx_payments_user_id (user_id),
    INDEX idx_payments_status (status),
    INDEX idx_payments_channel (channel),
    INDEX idx_payments_transaction_id (transaction_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```