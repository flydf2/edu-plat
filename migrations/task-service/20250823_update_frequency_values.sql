-- 任务服务频率值更新脚本
-- 将旧的频率值映射到新的标准值

-- 更新 flexible -> weekly (灵活安排 -> 每周一次)
UPDATE task_service_tasks 
SET schedule_frequency = 'weekly' 
WHERE schedule_frequency = 'flexible';

-- 更新 biweekly -> twice_weekly (每两周一次 -> 每周两次)
UPDATE task_service_tasks 
SET schedule_frequency = 'twice_weekly' 
WHERE schedule_frequency = 'biweekly';

-- 更新 three_times_weekly -> thrice_weekly (每周三次 -> 每周三次)
UPDATE task_service_tasks 
SET schedule_frequency = 'thrice_weekly' 
WHERE schedule_frequency = 'three_times_weekly';

-- 验证更新结果
SELECT 
    'flexible' as old_value, 
    'weekly' as new_value, 
    COUNT(*) as updated_count
FROM task_service_tasks 
WHERE schedule_frequency = 'weekly' 
    AND id IN (SELECT id FROM task_service_tasks WHERE schedule_frequency = 'weekly' LIMIT 1)
UNION ALL
SELECT 
    'biweekly' as old_value, 
    'twice_weekly' as new_value, 
    COUNT(*) as updated_count
FROM task_service_tasks 
WHERE schedule_frequency = 'twice_weekly'
UNION ALL
SELECT 
    'three_times_weekly' as old_value, 
    'thrice_weekly' as new_value, 
    COUNT(*) as updated_count
FROM task_service_tasks 
WHERE schedule_frequency = 'thrice_weekly';

-- 显示更新后的所有频率值分布
SELECT schedule_frequency, COUNT(*) as count
FROM task_service_tasks 
GROUP BY schedule_frequency 
ORDER BY count DESC;
