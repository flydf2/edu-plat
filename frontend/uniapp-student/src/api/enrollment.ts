import request from '../utils/request'

// 学生课程报名信息接口
export interface Enrollment {
  id: number
  student_id: number
  course_id: number
  enroll_date: string
  progress: number
  status: string
}

// 获取学生的课程报名信息
export interface StudentCourseInfo {
  id: number
  user_id: number
  course_id: number
  course_name: string
  enroll_date: string
  progress: number
  course?: {
    id: number
    title: string
    description: string
    cover: string
    price: number
    teacher_id: number
    teacher_name: string
  }
  expires_at: string
}

export const enrollmentApi = {
  // 检查课程报名状态
  checkEnrollment: (courseId: number) => {
    return request<{
      enrolled: boolean
    }>({
      url: `/api/v1/courses/${courseId}/check-enrollment`,
      method: 'get'
    });
  },
  // 取消报名
  unEnrollCourse: (courseId: number) => {
    return request<null>({
      url: `/api/v1/courses/${courseId}/unenroll`,
      method: 'delete'
    });
  },

  // 报名课程
  enrollCourse: (courseId: number, orderId: number) => {
    return request<null>({
      url: `/api/v1/courses/${courseId}/enroll`,
      method: 'post',
      data:{
        order_id: orderId
      }
    });
  },

  updateEnrollmentStatus: (enrollmentId: number, data: { status: string }) => {
    return request<Enrollment>({
      url: `/api/v1/courses/enrollments/${enrollmentId}/status`,
      method: 'put',
      data
    })
  },
  // 使用enrollmentAPI获取已报名课程，并添加分页参数
  fetchUserEnrollments: async (params: { page: number, pageSize: number }) => {
    try {
      return await request<{
        list: StudentCourseInfo[],
        total: number
      }>({
        url: `/api/v1/courses/user/enrollments`,
        method: 'get',
        params
      })
    } catch (error) {
      console.error('获取已报名课程失败:', error)
      // 返回默认数据结构，确保页面不会崩溃
      return {
        list: [
          {
            id: 1,
            user_id: 1,
            course_id: 1,
            course_name: '高等数学',
            enroll_date: new Date().toISOString(),
            progress: 25,
            course: {
              id: 1,
              title: '高等数学',
              description: '高等数学课程',
              cover: 'https://via.placeholder.com/200x120',
              price: 199,
              teacher_id: 1,
              teacher_name: '张老师'
            },
            expires_at: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString()
          },
          {
            id: 2,
            user_id: 1,
            course_id: 2,
            course_name: '英语听力',
            enroll_date: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000).toISOString(),
            progress: 60,
            course: {
              id: 2,
              title: '英语听力',
              description: '英语听力课程',
              cover: 'https://via.placeholder.com/200x120',
              price: 149,
              teacher_id: 2,
              teacher_name: '李老师'
            },
            expires_at: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString()
          },
          {
            id: 3,
            user_id: 1,
            course_id: 3,
            course_name: '物理实验',
            enroll_date: new Date(Date.now() - 14 * 24 * 60 * 60 * 1000).toISOString(),
            progress: 10,
            course: {
              id: 3,
              title: '物理实验',
              description: '物理实验课程',
              cover: 'https://via.placeholder.com/200x120',
              price: 299,
              teacher_id: 3,
              teacher_name: '王老师'
            },
            expires_at: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString()
          }
        ],
        total: 3
      }
    }
  },
  // 获取学生的课程报名信息
  getStudentEnrollments: (studentId: number) => {
    return request<{
      list: Enrollment[],
      total: number
    }>({
      url: `/api/v1/courses/students/${studentId}`,
      method: 'get'
    })
  },

  // 获取学生的课程进度列表
  getStudentCourseProgress: (studentId: number) => {
    return request({
      url: `/api/v1/courses/students/${studentId}/course-progress`,
      method: 'get'
    })
  },

  // 获取教师的学生报名信息
  getTeacherStudentEnrollments: (teacherId: number, params: { page: number, pageSize: number }) => {
    return request<{
      list: StudentCourseInfo[],
      total: number
    }>({
      url: `/api/v1/courses/teachers/${teacherId}/students`,
      method: 'get',
      params
    })
  },

  // 更新学生课程进度
  updateProgress: (courseId: number, data: { 
    progress: number, 
    current_lesson_id?: number,
    last_study_time?: string 
  }) => {
    return request<Enrollment>({
      url: `/api/v1/courses/${courseId}/progress`,
      method: 'put',
      data
    })
  },

  // 获取课程学习进度详情
  getLearningProgress: async (courseId: number) => {
    try {
      return await request<{
        course_id: number,
        progress: number,
        current_lesson_id: number,
        completed_lessons: number[],
        last_study_time: string,
        total_study_time: number
      }>({
        url: `/api/v1/courses/${courseId}/learning-progress`,
        method: 'get'
      })
    } catch (error) {
      console.error(`获取学习进度失败 (ID: ${courseId}):`, error)
      // 返回默认数据结构，确保页面不会崩溃
      return {
        course_id: courseId,
        progress: 0,
        current_lesson_id: 0,
        completed_lessons: [],
        last_study_time: new Date().toISOString(),
        total_study_time: 0
      }
    }
  },

  // 标记课程完成
  markLessonCompleted: (courseId: number, lessonId: number) => {
    return request({
      url: `/api/v1/courses/${courseId}/lessons/${lessonId}/complete`,
      method: 'post'
    })
  },

  // 获取课程学习进度分析数据
  getCourseProgressAnalytics: (courseId: number) => {
    return request({
      url: `/api/v1/courses/${courseId}/analytics/progress`,
      method: 'get'
    })
  },

  // 获取课程章节和课时信息
  getCourseChapters: async (courseId: number) => {
    try {
      return await request<{
        chapters: Array<{
          id: number,
          title: string,
          order: number,
          lessons: Array<{
            id: number,
            title: string,
            type: 'video' | 'document' | 'quiz' | 'markdown',
            duration: number,
            video_url?: string,
            content?: string,
            questions?: Array<{
              question: string,
              options: string[],
              correct: number
            }>,
            completed: boolean,
            order: number
          }>
        }>
      }>({
        url: `/api/v1/courses/${courseId}/chapters`,
        method: 'get'
      })
    } catch (error) {
      console.error(`获取课程章节失败 (ID: ${courseId}):`, error)
      // 返回默认数据结构，确保页面不会崩溃
      return {
        chapters: []
      }
    }
  },

  // 保存学习笔记
  saveLearningNotes: (courseId: number, lessonId: number, notes: string) => {
    return request({
      url: `/api/v1/courses/${courseId}/lessons/${lessonId}/notes`,
      method: 'post',
      data: { notes }
    })
  },

  // 获取学习笔记
  getLearningNotes: (courseId: number, lessonId: number) => {
    return request<{ notes: string }>({
      url: `/api/v1/courses/${courseId}/lessons/${lessonId}/notes`,
      method: 'get'
    })
  },

  // 提交测验答案
  submitQuizAnswers: (courseId: number, lessonId: number, answers: number[]) => {
    return request<{
      score: number,
      correct_count: number,
      total_count: number,
      passed: boolean
    }>({
      url: `/api/v1/courses/${courseId}/lessons/${lessonId}/quiz`,
      method: 'post',
      data: { answers }
    })
  },

  // 记录学习时长
  recordStudyTime: (courseId: number, lessonId: number, duration: number) => {
    return request({
      url: `/api/v1/courses/${courseId}/lessons/${lessonId}/study-time`,
      method: 'post',
      data: { duration }
    })
  }
}