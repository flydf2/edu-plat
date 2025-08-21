// 管理员路由配置 - 按功能组和操作顺序排列
export default [
  // ==================== 系统总览 ====================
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

  // ==================== 用户管理 ====================
  // 用户列表
  {
    path: 'users',
    name: 'AdminUserManagement',
    component: () => import('../views/admin/UserManagement.vue'),
    meta: {
      title: '用户管理'
    }
  },
  // 用户详情
  {
    path: 'users/detail/:id',
    name: 'AdminUserDetail',
    component: () => import('../views/admin/UserDetail.vue'),
    meta: {
      title: '用户详情'
    }
  },
  // 教师审核
  {
    path: 'teacher-verify',
    name: 'AdminTeacherVerify',
    component: () => import('../views/admin/TeacherVerify.vue'),
    meta: {
      title: '教师审核'
    }
  },

  // ==================== 课程管理 ====================
  // 课程列表
  {
    path: 'courses',
    name: 'AdminCourseManagement',
    component: () => import('../views/course/admin/CourseManagement.vue'),
    meta: {
      title: '课程管理'
    }
  },
  // 课程详情
  {
    path: 'courses/detail/:id',
    name: 'AdminCourseDetail',
    component: () => import('../views/course/admin/CourseDetail.vue'),
    meta: {
      title: '课程详情'
    }
  },

  // ==================== 任务管理 ====================
  // 任务列表
  {
    path: 'tasks',
    name: 'AdminTaskManagement',
    component: () => import('../views/task/admin/TaskManagement.vue'),
    meta: {
      title: '任务管理'
    }
  },
  // 任务详情
  {
    path: 'tasks/detail/:id',
    name: 'AdminTaskDetail',
    component: () => import('../views/task/admin/TaskDetail.vue'),
    meta: {
      title: '任务详情'
    }
  },

  // ==================== 新闻管理 ====================
  // 新闻列表
  {
    path: 'news',
    name: 'NewsManagement',
    component: () => import('../views/news/admin/NewsManagement.vue'),
    meta: {
      title: '新闻管理'
    }
  },
  // 创建/编辑新闻
  {
    path: 'news/edit/:id?',
    name: 'NewsEdit',
    component: () => import('../views/news/admin/NewsEdit.vue'),
    meta: {
      title: '编辑新闻'
    }
  },
  // 新闻详情
  {
    path: 'news/detail/:id',
    name: 'NewsDetailAdmin',
    component: () => import('../views/news/admin/NewsDetail.vue'),
    meta: {
      title: '新闻详情'
    }
  },

  // ==================== 订单管理 ====================
  // 订单列表
  {
    path: 'orders',
    name: 'AdminOrderManagement',
    component: () => import('../views/order/admin/OrderManagement.vue'),
    meta: {
      title: '订单管理'
    }
  },
  // 订单详情
  {
    path: 'orders/detail/:id',
    name: 'AdminOrderDetail',
    component: () => import('../views/order/admin/OrderDetail.vue'),
    meta: {
      title: '订单详情'
    }
  },

  // ==================== 财务管理 ====================
  // 支付管理
  {
    path: 'payment',
    name: 'AdminPayment',
    component: () => import('../views/admin/Payment.vue'),
    meta: {
      title: '支付管理'
    }
  },

  // ==================== 活动管理 ====================
  // 活动列表
  {
    path: 'activities',
    name: 'AdminActivitiesManagement',
    component: () => import('../views/admin/ActivitiesManagement.vue'),
    meta: {
      title: '活动管理'
    }
  },

  // ==================== 公告管理 ====================
  // 公告列表
  {
    path: 'announcements',
    name: 'AdminAnnouncementsManagement',
    component: () => import('../views/admin/AnnouncementsManagement.vue'),
    meta: {
      title: '公告管理'
    }
  },

  // ==================== 系统日志 ====================
  // 日志列表
  {
    path: 'logs',
    name: 'AdminLogs',
    component: () => import('../views/admin/Logs.vue'),
    meta: {
      title: '系统日志'
    }
  }
]