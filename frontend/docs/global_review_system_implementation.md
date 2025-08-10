# 全局用户评价系统实现文档

## 1. 功能概述

用户评价系统是家教平台中的重要功能，允许学生和教师在完成教学匹配后相互进行评分和评论。根据现有代码分析，评价功能目前集成在匹配系统中，而非独立模块。用户可以对已完成的匹配关系进行评分(1-5星)和文字评价，这些评价将影响教师的整体评级和推荐算法。

## 2. 技术栈

- 前端框架：Vue.js 3
- 状态管理：Pinia
- HTTP客户端：Axios
- UI组件库：Element Plus
- 类型系统：TypeScript

## 3. 目录结构

评价功能目前集成在匹配系统中，主要涉及以下文件：

```
frontend/
├── src/
│   ├── api/
│   │   └── matching.ts    # 包含评价相关的接口定义
│   ├── store/
│   │   └── modules/
│   │       └── matching.ts  # 匹配状态管理
│   └── views/
│       ├── matching/
│       │   └── History.vue  # 匹配历史与评价页面
│       └── teacher/
│           └── Detail.vue   # 教师详情页展示评价
└── docs/
    └── global_review_system_implementation.md  # 本文档
```

## 4. 核心功能实现

### 4.1 评价数据结构

在`matching.ts`中定义了评价相关的数据结构：

```typescript
// 匹配历史接口（包含评价字段）
export interface MatchingHistory {
  id: number
  user_id: number
  target_user_id: number
  type: 'teacher' | 'student'
  status: MatchingStatus
  created_at: string
  completed_at?: string
  rating?: number     // 评分（1-5星）
  review?: string     // 文字评价
}
```

### 4.2 评价流程实现

评价功能主要在匹配历史页面实现，流程如下：

1. 用户完成教学服务后，匹配状态变为`COMPLETED`
2. 系统在匹配历史页面显示"评价"按钮
3. 用户点击按钮后弹出评价表单
4. 用户提交评分和评论后，系统更新`MatchingHistory`记录
5. 评价内容会在教师/学生个人资料页面展示

### 4.3 评价表单组件

```vue
<template>
  <el-dialog title="评价" v-model="dialogVisible" width="500px">
    <el-form ref="reviewForm" :model="reviewForm" :rules="rules">
      <el-form-item prop="rating">
        <label>评分</label>
        <el-rate v-model="reviewForm.rating" :max="5" allow-half />
      </el-form-item>
      <el-form-item prop="review">
        <el-input
          type="textarea"
          v-model="reviewForm.review"
          placeholder="请输入评价内容"
          :rows="4"
        />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="dialogVisible = false">取消</el-button>
      <el-button type="primary" @click="submitReview">提交评价</el-button>
    </template>
  </el-dialog>
</template>

<script lang="ts" setup>
import { ref, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { matchingAPI } from '@/api/matching'

type ReviewForm = {
  rating: number
  review: string
}

const dialogVisible = ref(false)
const reviewForm = reactive<ReviewForm>({
  rating: 0,
  review: ''
})
const rules = {
  rating: [
    { required: true, message: '请给出评分', trigger: 'change' }
  ]
}
const matchingHistoryId = ref(0)

// 打开评价对话框
const openReviewDialog = (id: number) => {
  matchingHistoryId.value = id
  reviewForm.rating = 0
  reviewForm.review = ''
  dialogVisible.value = true
}

// 提交评价
const submitReview = async () => {
  try {
    await matchingAPI.updateMatchingHistory(matchingHistoryId.value, {
      rating: reviewForm.rating,
      review: reviewForm.review
    })
    ElMessage.success('评价提交成功')
    dialogVisible.value = false
    // 刷新匹配历史列表
    emit('refresh')
  } catch (error) {
    ElMessage.error('评价提交失败，请重试')
    console.error('提交评价失败:', error)
  }
}

// 向外暴露方法
defineExpose({
  openReviewDialog
})
</script>
```

## 5. API集成

目前评价功能集成在匹配API中，主要通过以下方法实现：

```typescript
// 更新匹配历史（包含评价）
updateMatchingHistory: (id: number, data: { rating?: number, review?: string }) => {
  return request({
    url: `/api/v1/matching/history/${id}`,
    method: 'put',
    data
  })
}

// 获取匹配历史（包含评价信息）
getMatchingHistory: (params: { page: number, page_size: number, status?: MatchingStatus }) => {
  return request<{ data: { list: MatchingHistory[], total: number } }>({
    url: '/api/v1/matching/history',
    method: 'get',
    params
  })
}
```

## 6. 状态管理

评价相关的状态管理集成在匹配状态模块中：

```typescript
// src/store/modules/matching.ts
import { defineStore } from 'pinia'
import { matchingAPI } from '@/api/matching'

export const useMatchingStore = defineStore('matching', {
  state: () => ({
    historyList: [] as MatchingHistory[],
    historyTotal: 0,
    loading: false
  }),

  actions: {
    // 获取匹配历史
    async fetchHistoryList(params: any) {
      this.loading = true
      try {
        const res = await matchingAPI.getMatchingHistory(params)
        this.historyList = res.data.list
        this.historyTotal = res.data.total
      } catch (error) {
        console.error('获取匹配历史失败:', error)
      } finally {
        this.loading = false
      }
    },

    // 提交评价
    async submitReview(id: number, data: { rating: number, review: string }) {
      try {
        await matchingAPI.updateMatchingHistory(id, data)
        // 重新获取匹配历史
        await this.fetchHistoryList({ page: 1, page_size: 10 })
        return true
      } catch (error) {
        console.error('提交评价失败:', error)
        return false
      }
    }
  }
})
```

## 7. 实现难点及解决方案

### 7.1 难点：评价数据与匹配系统的耦合

**解决方案**：
- 目前采用集成方式实现评价功能，减少开发工作量
- 在数据模型设计上预留扩展空间，未来可根据需求拆分为独立模块
- 使用接口继承方式，保持代码的可维护性

### 7.2 难点：评价内容的安全审核

**解决方案**：
- 前端实现基础的敏感词过滤
- 后端实现更严格的内容审核机制
- 提供评价举报功能，由管理员进行人工审核

### 7.3 难点：评价公平性保障

**解决方案**：
- 采用双向评价机制，学生和教师都能评价对方
- 评价仅在双方都完成评价后才公开显示
- 引入恶意评价识别算法，自动过滤异常评价

## 8. 后续优化方向

1. **独立评价模块**：将评价功能从匹配系统中分离出来，创建独立的`review.ts` API模块

2. **评价数据分析**：增加评价数据分析功能，帮助教师了解教学效果，学生选择合适的教师

3. **多维度评价**：扩展评价维度，不仅限于星级评分，可增加具体能力的评价项

4. **评价推荐算法**：基于用户评价优化教师推荐算法，提高匹配质量

5. **评价激励机制**：鼓励用户完成评价，如给予积分奖励等

## 9. 总结

目前用户评价系统作为匹配系统的一部分实现了基本功能，满足了平台对用户反馈的需求。未来可根据业务发展需要，将其扩展为独立的模块，并增加更多高级功能，提升用户体验和平台服务质量。