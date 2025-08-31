import { createRouter, createWebHistory } from 'vue-router';
import type { RouteRecordRaw } from 'vue-router';

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: '/dashboard'
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/Dashboard.vue'),
    meta: {
      title: '统计仪表板',
      icon: 'dashboard'
    }
  },
  {
    path: '/traces',
    name: 'TraceList',
    component: () => import('@/views/TraceList.vue'),
    meta: {
      title: '链路列表',
      icon: 'list'
    }
  },
  {
    path: '/traces/:traceId',
    name: 'TraceDetail',
    component: () => import('@/views/TraceDetail.vue'),
    meta: {
      title: '链路详情',
      icon: 'detail'
    },
    props: true
  },
  {
    path: '/topology',
    name: 'ServiceTopology',
    component: () => import('@/views/ServiceTopology.vue'),
    meta: {
      title: '服务拓扑',
      icon: 'topology'
    }
  },
  {
    path: '/search',
    name: 'Search',
    component: () => import('@/views/Search.vue'),
    meta: {
      title: '链路搜索',
      icon: 'search'
    }
  }
];

const router = createRouter({
  history: createWebHistory(),
  routes
});

// 路由守卫
router.beforeEach((to, from, next) => {
  // 设置页面标题
  if (to.meta.title) {
    document.title = `${to.meta.title} - Trace Service`;
  }
  
  next();
});

export default router;
