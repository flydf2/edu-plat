# API接口转移记录

## 创建日期
2024-01-15

## 转移目的
将教师统计相关的接口从userAPI转移到courseAPI，因为这些接口主要涉及课程服务的统计数据，更适合放在课程服务中。

## 转移的接口列表

### 1. getTeacherStats() - 获取教师统计信息

**原位置：** `frontend/src/api/user.ts`
**新位置：** `frontend/src/api/course.ts`

**接口地址：** `/api/v1/courses/teachers/stats`

**功能描述：** 获取教师整体统计数据，支持按条件筛选

**参数：**
```typescript
interface TeacherStatsFilters {
  subjects?: string[]      // 学科数组
  grades?: string[]        // 年级数组
  price_min?: number       // 最低价格
  price_max?: number       // 最高价格
  rating_min?: number      // 最低评分
  experience_min?: number  // 最低经验年限
}
```

**返回数据：**
```typescript
interface TeacherStats {
  total_teachers: number
  average_rating: number
  average_price: number
  average_experience: number
  total_courses: number
  total_students: number
  total_hours: number
  subject_distribution: Array<{
    subject: string
    count: number
    percentage: number
  }>
  experience_distribution: Array<{
    range: string
    count: number
    percentage: number
  }>
  rating_distribution: Array<{
    range: string
    count: number
    percentage: number
  }>
}
```

### 2. getTeacherDetailStats() - 获取教师详细统计

**原位置：** `frontend/src/api/user.ts`
**新位置：** `frontend/src/api/course.ts`

**接口地址：** `/api/v1/courses/teachers/{teacher_id}/stats`

**功能描述：** 获取指定教师的详细统计数据

**参数：**
- `teacherId`: 教师ID

**返回数据：**
```typescript
interface TeacherDetailStats {
  total_courses: number
  total_students: number
  total_hours: number
  total_revenue: number
  completion_rate: number
  average_rating: number
  rating_count: number
  response_time: number
  recent_courses: Array<{
    id: number
    title: string
    status: string
    student_count: number
    created_at: string
  }>
  recent_reviews: Array<{
    id: number
    reviewer_name: string
    rating: number
    comment: string
    created_at: string
  }>
}
```

### 3. getSimilarTeachers() - 获取相似教师推荐

**原位置：** `frontend/src/api/user.ts`
**新位置：** `frontend/src/api/course.ts`

**接口地址：** `/api/v1/courses/teachers/{teacher_id}/similar`

**功能描述：** 基于当前教师的学科、经验和价格范围，推荐相似的教师

**参数：**
- `teacherId`: 教师ID
- `limit`: 推荐数量，默认3个

**返回数据：**
```typescript
interface SimilarTeacher {
  id: number
  user_id: number
  real_name: string
  avatar_url: string
  subjects: string[]
  grades: string[]
  experience_years: number
  university: string
  major: string
  hourly_rate: number
  rating: number
}
```

## 代码变更详情

### 1. course.ts 更新

**新增导入：**
```typescript
// 导入教师相关类型定义
import type { TeacherInfo, TeacherStats } from './user'
```

**新增接口：**
- `getTeacherStats()`: 使用courseRequest替代userRequest
- `getTeacherDetailStats()`: 使用courseRequest替代userRequest
- `getSimilarTeachers()`: 使用courseRequest替代userRequest

### 2. user.ts 更新

**移除接口：**
- 删除了`getTeacherStats()`方法
- 删除了`getTeacherDetailStats()`方法
- 删除了`getSimilarTeachers()`方法

**保留接口：**
- `getTeacherInfo()`: 获取教师基本信息
- `getTeacherList()`: 获取教师列表
- `updateTeacherInfo()`: 更新教师信息
- 其他用户管理相关接口

### 3. 组件更新

#### TeacherList.vue
**新增导入：**
```typescript
import { courseAPI } from '@/api/course'
```

**API调用更新：**
```typescript
// 获取教师统计数据
const response = await courseAPI.getTeacherStats(filters);

// 获取教师列表（保持不变）
const response = await userAPI.getTeacherList(queryParams);
```

#### TeacherDetail.vue
**新增导入：**
```typescript
import { courseAPI } from '@/api/course'
```

**API调用更新：**
```typescript
// 获取教师统计数据
const response = await courseAPI.getTeacherDetailStats(teacherId);

// 获取相似教师
const response = await courseAPI.getSimilarTeachers(teacherId, 3);

// 获取教师基本信息（保持不变）
const response = await userAPI.getTeacherInfo(teacherIdNum);
```

## 接口分类说明

### userAPI 负责的接口
- 用户基本信息管理
- 教师基本信息管理
- 学生基本信息管理
- 用户认证和权限管理

### courseAPI 负责的接口
- 课程管理
- 课程内容管理
- 学习进度管理
- 教师统计信息
- 课程相关数据分析

## 转移原因

1. **业务逻辑一致性**: 教师统计信息主要基于课程数据，与课程服务更相关
2. **数据来源**: 统计数据主要来自课程、报名、学习记录等表，这些都在课程服务中
3. **服务边界**: 用户服务专注于用户身份和基本信息，课程服务专注于教学相关数据
4. **维护性**: 将相关功能集中在一个服务中，便于维护和扩展

## 注意事项

1. **类型依赖**: courseAPI需要导入user.ts中的类型定义
2. **错误处理**: 两个API的错误处理方式可能不同，需要统一
3. **接口地址**: 接口地址从`/api/v1/teachers/`改为`/api/v1/courses/teachers/`
4. **向后兼容**: 确保现有功能不受影响

## 测试建议

1. **功能测试**: 验证三个转移的接口功能正常
2. **集成测试**: 确保组件与新的API调用正常工作
3. **错误处理测试**: 测试API调用失败时的错误处理
4. **性能测试**: 验证接口响应时间没有明显变化

## 更新记录

- 2024-01-15: 创建API接口转移记录文档
- 2024-01-15: 将三个教师统计接口从userAPI转移到courseAPI
- 2024-01-15: 更新相关组件的API调用
- 2024-01-15: 修复类型依赖和导入问题
