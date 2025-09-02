// API 类型定义

// 统一的API响应格式
export interface ApiResponse<T = any> {
  success: boolean
  code: number
  message: string
  data: T
}

// 分页响应格式
export interface PageResponse<T = any> {
  list: T[]
  total: number
  pageNum: number
  pageSize: number
  totalPages: number
}

// 机构相关类型
export interface Institution {
  id?: number
  name: string
  shortName?: string
  type: string
  level: string
  phone: string
  email: string
  website?: string
  establishmentYear?: number
  scale: string
  status: string
  province: string
  city: string
  district: string
  street: string
  address: string
  longitude?: number
  latitude?: number
  description: string
  advantages?: string
  recruitmentScope?: string
  businessLicense: string
  legalPerson: string
  contactPersonPhone: string
  businessHours?: string
  coverImage: string
  logo?: string
  isHot?: boolean
  isRecommended?: boolean
  rating?: number
  sortWeight?: number
  courseCount?: number
  reviewCount?: number
  teacherCount?: number
  studentCount?: number
  createdAt?: string
  updatedAt?: string
  distance?: number
}

export interface InstitutionQueryParams {
  pageNum?: number
  pageSize?: number
  name?: string
  type?: string
  status?: string
  minRating?: number
  province?: string
  city?: string
  district?: string
  isHot?: boolean
  isRecommended?: boolean
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
}

export interface InstitutionStatistics {
  totalInstitutions: number
  activeInstitutions: number
  totalCourses: number
  totalStudents: number
  totalTeachers: number
  averageRating: number
}

// 课程相关类型
export interface Course {
  id?: number
  name: string
  institutionId: number
  description: string
  coverImage: string
  images?: string[]
  price: number
  originalPrice?: number
  subject: string
  type: string
  duration: number
  lessonHours: number
  difficulty: string
  teachingMethod: string
  location?: string
  startDate?: string
  endDate?: string
  schedule?: string
  maxStudents: number
  syllabus?: string
  materials?: string[]
  refundPolicy?: string
  discountRules?: string
  tags?: string[]
  status?: string
  sortWeight?: number
  createdAt?: string
  updatedAt?: string
  institutionName?: string
  totalHours?: number
  studentCount?: number
  teacherIds?: number[]
  rating?: number
  reviewCount?: number
  isHot?: boolean
  isRecommended?: boolean
}

export interface CourseQueryParams {
  pageNum?: number
  pageSize?: number
  name?: string
  institutionId?: number
  type?: string
  status?: string
  subject?: string
  minPrice?: number
  maxPrice?: number
  startDate?: string
  endDate?: string
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
}

export interface CourseStatistics {
  total: number
  published: number
  draft: number
  closed: number
  hot: number
  recommended?: number
  comingSoon?: number
}

// 课时相关类型
export interface Lesson {
  id?: number
  courseId: number
  name: string
  description: string
  content?: string
  duration: number
  lessonOrder: number
  videoUrl?: string
  materials?: string[]
  teachingMethod: string
  location?: string
  startTime?: string
  endTime?: string
  status: string
  isFree?: boolean
  previewUrl?: string
  sortWeight?: number
  createdAt?: string
  updatedAt?: string
  courseName?: string
  completionRate?: number
  studentCount?: number
  reviewCount?: number
}

export interface LessonQueryParams {
  pageNum?: number
  pageSize?: number
  courseId?: number
  name?: string
  status?: string
  isFree?: boolean
  startDate?: string
  endDate?: string
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
}

export interface LessonStatistics {
  total: number
  published: number
  draft: number
  completed: number
  active: number
}
