# 申请记录查看按钮功能添加

## 修改说明
- 文件路径: src/views/task/common/TaskDetail.vue
- 修改时间: 2024年
- 功能描述: 在申请记录区域添加"点击查看"按钮，实现点击跳转到申请详情页面

## 具体修改
1. 在申请记录的每个申请项中添加了查看按钮:
```html
<el-button type="primary" size="small" @click="viewApplicationDetail(app.id)">
  点击查看
</el-button>
```

2. 修改了viewApplicationDetail方法，使其接收申请ID参数并跳转:
```javascript
const viewApplicationDetail = (applicationId) => {
  router.push(`/application/${applicationId}`);
};
```

3. 添加了按钮样式容器(status-actions)以美化布局