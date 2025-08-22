# 收藏API集成更新记录

## 更新概述
将 `common/CourseDetail.vue` 页面的收藏功能从 `userAPI` 迁移到专门的 `collect.ts` API接口，使用 `contentType` 为 `course` 的收藏服务。

## 主要更新内容

### 1. API接口迁移

#### 1.1 从userAPI迁移到collectAPI
- **移除的方法**：
  - `userAPI.addToFavorite(courseId: number)`
  - `userAPI.removeFromFavorite(courseId: number)`
  - `userAPI.checkFavoriteStatus(courseId: number)`

- **新增的方法**：
  - `createCollect(data: CreateCollectRequest)` - 创建收藏
  - `deleteCollect(contentId: number, contentType: string)` - 删除收藏
  - `checkCollectStatus(contentId: number, contentType: string)` - 检查收藏状态
  - `getCollectCount(contentType?: string)` - 获取收藏数量

#### 1.2 参数结构调整
```typescript
// 旧方式
await userAPI.addToFavorite(courseId)

// 新方式
await createCollect({
  content_id: courseId,
  content_type: 'course'
})
```

### 2. 类型定义更新

#### 2.1 收藏状态接口
```typescript
interface FavoriteStatus {
  isFavorite: boolean
  favoriteCount: number
}
```

#### 2.2 API响应类型
```typescript
interface CheckCollectStatusResponse {
  code: number
  message: string
  data: {
    is_collected: boolean
    collect_count?: number
  }
}

interface GetCollectCountResponse {
  code: number
  message: string
  data: {
    count: number
  }
}
```

### 3. 功能实现更新

#### 3.1 添加收藏
```typescript
const addToFavorite = async () => {
  try {
    const courseId = Number(route.params.id)
    await createCollect({
      content_id: courseId,
      content_type: 'course'
    })
    ElMessage.success('收藏成功！')
    // 更新收藏状态
    favoriteStatus.value.isFavorite = true
    favoriteStatus.value.favoriteCount += 1
  } catch (error) {
    console.error('添加收藏失败:', error)
    ElMessage.error('添加收藏失败，请重试')
  }
}
```

#### 3.2 取消收藏
```typescript
const removeFromFavorite = async () => {
  try {
    const courseId = Number(route.params.id)
    await deleteCollect(courseId, 'course')
    ElMessage.success('取消收藏成功！')
    // 更新收藏状态
    favoriteStatus.value.isFavorite = false
    favoriteStatus.value.favoriteCount = Math.max(0, favoriteStatus.value.favoriteCount - 1)
  } catch (error) {
    console.error('取消收藏失败:', error)
    ElMessage.error('取消收藏失败，请重试')
  }
}
```

#### 3.3 检查收藏状态
```typescript
const checkFavoriteStatus = async (courseId: number) => {
  try {
    const response = await checkCollectStatus(courseId, 'course')
    
    // 使用类型断言安全访问响应数据
    const responseData = response.data as any
    
    if (responseData && typeof responseData.is_collected === 'boolean') {
      favoriteStatus.value.isFavorite = responseData.is_collected
    } else {
      console.warn('收藏状态响应数据格式异常:', responseData)
      favoriteStatus.value.isFavorite = false
    }
    
    // 尝试从状态响应中获取收藏数量，如果没有则单独获取
    if (responseData && typeof responseData.collect_count === 'number') {
      favoriteStatus.value.favoriteCount = responseData.collect_count
    } else {
      // 获取收藏数量
      try {
        const countResponse = await getCollectCount('course')
        const countData = countResponse.data as any
        
        if (countData && typeof countData.count === 'number') {
          favoriteStatus.value.favoriteCount = countData.count
        } else {
          console.warn('收藏数量响应数据格式异常:', countData)
          favoriteStatus.value.favoriteCount = 0
        }
      } catch (countError) {
        console.error('获取收藏数量失败:', countError)
        favoriteStatus.value.favoriteCount = 0
      }
    }
  } catch (error) {
    console.error('检查收藏状态失败:', error)
    favoriteStatus.value.isFavorite = false
    favoriteStatus.value.favoriteCount = 0
  }
}
```

### 4. 错误处理改进

#### 4.1 类型安全处理
- 使用类型断言 `as any` 来安全访问响应数据
- 添加数据类型检查，确保响应数据格式正确
- 提供默认值，避免类型错误导致的运行时问题

#### 4.2 分级错误处理
- **主要功能错误**：显示给用户，影响核心功能
- **次要功能错误**：静默处理，不影响主要体验
- **数据格式异常**：记录警告日志，使用默认值

### 5. 性能优化

#### 5.1 智能数据获取
- 优先从状态响应中获取收藏数量
- 只在必要时调用单独的收藏数量API
- 减少不必要的API调用

#### 5.2 错误恢复
- 收藏状态检查失败时使用默认值
- 收藏数量获取失败时不影响状态检查
- 确保功能的健壮性

## 技术实现细节

### 6.1 导入更新
```typescript
// 导入收藏API
import { createCollect, deleteCollect, checkCollectStatus, getCollectCount } from '@/api/collect'
```

### 6.2 类型断言使用
```typescript
// 安全访问响应数据
const responseData = response.data as any

// 类型检查
if (responseData && typeof responseData.is_collected === 'boolean') {
  // 使用数据
}
```

### 6.3 错误边界处理
```typescript
try {
  // 主要操作
} catch (error) {
  console.error('操作失败:', error)
  // 使用默认值
  favoriteStatus.value.isFavorite = false
  favoriteStatus.value.favoriteCount = 0
}
```

## 测试要点

### 7.1 功能测试
- [ ] 添加收藏功能正常
- [ ] 取消收藏功能正常
- [ ] 收藏状态检查正常
- [ ] 收藏数量显示正确
- [ ] 收藏状态切换正常

### 7.2 错误处理测试
- [ ] API调用失败时的错误处理
- [ ] 响应数据格式异常时的处理
- [ ] 网络错误时的降级处理
- [ ] 类型错误的防护

### 7.3 性能测试
- [ ] 收藏状态检查响应时间
- [ ] 收藏数量获取效率
- [ ] 错误情况下的性能表现

## 总结

通过这次收藏API集成更新，`common/CourseDetail.vue` 页面的收藏功能得到了以下改进：

1. **API标准化**：使用专门的收藏服务API，符合微服务架构设计
2. **类型安全**：完善了类型定义，提高了代码的健壮性
3. **错误处理**：改进了错误处理策略，提供了更好的用户体验
4. **性能优化**：智能数据获取，减少了不必要的API调用
5. **维护性提升**：代码结构更清晰，易于维护和扩展

这次更新使得收藏功能更加稳定和可靠，同时保持了良好的用户体验和代码质量。
