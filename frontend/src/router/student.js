// 学生端子路由配置
const studentRoutes = [
  // ==================== 仪表板 ====================
  {
    path: 'dashboard',
    name: 'StudentDashboard',
    component: () => import('../views/student/Dashboard.vue'),
    meta: {
      title: '学生仪表板',
      requiresAuth: true,
      roles: ['student']
    }
  },

  // ==================== 任务管理 ====================
  // 任务列表
  {
    path: 'task-management',
    name: 'StudentTaskManagement',
    component: () => import('../views/task/teacher/TaskManagement.vue'),
    meta: {
      title: '任务管理',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 创建任务
  {
    path: 'tasks/create',
    name: 'StudentCreateTask',
    component: () => import('../views/task/student/CreateRequirement.vue'),
    meta: {
      title: '发布家教需求',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 任务申请
  {
    path: 'tasks/apply',
    name: 'StudentApplyTasks',
    component: () => import('../views/task/student/RequirementList.vue'),
    meta: {
      title: '找教学任务',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 报名教师任务
  {
    path: 'task-application',
    name: 'StudentTaskApplication',
    component: () => import('../views/task/student/TaskApplication.vue'),
    meta: {
      title: '报名教师任务',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 我的申请
  {
    path: 'applications',
    name: 'StudentApplications',
    component: () => import('../views/task/common/Applications.vue'),
    meta: {
      title: '我的申请',
      requiresAuth: false
    }
  },

  // ==================== 课程管理 ====================
  // 课程列表
  {
    path: 'courses',
    name: 'StudentCourseList',
    component: () => import('../views/course/student/CourseList.vue'),
    meta: {
      title: '课程列表',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 课程详情
  {
    path: 'courses/:id',
    name: 'StudentCourseDetail',
    component: () => import('../views/course/student/CourseDetail.vue'),
    meta: {
      title: '课程详情',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 在线学习
  {
    path: 'courses/:id/learn',
    name: 'StudentCourseLearn',
    component: () => import('../views/course/student/CourseLearn.vue'),
    meta: {
      title: '在线学习',
      requiresAuth: true,
      roles: ['student']
    }
  },

  // ==================== 订单管理 ====================
  // 订单列表
  {
    path: 'orders',
    name: 'StudentOrderList',
    component: () => import('../views/order/student/OrderList.vue'),
    meta: {
      title: '我的订单',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 订单详情
  {
    path: 'orders/:id',
    name: 'StudentOrdersDetail',
    component: () => import('../views/order/student/OrderDetail.vue'),
    meta: {
      title: '订单详情',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 接单管理
  {
    path: 'orders',
    name: 'StudentOrders',
    component: () => import('../views/order/student/OrderList.vue'),
    meta: {
      title: '订单管理',
      requiresAuth: true,
      roles: ['student']
    }
  },

  // ==================== 交易管理 ====================
  // 交易记录
  {
    path: 'transactions',
    name: 'StudentTransactions',
    component: () => import('../views/student/Transactions.vue'),
    meta: {
      title: '我的交易',
      requiresAuth: true,
      roles: ['student']
    }
  },

  // ==================== 面试管理 ====================
  // 面试安排
  {
    path: 'interviews',
    name: 'StudentInterviews',
    component: () => import('../views/task/student/StudentInterviews.vue'),
    meta: {
      title: '面试安排',
      requiresAuth: true,
      roles: ['student']
    }
  },

  // ==================== 签到管理 ====================
  // 签到
  {
    path: 'checkin/:transactionId',
    name: 'StudentCheckin',
    component: () => import('../views/task/student/Checkin.vue'),
    meta: {
      title: '签到',
      requiresAuth: true,
      roles: ['student']
    }
  },

  // ==================== 个人管理 ====================
  // 个人资料
  {
    path: 'profile',
    name: 'StudentProfile',
    component: () => import('../views/student/Profile.vue'),
    meta: {
      title: '个人资料',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 学习进度
  {
    path: 'progress',
    name: 'StudentProgress',
    component: () => import('../views/student/Progress.vue'),
    meta: {
      title: '学习进度',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 教师档案
  {
    path: 'teacher-profile',
    name: 'StudentTeacherProfile',
    component: () => import('../views/student/TeacherProfile.vue'),
    meta: {
      title: '教师档案',
      requiresAuth: true,
      roles: ['student']
    }
  },

  // ==================== 消息通知 ====================
  // 消息中心
  {
    path: 'messages',
    name: 'StudentMessages',
    component: () => import('../views/message/Messages.vue'),
    meta: {
      title: '消息中心',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 消息通知
  {
    path: 'notifications',
    name: 'StudentNotifications',
    component: () => import('../views/notice/NotificationList.vue'),
    meta: {
      title: '通知管理',
      requiresAuth: true,
      roles: ['student']
    }
  },

  {
    path: 'notifications/:id',
    name: 'StudentNotificationDetail',
    component: () => import('../views/notice/NotificationDetail.vue'),
    meta: {
      title: '通知管理',
      requiresAuth: true,
      roles: ['student']
    }
  },


  // ==================== 社交互动 ====================
  // 收藏管理
  {
    path: 'collects',
    name: 'StudentCollects',
    component: () => import('../views/collect/CollectList.vue'),
    meta: {
      title: '我的收藏',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 关注管理
  {
    path: 'relations/follows',
    name: 'StudentFollows',
    component: () => import('../views/relation/FollowList.vue'),
    meta: {
      title: '我的关注',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 点赞管理
  {
    path: 'likes',
    name: 'StudentLikes',
    component: () => import('../views/like/LikeList.vue'),
    meta: {
      title: '点赞管理',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 黑名单管理
  {
    path: 'relations/blocks',
    name: 'StudentBlocks',
    component: () => import('../views/relation/BlockList.vue'),
    meta: {
      title: '黑名单管理',
      requiresAuth: true,
      roles: ['student']
    }
  },

  // ==================== 日程提醒 ====================
  // 日程提醒
  {
    path: 'reminder',
    name: 'StudentReminder',
    component: () => import('../views/reminder/Reminder.vue'),
    meta: {
      title: '日程提醒',
      requiresAuth: true,
      roles: ['student']
    }
  }
]

export default studentRoutes