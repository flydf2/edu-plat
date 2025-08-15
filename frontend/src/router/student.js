// 学生端子路由配置
const studentRoutes = [
  // 学生仪表板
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
  }
]

export default studentRoutes