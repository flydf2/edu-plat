# 匹配服务 API 实现记录

## 创建日期
2023-10-16

## 创建目的
实现匹配服务相关的前端API接口，包括设置匹配偏好、获取推荐教师/学生、发起和响应匹配请求等功能，为前端页面提供匹配相关的数据交互支持。

## 实现的API接口列表
- `setMatchingPreferences`: 设置匹配偏好
- `getRecommendedTeachers`: 获取推荐教师
- `getRecommendedStudents`: 获取推荐学生
- `sendMatchingRequest`: 发起匹配请求
- `respondToMatchingRequest`: 响应匹配请求
- `getMatchingHistory`: 获取匹配历史

## 数据类型定义

### MatchingStatus
```typescript
enum MatchingStatus {
  PENDING = 'pending',
  ACCEPTED = 'accepted',
  REJECTED = 'rejected',
  COMPLETED = 'completed',
  CANCELLED = 'cancelled'
}
```

### MatchingPreferences
```typescript
interface MatchingPreferences {
  subject?: string[]
  level?: string[]
  price_range?: [number, number]
  teaching_style?: string[]
  availability?: string[]
  location?: string
  distance?: number
}
```

### TeacherMatchItem
```typescript
interface TeacherMatchItem {
  id: number
  user_id: number
  name: string
  avatar: string
  rating: number
  teaching_experience: number
  subjects: string[]
  levels: string[]
  price: number
  location: string
  distance: number
  availability: string[]
  matching_score: number
}
```

### StudentMatchItem
```typescript
interface StudentMatchItem {
  id: number
  user_id: number
  name: string
  avatar: string
  learning_goals: string[]
  subjects: string[]
  levels: string[]
  budget: number
  location: string
  distance: number
  availability: string[]
  matching_score: number
}
```

### MatchingRequest
```typescript
interface MatchingRequest {
  id: number
  user_id: number
  target_user_id: number
  type: 'teacher' | 'student'
  status: MatchingStatus
  message: string
  created_at: string
  updated_at: string
  responded_at?: string
}
```

### MatchingHistory
```typescript
interface MatchingHistory {
  id: number
  user_id: number
  target_user_id: number
  type: 'teacher' | 'student'
  status: MatchingStatus
  created_at: string
  completed_at?: string
  rating?: number
  review?: string
}
```

## 接口实现说明
所有API接口均使用封装的`request`函数发送HTTP请求，并根据后端API文档定义了相应的请求参数和返回类型。接口遵循RESTful设计风格，使用不同的HTTP方法表示不同的操作类型。

## 使用示例
```typescript
// 设置匹配偏好示例
import { matchingAPI } from '@/api/matching'

async function setPreferences() {
  try {
    await matchingAPI.setMatchingPreferences({
      subject: ['math', 'physics'],
      level: ['high_school'],
      price_range: [100, 300],
      teaching_style: ['interactive', 'practical'],
      availability: ['weekends', 'evenings'],
      location: 'Beijing',
      distance: 5
    })
    console.log('设置匹配偏好成功')
  } catch (error) {
    console.error('设置匹配偏好失败:', error)
    throw error
  }
}
```

## 后续建议
1. 完善匹配算法，提高匹配精准度
2. 添加实时匹配通知功能
3. 实现匹配成功后的聊天功能对接
4. 完善匹配失败的原因反馈机制
5. 添加基于AI的匹配建议功能
6. 实现匹配历史的筛选和搜索功能
7. 考虑添加批量匹配和推荐功能
8. 完善单元测试和集成测试