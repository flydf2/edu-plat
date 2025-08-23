// 教师端子路由配置
const teacherRoutes = [
  // ==================== 仪表板 ====================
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

  // ==================== 教学全流程 ====================
  {
    path: 'workflow',
    name: 'TeacherWorkFlow',
    component: () => import('../views/work/TeacherWorkFlow.vue'),
    meta: {
      title: '教学全流程',
      requiresAuth: true,
      roles: ['teacher']
    }
  },

  // ==================== 任务管理 ====================
  // 任务列表
  {
    path: 'tasks',
    name: 'TeacherTaskManagement',
    component: () => import('../views/task/teacher/TaskManagement.vue'),
    meta: {
      title: '我的教学任务',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 创建任务
  {
    path: 'tasks/create',
    name: 'TeacherCreateTask',
    component: () => import('../views/task/teacher/CreateTask.vue'),
    meta: {
      title: '发布教学任务',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 编辑任务
  {
    path: 'tasks/:id/edit',
    name: 'TeacherEditTask',
    component: () => import('../views/task/teacher/CreateTask.vue'),
    meta: {
      title: '编辑教学任务',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 任务详情
  {
    path: 'tasks/:id',
    name: 'TeacherTaskDetail',
    component: () => import('../views/task/teacher/TaskDetail.vue'),
    meta: {
      title: '教学任务详情',
      requiresAuth: true,
      roles: ['teacher']
    }
  },

  // ==================== 接单管理 ====================
  // 接单列表
  {
    path: 'orders',
    name: 'TeacherOrders',
    component: () => import('../views/order/teacher/Orders.vue'),
    meta: {
      title: '接单管理',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 接单详情
  {
    path: 'orders/:id',
    name: 'TeacherOrdersDetail',
    component: () => import('../views/order/teacher/OrdersDetail.vue'),
    meta: {
      title: '接单管理详情',
      requiresAuth: true,
      roles: ['teacher']
    }
  },

  // ==================== 申请管理 ====================
  // 申请列表
  {
    path: 'applications',
    name: 'ApplicationManagement',
    component: () => import('../views/task/common/Applications.vue'),
    meta: {
      title: '申请管理',
      requiresAuth: false
    }
  },

  // ==================== 交易管理 ====================
  // 交易列表
  {
    path: 'transactions',
    name: 'TeacherTransactions',
    component: () => import('../views/task/teacher/Transactions.vue'),
    meta: {
      title: '教学交易',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 交易完成确认
  {
    path: 'transaction-complete/:id',
    name: 'TeacherTransactionComplete',
    component: () => import('../views/task/teacher/TransactionComplete.vue'),
    meta: {
      title: '交易完成确认',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 交易状态控制
  {
    path: 'transaction-control',
    name: 'TeacherTransactionControl',
    component: () => import('../views/task/teacher/TransactionControl.vue'),
    meta: {
      title: '交易控制',
      requiresAuth: true,
      roles: ['teacher']
    }
  },

  // ==================== 面试管理 ====================
  // 面试安排
  {
    path: 'interviews',
    name: 'TeacherInterviews',
    component: () => import('../views/task/teacher/TeacherInterviews.vue'),
    meta: {
      title: '面试安排',
      requiresAuth: true,
      roles: ['teacher']
    }
  },

  // ==================== 学生管理 ====================
  // 学生列表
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
  // 学生详情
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

  // ==================== 课程管理 ====================
    // 课程管理
    {
      path: 'courses',
      name: 'TeacherCourseManagement',
      component: () => import('../views/course/teacher/CourseManage.vue'),
      meta: {
        title: '课程管理',
        requiresAuth: true,
        roles: ['teacher']
      }
    },
    {
      path: 'courses/create',
      name: 'TeacherCreateCourse',
      component: () => import('../views/course/teacher/CreateCourse.vue'),
      meta: { 
        title: '创建课程',
        requiresAuth: true,
        roles: ['teacher']
      }
    },
    {
      path: 'courses/:id/edit',
      name: 'TeacherEditCourse',
      component: () => import('../views/course/teacher/CreateCourse.vue'),
      meta: { 
        title: '编辑课程',
        requiresAuth: true,
        roles: ['teacher']
      }
    },
    {
      path: 'courses/:id',
      name: 'TeacherCourseDetail',
      component: () => import('../views/course/teacher/CourseDetail.vue'),
      meta: { 
        title: '课程详情',
        requiresAuth: true,
        roles: ['teacher']
      }
    },
    {
      path: 'courses/:id/content',
      name: 'TeacherCourseContent',
      component: () => import('../views/course/teacher/CourseContent.vue'),
      meta: { 
        title: '课程内容管理',
        requiresAuth: true,
        roles: ['teacher']
      }
    },
    {
      path: 'courses/new/content',
      name: 'TeacherCreateCourseContent',
      component: () => import('../views/course/teacher/CourseContent.vue'),
      meta: { 
        title: '创建课程内容',
        requiresAuth: true,
        roles: ['teacher']
      }
    },
  

  // ==================== 数据分析 ====================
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

  // ==================== 个人管理 ====================
  // 个人资料
  {
    path: 'profile',
    name: 'TeacherProfile',
    component: () => import('../views/teacher/Profile.vue'),
    meta: {
      title: '个人资料',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 个人资料设置
  {
    path: 'profile-setup',
    name: 'TeacherProfileSetup',
    component: () => import('../views/teacher/ProfileSetup.vue'),
    meta: {
      title: '个人资料设置',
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

  // ==================== 消息通知 ====================
  // 消息中心
  {
    path: 'messages',
    name: 'TeacherMessages',
    component: () => import('../views/message/Messages.vue'),
    meta: {
      title: '消息中心',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 通知管理
  {
    path: 'notifications',
    name: 'TeacherNotifications',
    component: () => import('../views/notice/NotificationList.vue'),
    meta: {
      title: '通知管理',
      requiresAuth: true,
      roles: ['teacher']
    }
  },

  {
    path: 'notifications/:id',
    name: 'TeacherNotificationDetail',
    component: () => import('../views/notice/NotificationDetail.vue'),
    meta: {
      title: '通知管理',
      requiresAuth: true,
      roles: ['teacher']
    }
  },

  // ==================== 日程提醒 ====================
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
  },

  // ==================== 社交互动 ====================
  // 我的收藏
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
    name: 'TeacherLikes',
    component: () => import('../views/like/LikeList.vue'),
    meta: {
      title: '我的点赞',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 我的关注
  {
    path: 'relations/follows',
    name: 'TeacherFollows',
    component: () => import('../views/relation/FollowList.vue'),
    meta: {
      title: '我的关注',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 黑名单管理
  {
    path: 'relations/blocks',
    name: 'TeacherBlocks',
    component: () => import('../views/relation/BlockList.vue'),
    meta: {
      title: '黑名单管理',
      requiresAuth: true,
      roles: ['teacher']
    }
  }
]

export default teacherRoutes