import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'

// 主要路由
const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: '/live/home'
  },
  {
    path: '/live',
    component: () => import('@/layout/LiveLayout.vue'),
    children: [
      {
        path: 'home',
        name: 'LiveHome',
        component: () => import('@/views/live/LiveHome.vue'),
        meta: {
          title: '直播首页',
          requiresAuth: false
        }
      },
      {
        path: 'room/:roomId',
        name: 'LiveRoom',
        component: () => import('@/views/live/LiveRoom.vue'),
        meta: {
          title: '直播间',
          requiresAuth: false
        }
      },
      {
        path: 'create',
        name: 'CreateLive',
        component: () => import('@/views/live/CreateLive.vue'),
        meta: {
          title: '创建直播',
          requiresAuth: true,
          roles: ['teacher', 'admin']
        }
      },

      {
        path: 'edit/:roomId',
        name: 'EditLive',
        component: () => import('@/views/live/EditLive.vue'),
        meta: {
          title: '编辑直播',
          requiresAuth: true,
          roles: ['teacher', 'admin']
        }
      },
      {
        path: 'manage',
        name: 'ManageLive',
        component: () => import('@/views/live/ManageLive.vue'),
        meta: {
          title: '直播管理',
          requiresAuth: true,
          roles: ['teacher', 'admin']
        }
      },
      {
        path: 'studio/:roomId',
        name: 'LiveStudio',
        component: () => import('@/views/live/LiveStudio.vue'),
        meta: {
          title: '直播间管理',
          requiresAuth: true,
          roles: ['teacher', 'admin']
        }
      },
      {
        path: 'analytics/:roomId',
        name: 'LiveAnalytics',
        component: () => import('@/views/live/LiveAnalytics.vue'),
        meta: {
          title: '直播数据分析',
          requiresAuth: true,
          roles: ['teacher', 'admin']
        }
      },
      {
        path: 'settings/:roomId',
        name: 'LiveSettings',
        component: () => import('@/views/live/LiveSettings.vue'),
        meta: {
          title: '直播间设置',
          requiresAuth: true,
          roles: ['teacher', 'admin']
        }
      }
    ]
  },
  // 用户相关路由
  {
    path: '/user',
    component: () => import('@/layout/LiveLayout.vue'),
    children: [
      {
        path: 'settings',
        name: 'UserSettings',
        component: () => import('@/views/user/Settings.vue'),
        meta: {
          title: '账号设置',
          requiresAuth: true
        }
      },
      {
        path: 'recharge',
        name: 'UserRecharge',
        component: () => import('@/views/user/Recharge.vue'),
        meta: {
          title: '账户充值',
          requiresAuth: true
        }
      }
    ]
  },
//   // 管理员相关路由
//   {
//     path: '/admin',
//     component: () => import('@/layout/AdminLayout.vue'),
//     children: [
//       {
//         path: 'dashboard',
//         name: 'AdminDashboard',
//         component: () => import('@/views/admin/Dashboard.vue'),
//         meta: {
//           title: '管理后台',
//           requiresAuth: true,
//           roles: ['admin']
//         }
//       },
//       {
//         path: 'users',
//         name: 'AdminUsers',
//         component: () => import('@/views/admin/Users.vue'),
//         meta: {
//           title: '用户管理',
//           requiresAuth: true,
//           roles: ['admin']
//         }
//       },
//       {
//         path: 'live-rooms',
//         name: 'AdminLiveRooms',
//         component: () => import('@/views/admin/LiveRooms.vue'),
//         meta: {
//           title: '直播间管理',
//           requiresAuth: true,
//           roles: ['admin']
//         }
//       },
//       {
//         path: 'system',
//         name: 'AdminSystem',
//         component: () => import('@/views/admin/System.vue'),
//         meta: {
//           title: '系统设置',
//           requiresAuth: true,
//           roles: ['admin']
//         }
//       }
//     ]
//   },
  // API测试页面 (开发环境)
  {
    path: '/api-test',
    name: 'ApiTest',
    component: () => import('@/views/live/ApiTest.vue'),
    meta: {
      title: 'API测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  // API调试页面 (开发环境)
  {
    path: '/api-debug',
    name: 'ApiDebug',
    component: () => import('@/views/debug/ApiDebug.vue'),
    meta: {
      title: 'API调试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  // 推流API调试页面 (开发环境)
  {
    path: '/publish-debug',
    name: 'PublishDebug',
    component: () => import('@/views/debug/PublishDebug.vue'),
    meta: {
      title: '推流API调试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  // 登录API调试页面 (开发环境)
  {
    path: '/login-debug',
    name: 'LoginDebug',
    component: () => import('@/views/debug/LoginDebug.vue'),
    meta: {
      title: '登录API调试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  // 视频预览测试页面 (开发环境)
  {
    path: '/video-preview-test',
    name: 'VideoPreviewTest',
    component: () => import('@/views/debug/VideoPreviewTest.vue'),
    meta: {
      title: '视频预览测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  // WebRTC推流测试页面 (开发环境)
  {
    path: '/webrtc-stream-test',
    name: 'WebRTCStreamTest',
    component: () => import('@/views/debug/WebRTCStreamTest.vue'),
    meta: {
      title: 'WebRTC推流测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  // RTMP推流测试页面 (开发环境)
  {
    path: '/rtmp-stream-test',
    name: 'RTMPStreamTest',
    component: () => import('@/views/debug/RTMPStreamTest.vue'),
    meta: {
      title: 'RTMP推流测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // 改进的实时RTMP推流测试页面 (开发环境)
  {
    path: '/improved-realtime-rtmp-stream-test',
    name: 'ImprovedRealtimeRTMPStreamTest',
    component: () => import('@/views/debug/ImprovedRealtimeRTMPStreamTest.vue'),
    meta: {
      title: '改进的实时RTMP推流测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // 视频流接收测试页面 (开发环境)
  {
    path: '/video-stream-receiver-test',
    name: 'VideoStreamReceiverTest',
    component: () => import('@/views/debug/VideoStreamReceiverTest.vue'),
    meta: {
      title: '视频流接收测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket端点测试页面 (开发环境)
  {
    path: '/websocket-test',
    name: 'WebSocketTest',
    component: () => import('@/views/debug/WebSocketTest.vue'),
    meta: {
      title: 'WebSocket端点测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket观看端点测试页面 (开发环境)
  {
    path: '/websocket-watcher-test',
    name: 'WebSocketWatcherTest',
    component: () => import('@/views/debug/WebSocketWatcherTest.vue'),
    meta: {
      title: 'WebSocket观看端点测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // 简单WebSocket连接测试页面 (开发环境)
  {
    path: '/simple-websocket-test',
    name: 'SimpleWebSocketTest',
    component: () => import('@/views/debug/SimpleWebSocketTest.vue'),
    meta: {
      title: '简单WebSocket连接测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // 增强版WebRTC流接收测试页面 (开发环境)
  {
    path: '/enhanced-webrtc-receiver-test',
    name: 'EnhancedWebRTCReceiverTest',
    component: () => import('@/views/debug/EnhancedWebRTCReceiverTest.vue'),
    meta: {
      title: '增强版WebRTC流接收测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket消息接收测试页面 (开发环境)
  {
    path: '/websocket-message-test',
    name: 'WebSocketMessageTest',
    component: () => import('@/views/debug/WebSocketMessageTest.vue'),
    meta: {
      title: 'WebSocket消息接收测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket消息分析页面 (开发环境)
  {
    path: '/websocket-message-analyzer',
    name: 'WebSocketMessageAnalyzer',
    component: () => import('@/views/debug/WebSocketMessageAnalyzer.vue'),
    meta: {
      title: 'WebSocket消息分析',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket流接收诊断页面 (开发环境)
  {
    path: '/websocket-stream-diagnostics',
    name: 'WebSocketStreamDiagnostics',
    component: () => import('@/views/debug/WebSocketStreamDiagnostics.vue'),
    meta: {
      title: 'WebSocket流接收诊断',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // 增强版视频流接收诊断页面 (开发环境)
  {
    path: '/enhanced-stream-receiver-diagnostics',
    name: 'EnhancedStreamReceiverDiagnostics',
    component: () => import('@/views/debug/EnhancedStreamReceiverDiagnostics.vue'),
    meta: {
      title: '增强版视频流接收诊断',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebRTC连接诊断工具 (开发环境)
  {
    path: '/webrtc-connection-diagnostics',
    name: 'WebRTCConnectionDiagnostics',
    component: () => import('@/views/debug/WebRTCConnectionDiagnostics.vue'),
    meta: {
      title: 'WebRTC连接诊断工具',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket二进制数据分析工具 (开发环境)
  {
    path: '/websocket-binary-data-analyzer',
    name: 'WebSocketBinaryDataAnalyzer',
    component: () => import('@/views/debug/WebSocketBinaryDataAnalyzer.vue'),
    meta: {
      title: 'WebSocket二进制数据分析工具',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket二进制数据详细分析工具 (开发环境)
  {
    path: '/websocket-binary-data-detailed-analyzer',
    name: 'WebSocketBinaryDataDetailedAnalyzer',
    component: () => import('@/views/debug/WebSocketBinaryDataDetailedAnalyzer.vue'),
    meta: {
      title: 'WebSocket二进制数据详细分析工具',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket v2二进制数据传输测试页面 (开发环境)
  {
    path: '/simple-websocket-binary-test',
    name: 'SimpleWebSocketBinaryTest',
    component: () => import('@/views/debug/SimpleWebSocketBinaryTest.vue'),
    meta: {
      title: 'WebSocket v2二进制数据传输测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket测试报告页面 (开发环境)
  {
    path: '/websocket-test-report',
    name: 'WebSocketTestReport',
    component: () => import('@/views/debug/WebSocketTestReport.vue'),
    meta: {
      title: 'WebSocket测试报告',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket v2推流测试页面 (开发环境)
  {
    path: '/websocket-v2-stream-test',
    name: 'WebSocketV2StreamTest',
    component: () => import('@/views/debug/WebSocketV2StreamTest.vue'),
    meta: {
      title: 'WebSocket v2推流测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket v2观看测试页面 (开发环境)
  {
    path: '/websocket-v2-viewer-test',
    name: 'WebSocketV2ViewerTest',
    component: () => import('@/views/debug/WebSocketV2ViewerTest.vue'),
    meta: {
      title: 'WebSocket v2观看测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },
  
  // WebSocket v2通用测试页面 (开发环境)
  {
    path: '/websocket-v2-general-test',
    name: 'WebSocketV2GeneralTest',
    component: () => import('@/views/debug/WebSocketV2GeneralTest.vue'),
    meta: {
      title: 'WebSocket v2通用测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },

  // WebSocket v2完整功能测试页面 (开发环境)
  {
    path: '/websocket-v2-test',
    name: 'WebSocketV2Test',
    component: () => import('@/views/debug/WebSocketV2Test.vue'),
    meta: {
      title: 'WebSocket v2完整功能测试',
      requiresAuth: false,
      hidden: import.meta.env.PROD // 生产环境隐藏
    }
  },

  // 认证相关路由
  {
    path: '/auth',
    component: () => import('@/layout/AuthLayout.vue'),
    children: [
      {
        path: 'login',
        name: 'Login',
        component: () => import('@/views/auth/Login.vue'),
        meta: {
          title: '登录',
          guest: true,
          requiresAuth: false
        }
      },
      {
        path: 'register',
        name: 'Register',
        component: () => import('@/views/auth/Register.vue'),
        meta: {
          title: '注册',
          guest: true,
          requiresAuth: false
        }
      }
    ]
  },
  // 404页面
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/error/NotFound.vue'),
    meta: {
      title: '页面未找到'
    }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    }
    return { top: 0 }
  }
})

// 路由守卫
router.beforeEach((to, from, next) => {
  // 设置页面标题
  const title = to.meta.title as string
  if (title) {
    document.title = `${title} - 家教平台直播`
  } else {
    document.title = '家教平台直播'
  }

  // 检查是否需要认证
  const requiresAuth = to.matched.some(record => record.meta.requiresAuth)
  const requiredRoles = to.meta.roles as string[] | undefined

  // 从localStorage获取用户信息
  const authData = localStorage.getItem('live-auth')
  let isAuthenticated = false
  let userRole = ''

  if (authData) {
    try {
      const parsedAuth = JSON.parse(authData)
      isAuthenticated = parsedAuth?.isAuthenticated || false
      userRole = parsedAuth?.user?.role || ''
    } catch (error) {
      console.error('解析localStorage中的auth数据失败:', error)
      localStorage.removeItem('live-auth')
    }
  }

  if (requiresAuth && !isAuthenticated) {
    // 需要认证但未登录，重定向到登录页
    next({
      name: 'Login',
      query: { redirect: to.fullPath }
    })
  } else if (isAuthenticated && to.meta.guest) {
    // 已登录但访问guest页面，重定向到首页
    next({ name: 'LiveHome' })
  } else if (requiredRoles && !requiredRoles.includes(userRole)) {
    // 角色权限不足
    next({ name: 'LiveHome' })
  } else {
    next()
  }
})

export default router