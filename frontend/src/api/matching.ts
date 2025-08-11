import request from '@/utils/request'
import type { AxiosResponse } from 'axios'

// 匹配状态枚举
export enum MatchingStatus {
  PENDING = 'pending',
  ACCEPTED = 'accepted',
  REJECTED = 'rejected',
  COMPLETED = 'completed',
  CANCELLED = 'cancelled'
}

// 匹配偏好接口
export interface MatchingPreferences {
  subject?: string[]
  level?: string[]
  price_range?: [number, number]
  teaching_style?: string[]
  availability?: string[]
  location?: string
  distance?: number
}

// 教师匹配项接口
export interface TeacherMatchItem {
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

// 学生匹配项接口
export interface StudentMatchItem {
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

// 匹配请求接口
export interface MatchingRequest {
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

// 匹配历史接口
export interface MatchingHistory {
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

export const matchingAPI = {
  // 设置匹配偏好
  setMatchingPreferences: (data: MatchingPreferences) => {
    return request({
      url: '/api/v1/matching/preferences',
      method: 'post',
      data
    })
  },

  // 获取推荐教师
  getRecommendedTeachers: (params: { page: number, page_size: number }) => {
    return request<{ list: TeacherMatchItem[], total: number }>({
      url: '/api/v1/matching/teachers',
      method: 'get',
      params
    })
  },

  // 获取推荐学生
  getRecommendedStudents: (params: { page: number, page_size: number }) => {
    return request<{ list: StudentMatchItem[], total: number }>({
      url: '/api/v1/matching/students',
      method: 'get',
      params
    })
  },

  // 发起匹配请求
  sendMatchingRequest: (data: { target_user_id: number, type: 'teacher' | 'student', message?: string }) => {
    return request<MatchingRequest>({
      url: '/api/v1/matching/request',
      method: 'post',
      data
    })
  },

  // 响应匹配请求
  respondToMatchingRequest: (id: number, data: { status: MatchingStatus, message?: string }) => {
    return request({
      url: `/api/v1/matching/request/${id}`,
      method: 'put',
      data
    })
  },

  // 获取匹配历史
  getMatchingHistory: (params: { page: number, page_size: number, status?: MatchingStatus }) => {
    return request<{ list: MatchingHistory[], total: number }>({
      url: '/api/v1/matching/history',
      method: 'get',
      params
    })
  }
}