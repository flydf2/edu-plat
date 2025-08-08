// 路由工具函数

/**
 * 根据用户角色获取默认路由
 * @param {string} role - 用户角色
 * @returns {string} 默认路由路径
 */
export function getDefaultRoute(role) {
  const routeMap = {
    student: '/student/dashboard',
    teacher: '/teacher/dashboard',
    admin: '/admin/dashboard'
  }
  return routeMap[role] || '/'
}

/**
 * 检查用户是否有权限访问路由
 * @param {object} route - 路由对象
 * @param {object} user - 用户信息
 * @returns {boolean} 是否有权限
 */
export function hasPermission(route, user) {
  // 不需要认证的路由
  if (!route.meta?.requiresAuth) {
    return true
  }
  
  // 需要认证但用户未登录
  if (!user?.isAuthenticated) {
    return false
  }
  
  // 需要特定角色
  if (route.meta?.role && route.meta.role !== user.role) {
    return false
  }
  
  return true
}

/**
 * 获取路由面包屑
 * @param {object} route - 当前路由
 * @returns {array} 面包屑数组
 */
export function getBreadcrumbs(route) {
  const breadcrumbs = []
  const matched = route.matched
  
  matched.forEach((match, index) => {
    if (match.meta?.title) {
      breadcrumbs.push({
        title: match.meta.title,
        path: index === matched.length - 1 ? null : match.path,
        name: match.name
      })
    }
  })
  
  return breadcrumbs
}

/**
 * 路由角色映射
 */
export const ROLE_ROUTES = {
  STUDENT: 'student',
  TEACHER: 'teacher',
  ADMIN: 'admin'
}

/**
 * 公共路由路径（不需要认证的路由）
 */
export const PUBLIC_ROUTES = [
  '/',
  '/about',
  '/contact',
  '/login',
  '/register'
]

/**
 * 游客路由（已登录用户不应访问的路由）
 */
export const GUEST_ROUTES = [
  '/login',
  '/register'
]

/**
 * 生成路由菜单项
 * @param {string} role - 用户角色
 * @returns {array} 菜单项数组
 */
export function generateMenuItems(role) {
  const menuMap = {
    student: [
      { name: 'StudentDashboard', title: '仪表板', icon: 'Dashboard', path: '/student/dashboard' },
      { name: 'StudentCourseList', title: '课程列表', icon: 'Reading', path: '/student/courses' },
      { name: 'StudentOrderList', title: '我的订单', icon: 'ShoppingCart', path: '/student/orders' },
      { name: 'StudentProgress', title: '学习进度', icon: 'TrendCharts', path: '/student/progress' },
      { name: 'StudentMessages', title: '消息中心', icon: 'Message', path: '/student/messages' },
      { name: 'StudentProfile', title: '个人资料', icon: 'User', path: '/student/profile' }
    ],
    teacher: [
      { name: 'TeacherDashboard', title: '仪表板', icon: 'Dashboard', path: '/teacher/dashboard' },
      { name: 'TeacherCourseManagement', title: '课程管理', icon: 'Reading', path: '/teacher/courses' },
      { name: 'TeacherStudentManagement', title: '学生管理', icon: 'UserFilled', path: '/teacher/students' },
      { name: 'TeacherEarnings', title: '收入统计', icon: 'Money', path: '/teacher/earnings' },
      { name: 'TeacherAnalytics', title: '课程分析', icon: 'DataAnalysis', path: '/teacher/analytics' },
      { name: 'TeacherMessages', title: '消息中心', icon: 'Message', path: '/teacher/messages' },
      { name: 'TeacherProfile', title: '个人资料', icon: 'User', path: '/teacher/profile' }
    ],
    admin: [
      { name: 'AdminDashboard', title: '仪表板', icon: 'Dashboard', path: '/admin/dashboard' },
      { name: 'AdminUserManagement', title: '用户管理', icon: 'UserFilled', path: '/admin/users' },
      { name: 'AdminCourseManagement', title: '课程管理', icon: 'Reading', path: '/admin/courses' },
      { name: 'AdminOrderManagement', title: '订单管理', icon: 'ShoppingCart', path: '/admin/orders' },
      { name: 'AdminAnalytics', title: '数据统计', icon: 'DataAnalysis', path: '/admin/analytics' },
      { name: 'AdminFinance', title: '财务管理', icon: 'Money', path: '/admin/finance' },
      { name: 'AdminMessages', title: '消息管理', icon: 'Message', path: '/admin/messages' },
      { name: 'AdminSystemSettings', title: '系统设置', icon: 'Setting', path: '/admin/settings' },
      { name: 'AdminLogs', title: '系统日志', icon: 'Document', path: '/admin/logs' }
    ]
  }
  
  return menuMap[role] || []
} 