# NewsEdit组件添加Markdown编辑器支持

## 修改说明
为 `NewsEdit.vue` 组件集成了支持Markdown格式的富文本编辑器，替换了原有的普通文本区域。

## 主要内容
1. 使用 `@vueup/vue-quill` 作为富文本编辑器组件
2. 配置编辑器支持Markdown相关功能（如代码块、引用块、标题等）
3. 添加特定的Markdown样式支持
4. 更新界面提示文本，明确告知用户内容支持Markdown格式

## 技术实现

### 1. 导入必要的依赖
```typescript
import { QuillEditor } from '@vueup/vue-quill';
import '@vueup/vue-quill/dist/vue-quill.snow.css';
```

### 2. 配置编辑器选项
```typescript
const editorOptions = {
  theme: 'snow',
  modules: {
    toolbar: [
      ['bold', 'italic', 'underline', 'strike'],
      ['blockquote', 'code-block'],
      [{ header: 1 }, { header: 2 }],
      [{ list: 'ordered' }, { list: 'bullet' }],
      // 其他工具栏选项...
      ['link', 'image', 'video']
    ]
  }
};
```

### 3. 替换原有的文本区域
```vue
<!-- 使用支持Markdown的富文本编辑器 -->
<QuillEditor
  v-model:content="newsForm.content"
  :options="editorOptions"
  class="markdown-editor"
/>
```

### 4. 添加Markdown样式支持
为编辑器添加了特定的Markdown样式，包括：
- 代码块样式
- 内联代码样式
- 引用块样式
- 表格样式

## 功能优势
1. **丰富的文本格式化能力**：支持标题、列表、代码块等Markdown常用格式
2. **所见即所得**：用户可以直观地看到格式化后的效果
3. **友好的编辑体验**：提供直观的工具栏，简化了编辑操作
4. **与NewsDetail组件的Markdown支持相匹配**：确保内容的一致性

## 实现细节
- 保留了原有的数据模型和表单验证逻辑
- 编辑器高度设置为最小300px，确保有足够的编辑空间
- 更新了用户提示文本，指导用户可以使用Markdown语法
- 添加了针对Markdown特有元素（如代码块、引用块等）的专门样式

## 注意事项
- 编辑器保存的内容包含HTML标签，与后端存储方式兼容
- 在NewsDetail组件中已添加了Markdown解析支持，确保显示效果一致
- 如需扩展编辑器功能，可以修改`editorOptions`中的配置