import { createRouter, createWebHistory } from 'vue-router'


// 导入子路由模块
// @ts-ignore - 忽略JavaScript模块的类型检查
import studentRoutes from './student'
// @ts-ignore - 忽略JavaScript模块的类型检查
import teacherRoutes from './teacher'
// @ts-ignore - 忽略JavaScript模块的类型检查
import adminRoutes from './admin'

// 基础路由 - 使用动态布局
const baseRoute = {
  path: '',
  name: 'DynamicLayout',
  component: () => import('../layout/DynamicLayout.vue'),
  children: [
    {
      path: '/',
      name: 'Home',
      component: () => import('../views/common/Home.vue'),
      meta: {
        title: '首页',
        requiresAuth: false
      }
    },
    {
      path: '/home',
      name: 'Home',
      component: () => import('../views/common/Home.vue'),
      meta: {
        title: '首页',
        requiresAuth: false
      }
    },
    {
      path: '/news',
      name: 'NewsList',
      component: () => import('../views/news/common/NewsList.vue'),
      meta: { title: '新闻资讯', requiresAuth: false }
    },
    {
      path: '/news/:id',
      name: 'NewsDetail',
      component: () => import('../views/news/common/NewsDetail.vue'),
      meta: { title: '新闻详情', requiresAuth: false }
    },
    {
      path: '/about',
      name: 'About',
      component: () => import('../views/common/About.vue'),
      meta: {
        title: '关于我们',
        requiresAuth: false
      }
    },
    {
      path: '/contact',
      name: 'Contact',
      component: () => import('../views/common/Contact.vue'),
      meta: {
        title: '联系我们',
        requiresAuth: false
      }
    },
    {
      path: '/courses',
      name: 'CourseList',
      component: () => import('../views/course/common/CourseList.vue'),
      meta: {
        title: '课程列表',
        requiresAuth: true,
      }
    },
    // 课程详情
    {
      path: '/courses/:id',
      name: 'CourseDetail',
      component: () => import('../views/course/common/CourseDetail.vue'),
      meta: {
        title: '课程详情',
        requiresAuth: true,
      }
    },
    // 在线学习
    {
      path: '/courses/:id/learn',
      name: 'CourseLearn',
      component: () => import('../views/course/common/CourseLearn.vue'),
      meta: {
        title: '在线学习',
        requiresAuth: true,
      }
    },
    {
      path: '/teachers',
      name: 'TeacherList',
      component: () => import('../views/common/TeacherList.vue'),
      meta: { title: '教师列表', requiresAuth: false }
    },
    {
      path: '/teachers/:id',
      name: 'TeacherDetail',
      component: () => import('../views/common/TeacherDetail.vue'),
      meta: { title: '教师详情', requiresAuth: false }
    },
    // 任务广场页面
    {
      path: '/tasks',
      name: 'TaskMarket',
      component: () => import('../views/task/common/TaskMarket.vue'),
      meta: { title: '任务广场', requiresAuth: false }
    },
    {
      path: '/task-search',
      name: 'TaskSearchResult',
      component: () => import('../views/task/common/TaskSearchResult.vue'),
      meta: { title: '任务搜索结果', requiresAuth: false }
    },
    {
      path: '/task/:id',
      name: 'TaskDetail',
      component: () => import('../views/task/common/TaskDetail.vue'),
      meta: { title: '任务详情', requiresAuth: false }
    },
    // 申请列表
  {
    path: 'applications',
    name: 'ApplicationManagement',
    component: () => import('../views/task/common/Applications.vue'),
    meta: {
      title: '申请管理',
      requiresAuth: false
    }
  },// 申请详情
  {
    path: 'application/:id',
    name: 'ApplicationDetail',
    component: () => import('../views/task/common/ApplicationDetail.vue'),
    meta: {
      title: '申请详情',
      requiresAuth: false
    }
  },// 申请详情
  {
    path: 'applicationv2/:id',
    name: 'ApplicationDetailV2',
    component: () => import('../views/task/common/ApplicationDetailV2.vue'),
    meta: {
      title: '申请详情',
      requiresAuth: false
    }
  },
    // 任务全流程页面
    {
      path: '/workflow',
      name: 'WorkFlow',
      component: () => import('../views/work/WorkFlow.vue'),
      meta: { title: '任务全流程', requiresAuth: false }
    },
    // 任务全流程iframe页面
    {
      path: '/workflow-iframe',
      name: 'WorkFlowIframe',
      component: () => import('../views/work/WorkFlowIframe.vue'),
      meta: { title: '任务全流程', requiresAuth: false }
    },
    // 工作流步骤页面
    {
      path: '/workflow/:step',
      name: 'WorkFlowStep',
      component: () => import('../views/work/WorkFlowStep.vue'),
      meta: { title: '工作流步骤', requiresAuth: false },
      props: true
    },
    // 老师教学全流程页面
    {
      path: '/teacher-workflow',
      name: 'TeacherWorkFlow',
      component: () => import('../views/work/TeacherWorkFlow.vue'),
      meta: { title: '教学全流程', requiresAuth: true, roles: ['teacher'] }
    },

    // ==================== 平台使用指南详细页面 ====================
    // 学生找家教详细流程页面
    {
      path: '/work/student-tutor-detail',
      name: 'StudentTutorDetailInfo',
      component: () => import('../views/work/StudentTutorDetail.vue'),
      meta: { title: '学生找家教详细流程', requiresAuth: false }
    },
    // 学生线上学习详细流程页面
    {
      path: '/work/student-online-detail',
      name: 'StudentOnlineDetail',
      component: () => import('../views/work/StudentOnlineDetail.vue'),
      meta: { title: '学生线上学习详细流程', requiresAuth: false }
    },
    // 教师找学生详细流程页面
    {
      path: '/work/teacher-find-student-detail',
      name: 'TeacherFindStudentDetail',
      component: () => import('../views/work/TeacherFindStudentDetail.vue'),
      meta: { title: '教师找学生详细流程', requiresAuth: false }
    },
    // 教师发布线上教学详细流程页面
    {
      path: '/work/teacher-online-detail',
      name: 'TeacherOnlineDetail',
      component: () => import('../views/work/TeacherOnlineDetail.vue'),
      meta: { title: '教师发布线上教学详细流程', requiresAuth: false }
    },
    // 学生发布需求详细流程页面
    {
      path: '/work/student-publish-detail',
      name: 'StudentPublishDetail',
      component: () => import('../views/work/StudentPublishDetail.vue'),
      meta: { title: '学生发布需求详细流程', requiresAuth: false }
    },
    // 教师发布教学计划详细流程页面
    {
      path: '/work/teacher-publish-detail',
      name: 'TeacherPublishDetail',
      component: () => import('../views/work/TeacherPublishDetail.vue'),
      meta: { title: '教师发布教学计划详细流程', requiresAuth: false }
    },

    // ==================== 消息通知 ====================
  // 消息中心
  {
    path: '/messages',
    name: 'Messages',
    component: () => import('../views/message/Messages.vue'),
    meta: {
      title: '消息中心',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  // 通知管理
  {
    path: '/notifications',
    name: 'Notifications',
    component: () => import('../views/notice/NotificationList.vue'),
    meta: {
      title: '通知管理',
      requiresAuth: true,
      roles: ['teacher']
    }
  },

  {
    path: '/notifications/:id',
    name: 'NotificationDetail',
    component: () => import('../views/notice/NotificationDetail.vue'),
    meta: {
      title: '通知管理',
      requiresAuth: true,
      roles: ['teacher']
    }
  },
  {
    path: '/student-workflow',
    name: 'StudentTutorDetail',
    component: () => import('../views/work/StudentTutorDetail.vue'),
    meta: { title: '学生全流程', requiresAuth: true, roles: ['student'] }
  },  

  ]
}

// 认证相关路由（不使用公共布局）
const authRoutes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/auth/Login.vue'),
    meta: {
      title: '登录',
      guest: true,
      requiresAuth: false
    }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('../views/auth/Register.vue'),
    meta: {
      title: '注册',
      guest: true,
      requiresAuth: false
    }
  }
]

// 学生路由配置
const studentRoute = {
  path: '/student',
  name: 'StudentLayout',
  component: () => import('../layout/StudentLayout.vue'),
  redirect: '/student/dashboard',
  meta: {
    requiresAuth: true,
    roles: ['student']
  },
  children: studentRoutes
}

// 教师路由配置
const teacherRoute = {
  path: '/teacher',
  name: 'TeacherLayout',
  component: () => import('../layout/TeacherLayout.vue'),
  redirect: '/teacher/dashboard',
  meta: {
    requiresAuth: true,
    roles: ['teacher']
  },
  children: teacherRoutes
}

// 管理员路由配置
const adminRoute = {
  path: '/admin',
  name: 'AdminLayout',
  component: () => import('../layout/AdminLayout.vue'),
  redirect: '/admin/dashboard',
  meta: {
    requiresAuth: true,
    roles: ['admin']
  },
  children: adminRoutes
}

// 404路由
const notFoundRoute = {
  path: '/:pathMatch(.*)*',
  name: 'NotFound',
  component: () => import('../views/common/NotFound.vue'),
  meta: {
    title: '页面未找到'
  }
}

// 合并所有路由
const routes = [
  baseRoute,
  ...authRoutes,
  studentRoute,
  teacherRoute,
  adminRoute,
  notFoundRoute
]

// 创建路由实例
const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(_to, _from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    } else {
      return { top: 0 }
    }
  },
})

// 全局前置守卫
router.beforeEach((to, _from, next) => {
  // 设置页面标题
  const title = to.meta.title
  const iframeParam = to.query.iframe

  // 如果是iframe模式，简化标题
  if (iframeParam === 'Simple') {
    document.title = title ? `${title}` : '家教平台'
  } else {
    document.title = title ? `${title} - 家教平台` : '家教平台'
  }

  // 检查是否需要认证
  const requiresAuth = to.matched.some(record => record.meta.requiresAuth)

  // 检查是否需要特定角色
  const requiredRoles = to.meta.roles

  // 从localStorage获取用户信息（pinia持久化格式）
  const authData = localStorage.getItem('auth')
  let isAuthenticated = false
  let userRole = ''

  if (authData) {
    try {
      const parsedAuth = JSON.parse(authData)
      isAuthenticated = parsedAuth?.isAuthenticated || false
      userRole = parsedAuth?.user?.role || ''
    } catch (error) {
      console.error('解析localStorage中的auth数据失败:', error)
      // 清除损坏的数据
      localStorage.removeItem('auth')
    }
  }

  if (requiresAuth && !isAuthenticated) {
    // 需要认证但未登录，重定向到登录页
    // 在iframe模式下，保持iframe参数
    const redirectQuery: any = { redirect: to.fullPath }
    if (iframeParam) {
      redirectQuery.iframe = iframeParam
    }
    next({ name: 'Login', query: redirectQuery })
  } else if (isAuthenticated && to.meta.guest) {
    // 已登录但访问guest页面，重定向到对应仪表板
    // 在iframe模式下，保持iframe参数
    const dashboardPath = `/${userRole}/dashboard`
    if (iframeParam) {
      next({ path: dashboardPath, query: { iframe: iframeParam } })
    } else {
      next(dashboardPath)
    }
  } else if (requiredRoles && Array.isArray(requiredRoles) && !requiredRoles.includes(userRole)) {
    // 需要特定角色但不匹配，重定向到首页
    // 在iframe模式下，保持iframe参数
    if (iframeParam) {
      next({ path: '/', query: { iframe: iframeParam } })
    } else {
      next('/')
    }
  } else {
    // 其他情况，正常跳转
    next()
  }
})

// 全局后置钩子
router.afterEach((to, from) => {
  // 可以在这里添加页面访问统计、加载完成处理等
  console.log(`路由跳转: ${from.path} → ${to.path}`)
})

export default router