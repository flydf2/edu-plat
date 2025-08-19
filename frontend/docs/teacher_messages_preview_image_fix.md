# 教师消息中心图片预览功能优化

## 修改背景
原有的图片预览功能使用了直接操作DOM和组件实例的方式，不符合Vue 3和Element Plus的最佳实践，存在潜在的内存泄漏风险。

## 修改内容
1. 将动态创建对话框的方式改为声明式组件方式
2. 添加响应式状态管理对话框显示/隐藏和预览图片URL
3. 简化预览图片方法，使其只更新状态而不直接操作组件实例
4. 在模板中添加对话框和图片组件的声明式定义

## 具体修改
- 添加了两个响应式状态: `imageDialogVisible` 和 `previewImageUrl`
- 修改了 `previewImage` 方法，使其更简洁高效
- 在模板中添加了 `<el-dialog>` 和 `<el-image>` 组件

## 修改影响
- 提高了代码的可读性和可维护性
- 避免了潜在的内存泄漏问题
- 更好地符合Vue 3的响应式编程范式
- 确保了组件完整的生命周期管理

## 实现代码
### 脚本部分修改
```typescript
// 旧代码
const previewImage = (url: string) => {
  const imageDialog = ElDialog({
    title: '图片预览',
    visible: true,
    width: '80%',
    appendToBody: true,
    onClose: () => imageDialog.close()
  })
  
  imageDialog.$slots.default = () => (
    <ElImage
      src={url}
      previewSrcList={[url]}
      fit="contain"
      style={{ width: '100%', height: 'calc(100vh - 150px)' }}
    />
  )
  
  imageDialog.open()
}

// 新代码
// 预览图片相关状态
const imageDialogVisible = ref(false)
const previewImageUrl = ref('')

// 预览图片方法
const previewImage = (url: string) => {
  previewImageUrl.value = url
  imageDialogVisible.value = true
}
```

### 模板部分添加
```vue
<!-- 图片预览对话框 -->
<el-dialog
  v-model="imageDialogVisible"
  title="图片预览"
  width="80%"
  append-to-body
>
  <el-image
    :src="previewImageUrl"
    :preview-src-list="[previewImageUrl]"
    fit="contain"
    style="width: 100%; height: calc(100vh - 150px)"
  />
</el-dialog>
```