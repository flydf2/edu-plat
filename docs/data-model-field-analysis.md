# 数据模型字段分析报告

## 概述
本文档分析了前端模拟数据和后端数据模型之间的字段差异，识别出需要补充或调整的属性，确保前后端数据结构完全一致。

## 机构模型 (Institution) 字段对比

### ✅ 已对齐字段
- 基础信息：ID、名称、简称、类型、级别、电话、邮箱、网站
- 地理位置：省份、城市、区县、街道、地址、经度、纬度
- 业务信息：成立年份、规模、状态、描述、优势、招生范围
- 资质信息：营业执照、法人、联系人电话、营业时间
- 媒体资源：封面图片、Logo
- 运营数据：是否热门、是否推荐、评分、排序权重
- 统计字段：课程数量、评价数量、教师数量、学生数量

### ❌ 缺失字段
**前端模拟数据中有，后端模型缺失：**
- `distance` - 距离字段（用于附近机构查询返回）

### 🔧 需要补充的字段

#### 1. 距离字段 (Distance)
```go
// 在Institution模型中添加
Distance float64 `json:"distance" gorm:"-"` // 临时字段，不存储到数据库
```

**用途：** 在附近机构查询时返回距离信息
**实现方式：** 使用 `gorm:"-"` 标签，表示该字段不映射到数据库

## 课程模型 (Course) 字段对比

### ✅ 已对齐字段
- 基础信息：ID、名称、机构ID、描述、封面图片、图片数组
- 价格信息：价格、原价
- 课程属性：科目、类型、时长、课时数、难度、教学方法
- 时间安排：地点、开始日期、结束日期、课程安排
- 容量管理：学生数量、最大学生数
- 运营数据：评分、评价数量、是否热门、是否推荐、状态
- 课程内容：课程大纲、教材、退款政策、优惠规则
- 排序权重、总时长

### ❌ 缺失字段
**前端模拟数据中有，后端模型缺失：**
- `enrollmentCount` - 报名人数

### 🔧 需要补充的字段

#### 1. 报名人数字段 (EnrollmentCount)
```go
// 在Course模型中添加
EnrollmentCount int `json:"enrollmentCount" gorm:"column:enrollment_count;type:int;default:0"`
```

**用途：** 记录课程的报名人数
**数据库字段：** `enrollment_count`
**默认值：** 0

## 课时模型 (Lesson) 字段对比

### ✅ 已对齐字段
- 基础信息：ID、课程ID、名称、描述、内容、时长、课时顺序
- 媒体资源：视频URL、教材、预览URL
- 教学信息：教学方法、地点、开始时间、结束时间
- 运营数据：状态、是否免费、排序权重、创建者
- 关联字段：课程名称
- 统计字段：完成率、学生数量、评价数量

### ❌ 缺失字段
**前端模拟数据中有，后端模型缺失：**
- 无缺失字段，课时模型字段完整

## 数据库字段类型优化建议

### 1. 机构模型优化

#### 经纬度字段类型
```go
// 当前
Longitude float64 `json:"longitude" gorm:"column:longitude;type:decimal(10,6);"`
Latitude  float64 `json:"latitude" gorm:"column:latitude;type:decimal(10,6);"`

// 建议：添加空间索引
// 在数据库迁移中添加
// CREATE SPATIAL INDEX idx_location ON etinstitu_service_institutions (longitude, latitude);
```

### 2. 课程模型优化

#### 图片和标签字段
```go
// 当前
Images []string `json:"images" gorm:"column:images;type:json"`
Tags   []string `json:"tags" gorm:"column:tags;type:json"`

// 确保MySQL版本支持JSON类型
// 建议MySQL 5.7+ 或 8.0+
```

### 3. 课时模型优化

#### 教材字段
```go
// 当前
Materials []string `json:"materials" gorm:"column:materials;type:json"`

// 确保MySQL版本支持JSON类型
```

## 需要创建的数据库迁移文件

### 1. 添加报名人数字段
```sql
-- 为课程表添加报名人数字段
ALTER TABLE etinstitu_service_courses 
ADD COLUMN enrollment_count INT DEFAULT 0 COMMENT '报名人数';

-- 添加索引优化查询
CREATE INDEX idx_enrollment_count ON etinstitu_service_courses (enrollment_count);
```

### 2. 优化地理位置查询
```sql
-- 为机构表添加空间索引（如果MySQL版本支持）
-- CREATE SPATIAL INDEX idx_location ON etinstitu_service_institutions (longitude, latitude);

-- 或者添加复合索引
CREATE INDEX idx_location_status ON etinstitu_service_institutions (longitude, latitude, status);
```

## 前端类型定义建议

### 1. 机构类型定义
```typescript
interface Institution {
  // ... 现有字段
  distance?: number; // 可选字段，用于附近机构查询
}
```

### 2. 课程类型定义
```typescript
interface Course {
  // ... 现有字段
  enrollmentCount: number; // 报名人数
}
```

## 实现优先级

### 高优先级
1. **添加报名人数字段** - 前端模拟数据中有，用户体验完整
2. **距离字段支持** - 附近机构查询功能需要

### 中优先级
1. **数据库索引优化** - 提升查询性能
2. **字段类型验证** - 确保数据一致性

### 低优先级
1. **空间索引支持** - 需要MySQL版本支持
2. **JSON字段优化** - 当前已支持

## 测试建议

### 1. 字段完整性测试
- 验证新增字段是否正确映射
- 测试JSON字段的序列化和反序列化
- 验证默认值设置

### 2. 功能测试
- 测试附近机构查询的距离计算
- 验证报名人数字段的更新逻辑
- 测试分页和排序功能

### 3. 性能测试
- 验证新增索引的查询性能
- 测试大量数据下的地理位置查询
- 验证JSON字段的查询性能

## 总结

通过对比分析，主要需要补充以下字段：

1. **Institution模型**: 添加 `distance` 字段（临时字段）
2. **Course模型**: 添加 `enrollmentCount` 字段
3. **Lesson模型**: 字段完整，无需补充

这些补充将确保前后端数据结构完全一致，提供完整的用户体验。建议按优先级逐步实现，优先完成高优先级字段的补充。
