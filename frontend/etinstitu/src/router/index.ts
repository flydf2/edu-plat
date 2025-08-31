import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router'
import Layout from '@/layout/DefaultLayout.vue'
import AdminLayout from '@/layout/AdminLayout.vue'
import AuthLayout from '@/layout/AuthLayout.vue'

// 主要路由
const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: '/institution/list'
  },
  // 认证相关路由
  {
    path: '/auth',
    component: AuthLayout,
    children: [
      {
        path: 'login',
        name: 'Login',
        component: () => import('@/views/auth/Login.vue'),
        meta: {
          title: '登录',
          requiresAuth: false
        }
      },
      {
        path: 'register',
        name: 'Register',
        component: () => import('@/views/auth/Register.vue'),
        meta: {
          title: '注册',
          requiresAuth: false
        }
      },
      {
        path: 'forgot-password',
        name: 'ForgotPassword',
        component: () => import('@/views/auth/ForgotPassword.vue'),
        meta: {
          title: '忘记密码',
          requiresAuth: false
        }
      }
    ]
  },
  // 机构相关路由
  {
    path: '/institution',
    component: Layout,
    children: [
      {
        path: 'list',
        name: 'InstitutionList',
        component: () => import('@/views/institution/InstitutionList.vue'),
        meta: {
          title: '机构列表',
          requiresAuth: false
        }
      },
      {
        path: 'detail/:id',
        name: 'InstitutionDetail',
        component: () => import('@/views/institution/InstitutionDetail.vue'),
        meta: {
          title: '机构详情',
          requiresAuth: false
        }
      },
      {
        path: 'nearby',
        name: 'NearbyInstitutions',
        component: () => import('@/views/institution/NearbyInstitutions.vue'),
        meta: {
          title: '附近机构',
          requiresAuth: false
        }
      },
      {
        path: 'hot',
        name: 'HotInstitutions',
        component: () => import('@/views/institution/HotInstitutions.vue'),
        meta: {
          title: '热门机构',
          requiresAuth: false
        }
      },
      {
        path: 'recommended',
        name: 'RecommendedInstitutions',
        component: () => import('@/views/institution/RecommendedInstitutions.vue'),
        meta: {
          title: '推荐机构',
          requiresAuth: false
        }
      },
      // 需要登录的路由
      {
        path: 'create',
        name: 'CreateInstitution',
        component: () => import('@/views/institution/CreateInstitution.vue'),
        meta: {
          title: '创建机构',
          requiresAuth: true,
          roles: ['admin', 'institution_admin']
        }
      },
      {
        path: 'edit/:id',
        name: 'EditInstitution',
        component: () => import('@/views/institution/EditInstitution.vue'),
        meta: {
          title: '编辑机构',
          requiresAuth: true,
          roles: ['admin', 'institution_admin']
        }
      },
      {
        path: 'manage',
        name: 'ManageInstitutions',
        component: () => import('@/views/institution/ManageInstitutions.vue'),
        meta: {
          title: '管理机构',
          requiresAuth: true,
          roles: ['admin']
        }
      }
    ]
  },
  // 课程相关路由
  {
    path: '/course',
    component: Layout,
    children: [
      {
        path: 'list/:institutionId',
        name: 'CourseList',
        component: () => import('@/views/course/CourseList.vue'),
        meta: {
          title: '课程列表',
          requiresAuth: false
        }
      },
      {
        path: 'detail/:id',
        name: 'CourseDetail',
        component: () => import('@/views/course/CourseDetail.vue'),
        meta: {
          title: '课程详情',
          requiresAuth: false
        }
      },
      // 需要登录的路由
      {
        path: 'create/:institutionId',
        name: 'CreateCourse',
        component: () => import('@/views/course/CreateCourse.vue'),
        meta: {
          title: '创建课程',
          requiresAuth: true,
          roles: ['admin', 'institution_admin']
        }
      },
      {
        path: 'edit/:id',
        name: 'EditCourse',
        component: () => import('@/views/course/EditCourse.vue'),
        meta: {
          title: '编辑课程',
          requiresAuth: true,
          roles: ['admin', 'institution_admin']
        }
      }
    ]
  },
  // 课时相关路由
  {
    path: '/lesson',
    component: Layout,
    children: [
      {
        path: 'list/:courseId',
        name: 'LessonList',
        component: () => import('@/views/lesson/LessonList.vue'),
        meta: {
          title: '课时列表',
          requiresAuth: false
        }
      },
      {
        path: 'detail/:id',
        name: 'LessonDetail',
        component: () => import('@/views/lesson/LessonDetail.vue'),
        meta: {
          title: '课时详情',
          requiresAuth: false
        }
      },
      // 需要登录的路由
      {
        path: 'create/:courseId',
        name: 'CreateLesson',
        component: () => import('@/views/lesson/CreateLesson.vue'),
        meta: {
          title: '创建课时',
          requiresAuth: true,
          roles: ['admin', 'institution_admin']
        }
      },
      {
        path: 'edit/:id',
        name: 'EditLesson',
        component: () => import('@/views/lesson/EditLesson.vue'),
        meta: {
          title: '编辑课时',
          requiresAuth: true,
          roles: ['admin', 'institution_admin']
        }
      }
    ]
  },
  // 管理员路由
  {
    path: '/admin',
    component: AdminLayout,
    children: [
      {
        path: 'dashboard',
        name: 'AdminDashboard',
        component: () => import('@/views/admin/Dashboard.vue'),
        meta: {
          title: '管理仪表盘',
          requiresAuth: true,
          roles: ['admin']
        }
      },
      {
        path: 'users',
        name: 'AdminUsers',
        component: () => import('@/views/admin/Users.vue'),
        meta: {
          title: '用户管理',
          requiresAuth: true,
          roles: ['admin']
        }
      },
      {
        path: 'all-institutions',
        name: 'AdminAllInstitutions',
        component: () => import('@/views/admin/AllInstitutions.vue'),
        meta: {
          title: '所有机构管理',
          requiresAuth: true,
          roles: ['admin']
        }
      },
      {
        path: 'settings',
        name: 'AdminSettings',
        component: () => import('@/views/admin/Settings.vue'),
        meta: {
          title: '系统设置',
          requiresAuth: true,
          roles: ['admin']
        }
      }
    ]
  },
  // 错误页面
  {
    path: '/404',
    name: 'NotFound',
    component: () => import('@/views/error/NotFound.vue'),
    meta: {
      title: '页面不存在',
      requiresAuth: false
    }
  },
  {
    path: '/403',
    name: 'Forbidden',
    component: () => import('@/views/error/Forbidden.vue'),
    meta: {
      title: '无访问权限',
      requiresAuth: false
    }
  },
  {
    path: '/500',
    name: 'ServerError',
    component: () => import('@/views/error/ServerError.vue'),
    meta: {
      title: '服务器错误',
      requiresAuth: false
    }
  },
  // 匹配所有未定义的路由
  {
    path: '/:pathMatch(.*)*',
    redirect: '/404'
  }
]

// 创建路由实例
const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    // 回到顶部
    return { top: 0 }
  }
})

// 全局前置守卫
router.beforeEach((to, from, next) => {
  // 检查是否需要认证
  if (to.meta.requiresAuth) {
    // 检查是否登录
    const isLoggedIn = localStorage.getItem('token') !== null
    
    if (!isLoggedIn) {
      return next({
        path: '/auth/login',
        query: { redirect: to.fullPath }
      })
    }
    
    // 检查用户角色
    if (to.meta.roles) {
      const userRole = localStorage.getItem('role') || ''
      const roles = to.meta.roles as string[]
      
      if (!roles.includes(userRole)) {
        return next({
          path: '/403'
        })
      }
    }
  }
  
  next()
})

export default router