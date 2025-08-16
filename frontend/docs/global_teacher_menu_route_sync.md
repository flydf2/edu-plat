# 教师端菜单路由同步更新文档

## 变更说明

本次更新针对教师端布局组件`TeacherLayout.vue`中的导航栏进行了重构，按照对象类型、功能性以及业务场景对路由进行了分类整理，并重新设计了导航菜单的展示方式。

## 变更内容

### 1. 导航结构重构

将原来的扁平结构导航改为分组下拉菜单结构，使导航更加清晰和易于使用。新的导航结构将路由分为以下几个主要类别：

- **概览**：仪表板、课程分析、收入统计
- **课程管理**：课程列表、创建课程
- **教学任务**：我的任务、发布任务
- **订单交易**：接单管理、教学交易、申请管理
- **学生管理**：学生列表
- **沟通安排**：消息中心、通知管理、面试安排、日程提醒
- **社交互动**：我的收藏、我的点赞、我的关注、黑名单管理
- **个人设置**：个人资料、教师认证

### 2. 样式优化

添加了下拉菜单的CSS样式，包括：
- 悬停显示子菜单效果
- 白色背景子菜单，与顶部导航栏绿色背景形成对比
- 子菜单项的悬停背景色变化
- 调整了菜单项之间的间距和字体大小

### 3. 导航文本优化

优化了部分导航项的文本描述，使其更加直观和一致，例如：
- 将"课程管理"保留作为分组标题，子菜单显示为"课程列表"和"创建课程"
- 将"关注管理"改为"我的关注"，"点赞管理"改为"我的点赞"等

## 实现细节

### 主要代码变更

1. 将原有的扁平化`<ul>`列表替换为带分组的结构，每个分组包含标题和子内容：

```html
<li class="nav-group">
  <div class="nav-group-title">概览</div>
  <div class="nav-group-content">
    <router-link to="/teacher/dashboard">仪表板</router-link>
    <router-link to="/teacher/analytics">课程分析</router-link>
    <router-link to="/teacher/earnings">收入统计</router-link>
  </div>
</li>
```

2. 添加了下拉菜单的CSS样式：

```scss
.nav-group {
  position: relative;
  
  .nav-group-content {
    position: absolute;
    top: 100%;
    left: 0;
    background-color: white;
    color: #333;
    display: none;
    
    // 其他样式属性
  }
  
  &:hover .nav-group-content {
    display: block;
  }
}
```

## 路由映射关系

以下是新的导航分组与`teacher.js`中路由的映射关系：

| 导航分组 | 导航项 | 路由名称 | 路由路径 |
|---------|-------|---------|---------|
| 概览 | 仪表板 | TeacherDashboard | /teacher/dashboard |
| 概览 | 课程分析 | TeacherAnalytics | /teacher/analytics |
| 概览 | 收入统计 | TeacherEarnings | /teacher/earnings |
| 课程管理 | 课程列表 | TeacherCourseManagement | /teacher/courses |
| 课程管理 | 创建课程 | TeacherCreateCourse | /teacher/courses/create |
| 教学任务 | 我的任务 | TeacherTaskManagement | /teacher/tasks |
| 教学任务 | 发布任务 | TeacherCreateTask | /teacher/tasks/create |
| 订单交易 | 接单管理 | TeacherOrders | /teacher/orders |
| 订单交易 | 教学交易 | TeacherTransactions | /teacher/transactions |
| 订单交易 | 申请管理 | ApplicationManagement | /teacher/applications |
| 学生管理 | 学生列表 | TeacherStudentManagement | /teacher/students |
| 沟通安排 | 消息中心 | TeacherMessages | /teacher/messages |
| 沟通安排 | 通知管理 | TeacherNotifications | /teacher/notifications |
| 沟通安排 | 面试安排 | TeacherInterviews | /teacher/interviews |
| 沟通安排 | 日程提醒 | TeacherReminder | /teacher/reminder |
| 社交互动 | 我的收藏 | TeacherCollects | /teacher/collects |
| 社交互动 | 我的点赞 | TeacherLikeList | /teacher/likes |
| 社交互动 | 我的关注 | TeacherFollowList | /teacher/relations/follows |
| 社交互动 | 黑名单管理 | TeacherBlockList | /teacher/relations/blocks |
| 个人设置 | 个人资料 | TeacherProfile | /teacher/profile |
| 个人设置 | 教师认证 | TeacherCertification | /teacher/certification |

## 注意事项

1. 导航栏的分组是基于功能和业务场景进行的逻辑分类，便于教师用户快速找到所需功能
2. 所有原有路由均被保留，仅调整了展示方式，不会影响现有功能
3. 下拉菜单在鼠标悬停时显示，提高了空间利用率
4. 子菜单使用白色背景和深色文字，提高了可读性

## 变更影响

此次变更使教师端的导航结构更加清晰和有条理，减少了导航栏的视觉复杂度，同时通过分组形式将相关功能聚合，提高了用户查找和使用功能的效率。