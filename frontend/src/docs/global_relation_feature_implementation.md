# 关系功能实现文档

## 功能概述

本实现为系统添加了关系功能，包含关注和拉黑两个子功能。用户可以查看自己的关注列表和拉黑列表，并进行取消关注或取消拉黑操作。

## 组件开发

### 关注列表组件 (FollowList.vue)

- 实现路径: `src/views/relation/FollowList.vue`
- 功能:
  - 分页展示用户的关注列表
  - 显示关注用户的基本信息（头像、名称、ID）
  - 显示关注时间
  - 提供取消关注功能
- 技术要点:
  - 使用Element Plus的Table、Pagination、Avatar等组件
  - Vue 3 Composition API
  - 响应式布局
  - 加载状态和错误处理

### 拉黑列表组件 (BlockList.vue)

- 实现路径: `src/views/relation/BlockList.vue`
- 功能:
  - 分页展示用户的拉黑列表
  - 显示被拉黑用户的基本信息（头像、名称、ID）
  - 显示拉黑时间
  - 提供取消拉黑功能
- 技术要点:
  - 使用Element Plus的Table、Pagination、Avatar等组件
  - Vue 3 Composition API
  - 响应式布局
  - 加载状态和错误处理

## 路由配置

为三个角色（管理员、学生、教师）分别添加了关系功能的路由入口：

### 管理员路由 (admin.js)

```javascript
// 关系管理
{
  path: 'relations',
  name: 'AdminRelations',
  meta: {
    title: '关系管理',
    requiresAuth: true,
    roles: ['admin']
  },
  children: [
    {
      path: 'follows',
      name: 'AdminFollowList',
      component: () => import('../views/relation/FollowList.vue'),
      meta: {
        title: '关注列表',
        requiresAuth: true,
        roles: ['admin']
      }
    },
    {
      path: 'blocks',
      name: 'AdminBlockList',
      component: () => import('../views/relation/BlockList.vue'),
      meta: {
        title: '拉黑列表',
        requiresAuth: true,
        roles: ['admin']
      }
    }
  ]
}
```

### 学生路由 (student.js)

```javascript
// 关系管理
{
  path: 'relations',
  name: 'StudentRelations',
  meta: {
    title: '关系管理',
    requiresAuth: true,
    roles: ['student']
  },
  children: [
    {
      path: 'follows',
      name: 'StudentFollowList',
      component: () => import('../views/relation/FollowList.vue'),
      meta: {
        title: '我的关注',
        requiresAuth: true,
        roles: ['student']
      }
    },
    {
      path: 'blocks',
      name: 'StudentBlockList',
      component: () => import('../views/relation/BlockList.vue'),
      meta: {
        title: '我的拉黑',
        requiresAuth: true,
        roles: ['student']
      }
    }
  ]
}
```

### 教师路由 (teacher.js)

```javascript
// 关系管理
{
  path: 'relations',
  name: 'TeacherRelations',
  meta: {
    title: '关系管理',
    requiresAuth: true,
    roles: ['teacher']
  },
  children: [
    {
      path: 'follows',
      name: 'TeacherFollowList',
      component: () => import('../views/relation/FollowList.vue'),
      meta: {
        title: '我的关注',
        requiresAuth: true,
        roles: ['teacher']
      }
    },
    {
      path: 'blocks',
      name: 'TeacherBlockList',
      component: () => import('../views/relation/BlockList.vue'),
      meta: {
        title: '我的拉黑',
        requiresAuth: true,
        roles: ['teacher']
      }
    }
  ]
}
```

## API接口使用

组件中使用了以下API接口：

1. 获取关注列表: `GET /api/v1/follows/my`
   - 参数: page, page_size
   - 功能: 分页获取当前用户的关注列表

2. 取消关注: `DELETE /api/v1/follows/{userId}`
   - 参数: userId (路径参数)
   - 功能: 取消对指定用户的关注

3. 获取拉黑列表: `GET /api/v1/blocks/my`
   - 参数: page, page_size
   - 功能: 分页获取当前用户的拉黑列表

4. 取消拉黑: `DELETE /api/v1/blocks/{userId}`
   - 参数: userId (路径参数)
   - 功能: 取消对指定用户的拉黑

## 技术要点

1. Vue 3 Composition API
2. TypeScript类型约束
3. Element Plus组件库的使用
4. 响应式布局
5. 分页功能实现
6. 加载状态和错误处理
7. 基于角色的权限控制
8. 组件化开发

## 后续优化

1. 添加用户搜索和关注/拉黑功能
2. 优化列表加载性能
3. 添加批量操作功能
4. 完善异常处理机制