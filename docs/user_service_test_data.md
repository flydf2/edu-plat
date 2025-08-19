# 用户服务测试数据添加记录

## 背景
为用户服务（user-service）的数据库表添加测试数据，用于开发和测试环境。

## 添加内容
为以下三个表各添加了30条测试数据：

1. **users表**：用户基本信息
2. **student_profiles表**：学生详细信息
3. **teacher_profiles表**：教师详细信息

## 实现方法
使用MCP工具连接到数据库，执行SQL插入语句生成随机测试数据。数据关联关系如下：
- student_profiles表的user_id关联到users表中role为student的用户
- teacher_profiles表的user_id关联到users表中role为teacher的用户

## 数据生成规则
- 用户名、邮箱、手机号等唯一字段使用随机数确保唯一性
- 角色（role）按照一定比例分配为student、teacher和admin
- 其他字段（如姓名、学校、专业等）使用随机生成的合理值

## 修改时间
"+"2023-11-15 10:30:00