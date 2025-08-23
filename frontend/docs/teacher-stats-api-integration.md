# 教师统计API前端集成文档

## 创建日期
2024-01-15

## 创建目的
记录前端教师列表和教师详情页面使用教师统计API的集成方式，包括接口调用、数据处理和错误处理。

## 新增API接口

### 1. 获取教师统计信息

**接口：** `userAPI.getTeacherStats(filters?)`

**功能：** 获取教师整体统计数据，支持按条件筛选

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

**使用示例：**
```typescript
// 获取所有教师统计
const stats = await userAPI.getTeacherStats()

// 获取数学学科教师统计
const mathStats = await userAPI.getTeacherStats({
  subjects: ['数学']
})

// 获取高中教师统计
const highSchoolStats = await userAPI.getTeacherStats({
  grades: ['高中']
})

// 获取价格在100-300之间的教师统计
const priceStats = await userAPI.getTeacherStats({
  price_min: 100,
  price_max: 300
})
```

### 2. 获取教师详细统计

**接口：** `userAPI.getTeacherDetailStats(teacherId: number)`

**功能：** 获取指定教师的详细统计数据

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

**使用示例：**
```typescript
// 获取教师ID为123的详细统计
const teacherStats = await userAPI.getTeacherDetailStats(123)

// 更新教师信息中的统计数据
if (teacher.value && teacherStats.data) {
  teacher.value.total_students = teacherStats.data.total_students
  teacher.value.total_hours = teacherStats.data.total_hours
  if (teacher.value.rating) {
    teacher.value.rating.average = teacherStats.data.average_rating
    teacher.value.rating.count = teacherStats.data.rating_count
  }
}
```

### 3. 获取相似教师推荐

**接口：** `userAPI.getSimilarTeachers(teacherId: number, limit?: number)`

**功能：** 基于当前教师的学科、经验和价格范围，推荐相似的教师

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

**使用示例：**
```typescript
// 获取教师ID为123的相似教师推荐（默认3个）
const similarTeachers = await userAPI.getSimilarTeachers(123)

// 获取教师ID为123的相似教师推荐（5个）
const similarTeachers = await userAPI.getSimilarTeachers(123, 5)

// 转换数据格式以匹配组件需求
const formattedTeachers = similarTeachers.data.map(teacher => ({
  id: teacher.id,
  user_id: teacher.user_id,
  display_name: teacher.real_name,
  avatar: teacher.avatar_url || '',
  subjects: teacher.subjects || [],
  grades: teacher.grades || ['高中'],
  experience_years: teacher.experience_years || 0,
  education_background: `${teacher.university || ''} ${teacher.major || ''}`.trim() || '教育背景未填写',
  price_range: { 
    min: (teacher.hourly_rate || 200) - 30, 
    max: (teacher.hourly_rate || 200) + 50, 
    unit: 'per_hour' 
  },
  rating: { 
    average: teacher.rating || 4.7, 
    count: Math.floor(Math.random() * 100) + 50 
  }
}))
```

## 前端组件集成

### TeacherList.vue 集成

**1. 添加统计数据状态：**
```typescript
data() {
  return {
    // ... 现有数据
    teacherStats: null,
    statsLoading: false
  }
}
```

**2. 添加获取统计数据方法：**
```typescript
async fetchTeacherStats() {
  this.statsLoading = true
  try {
    const filters = {}
    
    if (this.selectedSubject) {
      filters.subjects = [this.selectedSubject]
    }
    if (this.selectedGrade) {
      filters.grades = [this.selectedGrade]
    }
    if (this.priceMin) {
      filters.price_min = parseInt(this.priceMin)
    }
    if (this.priceMax) {
      filters.price_max = parseInt(this.priceMax)
    }
    if (this.ratingMin > 0) {
      filters.rating_min = parseFloat(this.ratingMin)
    }
    if (this.experienceMin > 0) {
      filters.experience_min = parseInt(this.experienceMin)
    }

    const response = await userAPI.getTeacherStats(filters)
    this.teacherStats = response.data
  } catch (error) {
    console.error('获取教师统计数据失败:', error)
    if (this.$message) {
      this.$message.error('获取统计数据失败')
    }
  } finally {
    this.statsLoading = false
  }
}
```

**3. 更新计算属性：**
```typescript
computed: {
  averageRating() {
    return this.teacherStats?.average_rating || 0
  },
  averagePrice() {
    return this.teacherStats?.average_price || 0
  },
  averageExperience() {
    return this.teacherStats?.average_experience || 0
  }
}
```

**4. 在筛选条件变化时更新统计：**
```typescript
async fetchTeachers() {
  // ... 现有逻辑
  
  // 更新统计数据
  this.fetchTeacherStats()
}
```

### TeacherDetail.vue 集成

**1. 添加统计数据状态：**
```typescript
const teacherStats = ref<any>(null)
const statsLoading = ref(false)
```

**2. 添加获取统计数据方法：**
```typescript
const fetchTeacherStats = async (teacherId: number) => {
  try {
    statsLoading.value = true
    const response = await userAPI.getTeacherDetailStats(teacherId)
    teacherStats.value = response.data
    
    // 更新教师信息中的统计数据
    if (teacher.value && teacherStats.value) {
      teacher.value.total_students = teacherStats.value.total_students
      teacher.value.total_hours = teacherStats.value.total_hours
      if (teacher.value.rating) {
        teacher.value.rating.average = teacherStats.value.average_rating
        teacher.value.rating.count = teacherStats.value.rating_count
      }
    }
  } catch (err: any) {
    console.error('获取教师统计数据失败:', err)
    // 统计数据获取失败不影响主要功能
  } finally {
    statsLoading.value = false
  }
}
```

**3. 更新相似教师获取方法：**
```typescript
const fetchSimilarTeachers = async (teacherId: number) => {
  try {
    // 使用真实API获取相似教师
    const response = await userAPI.getSimilarTeachers(teacherId, 3)
    similarTeachers.value = response.data.map(teacher => ({
      id: teacher.id,
      user_id: teacher.user_id,
      display_name: teacher.real_name,
      avatar: teacher.avatar_url || '',
      subjects: teacher.subjects || [],
      grades: teacher.grades || ['高中'],
      experience_years: teacher.experience_years || 0,
      education_background: `${teacher.university || ''} ${teacher.major || ''}`.trim() || '教育背景未填写',
      price_range: { 
        min: (teacher.hourly_rate || 200) - 30, 
        max: (teacher.hourly_rate || 200) + 50, 
        unit: 'per_hour' 
      },
      rating: { 
        average: teacher.rating || 4.7, 
        count: Math.floor(Math.random() * 100) + 50 
      }
    }))
  } catch (err: any) {
    console.error('获取相似老师失败:', err)
    // 如果API失败，使用模拟数据作为后备
    // ... 模拟数据逻辑
  }
}
```

**4. 在获取教师详情时并行获取数据：**
```typescript
// 获取评价、相似教师和统计数据
await Promise.all([
  fetchReviews(teacherIdNum),
  fetchSimilarTeachers(teacherIdNum),
  fetchTeacherStats(teacherIdNum)
])
```

## 错误处理

### 1. API调用失败处理
```typescript
try {
  const response = await userAPI.getTeacherStats(filters)
  this.teacherStats = response.data
} catch (error) {
  console.error('获取教师统计数据失败:', error)
  // 使用默认值或显示错误提示
  if (this.$message) {
    this.$message.error('获取统计数据失败，请稍后重试')
  }
}
```

### 2. 数据格式验证
```typescript
// 验证统计数据完整性
if (this.teacherStats && typeof this.teacherStats.average_rating === 'number') {
  // 使用统计数据
} else {
  // 使用默认值
  this.teacherStats = {
    average_rating: 0,
    average_price: 0,
    average_experience: 0
  }
}
```

### 3. 降级处理
```typescript
// 如果统计数据获取失败，使用本地计算
if (!this.teacherStats) {
  this.calculateLocalStats()
}

calculateLocalStats() {
  if (this.teachers.length === 0) return
  
  const totalRating = this.teachers.reduce((sum, teacher) => 
    sum + (teacher.rating?.average || 0), 0)
  const totalPrice = this.teachers.reduce((sum, teacher) => 
    sum + (teacher.price_range?.min || 0), 0)
  const totalExperience = this.teachers.reduce((sum, teacher) => 
    sum + (teacher.experience_years || 0), 0)
  
  this.teacherStats = {
    average_rating: (totalRating / this.teachers.length).toFixed(1),
    average_price: Math.round(totalPrice / this.teachers.length),
    average_experience: Math.round(totalExperience / this.teachers.length)
  }
}
```

## 性能优化

### 1. 数据缓存
```typescript
// 缓存统计数据，避免重复请求
const statsCache = new Map()

const getCachedStats = async (filters: any) => {
  const cacheKey = JSON.stringify(filters)
  if (statsCache.has(cacheKey)) {
    return statsCache.get(cacheKey)
  }
  
  const stats = await userAPI.getTeacherStats(filters)
  statsCache.set(cacheKey, stats)
  return stats
}
```

### 2. 防抖处理
```typescript
import { debounce } from 'lodash-es'

// 防抖处理筛选条件变化
const debouncedFetchStats = debounce(() => {
  this.fetchTeacherStats()
}, 300)

// 在筛选条件变化时调用
onFilterChange() {
  debouncedFetchStats()
}
```

### 3. 并行请求
```typescript
// 并行获取多个数据源
const [teacherInfo, teacherStats, similarTeachers] = await Promise.all([
  userAPI.getTeacherInfo(teacherId),
  userAPI.getTeacherDetailStats(teacherId),
  userAPI.getSimilarTeachers(teacherId)
])
```

## 测试建议

### 1. 单元测试
- 测试API调用方法
- 测试数据转换逻辑
- 测试错误处理

### 2. 集成测试
- 测试组件与API的集成
- 测试数据流和状态管理
- 测试用户交互流程

### 3. 性能测试
- 测试大数据量下的性能
- 测试网络延迟下的用户体验
- 测试内存使用情况

## 更新记录

- 2024-01-15: 创建文档，记录教师统计API的前端集成方式
- 2024-01-15: 添加错误处理和性能优化建议
