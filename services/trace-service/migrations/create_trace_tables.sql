-- Trace Service 数据库表创建脚本
-- 数据库: trace_service
-- 创建时间: 2024-12-21

-- 1. 创建追踪表
CREATE TABLE IF NOT EXISTS `trace_service_tracetraces` (
  `trace_id` varchar(32) NOT NULL COMMENT '追踪ID',
  `root_span_id` varchar(16) NOT NULL COMMENT '根跨度ID',
  `service_name` varchar(100) NOT NULL COMMENT '服务名称',
  `operation_name` varchar(200) NOT NULL COMMENT '操作名称',
  `start_time` bigint NOT NULL COMMENT '开始时间',
  `end_time` bigint DEFAULT 0 COMMENT '结束时间',
  `duration` bigint DEFAULT 0 COMMENT '持续时间',
  `status` enum('running','success','error','timeout') DEFAULT 'running' COMMENT '状态',
  `error_message` text COMMENT '错误信息',
  `tags` json DEFAULT NULL COMMENT '标签',
  `created_at` timestamp DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`trace_id`),
  KEY `idx_service_time` (`service_name`, `start_time`),
  KEY `idx_duration` (`duration`),
  KEY `idx_status_time` (`status`, `start_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='追踪表';

-- 2. 创建跨度表
CREATE TABLE IF NOT EXISTS `trace_service_spans` (
  `span_id` varchar(16) NOT NULL COMMENT '跨度ID',
  `trace_id` varchar(32) NOT NULL COMMENT '追踪ID',
  `parent_span_id` varchar(16) DEFAULT NULL COMMENT '父跨度ID',
  `service_name` varchar(100) NOT NULL COMMENT '服务名称',
  `operation_name` varchar(200) NOT NULL COMMENT '操作名称',
  `start_time` bigint NOT NULL COMMENT '开始时间',
  `end_time` bigint DEFAULT 0 COMMENT '结束时间',
  `duration` bigint DEFAULT 0 COMMENT '持续时间',
  `status` enum('running','success','error','timeout') DEFAULT 'running' COMMENT '状态',
  `error_message` text COMMENT '错误信息',
  `tags` json DEFAULT NULL COMMENT '标签',
  `logs` json DEFAULT NULL COMMENT '日志',
  `created_at` timestamp DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`span_id`),
  KEY `idx_trace_id` (`trace_id`),
  KEY `idx_parent_span` (`parent_span_id`),
  KEY `idx_service_operation` (`service_name`, `operation_name`),
  KEY `idx_start_time` (`start_time`),
  CONSTRAINT `fk_spans_trace` FOREIGN KEY (`trace_id`) REFERENCES `trace_service_tracetraces` (`trace_id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `fk_spans_parent` FOREIGN KEY (`parent_span_id`) REFERENCES `trace_service_spans` (`span_id`) ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='跨度表';

-- 3. 创建跨度事件表
CREATE TABLE IF NOT EXISTS `trace_service_span_events` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '事件ID',
  `span_id` varchar(16) NOT NULL COMMENT '跨度ID',
  `trace_id` varchar(32) NOT NULL COMMENT '追踪ID',
  `event_time` bigint NOT NULL COMMENT '事件时间',
  `event_name` varchar(200) NOT NULL COMMENT '事件名称',
  `event_data` json DEFAULT NULL COMMENT '事件数据',
  `created_at` timestamp DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_span_time` (`span_id`, `event_time`),
  KEY `idx_trace_time` (`trace_id`, `event_time`),
  CONSTRAINT `fk_events_span` FOREIGN KEY (`span_id`) REFERENCES `trace_service_spans` (`span_id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `fk_events_trace` FOREIGN KEY (`trace_id`) REFERENCES `trace_service_tracetraces` (`trace_id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='跨度事件表';

-- 4. 插入初始数据（可选）
-- INSERT INTO `trace_service_tracetraces` (`trace_id`, `root_span_id`, `service_name`, `operation_name`, `start_time`, `status`) 
-- VALUES ('test_trace_001', 'test_span_001', 'test-service', 'test-operation', UNIX_TIMESTAMP() * 1000000, 'running');

-- 5. 查看表结构
-- DESCRIBE trace_service_tracetraces;
-- DESCRIBE trace_service_spans;
-- DESCRIBE trace_service_span_events;

-- 6. 查看索引
-- SHOW INDEX FROM trace_service_tracetraces;
-- SHOW INDEX FROM trace_service_spans;
-- SHOW INDEX FROM trace_service_span_events;
