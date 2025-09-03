// 路由元数据配置
// 用于支持导航菜单、权限控制、面包屑等功能

export const routeCategories = {
  // 学生端分类
  student: {
    learningCenter: {
      title: '学习中心',
      icon: '📊',
      description: '学习概览和课程管理',
      routes: [
        { path: '/student/dashboard', title: '仪表板', icon: '📈' },
        { path: '/student/courses', title: '我的课程', icon: '📚' },
        { path: '/tasks', title: '任务广场', icon: '🎯' }
      ]
    },
    orderManagement: {
      title: '订单管理',
      icon: '📋',
      description: '订单和交易管理',
      routes: [
        { path: '/student/orders', title: '我的订单', icon: '📝' },
        { path: '/student/transactions', title: '交易记录', icon: '💰' }
      ]
    },
    communication: {
      title: '沟通中心',
      icon: '💬',
      description: '消息和沟通管理',
      routes: [
        { path: '/student/messages', title: '消息中心', icon: '💌' },
        { path: '/student/notifications', title: '通知管理', icon: '🔔' },
        { path: '/student/interviews', title: '面试安排', icon: '🤝' }
      ]
    },
    personal: {
      title: '个人助理',
      icon: '📅',
      description: '个人日程和资料管理',
      routes: [
        { path: '/student/reminder', title: '日程提醒', icon: '⏰' },
        { path: '/student/profile', title: '个人资料', icon: '👤' }
      ]
    },
    social: {
      title: '互动社区',
      icon: '🎯',
      description: '社交互动管理',
      routes: [
        { path: '/student/collects', title: '我的收藏', icon: '⭐' },
        { path: '/student/relations/follows', title: '我的关注', icon: '👥' },
        { path: '/student/likes', title: '点赞管理', icon: '👍' },
        { path: '/student/relations/blocks', title: '黑名单管理', icon: '🚫' }
      ]
    }
  },

  // 教师端分类
  teacher: {
    teachingCenter: {
      title: '教学中心',
      icon: '📊',
      description: '教学概览和数据分析',
      routes: [
        { path: '/teacher/dashboard', title: '仪表板', icon: '📈' },
        { path: '/teacher/analytics', title: '课程分析', icon: '📊' },
        { path: '/teacher/earnings', title: '收入统计', icon: '💰' }
      ]
    },
    courseManagement: {
      title: '课程管理',
      icon: '🎓',
      description: '课程创建和管理',
      routes: [
        { path: '/teacher/courses', title: '课程列表', icon: '📚' },
        { path: '/teacher/courses/create', title: '创建课程', icon: '➕' }
      ]
    },
    taskManagement: {
      title: '任务管理',
      icon: '📚',
      description: '教学任务管理',
      routes: [
        { path: '/teacher/tasks', title: '我的任务', icon: '📝' },
        { path: '/teacher/tasks/create', title: '发布任务', icon: '📤' }
      ]
    },
    orderProcessing: {
      title: '订单交易',
      icon: '💼',
      description: '订单和交易处理',
      routes: [
        { path: '/teacher/orders', title: '接单管理', icon: '📥' },
        { path: '/teacher/transactions', title: '教学交易', icon: '💳' },
        { path: '/teacher/applications', title: '申请管理', icon: '📋' }
      ]
    },
    studentManagement: {
      title: '学生管理',
      icon: '👥',
      description: '学生信息和管理',
      routes: [
        { path: '/teacher/students', title: '学生列表', icon: '👨‍🎓' }
      ]
    },
    communication: {
      title: '沟通中心',
      icon: '💬',
      description: '沟通和信息管理',
      routes: [
        { path: '/teacher/messages', title: '消息中心', icon: '💌' },
        { path: '/teacher/notifications', title: '通知管理', icon: '🔔' },
        { path: '/teacher/interviews', title: '面试安排', icon: '🤝' },
        { path: '/teacher/reminder', title: '日程提醒', icon: '⏰' }
      ]
    },
    personalBrand: {
      title: '个人品牌',
      icon: '🎯',
      description: '个人形象和认证',
      routes: [
        { path: '/teacher/profile', title: '个人资料', icon: '👤' },
        { path: '/teacher/certification', title: '教师认证', icon: '✅' }
      ]
    },
    socialInteraction: {
      title: '社交互动',
      icon: '🎯',
      description: '社交互动管理',
      routes: [
        { path: '/teacher/collects', title: '我的收藏', icon: '⭐' },
        { path: '/teacher/likes', title: '我的点赞', icon: '👍' },
        { path: '/teacher/relations/follows', title: '我的关注', icon: '👥' },
        { path: '/teacher/relations/blocks', title: '黑名单管理', icon: '🚫' }
      ]
    }
  },

  // 管理员端分类
  admin: {
    systemOverview: {
      title: '系统总览',
      icon: '📊',
      description: '平台整体数据和运营',
      routes: [
        { path: '/admin/dashboard', title: '管理仪表板', icon: '📈' },
        { path: '/admin/analytics', title: '数据统计', icon: '📊' },
        { path: '/admin/finance', title: '财务管理', icon: '💰' }
      ]
    },
    userManagement: {
      title: '用户管理',
      icon: '👥',
      description: '用户和权限管理',
      routes: [
        { path: '/admin/users', title: '用户管理', icon: '👤' },
        { path: '/admin/teacher-verify', title: '教师审核', icon: '✅' }
      ]
    },
    contentManagement: {
      title: '内容管理',
      icon: '📚',
      description: '内容和业务管理',
      routes: [
        { path: '/admin/courses', title: '课程管理', icon: '📚' },
        { path: '/admin/orders', title: '订单管理', icon: '📝' }
      ]
    },
    systemManagement: {
      title: '系统管理',
      icon: '🔧',
      description: '系统和配置管理',
      routes: [
        { path: '/admin/settings', title: '系统设置', icon: '⚙️' },
        { path: '/admin/logs', title: '系统日志', icon: '📋' },
        { path: '/admin/notifications', title: '通知管理', icon: '🔔' },
        { path: '/admin/collects', title: '收藏管理', icon: '⭐' },
        { path: '/admin/relations/follows', title: '关注管理', icon: '👥' },
        { path: '/admin/relations/blocks', title: '黑名单管理', icon: '🚫' },
        { path: '/admin/likes', title: '点赞管理', icon: '👍' }
      ]
    },
    operationTools: {
      title: '运营工具',
      icon: '📅',
      description: '运营支持工具',
      routes: [
        { path: '/admin/reminder', title: '日程提醒', icon: '⏰' }
      ]
    }
  }
}

// 路由权限配置
export const routePermissions = {
  student: [
    { path: '/student/dashboard', roles: ['student'] },
    { path: '/student/courses', roles: ['student'] },
    { path: '/student/orders', roles: ['student'] },
    { path: '/student/transactions', roles: ['student'] },
    { path: '/student/messages', roles: ['student'] },
    { path: '/student/notifications', roles: ['student'] },
    { path: '/student/interviews', roles: ['student'] },
    { path: '/student/reminder', roles: ['student'] },
    { path: '/student/profile', roles: ['student'] },
    { path: '/student/collects', roles: ['student'] },
    { path: '/student/relations/follows', roles: ['student'] },
    { path: '/student/relations/blocks', roles: ['student'] },
    { path: '/student/likes', roles: ['student'] }
  ],
  teacher: [
    { path: '/teacher/dashboard', roles: ['teacher'] },
    { path: '/teacher/analytics', roles: ['teacher'] },
    { path: '/teacher/earnings', roles: ['teacher'] },
    { path: '/teacher/courses', roles: ['teacher'] },
    { path: '/teacher/courses/create', roles: ['teacher'] },
    { path: '/teacher/tasks', roles: ['teacher'] },
    { path: '/teacher/tasks/create', roles: ['teacher'] },
    { path: '/teacher/orders', roles: ['teacher'] },
    { path: '/teacher/transactions', roles: ['teacher'] },
    { path: '/teacher/applications', roles: ['teacher'] },
    { path: '/teacher/students', roles: ['teacher'] },
    { path: '/teacher/messages', roles: ['teacher'] },
    { path: '/teacher/notifications', roles: ['teacher'] },
    { path: '/teacher/interviews', roles: ['teacher'] },
    { path: '/teacher/reminder', roles: ['teacher'] },
    { path: '/teacher/profile', roles: ['teacher'] },
    { path: '/teacher/certification', roles: ['teacher'] },
    { path: '/teacher/collects', roles: ['teacher'] },
    { path: '/teacher/likes', roles: ['teacher'] },
    { path: '/teacher/relations/follows', roles: ['teacher'] },
    { path: '/teacher/relations/blocks', roles: ['teacher'] }
  ],
  admin: [
    { path: '/admin/dashboard', roles: ['admin'] },
    { path: '/admin/analytics', roles: ['admin'] },
    { path: '/admin/finance', roles: ['admin'] },
    { path: '/admin/users', roles: ['admin'] },
    { path: '/admin/teacher-verify', roles: ['admin'] },
    { path: '/admin/courses', roles: ['admin'] },
    { path: '/admin/orders', roles: ['admin'] },
    { path: '/admin/settings', roles: ['admin'] },
    { path: '/admin/logs', roles: ['admin'] },
    { path: '/admin/notifications', roles: ['admin'] },
    { path: '/admin/collects', roles: ['admin'] },
    { path: '/admin/relations/follows', roles: ['admin'] },
    { path: '/admin/relations/blocks', roles: ['admin'] },
    { path: '/admin/likes', roles: ['admin'] },
    { path: '/admin/reminder', roles: ['admin'] }
  ]
}

// 面包屑配置
export const breadcrumbConfig = {
  '/student/dashboard': ['学习中心', '仪表板'],
  '/student/courses': ['学习中心', '我的课程'],
  '/student/orders': ['订单管理', '我的订单'],
  '/student/transactions': ['订单管理', '交易记录'],
  '/student/messages': ['沟通中心', '消息中心'],
  '/student/notifications': ['沟通中心', '通知管理'],
  '/student/interviews': ['沟通中心', '面试安排'],
  '/student/reminder': ['个人助理', '日程提醒'],
  '/student/profile': ['个人助理', '个人资料'],
  '/student/collects': ['互动社区', '我的收藏'],
  '/student/relations/follows': ['互动社区', '我的关注'],
  '/student/likes': ['互动社区', '点赞管理'],
  '/student/relations/blocks': ['互动社区', '黑名单管理'],

  '/teacher/dashboard': ['教学中心', '仪表板'],
  '/teacher/analytics': ['教学中心', '课程分析'],
  '/teacher/earnings': ['教学中心', '收入统计'],
  '/teacher/courses': ['课程管理', '课程列表'],
  '/teacher/courses/create': ['课程管理', '创建课程'],
  '/teacher/tasks': ['任务管理', '我的任务'],
  '/teacher/tasks/create': ['任务管理', '发布任务'],
  '/teacher/orders': ['订单交易', '接单管理'],
  '/teacher/transactions': ['订单交易', '教学交易'],
  '/teacher/applications': ['订单交易', '申请管理'],
  '/teacher/students': ['学生管理', '学生列表'],
  '/teacher/messages': ['沟通安排', '消息中心'],
  '/teacher/notifications': ['沟通安排', '通知管理'],
  '/teacher/interviews': ['沟通安排', '面试安排'],
  '/teacher/reminder': ['沟通安排', '日程提醒'],
  '/teacher/profile': ['个人品牌', '个人资料'],
  '/teacher/certification': ['个人品牌', '教师认证'],
  '/teacher/collects': ['社交互动', '我的收藏'],
  '/teacher/likes': ['社交互动', '我的点赞'],
  '/teacher/relations/follows': ['社交互动', '我的关注'],
  '/teacher/relations/blocks': ['社交互动', '黑名单管理'],

  '/admin/dashboard': ['系统总览', '管理仪表板'],
  '/admin/analytics': ['系统总览', '数据统计'],
  '/admin/finance': ['系统总览', '财务管理'],
  '/admin/users': ['用户管理', '用户管理'],
  '/admin/teacher-verify': ['用户管理', '教师审核'],
  '/admin/courses': ['内容管理', '课程管理'],
  '/admin/orders': ['内容管理', '订单管理'],
  '/admin/settings': ['系统管理', '系统设置'],
  '/admin/logs': ['系统管理', '系统日志'],
  '/admin/notifications': ['系统管理', '通知管理'],
  '/admin/collects': ['系统管理', '收藏管理'],
  '/admin/relations/follows': ['系统管理', '关注管理'],
  '/admin/relations/blocks': ['系统管理', '黑名单管理'],
  '/admin/likes': ['系统管理', '点赞管理'],
  '/admin/reminder': ['运营工具', '日程提醒']
}

// 快捷操作配置
export const quickActions = {
  student: [
    { title: '查找课程', path: '/tasks', icon: '🔍', color: '#409EFF' },
    { title: '我的订单', path: '/student/orders', icon: '📝', color: '#67C23A' },
    { title: '消息中心', path: '/student/messages', icon: '💬', color: '#E6A23C' }
  ],
  teacher: [
    { title: '发布课程', path: '/teacher/courses/create', icon: '➕', color: '#409EFF' },
    { title: '发布任务', path: '/teacher/tasks/create', icon: '📤', color: '#67C23A' },
    { title: '查看订单', path: '/teacher/orders', icon: '📋', color: '#E6A23C' }
  ],
  admin: [
    { title: '审核教师', path: '/admin/teacher-verify', icon: '✅', color: '#409EFF' },
    { title: '数据统计', path: '/admin/analytics', icon: '📊', color: '#67C23A' },
    { title: '用户管理', path: '/admin/users', icon: '👥', color: '#E6A23C' }
  ]
}