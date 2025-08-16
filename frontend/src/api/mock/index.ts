// 模拟API统一管理
import interviewAPIMock from './interview-mock'
import locationAPIMock from './location-mock'
import transactionAPIMock from './transaction-mock'

// 导出模拟API实例
export {
  interviewAPIMock,
  locationAPIMock,
  transactionAPIMock
}

// 统一导出所有模拟API
export default {
  interview: interviewAPIMock,
  location: locationAPIMock,
  transaction: transactionAPIMock
}