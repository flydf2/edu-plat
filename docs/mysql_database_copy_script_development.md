# MySQL数据库复制脚本开发记录

## 开发日期
2024-12-21

## 开发目标
创建一个Python脚本，将所有微服务数据库中的表（包含数据）全部复制到`edu_plat`数据库。

## 开发内容

### 1. 主要脚本文件
- `scripts/python_mysql_group.py` - 主要的Python复制脚本
- `scripts/requirements.txt` - Python依赖包列表
- `scripts/run_mysql_copy.sh` - 执行脚本的Shell脚本
- `scripts/README_mysql_copy.md` - 详细的使用说明文档

### 2. 核心功能实现

#### 2.1 MySQLTableCopier类
- **连接管理**: 支持连接到不同的数据库
- **表结构获取**: 使用`SHOW CREATE TABLE`获取表的完整创建语句
- **数据获取**: 批量获取表的所有数据
- **表创建**: 在目标数据库中创建表结构
- **数据插入**: 批量插入数据到目标表

#### 2.2 支持的微服务数据库
脚本支持以下17个微服务数据库：
- auth-service
- collect-service
- comment-service
- course-service
- file-service
- gateway-service
- like-service
- message-service
- news-service
- notice-service
- order-service
- payment-service
- relation-service
- reminder-service
- task-service
- trace-service
- user-service

#### 2.3 复制流程
1. 检查目标数据库是否存在，不存在则创建
2. 遍历所有源数据库
3. 获取每个数据库中的所有表
4. 复制表结构到目标数据库
5. 复制表数据到目标数据库
6. 生成详细的复制报告

### 3. 技术特点

#### 3.1 错误处理
- 完善的异常捕获和处理
- 详细的日志记录
- 跳过不存在的数据库
- 继续处理其他表即使某个表失败

#### 3.2 性能优化
- 批量数据插入
- 连接池管理
- 事务提交优化

#### 3.3 安全性
- 使用参数化查询防止SQL注入
- 数据库连接权限验证
- 表名和列名的安全处理

### 4. 配置信息

#### 4.1 数据库连接配置
从`configs/config.yaml`获取的配置：
```yaml
database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: NkKMRtRPdBrCrAii
    database: edu_plat
    charset: utf8mb4
```

#### 4.2 Python依赖包
- `pymysql==1.1.0` - MySQL数据库连接
- `cryptography==41.0.7` - 加密支持

### 5. 使用方法

#### 5.1 自动执行（推荐）
```bash
cd scripts
./run_mysql_copy.sh
```

#### 5.2 手动执行
```bash
cd scripts
pip3 install -r requirements.txt
python3 python_mysql_group.py
```

### 6. 输出结果

#### 6.1 控制台输出
- 实时显示复制进度
- 详细的日志信息
- 错误和警告提示

#### 6.2 报告文件
生成`mysql_copy_report.txt`文件，包含：
- 每个数据库的复制状态
- 成功和失败的表统计
- 总体复制结果摘要

### 7. 注意事项

#### 7.1 数据安全
- 执行前建议备份目标数据库
- 确保有足够的磁盘空间
- 建议在非生产环境中测试

#### 7.2 权限要求
- 需要源数据库的读取权限
- 需要目标数据库的创建表和插入数据权限

#### 7.3 性能考虑
- 大表复制可能需要较长时间
- 建议在数据库负载较低时执行

### 8. 扩展性

#### 8.1 自定义配置
- 可以修改源数据库列表
- 可以调整批处理大小
- 可以自定义目标数据库名称

#### 8.2 功能扩展
- 支持增量复制
- 支持数据过滤
- 支持并行处理

### 9. 测试建议

#### 9.1 功能测试
- 测试单个数据库的复制
- 测试表结构复制
- 测试数据复制
- 测试错误处理

#### 9.2 性能测试
- 测试大表的复制性能
- 测试多数据库并发复制
- 测试内存使用情况

### 10. 维护和更新

#### 10.1 定期检查
- 检查MySQL版本兼容性
- 更新Python依赖包
- 优化复制性能

#### 10.2 版本管理
- 记录所有修改
- 保持向后兼容性
- 提供升级指南

## 总结

这个MySQL数据库复制脚本提供了一个完整的解决方案，能够自动将所有微服务数据库中的表和数据复制到统一的`edu_plat`数据库中。脚本具有良好的错误处理、日志记录和性能优化特性，适用于生产环境的数据整合需求。

通过使用这个脚本，可以：
1. 简化数据库管理
2. 提高数据访问效率
3. 支持统一的数据分析
4. 便于数据备份和恢复

脚本的设计考虑了扩展性和维护性，可以根据实际需求进行定制和优化。
