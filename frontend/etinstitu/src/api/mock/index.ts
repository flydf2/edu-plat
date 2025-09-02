// 模拟数据统一导出文件

// 机构相关模拟数据
export * from './institution'

// 课程相关模拟数据
export * from './course'

// 课时相关模拟数据
export * from './lesson'

// 通用模拟数据
export * from './common'

// 重命名导出，避免命名冲突
export { generateMockCourseReviews as generateMockCourseReviews } from './course'
export { generateMockReviews as generateMockInstitutionReviews } from './institution'
