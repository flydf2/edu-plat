// 管理员路由配置 - 按菜单顺序排列
export default [
  // 系统总览
  {
    path: 'dashboard',
    name: 'AdminDashboard',
    component: () => import('../views/admin/Dashboard.vue'),
    meta: {
      title: '管理员仪表板'
    }
  },
  {
    path: 'analytics',
    name: 'AdminAnalytics',
    component: () => import('../views/admin/Analytics.vue'),
    meta: {
      title: '数据分析'
    }
  },

  // 用户管理
  {
    path: 'users',
    name: 'AdminUserManagement',
    component: () => import('../views/admin/UserManagement.vue'),
    meta: {
      title: '用户管理'
    }
  },
  {
    path: 'users/detail/:id',
    name: 'AdminUserDetail',
    component: () => import('../views/admin/UserDetail.vue'),
    meta: {
      title: '用户详情'
    }
  },
  {
    path: 'teacher-verify',
    name: 'AdminTeacherVerify',
    component: () => import('../views/admin/TeacherVerify.vue'),
    meta: {
      title: '教师审核'
    }
  },

  // 内容管理
  {
    path: 'courses',
    name: 'AdminCourseManagement',
    component: () => import('../views/admin/CourseManagement.vue'),
    meta: {
      title: '课程管理'
    }
  },
  {
    path: 'courses/detail/:id',
    name: 'AdminCourseDetail',
    component: () => import('../views/admin/CourseDetail.vue'),
    meta: {
      title: '课程详情'
    }
  },
  {
    path: 'news',
    name: 'NewsManagement',
    component: () => import('../views/admin/NewsManagement.vue'),
    meta: {
      title: '新闻管理'
    }
  },
  {
    path: 'news/edit/:id?',
    name: 'NewsEdit',
    component: () => import('../views/admin/NewsEdit.vue'),
    meta: {
      title: '编辑新闻'
    }
  },
  {
    path: 'news/detail/:id',
    name: 'NewsDetailAdmin',
    component: () => import('../views/admin/NewsDetail.vue'),
    meta: {
      title: '新闻详情'
    }
  },

  // 财务管理
  {
    path: 'payment',
    name: 'AdminPayment',
    component: () => import('../views/admin/Payment.vue'),
    meta: {
      title: '支付管理'
    }
  },
  {
    path: 'orders',
    name: 'AdminOrderManagement',
    component: () => import('../views/admin/OrderManagement.vue'),
    meta: {
      title: '订单管理'
    }
  },
  {
    path: 'orders/detail/:id',
    name: 'AdminOrderDetail',
    component: () => import('../views/admin/OrderDetail.vue'),
    meta: {
      title: '订单详情'
    }
  },

  // 社区管理
  // 收藏管理
  {
    path: 'collects',
    name: 'AdminCollects',
    component: () => import('../views/collect/Analytics.vue'),
    meta: {
      title: '收藏统计/分析',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  // 我的点赞
  {
    path: 'likes',
    name: 'AdminLikeList',
    component: () => import('../views/like/Analytics.vue'),
    meta: {
      title: '点赞统计/分析',
      requiresAuth: true,
      roles: ['admin']
    }
  },
  // 关系管理
  {
    path: 'relations',
    name: 'AdminRelations',
    component: () => import('../views/relation/Analytics.vue'),
    meta: {
      title: '关系管理统计/分析',
      requiresAuth: true,
      roles: ['admin']
    },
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
  {
    path: 'messages',
    name: 'AdminMessages',
    component: () => import('../views/admin/Messages.vue'),
    meta: {
      title: '消息中心',
      requiresAuth: true,
      roles: ['admin']
    }
  },

  // 系统管理
  {
    path: 'settings',
    name: 'AdminSystemSettings',
    component: () => import('../views/admin/SystemSettings.vue'),
    meta: {
      title: '系统设置'
    }
  },
  {
    path: 'logs',
    name: 'AdminLogs',
    component: () => import('../views/admin/Logs.vue'),
    meta: {
      title: '系统日志'
    }
  },
  {
    path: 'ReminderCustom',
    name: 'AdminReminderCustom',
    component: () => import('../views/reminder/ReminderCustom.vue'),
    meta: {
      title: '日程提醒'
    }
  },
  {
    path: 'reminder',
    name: 'AdminReminder',
    component: () => import('../views/reminder/Reminder.vue'),
    meta: {
      title: '日程提醒'
    }
  },
  {
    path: 'reminderSimple',
    name: 'AdminReminderSimple',
    component: () => import('../views/reminder/ReminderSimple.vue'),
    meta: {
      title: '日程提醒'
    }
  },
  {
    path: 'reminderNative',
    name: 'AdminReminderNative',
    component: () => import('../views/reminder/ReminderNative.vue'),
    meta: {
      title: '日程提醒'
    }
  },
  // 专题管理
  {
    path: 'specials',
    name: 'AdminSpecials',
    component: () => import('../views/admin/SpecialsManagement.vue'),
    meta: {
      title: '专题管理'
    }
  },
  // 活动管理
  {
    path: 'activities',
    name: 'AdminActivities',
    component: () => import('../views/admin/ActivitiesManagement.vue'),
    meta: {
      title: '活动管理'
    }
  },
  // 公告管理
  {
    path: 'announcements',
    name: 'AdminAnnouncements',
    component: () => import('../views/admin/AnnouncementsManagement.vue'),
    meta: {
      title: '公告管理'
    }
  }
]