import request from '../utils/request'

// 学生课程信息接口
export interface StudentCourseInfo {
  id: number
  user_id: number
  course_id: number
  course_name: string
  enroll_date: string
  progress: number
  status: string
}

// 报名管理相关API
export const enrollmentAPI = {
  // 获取教师的学生报名信息
  getTeacherStudentEnrollments: (teacherId: number, params: { page: number, pageSize: number }) => {
    return request({
      url: `/api/v1/courses/teachers/${teacherId}/students`,
      method: 'get',
      params
    })
  },

  // 获取学生的课程报名信息
  getStudentEnrollments: (params: { page: number, pageSize: number }) => {
    return request({
      url: '/api/v1/student/enrollments',
      method: 'get',
      params
    })
  },

  // 报名课程
  enrollCourse: (courseId: number) => {
    return request({
      url: `/api/v1/courses/${courseId}/enroll`,
      method: 'post'
    })
  },

  // 取消报名
  cancelEnrollment: (enrollmentId: number) => {
    return request({
      url: `/api/v1/enrollments/${enrollmentId}/cancel`,
      method: 'post'
    })
  },

  // 更新学习进度
  updateProgress: (enrollmentId: number, progress: number) => {
    return request({
      url: `/api/v1/enrollments/${enrollmentId}/progress`,
      method: 'put',
      data: { progress }
    })
  }
}
