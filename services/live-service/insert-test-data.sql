-- 插入测试数据的SQL脚本
-- 基于现有的表结构

USE live_service;

-- 插入测试用户
INSERT INTO live_service_users (username, nickname, user_type, status, created_at, updated_at) VALUES 
('testuser', '测试用户', 'student', 'active', NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE 
    nickname = VALUES(nickname),
    user_type = VALUES(user_type),
    status = VALUES(status),
    updated_at = NOW(3);

-- 插入测试房间
INSERT INTO live_service_rooms (
    room_id, 
    user_id, 
    title, 
    description, 
    category, 
    stream_key, 
    stream_url, 
    play_url, 
    status, 
    is_public,
    created_at,
    updated_at
) VALUES 
(
    'test_room_001',
    (SELECT id FROM live_service_users WHERE username = 'testuser'),
    'WebSocket v2推流测试直播间',
    '用于测试WebSocket v2推流到OSSRS服务器的功能',
    'test',
    'test_stream_key_001',
    'rtmp://localhost:1935/live/test_stream_key_001',
    'http://localhost:8098/api/v1/live/live/test_room_001/index.m3u8',
    'created',
    TRUE,
    NOW(3),
    NOW(3)
)
ON DUPLICATE KEY UPDATE 
    title = VALUES(title),
    description = VALUES(description),
    category = VALUES(category),
    stream_url = VALUES(stream_url),
    play_url = VALUES(play_url),
    updated_at = NOW(3);

-- 显示创建的用户和房间
SELECT 'Users:' as info;
SELECT id, username, nickname, user_type, status, created_at FROM live_service_users WHERE username = 'testuser';

SELECT 'Rooms:' as info;
SELECT id, room_id, user_id, title, category, stream_key, status, created_at FROM live_service_rooms WHERE room_id = 'test_room_001';

-- 显示完整的房间信息
SELECT 
    r.id,
    r.room_id,
    r.title,
    r.description,
    r.category,
    r.stream_key,
    r.stream_url,
    r.play_url,
    r.status,
    u.username as owner,
    r.created_at
FROM live_service_rooms r
JOIN live_service_users u ON r.user_id = u.id
WHERE r.room_id = 'test_room_001' AND r.deleted_at IS NULL;
