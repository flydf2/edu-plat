// 申请API - 支持模拟数据
import { applicationAPI } from './application'
import { teacherTaskAPI } from './mock/teacher-task-mock'

// 通过环境变量控制是否使用模拟数据
const USE_MOCK = import.meta.env.VITE_USE_MOCK === 'true'

// 模拟延迟函数
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

// 模拟的contactApplicant方法
const mockContactApplicant = async (applicationId: number, params: { message: string, contact_type: string }) => {
  await delay(300)
  console.log('联系申请人', applicationId, params)
  // 在实际场景中，这里可能会发送通知或存储联系记录
  return { success: true, message: '联系信息已发送' }
}

// 根据环境变量选择使用真实API还是模拟API
export const applicationAPIWrapper = USE_MOCK ? {
  getTaskApplications: teacherTaskAPI.getApplications,
  handleApplication: teacherTaskAPI.handleApplication,
  contactApplicant: mockContactApplicant
} : applicationAPI

export default applicationAPIWrapper