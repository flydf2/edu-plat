# 教师课程管理页面默认值填充实现

## 修改目的
为课程管理页面中的学生数和价格列添加默认值填充功能，确保即使数据缺失也能显示合理的默认值，提升用户体验。

## 修改内容
1. 为学生数列添加默认值填充，当数据为null或undefined时显示0
2. 改进价格列的格式化函数，当价格为null或undefined时显示¥0.00

## 实现方式
### 学生数列修改
将原来直接使用prop的方式改为使用模板插槽，并添加默认值判断：
```vue
<el-table-column prop="student_count" label="学生数" width="100">
  <template #default="scope">
    {{ scope.row.student_count || 0 }}
  </template>
</el-table-column>
```

### 价格列修改
改进formatPrice函数，添加空值判断：
```typescript
// 格式化价格
const formatPrice = (row: Course) => {
  const price = row.price ?? 0
  return '¥' + price.toFixed(2)
}
```
并在模板中将formatter改为绑定属性：
```vue
<el-table-column prop="price" label="价格" width="100" :formatter="formatPrice" />
```

## 实现效果
- 当课程没有学生时，学生数列显示0
- 当课程价格未设置时，价格列显示¥0.00
- 增强了页面的健壮性，避免了数据缺失导致的显示问题