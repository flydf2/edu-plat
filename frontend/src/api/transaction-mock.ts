// 交易API - 支持模拟数据
import { transactionAPI } from './transaction'
import { transactionAPIMock } from './mock/transaction-mock'

// 通过环境变量控制是否使用模拟数据
const USE_MOCK = import.meta.env.VITE_USE_MOCK === 'true'

// 根据环境变量选择使用真实API还是模拟API
export const transactionAPIWrapper = USE_MOCK ? transactionAPIMock : transactionAPI

// 重新导出所有接口
export default transactionAPIWrapper