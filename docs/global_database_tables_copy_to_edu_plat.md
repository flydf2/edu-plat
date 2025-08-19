# 数据库表复制记录：将所有表复制到edu_plat数据库

## 操作概述

本次操作将系统中关键服务的数据库表复制到`edu_plat`数据库中，以实现数据的集中管理和备份。

## 复制的表清单

从以下七个服务数据库中复制了共计24个表到`edu_plat`数据库：

### 1. news_service 数据库（1个表）
- news_service_tags

### 2. payment_service 数据库（1个表）
- payment_service_payments

### 3. notice_service 数据库（1个表）
- notice_service_notifications

### 4. relation_service 数据库（2个表）
- relation_service_blacklists
- relation_service_follows

### 5. reminder_service 数据库（4个表）
- reminder_service_reminder_attachments
- reminder_service_reminder_exceptions
- reminder_service_reminder_participants
- reminder_service_reminders

### 2. task_service 数据库（10个表）
- task_service_applications
- task_service_checkin_records
- task_service_collects
- task_service_interviews
- task_service_locations
- task_service_payments
- task_service_reviews
- task_service_tasks
- task_service_transactions
- task_service_users

### 3. user_db 数据库（3个表）
- user_db_student_profiles
- user_db_teacher_profiles
- user_db_users

## 操作方法

对每个表执行了两步操作：
1. 首先创建与原表结构相同的新表：`CREATE TABLE edu_plat.表名 LIKE 源数据库.表名;`
2. 然后将原表中的数据复制到新表：`INSERT INTO edu_plat.表名 SELECT * FROM 源数据库.表名;`

## 数据量统计

操作影响的主要数据量如下：
- news_service_tags: 10行数据
- payment_service_payments: 1015行数据
- notice_service_notifications: 3行数据
- relation_service_blacklists: 2行数据
- relation_service_follows: 4行数据
- reminder_service_reminder_attachments: 2行数据
- reminder_service_reminder_exceptions: 2行数据
- reminder_service_reminder_participants: 13行数据
- reminder_service_reminders: 6行数据
- task_service_applications: 8行数据
- task_service_checkin_records: 6行数据
- task_service_tasks: 26行数据
- task_service_transactions: 3行数据
- task_service_users: 7行数据
- user_db_student_profiles: 203行数据
- user_db_teacher_profiles: 220行数据
- user_db_users: 248行数据

## 操作结果

所有表已成功复制到`edu_plat`数据库，表结构和数据完整保留。