import request from '../utils/request'

// 教师仪表板统计数据接口
export interface TeacherDashboardStats {
  total_students: number
  total_courses: number
  total_lessons: number
  total_revenue: number
  average_rating: number
}

// 最近学生接口
export interface RecentStudent {
  id: number
  name: string
  avatar?: string
  enrolled_date: string
  progress: number
}

// 即将到来的课程接口
export interface UpcomingClass {
  id: number
  course_id: number
  course_title: string
  student_id: number
  student_name: string
  start_time: string
  status: string
}

// 教师仪表板数据接口
export interface TeacherDashboardData {
  stats: TeacherDashboardStats
  recent_students: RecentStudent[]
  upcoming_classes: UpcomingClass[]
}

export const dashboardApi = {
  // 获取教师仪表板数据
  getTeacherDashboardData: () => {
    return request<TeacherDashboardData>('/api/v1/teacher/dashboard')
  }
}
