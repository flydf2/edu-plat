// 教师端子路由配置
const teacherRoutes = [
  // 申请管理页面
  {
    path: 'applications',
    name: 'ApplicationManagement',
    component: () => import('../views/teacher/Applications.vue'),
    meta: {
      title: '申请管理',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 发布教学任务
  {
    path: 'tasks/create',
    name: 'TeacherCreateTask',
    component: () => import('../views/teacher/CreateTask.vue'),
    meta: {
      title: '发布教学任务',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 编辑教学任务
  {
    path: 'tasks/:id/edit',
    name: 'TeacherEditTask',
    component: () => import('../views/teacher/CreateTask.vue'),
    meta: {
      title: '编辑教学任务',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 我的教学任务
  {
    path: 'tasks',
    name: 'TeacherTaskManagement',
    component: () => import('../views/teacher/TaskManagement.vue'),
    meta: {
      title: '我的教学任务',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 教学任务详情
  {
    path: 'tasks/:id',
    name: 'TeacherTaskDetail',
    component: () => import('../views/teacher/TaskDetail.vue'),
    meta: {
      title: '教学任务详情',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 接单管理页面
  {
    path: 'orders',
    name: 'TeacherOrders',
    component: () => import('../views/teacher/Orders.vue'),
    meta: {
      title: '接单管理',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 接单管理详情
  {
    path: 'orders/:id',
    name: 'TeacherOrdersDetail',
    component: () => import('../views/teacher/OrdersDetail.vue'),
    meta: {
      title: '接单管理详情',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 交易管理页面
  {
    path: 'transactions',
    name: 'TeacherTransactions',
    component: () => import('../views/teacher/Transactions.vue'),
    meta: {
      title: '教学交易',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 面试管理页面
  {
    path: 'interviews',
    name: 'TeacherInterviews',
    component: () => import('../views/teacher/Interviews.vue'),
    meta: {
      title: '面试安排',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 课程结束确认
  {
    path: 'complete/:transactionId',
    name: 'TeacherCompleteTransaction',
    component: () => import('../views/teacher/CompleteCourse.vue'),
    meta: {
      title: '课程结束确认',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 教师认证
  {
    path: 'certification',
    name: 'TeacherCertification',
    component: () => import('../views/teacher/Certification.vue'),
    meta: {
      title: '教师认证',
      requiresAuth: true,
      roles: ['teacher']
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
      roles: ['teacher']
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
      roles: ['teacher']
    }
  },
  {
    path: 'courses/create',
    name: 'TeacherCreateCourse',
    component: () => import('../views/teacher/CreateCourse.vue'),
    meta: {
      title: '创建课程',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  {
    path: 'courses/:id/edit',
    name: 'TeacherEditCourse',
    component: () => import('../views/teacher/CreateCourse.vue'),
    meta: {
      title: '编辑课程',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  {
    path: 'courses/:id',
    name: 'TeacherCourseDetail',
    component: () => import('../views/teacher/CourseDetail.vue'),
    meta: {
      title: '课程详情',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  {
    path: 'courses/:id/content',
    name: 'TeacherCourseContent',
    component: () => import('../views/teacher/CourseContent.vue'),
    meta: {
      title: '课程内容管理',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  {
    path: 'courses/new/content',
    name: 'TeacherCreateCourseContent',
    component: () => import('../views/teacher/CourseContent.vue'),
    meta: {
      title: '创建课程内容',
      requiresAuth: true,
      roles: ['teacher']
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
      roles: ['teacher']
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
      roles: ['teacher']
    }
  },
  // 关系管理
  {
    path: 'relations',
    name: 'TeacherRelations',
    meta: {
      title: '关系管理',
      requiresAuth: true,
      roles: ['teacher']
    },
    children: [
      {
        path: 'follows',
        name: 'TeacherFollowList',
        component: () => import('../views/relation/FollowList.vue'),
        meta: {
          title: '我的关注',
          requiresAuth: true,
          roles: ['teacher']
        }
      },
      {
        path: 'blocks',
        name: 'TeacherBlockList',
        component: () => import('../views/relation/BlockList.vue'),
        meta: {
          title: '我的拉黑',
          requiresAuth: true,
          roles: ['teacher']
        }
      }
    ]
  },
  // 通知管理
  {
    path: 'notifications',
    name: 'TeacherNotifications',
    component: () => import('../views/notice/NotificationList.vue'),
    meta: {
      title: '我的通知',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  {
    path: 'notifications/:id',
    name: 'TeacherNotificationDetail',
    component: () => import('../views/notice/NotificationDetail.vue'),
    meta: {
      title: '通知详情',
      requiresAuth: true,
      roles: ['teacher']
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
      roles: ['teacher']
    }
  },
  {
    path: 'students/:id',
    name: 'TeacherStudentDetail',
    component: () => import('../views/teacher/StudentDetail.vue'),
    meta: {
      title: '学生详情',
      requiresAuth: true,
      roles: ['teacher']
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
      roles: ['teacher']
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
      roles: ['teacher']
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
      roles: ['teacher']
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
      roles: ['teacher']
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
      roles: ['teacher']
    }
  }
]

export default teacherRoutes