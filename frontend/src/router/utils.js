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
  '/register',
  '/tasks',
  '/teachers',
  '/teachers/:id'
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
      { name: 'MyTasks', title: '我的任务', icon: 'ToDoList', path: '/student/mytasks' },
      { name: 'MyApplications', title: '我的申请', icon: 'FileSearch', path: '/student/applications' },
      { name: 'StudentProfile', title: '个人资料', icon: 'User', path: '/student/profile' }
    ],
    teacher: [
      { name: 'TeacherDashboard', title: '仪表板', icon: 'Dashboard', path: '/teacher/dashboard' },
      { name: 'TeacherProfile', title: '教师资料', icon: 'User', path: '/teacher/profile' },
      { name: 'ApplicationManagement', title: '申请管理', icon: 'FileText', path: '/teacher/applications' },
      { name: 'MyCourses', title: '我的课程', icon: 'Reading', path: '/teacher/courses' }
    ],
    admin: [
      { name: 'AdminDashboard', title: '仪表板', icon: 'Dashboard', path: '/admin/dashboard' },
      { name: 'AdminUserManagement', title: '用户管理', icon: 'UserFilled', path: '/admin/users' },
      { name: 'AdminTeacherVerify', title: '教师审核', icon: 'CheckCircle', path: '/admin/teacher-verify' },
      { name: 'AdminSystemSettings', title: '系统设置', icon: 'Setting', path: '/admin/settings' }
    ]
  }
  
  return menuMap[role] || []
}