// 模拟API统一管理
import { interviewAPIMock } from './interview-mock'
import { locationAPIMock } from './location-mock'
import { transactionAPIMock } from './transaction-mock'
import { teacherTaskAPI } from './teacher-task-mock'
import { taskMarketAPI } from './task-market-mock'
import { teacherDetailAPI } from './teacher-detail-mock'
import { teacherListAPI } from './teacher-list-mock'
import { checkinAPI } from './checkin-mock'
import { orderAPI } from './order-mock'
import { requirementAPI } from './requirement-mock'
import systemAPIMock from './system-mock'
import { userAPIMock } from './user-mock'

// 导出模拟API实例
export {
  interviewAPIMock,
  locationAPIMock,
  transactionAPIMock,
  teacherTaskAPI,
  taskMarketAPI,
  teacherDetailAPI,
  orderAPI,
  requirementAPI,
  systemAPIMock,
  userAPIMock
}

// 统一导出所有模拟API
export default {
  interview: interviewAPIMock,
  location: locationAPIMock,
  transaction: transactionAPIMock,
  teacherTask: teacherTaskAPI,
  taskMarket: taskMarketAPI,
  teacherDetail: teacherDetailAPI,
  teacherList: teacherListAPI,
  checkin: checkinAPI,
  order: orderAPI,
  requirement: requirementAPI,
  system: systemAPIMock,
  user: userAPIMock
}