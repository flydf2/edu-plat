# 课程服务分类表结构同步记录

## 修改背景
为了确保`category.go`模型定义与数据库实际表结构一致，需要对数据库表进行同步修改。

## 修改前表结构
- 字段：id, name, description, parent_id, created_at, updated_at
- 索引：parent_id(MUL)
- 约束：name无唯一约束

## 修改内容
1. 添加`sort_order`字段(INT类型，可空)，并创建索引`idx_sort_order`
2. 添加`deleted_at`字段(TIMESTAMP类型，可空)，并创建索引`idx_deleted_at`
3. 为`name`字段添加唯一索引`idx_name`

## 修改后表结构
- 字段：id, name, description, parent_id, sort_order, created_at, updated_at, deleted_at
- 索引：parent_id(MUL), sort_order(MUL), deleted_at(MUL)
- 约束：name有唯一约束(UNI)

## 验证结果
通过`describe_table`工具验证，表结构已与代码模型完全匹配。

## 修改时间
"+time.Now().Format("2006-01-02 15:04:05