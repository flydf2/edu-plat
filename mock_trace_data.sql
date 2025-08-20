-- 为 gateway_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    'de55ae348f768390', '4c61aee8998687ea70feb5d59473de3a', NULL, 'gateway_service', 'gateway_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "gateway_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 auth_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    '6e2b700666f03ddf', '5a7d42b6fdbeba2d44522bbe55fa091f', NULL, 'auth_service', 'auth_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "auth_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 user_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    'c7fb74b22ec85fa9', '300aa524025b399d3033bec14b7e09f7', NULL, 'user_service', 'user_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "user_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 course_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    '0b13e5feb9445f70', '2c9d93f8b2edd28acfd58cf8a05b90f8', NULL, 'course_service', 'course_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "course_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 file_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    '1b207eb6cc2da3f9', 'ee0a8712ed796a241b2cbbaf776230a8', NULL, 'file_service', 'file_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "file_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 comment_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    '9ef8563e9b2a31fa', 'a5f5e72362e6d986ea495c1c73895268', NULL, 'comment_service', 'comment_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "comment_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 like_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    'cb15442792a8bef4', '78b6597f09c0526f9e8e29d5040f16d4', NULL, 'like_service', 'like_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "like_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 collect_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    '756112abc097cbe8', '612e3477bf4910f32db899a88808b9a9', NULL, 'collect_service', 'collect_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "collect_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 message_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    '5640cfc0848ed5cd', 'b81619ea787e6e6a05699373de427ac2', NULL, 'message_service', 'message_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "message_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 news_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    'c4fc93abf73692ff', '69aa1fa21aa21dc6e1685e4a314fdf92', NULL, 'news_service', 'news_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "news_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 notice_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    '31f3a3d27986d206', 'd7992b178b10f890b454ad86c7f3983f', NULL, 'notice_service', 'notice_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "notice_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 order_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    'b71057f3b300e29c', '0f33dce0f3ee5ea5a09a9cc4e54b4257', NULL, 'order_service', 'order_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "order_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 payment_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    '3245578b88cab08d', 'bffd354dc74e9b717bfdc8961195fd05', NULL, 'payment_service', 'payment_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "payment_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 relation_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    'c6db889c3c7c7313', '6e37fe992ead4cea1a672de2241cca15', NULL, 'relation_service', 'relation_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "relation_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 reminder_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    'ec2a7f2aa2f53f62', 'f0d8de3e1cdbea290dd3dfac33f9d4d7', NULL, 'reminder_service', 'reminder_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "reminder_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
-- 为 task_service 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    '97e39259b9e89851', '8be0f57a844da7916d6389d64d8cbe88', NULL, 'task_service', 'task_request',
    1755676649000000000, 1755676649000000000, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "task_service"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
