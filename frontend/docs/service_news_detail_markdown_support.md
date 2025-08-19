# NewsDetail 组件添加 Markdown 格式支持

## 修改说明

为 NewsDetail.vue 组件添加了 Markdown 格式支持，使用户能够查看以 Markdown 格式编写的新闻内容。

## 主要修改内容

1. **引入 Markdown 解析库**
   - 安装并导入了 `marked` 库用于将 Markdown 文本转换为 HTML
   - 在 script 部分添加了 `import { marked } from 'marked';` 导入语句

2. **添加内容渲染逻辑**
   - 创建了 `renderedContent` 计算属性，用于处理新闻内容的渲染
   - 实现了 Markdown 内容的自动检测功能，通过正则表达式识别常见的 Markdown 语法
   - 当检测到内容为 Markdown 格式时，使用 `marked` 库将其转换为 HTML
   - 添加了错误处理，确保即使 Markdown 解析失败，也能显示原始内容

3. **修改模板渲染方式**
   - 将模板中的 `v-html="currentNews.content"` 改为 `v-html="renderedContent"`
   - 确保使用经过处理的内容而不是原始内容进行渲染

4. **增强 Markdown 样式支持**
   - 添加了 Markdown 特定的样式，包括：
     - 代码块 (`pre` 和 `code`) 样式
     - 引用块 (`blockquote`) 样式
     - 表格样式
   - 确保 Markdown 转换后的 HTML 元素有良好的视觉呈现

## 技术实现

1. **Markdown 检测算法**
   - 使用正则表达式 `/^#{1,6}\s+|^\*\s+|^-\s+|^\d+\.\s+|`{3}|\[.+\]\(.+\)|\*\*|__|<\!--/` 检测常见的 Markdown 语法
   - 通过 `/<\/?[a-z][\s\S]*>/i` 排除纯 HTML 内容的情况
   - 当两个条件都满足时，判断内容为 Markdown 格式

2. **安全性考虑**
   - 保留了原有的 `v-html` 指令用于内容渲染
   - 添加了错误处理机制，防止 Markdown 解析失败导致页面显示异常

## 功能优势

1. **提升内容表现力**
   - 支持丰富的 Markdown 语法，包括标题、列表、代码块、链接、引用等
   - 使新闻内容更加结构化和易于阅读

2. **向后兼容性**
   - 保留了对原有 HTML 格式内容的支持
   - 通过自动检测机制，确保不同格式的内容都能正确显示

3. **用户体验优化**
   - 为 Markdown 特有元素（如代码块、引用）添加了专门的样式
   - 提供了更好的阅读体验和视觉效果

## 实现细节

```vue
// 核心 Markdown 渲染逻辑
const renderedContent = computed(() => {
  if (!currentNews.value?.content) {
    return '';
  }

  // 检查内容是否可能是 markdown 格式
  const isMarkdown = /(^#{1,6}\s+|^\*\s+|^-\s+|^\d+\.\s+|`{3}|\[.+\]\(.+\)|\*\*|__|<\!--)/.test(currentNews.value.content)
    && !/<\/?[a-z][\s\S]*>/i.test(currentNews.value.content);

  if (isMarkdown) {
    try {
      // 解析 markdown 为 HTML
      return marked(currentNews.value.content);
    } catch (error) {
      console.error('Markdown解析失败:', error);
      // 解析失败时返回原始内容
      return currentNews.value.content;
    }
  }

  // 非 markdown 内容直接返回
  return currentNews.value.content;
});
```

## 依赖项

- **marked**: 用于将 Markdown 文本解析为 HTML 的 JavaScript 库
  - 版本：最新版本
  - 安装命令：`npm install marked --save`