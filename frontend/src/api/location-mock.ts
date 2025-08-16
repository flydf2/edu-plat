// 位置API - 支持模拟数据
import { locationAPI } from './location'
import locationAPIMock from './mock/location-mock'

// 通过环境变量控制是否使用模拟数据
const USE_MOCK = import.meta.env.VITE_USE_MOCK === 'true'

// 根据环境变量选择使用真实API还是模拟API
export const locationAPIWrapper = USE_MOCK ? locationAPIMock : locationAPI

// 重新导出所有接口
export default locationAPIWrapper