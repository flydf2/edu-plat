// 教师端子路由配置
const teacherRoutes = [
  // 教师认证
  {
    path: 'certification',
    name: 'TeacherCertification',
    component: () => import('../views/teacher/Certification.vue'),
    meta: {
      title: '教师认证',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  // 教师仪表板
  {
    path: 'dashboard',
    name: 'TeacherDashboard',
    component: () => import('../views/teacher/Dashboard.vue'),
    meta: { 
      title: '教师仪表板',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  
  // 课程管理
  {
    path: 'courses',
    name: 'TeacherCourseManagement',
    component: () => import('../views/teacher/CourseManage.vue'),
    meta: {
      title: '课程管理',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: 'courses/create',
    name: 'TeacherCreateCourse',
    component: () => import('../views/teacher/CreateCourse.vue'),
    meta: { 
      title: '创建课程',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: 'courses/:id/edit',
    name: 'TeacherEditCourse',
    component: () => import('../views/teacher/CreateCourse.vue'),
    meta: { 
      title: '编辑课程',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: 'courses/:id',
    name: 'TeacherCourseDetail',
    component: () => import('../views/teacher/CourseDetail.vue'),
    meta: { 
      title: '课程详情',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: 'courses/:id/content',
    name: 'TeacherCourseContent',
    component: () => import('../views/teacher/CourseContent.vue'),
    meta: { 
      title: '课程内容管理',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: 'courses/new/content',
    name: 'TeacherCreateCourseContent',
    component: () => import('../views/teacher/CourseContent.vue'),
    meta: { 
      title: '创建课程内容',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  
  // 收藏管理
  {
    path: 'collects',
    name: 'TeacherCollects',
    component: () => import('../views/collect/CollectList.vue'),
    meta: {
      title: '我的收藏',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  // 我的点赞
  {
    path: 'likes',
    name: 'TeacherLikeList',
    component: () => import('../views/like/LikeList.vue'),
    meta: {
      title: '我的点赞',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  // 通知管理
  {
    path: 'notifications',
    name: 'TeacherNotifications',
    component: () => import('../views/notice/NotificationList.vue'),
    meta: {
      title: '我的通知',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: 'notifications/:id',
    name: 'TeacherNotificationDetail',
    component: () => import('../views/notice/NotificationDetail.vue'),
    meta: {
      title: '通知详情',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  // 学生管理
  {
    path: 'students',
    name: 'TeacherStudentManagement',
    component: () => import('../views/teacher/StudentManagement.vue'),
    meta: {
      title: '学生管理',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: 'students/:id',
    name: 'TeacherStudentDetail',
    component: () => import('../views/teacher/StudentDetail.vue'),
    meta: { 
      title: '学生详情',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  
  // 个人资料
  {
    path: 'profile',
    name: 'TeacherProfile',
    component: () => import('../views/teacher/ProfileSetup.vue'),
    meta: {
      title: '个人资料',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  
  // 收入统计
  {
    path: 'earnings',
    name: 'TeacherEarnings',
    component: () => import('../views/teacher/Earnings.vue'),
    meta: { 
      title: '收入统计',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  
  // 课程分析
  {
    path: 'analytics',
    name: 'TeacherAnalytics',
    component: () => import('../views/teacher/Analytics.vue'),
    meta: { 
      title: '课程分析',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  
  // 消息中心
  {
    path: 'messages',
    name: 'TeacherMessages',
    component: () => import('../views/teacher/Messages.vue'),
    meta: { 
      title: '消息中心',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  // 日程提醒
  {
    path: 'reminder',
    name: 'TeacherReminder',
    component: () => import('../views/reminder/Reminder.vue'),
    meta: { 
      title: '日程提醒',
      requiresAuth: true,
      role: 'teacher'
    }
  }
]

export default teacherRoutes