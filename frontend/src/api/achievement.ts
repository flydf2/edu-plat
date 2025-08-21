import request from '@/utils/request'

// 成就类型枚举
export enum AchievementType {
  TASK = 'task',           // 任务成就
  COURSE = 'course',       // 课程成就
  STUDENT = 'student',     // 学生评价成就
  SYSTEM = 'system'        // 系统成就
}

// 成就状态枚举
export enum AchievementStatus {
  LOCKED = 'locked',       // 未解锁
  IN_PROGRESS = 'in_progress', // 进行中
  COMPLETED = 'completed'  // 已完成
}

// 成就接口
export interface Achievement {
  id: number
  title: string
  description: string
  icon: string
  type: AchievementType
  requirements: string
  progress: number
  status: AchievementStatus
  completed: boolean
  completed_at?: string
  rewards: string
  related_tasks?: number[]
  created_at: string
  updated_at: string
}

// 用户成就接口
export interface UserAchievement extends Achievement {
  user_id: number
  unlocked_at?: string
  progress_details?: {
    current: number
    target: number
    unit: string
  }
}

// 成就分类接口
export interface AchievementCategory {
  id: number
  name: string
  description: string
  icon: string
  achievements: Achievement[]
}

// 创建成就参数接口
export interface CreateAchievementParams {
  title: string
  description: string
  icon: string
  type: AchievementType
  requirements: string
  rewards: string
  related_tasks?: number[]
}

// 更新成就参数接口
export interface UpdateAchievementParams {
  title?: string
  description?: string
  icon?: string
  type?: AchievementType
  requirements?: string
  rewards?: string
  related_tasks?: number[]
}

// 成就进度更新参数接口
export interface UpdateProgressParams {
  achievement_id: number
  progress: number
  details?: {
    current: number
    target: number
    unit: string
  }
}

// 成就API
export const achievementAPI = {
  // 获取所有成就列表
  getAllAchievements: (params: {
    page: number
    pageSize: number
    type?: AchievementType
    status?: AchievementStatus
  }) => {
    return request<{ list: Achievement[], total: number }>({
      url: '/api/v1/achievements',
      method: 'get',
      params
    })
  },

  // 获取用户成就列表
  getUserAchievements: (userId: number, params: {
    page: number
    pageSize: number
    type?: AchievementType
    status?: AchievementStatus
  }) => {
    return request<{ list: UserAchievement[], total: number }>({
      url: `/api/v1/users/${userId}/achievements`,
      method: 'get',
      params
    })
  },

  // 获取成就详情
  getAchievementDetail: (id: number) => {
    return request<Achievement>({
      url: `/api/v1/achievements/${id}`,
      method: 'get'
    })
  },

  // 获取用户成就详情
  getUserAchievementDetail: (userId: number, achievementId: number) => {
    return request<UserAchievement>({
      url: `/api/v1/users/${userId}/achievements/${achievementId}`,
      method: 'get'
    })
  },

  // 创建成就（管理员）
  createAchievement: (data: CreateAchievementParams) => {
    return request<Achievement>({
      url: '/api/v1/achievements',
      method: 'post',
      data
    })
  },

  // 更新成就（管理员）
  updateAchievement: (id: number, data: UpdateAchievementParams) => {
    return request<Achievement>({
      url: `/api/v1/achievements/${id}`,
      method: 'put',
      data
    })
  },

  // 删除成就（管理员）
  deleteAchievement: (id: number) => {
    return request<{ success: boolean; message: string }>({
      url: `/api/v1/achievements/${id}`,
      method: 'delete'
    })
  },

  // 更新成就进度
  updateProgress: (data: UpdateProgressParams) => {
    return request<{ success: boolean; message: string }>({
      url: '/api/v1/achievements/progress',
      method: 'post',
      data
    })
  },

  // 批量更新成就进度
  batchUpdateProgress: (data: UpdateProgressParams[]) => {
    return request<{ success: boolean; message: string }>({
      url: '/api/v1/achievements/progress/batch',
      method: 'post',
      data
    })
  },

  // 解锁成就
  unlockAchievement: (userId: number, achievementId: number) => {
    return request<{ success: boolean; message: string }>({
      url: `/api/v1/users/${userId}/achievements/${achievementId}/unlock`,
      method: 'post'
    })
  },

  // 完成成就
  completeAchievement: (userId: number, achievementId: number) => {
    return request<{ success: boolean; message: string }>({
      url: `/api/v1/users/${userId}/achievements/${achievementId}/complete`,
      method: 'post'
    })
  },

  // 获取成就分类
  getAchievementCategories: () => {
    return request<AchievementCategory[]>({
      url: '/api/v1/achievements/categories',
      method: 'get'
    })
  },

  // 获取用户成就统计
  getUserAchievementStats: (userId: number) => {
    return request<{
      total: number
      completed: number
      in_progress: number
      locked: number
      completion_rate: number
      recent_completed: number
      total_rewards: string
    }>({
      url: `/api/v1/users/${userId}/achievements/stats`,
      method: 'get'
    })
  },

  // 获取成就排行榜
  getAchievementLeaderboard: (params: {
    page: number
    pageSize: number
    type?: AchievementType
    period?: 'daily' | 'weekly' | 'monthly' | 'all_time'
  }) => {
    return request<{
      list: {
        user_id: number
        username: string
        avatar_url?: string
        achievement_count: number
        total_score: number
        rank: number
      }[]
      total: number
    }>({
      url: '/api/v1/achievements/leaderboard',
      method: 'get',
      params
    })
  },

  // 分享成就
  shareAchievement: (userId: number, achievementId: number, platform: string) => {
    return request<{ share_url: string; success: boolean }>({
      url: `/api/v1/users/${userId}/achievements/${achievementId}/share`,
      method: 'post',
      data: { platform }
    })
  },

  // 导出用户成就
  exportUserAchievements: (userId: number, params: {
    format: 'excel' | 'pdf' | 'csv'
    type?: AchievementType
    status?: AchievementStatus
    start_date?: string
    end_date?: string
  }) => {
    return request<{ download_url: string }>({
      url: `/api/v1/users/${userId}/achievements/export`,
      method: 'post',
      data: params
    })
  },

  // 检查成就完成条件
  checkAchievementConditions: (userId: number, achievementId: number) => {
    return request<{
      can_complete: boolean
      current_progress: number
      target_progress: number
      missing_conditions: string[]
    }>({
      url: `/api/v1/users/${userId}/achievements/${achievementId}/check`,
      method: 'get'
    })
  },

  // 获取推荐成就
  getRecommendedAchievements: (userId: number, limit: number = 5) => {
    return request<Achievement[]>({
      url: `/api/v1/users/${userId}/achievements/recommended`,
      method: 'get',
      params: { limit }
    })
  }
}
