# TaskDetail页面申请按钮交互优化

## 修改内容

修改了TaskDetail.vue页面中的申请按钮逻辑，主要针对不同申请状态的按钮交互进行了优化：

1. **等待审核状态按钮**：
   - 移除了原有的`disabled`属性
   - 添加了动态class绑定：`:class="['cursor-pointer', applicationStatus === 'pending' ? 'is-disabled' : '']"`
   - 保留了点击事件`@click="viewApplicationDetail"`
   - 视觉上保持置灰状态，但实际上可以点击进入申请详情页面

2. **已审核状态按钮**：
   - 移除了原有的`disabled`属性
   - 保留了`class="cursor-pointer"`和点击事件`@click="viewApplicationDetail"`
   - 现在按钮可以正常点击并进入申请详情页面

## 实现代码

```html
<!-- 等待审核状态按钮 -->
<el-button 
  :class="['cursor-pointer', applicationStatus === 'pending' ? 'is-disabled' : '']"
  v-else-if="applicationStatus === 'pending'"
  @click="viewApplicationDetail"
>
  <el-icon><Clock /></el-icon>
  等待审核
</el-button>

<!-- 已审核状态按钮 -->
<el-button 
  class="cursor-pointer"
  v-else
  @click="viewApplicationDetail"
>
  <el-icon><Check /></el-icon>
  {{ applicationStatus === 'approved' ? '已通过' : '已申请' }}
</el-button>
```

## 功能说明

1. 等待审核状态的按钮会显示为置灰样式（通过`is-disabled`类），但仍然可以点击
2. 点击任何状态下的申请按钮都会调用`viewApplicationDetail`方法，该方法会检查`currentApplicationId`，如果存在则跳转到申请详情页面`/application/:id`
3. 这样用户可以方便地查看自己的申请详情，无论申请处于什么状态

## 影响范围

- 仅影响TaskDetail.vue页面中申请按钮的交互行为
- 不影响其他页面或功能
- TypeScript编译检查中存在的其他无关错误不影响此功能的正常使用

## 注意事项

1. 请确保`currentApplicationId`在用户有申请记录时正确设置
2. 申请详情页面路由`/application/:id`必须存在且能正确显示申请信息
3. 如果需要调整按钮样式，可以修改CSS中的`.cursor-pointer`和`.is-disabled`类