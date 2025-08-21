# 新闻相关路由配置更新文档

## 更新时间

2024-01-15T00:00:00.000Z

## 相关文件

- `src/router/index.ts`
- `src/router/admin.js`
- `src/views/admin/NewsManagement.vue`
- `src/views/admin/NewsEdit.vue`
- `src/views/admin/NewsDetail.vue`
- `src/views/common/NewsList.vue`
- `src/views/common/NewsDetail.vue`

## 修改内容

为了更好地组织代码结构，我们将新闻相关页面独立处理，并按照角色分类存放在适当的目录下：

1. **目录结构调整**：
   - 创建了 `src/views/news/` 主目录
   - 在 `news` 目录下创建了 `admin` 和 `common` 两个子目录，分别用于存放管理员和公共的新闻页面

2. **文件迁移**：
   - 将管理员相关的新闻文件从 `src/views/admin/` 移动到 `src/views/news/admin/`：
     - NewsManagement.vue（新闻管理）
     - NewsEdit.vue（编辑新闻）
     - NewsDetail.vue（新闻详情 - 管理员版）
   - 将公共的新闻文件从 `src/views/common/` 移动到 `src/views/news/common/`：
     - NewsList.vue（新闻列表）
     - NewsDetail.vue（新闻详情 - 公共版）

3. **路由配置更新**：
   - 更新了 `src/router/admin.js` 中的管理员新闻路由组件路径
   - 更新了 `src/router/index.ts` 中的公共新闻路由组件路径

## 技术实现

1. 使用命令行工具创建了所需的目录结构
2. 使用 `mv` 命令将相关文件移动到新的目录位置
3. 更新了各个路由文件中的组件导入路径

## 注意事项

1. **代码引用更新**：确保所有对这些文件的引用都已经更新到新的路径
2. **构建验证**：在部署前请验证项目能够正常构建和运行
3. **访问权限**：管理员版新闻页面需要管理员权限才能访问，公共版新闻页面无需登录即可访问
4. **后续规划**：未来可以考虑根据角色添加更多细分的新闻功能，如教师专属新闻、学生专属新闻等

## 修改影响

- 提高了代码结构的清晰度和可维护性
- 统一了新闻相关功能的存放位置
- 为后续新闻功能的扩展奠定了良好的基础

## 测试建议

1. 测试管理员登录后是否能正常访问和使用新闻管理功能
2. 测试普通用户（无需登录）是否能正常查看新闻列表和新闻详情
3. 验证所有新闻相关页面的链接和功能是否正常工作