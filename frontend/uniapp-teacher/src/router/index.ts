import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      redirect: '/login'
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('../views/auth/Login.vue')
    },
    {
      path: '/register',
      name: 'register',
      component: () => import('../views/auth/Register.vue')
    },
    {
      path: '/teacher',
      name: 'teacher',
      redirect: '/teacher/dashboard',
      children: [
        {
          path: 'dashboard',
          name: 'dashboard',
          component: () => import('../views/teacher/Dashboard.vue')
        },
        {
          path: 'workflow',
          name: 'workflow',
          component: () => import('../views/work/TeacherWorkFlow.vue')
        },
        {
          path: 'tasks',
          name: 'tasks',
          component: () => import('../views/task/teacher/TaskManagement.vue')
        },
        {
          path: 'tasks/create',
          name: 'createTask',
          component: () => import('../views/task/teacher/CreateTask.vue')
        },
        {
          path: 'tasks/:id',
          name: 'taskDetail',
          component: () => import('../views/task/teacher/TaskDetail.vue')
        },
        {
          path: 'orders',
          name: 'orders',
          component: () => import('../views/order/OrderList.vue')
        },
        {
          path: 'orders/:id',
          name: 'orderDetail',
          component: () => import('../views/order/OrderDetail.vue')
        },
        {
          path: 'applications',
          name: 'applications',
          component: () => import('../views/application/ApplicationList.vue')
        },
        {
          path: 'applications/:id',
          name: 'applicationDetail',
          component: () => import('../views/application/ApplicationDetail.vue')
        },
        {
          path: 'interviews',
          name: 'interviews',
          component: () => import('../views/interview/InterviewList.vue')
        },
        {
          path: 'interviews/create',
          name: 'createInterview',
          component: () => import('../views/interview/CreateInterview.vue')
        },
        {
          path: 'interviews/:id',
          name: 'interviewDetail',
          component: () => import('../views/interview/InterviewDetail.vue')
        },
        {
          path: 'students',
          name: 'students',
          component: () => import('../views/student/StudentList.vue')
        },
        {
          path: 'students/:id',
          name: 'studentDetail',
          component: () => import('../views/student/StudentDetail.vue')
        },
        {
          path: 'teacher-students',
          name: 'teacherStudents',
          component: () => import('../views/student/TeacherStudents.vue')
        },
        {
          path: 'courses',
          name: 'courses',
          component: () => import('../views/course/CourseManagement.vue')
        },
        {
          path: 'courses/create',
          name: 'createCourse',
          component: () => import('../views/course/CreateCourse.vue')
        },
        {
          path: 'courses/:id',
          name: 'courseDetail',
          component: () => import('../views/course/CourseDetail.vue')
        },
        {
          path: 'courses/:id/edit',
          name: 'editCourse',
          component: () => import('../views/course/CreateCourse.vue')
        },
        {
          path: 'courses/:id/content',
          name: 'courseContent',
          component: () => import('../views/course/CourseContent.vue')
        },
        {
          path: 'analytics/courses',
          name: 'courseAnalytics',
          component: () => import('../views/analytics/CourseAnalytics.vue')
        },
        {
          path: 'analytics/income',
          name: 'incomeStatistics',
          component: () => import('../views/analytics/IncomeStatistics.vue')
        },
        {
          path: 'profile',
          name: 'profile',
          component: () => import('../views/profile/Profile.vue')
        },
        {
          path: 'profile/settings',
          name: 'profileSettings',
          component: () => import('../views/profile/Settings.vue')
        },
        {
          path: 'profile/certification',
          name: 'certification',
          component: () => import('../views/profile/Certification.vue')
        },
        {
          path: 'messages',
          name: 'messages',
          component: () => import('../views/message/MessageCenter.vue')
        },
        {
          path: 'notifications',
          name: 'notifications',
          component: () => import('../views/message/NotificationManagement.vue')
        },

        {
          path: 'schedule',
          name: 'schedule',
          component: () => import('../views/schedule/ScheduleManagement.vue')
        },
        // ==================== 社交互动 ====================
        // 我的收藏
        {
          path: 'collects',
          name: 'collects',
          component: () => import('../views/collect/CollectList.vue')
        },
        // 我的点赞
        {
          path: 'likes',
          name: 'likes',
          component: () => import('../views/like/LikeList.vue')
        },
        // 我的关注
        {
          path: 'follows',
          name: 'follows',
          component: () => import('../views/social/FollowList.vue')
        },
        // 黑名单管理
        {
          path: 'blocks',
          name: 'blocks',
          component: () => import('../views/social/BlockList.vue')
        }
      ]
    }
  ]
})

export default router