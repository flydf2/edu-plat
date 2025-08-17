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
    path: 'teacher-verify',
    name: 'AdminTeacherVerify',
    component: () => import('../views/admin/TeacherVerify.vue'),
    meta: {
      title: '教师审核'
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