// 管理员路由配置
export default [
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
  {
    path: 'finance',
    name: 'AdminFinance',
    component: () => import('../views/admin/Finance.vue'),
    meta: {
      title: '财务管理'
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
    path: 'messages',
    name: 'AdminMessages',
    component: () => import('../views/admin/Messages.vue'),
    meta: {
      title: '消息管理'
    }
  },
  {
    path: 'settings',
    name: 'AdminSystemSettings',
    component: () => import('../views/admin/SystemSettings.vue'),
    meta: {
      title: '系统设置'
    }
  }
]