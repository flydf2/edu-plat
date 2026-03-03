-- 添加markdown类型到课时类型枚举
ALTER TABLE course_service_lessons MODIFY COLUMN type ENUM('video', 'document', 'quiz', 'text', 'markdown') DEFAULT 'video';
