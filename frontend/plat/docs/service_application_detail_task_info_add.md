# 申请详情页面任务信息添加记录

## 修改背景

根据需求，需要在申请详情页面的申请详情信息下方增加任务详情信息，以便用户能够更全面地了解当前申请相关的任务信息。

## 修改内容

在`ApplicationDetail.vue`文件中，于原有的申请详情区域下方添加了新的任务详情区域，具体修改如下：

1. 在申请详情区域的`</div>`标签前添加了新的任务详情区域
2. 任务详情区域使用与申请详情相同的`detail-section`样式类，保持页面风格一致性
3. 在任务详情区域内，添加了以下信息：
   - 任务标题：从`selectedApplication.task?.title`获取
   - 任务类型：通过`formatSubject`和`formatGrade`函数格式化`selectedApplication.task?.subject`和`selectedApplication.task?.grade`
   - 发布时间：通过`formatDate`函数格式化`selectedApplication.task?.created_at`
   - 发布人：从`selectedApplication.task?.user?.nickname`或`selectedApplication.task?.user?.username`获取
   - 服务周期：从`selectedApplication.service_period`获取
   - 合作金额：从`selectedApplication.final_price`或`selectedApplication.price_offer`获取

## 技术实现

修改使用了与原申请详情区域相同的布局结构（`info-grid`和`info-item`），确保视觉一致性。同时，对所有可能为null或undefined的属性都使用了可选链操作符`?.`和默认值`||`，避免页面渲染错误。

## 验证结果

1. TypeScript编译检查通过（`npx tsc -b`，退出码0）
2. Vite构建成功（`npx vite build`，退出码0）
3. 开发服务器运行正常，浏览器预览无错误

## 页面效果

修改后，申请详情页面现在包含两个主要信息区域：
1. 申请详情：显示申请ID、任务ID、申请时间等申请相关信息
2. 任务详情：显示任务标题、任务类型、发布时间、发布人等任务相关信息

这两个区域使用相同的布局和样式，使页面整体风格统一，同时为用户提供了更全面的信息展示。