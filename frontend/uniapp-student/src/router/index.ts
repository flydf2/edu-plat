import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import StudentLayout from '../layout/StudentLayout.vue'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: '/student/dashboard'
  },
  {
    path: '/auth',
    children: [
      {
        path: 'login',
        name: 'Login',
        component: () => import('../views/auth/Login.vue'),
        meta: { title: '登录' }
      },
      {
        path: 'register',
        name: 'Register',
        component: () => import('../views/auth/Register.vue'),
        meta: { title: '注册' }
      }
    ]
  },

  {
    path: '/student',
    component: StudentLayout,
    children: [
      {
        path: 'dashboard',
        name: 'StudentDashboard',
        component: () => import('../views/student/Dashboard.vue'),
        meta: { title: '学生中心' }
      },
      {
        path: 'profile',
        name: 'StudentProfile',
        component: () => import('../views/student/Profile.vue'),
        meta: { title: '个人资料' }
      },
      {
        path: 'courses',
        name: 'StudentCourses',
        component: () => import('../views/student/CourseList.vue'),
        meta: { title: '线上课程' }
      },
      {
        path: 'tasks',
        name: 'StudentTasks',
        component: () => import('../views/student/TaskList.vue'),
        meta: { title: '家教需求' }
      },
      {
        path: 'mytasks',
        name: 'StudentMyTasks',
        component: () => import('../views/student/MyTaskList.vue'),
        meta: { title: '我的家教' }
      },
      {
        path: 'orders',
        name: 'StudentOrders',
        component: () => import('../views/student/OrderList.vue'),
        meta: { title: '我的订单' }
      },
      {
        path: 'order/detail/:id',
        name: 'StudentOrderDetail',
        component: () => import('../views/student/OrderDetail.vue'),
        meta: { title: '订单详情' }
      },
      {
        path: 'messages',
        name: 'StudentMessages',
        component: () => import('../views/student/Messages.vue'),
        meta: { title: '消息中心' }
      },
      {
        path: 'collects',
        name: 'StudentCollects',
        component: () => import('../views/student/CollectList.vue'),
        meta: { title: '我的收藏' }
      },
      {
        path: 'learn-courses',
        name: 'StudentLearnCourses',
        component: () => import('../views/student/LearnCourseList.vue'),
        meta: { title: '学习课程（热更新测试）' }
      },
      {
        path: 'applications',
        name: 'StudentApplications',
        component: () => import('../views/student/ApplicationList.vue'),
        meta: { title: '家教申请' }
      },

    ]
  },
  {
    path: '/course',
    children: [
      {
        path: 'detail/:id',
        name: 'CourseDetail',
        component: () => import('../views/common/CourseDetail.vue'),
        meta: { title: '课程详情' }
      },
      {
        path: 'learn/:id',
        name: 'CourseLearn',
        component: () => import('../views/common/CourseLearn.vue'),
        meta: { title: '课程学习' }
      }
    ]
  },
  {
    path: '/task',
    children: [
      {
        path: 'detail/:id',
        name: 'TaskDetail',
        component: () => import('../views/common/TaskDetail.vue'),
        meta: { title: '任务详情' }
      }
    ]
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('../views/common/NotFound.vue'),
    meta: { title: '页面不存在' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, _, next) => {
  // 设置页面标题
  document.title = to.meta.title as string || '学生端'
  
  // 简单的路由守卫，检查登录状态
  const isAuthenticated = localStorage.getItem('token')
  const publicRoutes = ['Login', 'Register']
  
  if (!isAuthenticated && !publicRoutes.includes(to.name as string)) {
    next('/auth/login')
  } else {
    next()
  }
})

export default router
