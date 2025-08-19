// 学生端子路由配置
const studentRoutes = [
  // 学生仪表板
  {
    path: 'tasks/create',
    name: 'StudentCreateTask',
    component: () => import('../views/student/CreateRequirement.vue'),
    meta: {
      title: '发布家教需求',
      requiresAuth: true,
      roles: ['student']
    }
  },
  {
    path: 'tasks/apply',
    name: 'StudentApplyTasks',
    component: () => import('../views/student/RequirementList.vue'),
    meta: {
      title: '找教学任务',
      requiresAuth: true,
      roles: ['student']
    }
  },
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
  {
    path: 'interviews',
    name: 'StudentInterviews',
    component: () => import('../views/student/Interviews.vue'),
    meta: {
      title: '面试安排',
      requiresAuth: true,
      roles: ['student']
    }
  },
  {
    path: 'checkin/:transactionId',
    name: 'StudentCheckin',
    component: () => import('../views/student/Checkin.vue'),
    meta: {
      title: '签到',
      requiresAuth: true,
      roles: ['student']
    }
  },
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
  
  // 课程相关
  {
    path: 'courses',
    name: 'StudentCourseList',
    component: () => import('../views/student/CourseList.vue'),
    meta: { 
      title: '课程列表',
      requiresAuth: true,
      roles: ['student']
    }
  },
  {
    path: 'courses/:id',
    name: 'StudentCourseDetail',
    component: () => import('../views/student/CourseDetail.vue'),
    meta: { 
      title: '课程详情',
      requiresAuth: true,
      roles: ['student']
    }
  },
  {
    path: 'courses/:id/learn',
    name: 'StudentCourseLearn',
    component: () => import('../views/student/CourseLearn.vue'),
    meta: { 
      title: '在线学习',
      requiresAuth: true,
      roles: ['student']
    }
  },
  
  // 订单管理
  {
    path: 'orders',
    name: 'StudentOrderList',
    component: () => import('../views/student/OrderList.vue'),
    meta: { 
      title: '我的订单',
      requiresAuth: true,
      roles: ['student']
    }
  },
  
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
  
  // 消息中心
  {
    path: 'notifications',
    name: 'StudentNotifications',
    component: () => import('../views/notice/NotificationList.vue'),
    meta: {
      title: '我的通知',
      requiresAuth: true,
      roles: ['student']
    }
  },
  {
    path: 'notifications/:id',
    name: 'StudentNotificationDetail',
    component: () => import('../views/notice/NotificationDetail.vue'),
    meta: {
      title: '通知详情',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 我的点赞
  {
    path: 'likes',
    name: 'StudentLikeList',
    component: () => import('../views/like/LikeList.vue'),
    meta: {
      title: '我的点赞',
      requiresAuth: true,
      roles: ['student']
    }
  },
  // 关系管理
  {
    path: 'relations',
    name: 'StudentRelations',
    meta: {
      title: '关系管理',
      requiresAuth: true,
      roles: ['student']
    },
    children: [
      {
        path: 'follows',
        name: 'StudentFollowList',
        component: () => import('../views/relation/FollowList.vue'),
        meta: {
          title: '我的关注',
          requiresAuth: true,
          roles: ['student']
        }
      },
      {
        path: 'blocks',
        name: 'StudentBlockList',
        component: () => import('../views/relation/BlockList.vue'),
        meta: {
          title: '我的拉黑',
          requiresAuth: true,
          roles: ['student']
        }
      }
    ]
  },
  // {
  //   path: 'messages/notification/:id',
  //   name: 'StudentMessagesNotificationDetail',
  //   component: () => import('../views/student/MessagesNotificationDetail.vue'),
  //   meta: { 
  //     title: '消息通知详情',
  //     requiresAuth: true,
  //     role: 'student'
  //   }
  // }
  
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
  // 消息中心
  {
    path: 'messages',
    name: 'StudentMessages',
    component: () => import('../views/student/Messages.vue'),
    meta: {
      title: '消息中心',
      requiresAuth: true,
      roles: ['student']
    }
  },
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
  },
  {
    path: 'mytasks',
    name: 'MyTasks',
    component: () => import('../views/student/RequirementList.vue'),
    meta: {
      title: '我的任务',
      requiresAuth: true,
      roles: ['student']
    }
  },
  {
    path: 'applications',
    name: 'MyApplications',
    component: () => import('../views/student/OrderList.vue'),
    meta: {
      title: '我的申请',
      requiresAuth: true,
      roles: ['student']
    }
  },
  {
    path: 'tasks/:id',
    name: 'StudentTaskDetail',
    component: () => import('../views/common/TaskDetail.vue'),
    meta: {
      title: '任务详情',
      requiresAuth: true,
      roles: ['student']
    }
  }
]

export default studentRoutes