// 面试API - 支持模拟数据
import { interviewAPI } from './interview'
import { interviewAPIMock } from './mock/interview-mock'

// 通过环境变量控制是否使用模拟数据
const USE_MOCK = import.meta.env.VITE_USE_MOCK === 'true'

// 根据环境变量选择使用真实API还是模拟API
export const interviewAPIWrapper = USE_MOCK ? interviewAPIMock : interviewAPI

// 重新导出所有接口
export default interviewAPIWrapper