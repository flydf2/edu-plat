// 管理员端子路由配置
const adminRoutes = [
  // 教师审核
  {
    path: 'teacher-verify',
    name: 'AdminTeacherVerify',
    component: () => import('../views/admin/TeacherVerify.vue'),
    meta: {
      title: '教师审核',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  // 管理员仪表板
  {
    path: 'dashboard',
    name: 'AdminDashboard',
    component: () => import('../views/admin/Dashboard.vue'),
    meta: { 
      title: '管理员仪表板',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  
  // 用户管理
  {
    path: 'users',
    name: 'AdminUserManagement',
    component: () => import('../views/admin/UserManagement.vue'),
    meta: { 
      title: '用户管理',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  {
    path: 'users/:id',
    name: 'AdminUserDetail',
    component: () => import('../views/admin/UserDetail.vue'),
    meta: { 
      title: '用户详情',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  
  // 课程管理
  {
    path: 'courses',
    name: 'AdminCourseManagement',
    component: () => import('../views/admin/CourseManagement.vue'),
    meta: { 
      title: '课程管理',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  {
    path: 'courses/:id',
    name: 'AdminCourseDetail',
    component: () => import('../views/admin/CourseDetail.vue'),
    meta: { 
      title: '课程详情',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  
  // 订单管理
  {
    path: 'orders',
    name: 'AdminOrderManagement',
    component: () => import('../views/admin/OrderManagement.vue'),
    meta: { 
      title: '订单管理',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  {
    path: 'orders/:id',
    name: 'AdminOrderDetail',
    component: () => import('../views/admin/OrderDetail.vue'),
    meta: { 
      title: '订单详情',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  // 系统设置
  {
    path: 'settings',
    name: 'AdminSystemSettings',
    component: () => import('../views/admin/SystemSettings.vue'),
    meta: {
      title: '系统设置',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  // 点赞管理
  {
    path: 'likes',
    name: 'AdminLikeList',
    component: () => import('../views/like/LikeList.vue'),
    meta: {
      title: '点赞管理',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  // 关系管理
  {
    path: 'relations',
    name: 'AdminRelations',
    meta: {
      title: '关系管理',
      requiresAuth: true,
      roles: ['admin']
    },
    children: [
      {
        path: 'follows',
        name: 'AdminFollowList',
        component: () => import('../views/relation/FollowList.vue'),
        meta: {
          title: '关注列表',
          requiresAuth: true,
          roles: ['admin']
        }
      },
      {
        path: 'blocks',
        name: 'AdminBlockList',
        component: () => import('../views/relation/BlockList.vue'),
        meta: {
          title: '拉黑列表',
          requiresAuth: true,
          roles: ['admin']
        }
      }
    ]
  },
  // 通知管理
  {
    path: 'notifications',
    name: 'AdminNotifications',
    component: () => import('../views/notice/NotificationList.vue'),
    meta: {
      title: '通知管理',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  {
    path: 'notifications/:id',
    name: 'AdminNotificationDetail',
    component: () => import('../views/notice/NotificationDetail.vue'),
    meta: {
      title: '通知详情',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  // 收藏管理
  {
    path: 'collects',
    name: 'AdminCollectManagement',
    component: () => import('../views/collect/CollectManagement.vue'),
    meta: {
      title: '收藏管理',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  
  // 数据统计
  {
    path: 'analytics',
    name: 'AdminAnalytics',
    component: () => import('../views/admin/Analytics.vue'),
    meta: { 
      title: '数据统计',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  
  // 财务管理
  {
    path: 'finance',
    name: 'AdminFinance',
    component: () => import('../views/admin/Finance.vue'),
    meta: { 
      title: '财务管理',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  
  // 消息管理
  {
    path: 'messages',
    name: 'AdminMessages',
    component: () => import('../views/admin/Messages.vue'),
    meta: { 
      title: '消息管理',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  
  // 系统日志
  {
    path: 'logs',
    name: 'AdminLogs',
    component: () => import('../views/admin/Logs.vue'),
    meta: { 
      title: '系统日志',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  // 日程提醒
  {
    path: 'reminder',
    name: 'AdminReminder',
    component: () => import('../views/reminder/Reminder.vue'),
    meta: { 
      title: '日程提醒',
      requiresAuth: true,
      roles: ['admin']
    }
  }
]

export default adminRoutes