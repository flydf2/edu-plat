# 路由系统重构文档

## 重构概述

本次重构将原有的单一路由文件拆分为模块化的路由系统，提高了代码的可维护性和可扩展性。

## 文件结构

```
src/router/
├── index.ts           # 主路由配置文件
├── admin.js           # 管理员路由模块
├── student.js         # 学生路由模块
├── teacher.js         # 教师路由模块
└── utils.js           # 路由工具函数
```

## 架构特点

### 1. 模块化设计
- **主路由**: `index.ts` 负责整体路由配置和全局守卫
- **子路由模块**: 按角色分离，每个角色独立管理自己的路由
- **工具函数**: 统一的路由相关工具函数

### 2. 嵌套路由结构
```javascript
/student                    # 学生布局组件
├── /student/dashboard      # 学生仪表板
├── /student/courses        # 课程列表
├── /student/courses/:id    # 课程详情
├── /student/orders         # 订单列表
├── /student/profile        # 个人资料
├── /student/progress       # 学习进度
└── /student/messages       # 消息中心
```

### 3. 权限控制
- **requiresAuth**: 需要登录认证
- **role**: 特定角色权限
- **guest**: 游客页面（已登录用户重定向）

## 路由配置

### 基础路由
```javascript
const baseRoutes = [
  { path: '/', name: 'Home', component: Home },
  { path: '/about', name: 'About', component: About },
  { path: '/contact', name: 'Contact', component: Contact },
  { path: '/login', name: 'Login', component: Login },
  { path: '/register', name: 'Register', component: Register }
]
```

### 角色路由
每个角色都有独立的布局组件和子路由：

#### 学生路由 (`/student/*`)
- Dashboard - 仪表板
- Courses - 课程管理
- Orders - 订单管理
- Profile - 个人资料
- Progress - 学习进度
- Messages - 消息中心

#### 教师路由 (`/teacher/*`)
- Dashboard - 仪表板
- Courses - 课程管理
- Students - 学生管理
- Profile - 个人资料
- Earnings - 收入统计
- Analytics - 课程分析
- Messages - 消息中心

#### 管理员路由 (`/admin/*`)
- Dashboard - 仪表板
- Users - 用户管理
- Courses - 课程管理
- Orders - 订单管理
- Settings - 系统设置
- Analytics - 数据统计
- Finance - 财务管理
- Messages - 消息管理
- Logs - 系统日志

## 路由守卫

### 全局前置守卫
```javascript
router.beforeEach((to, from, next) => {
  // 1. 设置页面标题
  // 2. 检查认证状态
  // 3. 验证角色权限
  // 4. 处理重定向逻辑
})
```

### 权限验证逻辑
1. **公共路由**: 无需认证，所有用户可访问
2. **需要认证**: 检查用户登录状态
3. **角色验证**: 检查用户角色是否匹配
4. **游客页面**: 已登录用户重定向到对应仪表板

## 工具函数

### `getDefaultRoute(role)`
根据用户角色获取默认路由路径

### `hasPermission(route, user)`
检查用户是否有权限访问特定路由

### `getBreadcrumbs(route)`
生成当前路由的面包屑导航

### `generateMenuItems(role)`
根据角色生成侧边栏菜单项

## 使用示例

### 路由跳转
```javascript
// 编程式导航
router.push({ name: 'StudentDashboard' })
router.push('/student/courses/123')

// 角色默认路由
const defaultRoute = getDefaultRoute(userRole)
router.push(defaultRoute)
```

### 权限检查
```javascript
import { hasPermission } from '@/router/utils'

const canAccess = hasPermission(route, user)
if (!canAccess) {
  // 处理无权限访问
}
```

### 菜单生成
```javascript
import { generateMenuItems } from '@/router/utils'

const menuItems = generateMenuItems('student')
// 渲染侧边栏菜单
```

## 路由元信息

每个路由都包含丰富的元信息：

```javascript
{
  path: 'dashboard',
  name: 'StudentDashboard',
  component: Dashboard,
  meta: {
    title: '学生仪表板',        // 页面标题
    requiresAuth: true,        // 需要认证
    role: 'student',          // 角色权限
    icon: 'Dashboard',        // 图标（用于菜单）
    breadcrumb: '仪表板'      // 面包屑显示
  }
}
```

## 性能优化

### 1. 懒加载
所有组件都使用动态导入实现懒加载：
```javascript
component: () => import('../views/student/Dashboard.vue')
```

### 2. 路由预加载
关键路由组件可以设置预加载策略

### 3. 代码分割
按角色分割路由文件，减少初始加载体积

## 扩展指南

### 添加新路由
1. 在对应的角色路由文件中添加路由配置
2. 更新 `utils.js` 中的菜单配置
3. 添加对应的组件文件
4. 更新权限配置

### 添加新角色
1. 创建新的路由模块文件
2. 在 `index.ts` 中导入并配置
3. 更新工具函数中的角色映射
4. 添加对应的布局组件

## 注意事项

1. **路径一致性**: 子路由路径不要包含父路径前缀
2. **命名规范**: 路由名称使用驼峰式，包含角色前缀
3. **权限验证**: 确保所有需要权限的路由都设置了正确的meta信息
4. **错误处理**: 404路由应该放在最后，使用通配符匹配

## 测试建议

1. **路由跳转**: 测试所有路由是否可正常访问
2. **权限控制**: 测试不同角色的访问权限
3. **重定向**: 测试登录/登出时的重定向逻辑
4. **面包屑**: 测试多级路由的面包屑显示

## 更新日志

- **v1.0** - 初始路由重构
- **v1.1** - 添加权限控制和工具函数
- **v1.2** - 完善子路由和菜单配置 