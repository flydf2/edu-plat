# 线下家教平台新页面开发分析

## 一、现有页面结构分析
通过查看路由配置和视图文件，现有页面结构如下：

### 基础页面
- Home.vue (首页)
- About.vue (关于我们)
- Contact.vue (联系我们)
- Login.vue (登录)
- Register.vue (注册)

### 学生页面
- Dashboard.vue (学生仪表板)
- CourseList.vue (课程列表)
- CourseDetail.vue (课程详情)
- OrderList.vue (订单列表)
- Profile.vue (个人资料)
- Progress.vue (学习进度)
- Messages.vue (消息)
- MessagesNotification.vue (消息通知)

### 老师页面
- Dashboard.vue (教师仪表板)
- Certification.vue (教师认证)
- CourseManage.vue (课程管理)
- CourseManagement.vue (课程管理)
- CreateCourse.vue (创建课程)
- CourseDetail.vue (课程详情)
- CourseContent.vue (课程内容管理)
- Profile.vue (个人资料)
- ProfileSetup.vue (个人资料设置)
- StudentManagement.vue (学生管理)
- StudentDetail.vue (学生详情)
- Messages.vue (消息)
- Analytics.vue (分析)
- Earnings.vue (收益)

## 二、需要新开发的页面
基于家教平台的功能需求，需要开发以下新页面：

### 1. 老师信息展示页面
- **文件路径**：src/views/common/TeacherList.vue
- **功能**：展示所有老师的相关信息，包括资质、教学科目、经验等
- **访问路径**：/teachers
- **权限**：公开访问

### 2. 学生任务发布页面
- **文件路径**：src/views/student/CreateTask.vue
- **功能**：学生发布家教任务，包括时间、地点(定位)、人数、金额、任务描述、学科、年级等信息
- **访问路径**：/student/tasks/create
- **权限**：学生角色

### 3. 老师任务发布页面
- **文件路径**：src/views/teacher/CreateTeachingTask.vue
- **功能**：老师发布教学任务，包括时间、地点(范围)、参与人数、金额、教学范围、学科、年级、效果等信息
- **访问路径**：/teacher/tasks/create
- **权限**：老师角色

### 4. 任务列表页面
- **文件路径**：src/views/common/TaskList.vue
- **功能**：展示任务列表，支持筛选和搜索
- **访问路径**：/tasks
- **权限**：公开访问，但接单功能需登录

### 5. 任务详情页面
- **文件路径**：src/views/common/TaskDetail.vue
- **功能**：展示任务详细信息，提供接单功能，显示已接单用户列表
- **访问路径**：/tasks/:id
- **权限**：公开访问，但接单功能需登录

### 6. 腾讯会议面试页面
- **文件路径**：src/views/common/MeetingRoom.vue
- **功能**：集成腾讯会议SDK，提供视频面试功能
- **访问路径**：/meetings/:id
- **权限**：参与面试的老师和学生

### 7. 任务确认页面
- **文件路径**：src/views/common/TaskConfirmation.vue
- **功能**：双方确认任务，可选择跳过面试直接确认
- **访问路径**：/tasks/:id/confirm
- **权限**：任务相关的老师和学生

### 8. 签到页面
- **文件路径**：src/views/common/Checkin.vue
- **功能**：老师或学生到达指定地点后签到
- **访问路径**：/tasks/:id/checkin
- **权限**：任务相关的老师和学生

### 9. 任务完成确认页面
- **文件路径**：src/views/common/TaskCompletion.vue
- **功能**：课程完成后，老师确认学生验证码，完成交易
- **访问路径**：/tasks/:id/complete
- **权限**：任务相关的老师

## 三、现有页面修改
除了新开发页面外，还需要对现有页面进行以下修改：

1. **Register.vue**：修改注册流程，支持选择老师/学生角色
2. **Messages.vue**：添加消息发送限制功能(学生3次/老师无限制)
3. **TeacherDashboard.vue**和**StudentDashboard.vue**：添加任务相关的统计和快捷入口
4. **Profile.vue**：完善用户资料，添加与家教相关的信息

## 四、路由配置修改
需要在以下路由文件中添加新路由：

1. **src/router/index.ts**：添加公共任务相关路由
2. **src/router/student.js**：添加学生任务发布路由
3. **src/router/teacher.js**：添加老师任务发布路由

## 五、开发优先级建议
1. 老师信息展示页面和任务发布页面(高优先级)
2. 任务列表和详情页面(中高优先级)
3. 签到和任务完成确认页面(中优先级)
4. 腾讯会议面试页面(中低优先级)
5. 其他功能优化(低优先级)