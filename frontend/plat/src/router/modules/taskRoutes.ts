import type { RouteRecordRaw } from 'vue-router';

const taskRoutes: RouteRecordRaw[] = [
  {
    path: '/task-management',
    name: 'TaskManagement',
    component: () => import('@/views/task/teacher/TaskManagement.vue'),
    meta: {
      title: '任务管理',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: '/create-task',
    name: 'CreateTask',
    component: () => import('@/views/task/teacher/CreateTask.vue'),
    meta: {
      title: '创建任务',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: '/edit-task/:id',
    name: 'EditTask',
    component: () => import('@/views/task/teacher/CreateTask.vue'),
    meta: {
      title: '编辑任务',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: '/task/:id',
    name: 'TaskDetail',
    component: () => import('@/views/task/common/TaskDetail.vue'),
    meta: {
      title: '任务详情',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: '/orders',
    name: 'Orders',
    component: () => import('@/views/task/teacher/Orders.vue'),
    meta: {
      title: '接单管理',
      requiresAuth: true,
      role: 'teacher'
    }
  },
  {
    path: '/orders/:id',
    name: 'OrdersDetail',
    component: () => import('@/views/task/teacher/OrdersDetail.vue'),
    meta: {
      title: '订单详情',
      requiresAuth: true,
      role: 'teacher'
    }
  }
];

export default taskRoutes;