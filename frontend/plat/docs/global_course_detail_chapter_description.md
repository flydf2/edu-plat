# 课程详情页面章节描述信息分析与改进

## 现状分析

在查看`CourseDetail.vue`文件后，我发现以下情况：

1. **数据获取**：章节数据确实包含`description`字段，并且在`loadCourseChapters`函数中被正确映射：
   ```typescript
   course.value.outline = chaptersResponse.data.map(chapter => ({
     title: chapter.title,
     description: chapter.description,
     lessons: chapter.lessons?.map(lesson => ({
       title: lesson.title,
       duration: formatDuration(lesson.duration)
     })) || []
   }))
   ```

2. **UI渲染**：在课程大纲标签页中，`el-collapse-item`组件绑定了`description`属性：
   ```vue
   <el-collapse-item
     v-for="(section, index) in course.outline"
     :key="index"
     :title="section.title"
     :description="section.description"
   >
   ```

## 问题发现

虽然数据和绑定都已存在，但可能存在以下问题：

1. Element Plus的`el-collapse-item`组件的`description`属性默认样式可能不够明显，导致用户难以察觉
2. 从代码中看，没有为章节描述信息添加专门的样式或展示增强

## 改进建议

### 方案1：增强默认展示样式

修改组件样式，使章节描述更加突出：

```vue
<el-collapse-item
  v-for="(section, index) in course.outline"
  :key="index"
  :title="section.title"
  :description="section.description"
  class="custom-collapse-item"
>
```

添加CSS样式：

```scss
.custom-collapse-item {
  .el-collapse-item__header {
    .el-collapse-item__description {
      color: #606266;
      font-size: 14px;
      margin-top: 4px;
      display: block; // 确保描述独占一行
    }
  }
}
```

### 方案2：自定义展示方式

如果需要更灵活的展示方式，可以在`el-collapse-item`内部自定义描述信息的展示：

```vue
<el-collapse-item
  v-for="(section, index) in course.outline"
  :key="index"
  :title="section.title"
>
  <template #title>
    <div class="custom-title">
      <span>{{ section.title }}</span>
      <span class="section-description">{{ section.description }}</span>
    </div>
  </template>
  <!-- 原有内容 -->
</el-collapse-item>
```

添加相应的CSS样式：

```scss
.custom-title {
  display: flex;
  flex-direction: column;
  .section-description {
    color: #606266;
    font-size: 14px;
    margin-top: 4px;
  }
}
```

## 实施建议

1. 优先采用**方案1**，因为它对现有代码修改最小，只需添加样式即可
2. 如果方案1不能满足需求，再考虑**方案2**的自定义实现
3. 实施后需验证不同屏幕尺寸下的显示效果，确保响应式设计

## 注意事项

1. 修改样式时需避免影响其他使用`el-collapse-item`组件的地方
2. 确保章节描述信息不会过长，影响用户体验
3. 如果章节描述可能包含HTML内容，需考虑使用`v-html`指令替代纯文本展示

以上改进将确保章节描述信息在UI中清晰可见，提升用户对课程结构的理解。