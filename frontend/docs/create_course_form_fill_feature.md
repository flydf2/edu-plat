# 创建课程页面 - 表单自动填充功能

## 功能概述
在创建课程页面（`src/views/course/teacher/CreateCourse.vue`）中添加了"自动填充测试数据"按钮，点击后可以自动填充表单字段，便于快速创建示例课程。

## 实现内容

### 1. 功能位置
- 功能按钮位于课程基本信息表单的底部
- 与"创建课程"、"取消"按钮并排显示
- 按钮类型：`type="success"`

### 2. 功能实现
- 实现了 `fillTestData()` 方法
- 自动填充表单的所有字段：
  - 课程名称：Vue 3 实战课程
  - 课程分类：1（前端开发）
  - 课程难度：intermediate（中级）
  - 课程价格：199元
  - 课程原价：299元
  - 课程封面：占位图链接
  - 课程简介：详细的Vue 3课程描述
  - 课程详情：富文本格式的详细内容
  - 课程状态：published（立即发布）

### 3. 使用场景
- 快速创建示例课程进行测试
- 学习表单字段的填写方式
- 减少重复输入工作
- 便于演示和教学
- 开发测试环境使用

## 使用方法
1. 进入创建课程页面
2. 在表单底部找到"自动填充测试数据"按钮
3. 点击按钮，表单将自动填充示例数据
4. 可以根据需要修改填充的数据
5. 点击"创建课程"按钮提交表单

## 功能特点
- **完整填充**：覆盖所有主要表单字段
- **富文本内容**：课程详情包含HTML格式的丰富内容
- **合理数据**：提供符合实际使用场景的示例数据
- **可编辑性**：填充后仍可手动修改任何字段
- **状态控制**：在加载状态下按钮会被禁用

## 注意事项
- 此功能仅填充表单，不会直接创建课程
- 填充后仍需要手动点击"创建课程"按钮提交
- 可以根据实际需求修改填充的示例数据
- 建议在开发测试环境中使用

## 待解决问题
由于类型定义不一致，存在以下linter错误需要解决：
1. `fileAPI.upload` 返回类型中缺少 `file_url` 属性
2. `chapterForm` 和 `lessonForm` 中缺少 `id` 属性
3. 需要修复这些类型定义问题

## 已修复的问题

### 富文本编辑器数据回显问题
**问题描述**：接口返回的`detail`字段是JSON字符串格式（Quill编辑器数据），但页面无法正确回显到富文本编辑器中。

**接口返回数据示例**：
```json
{
  "detail": "{\"ops\":[{\"insert\":\"123123123123123123123123123123123\\n\"}]}"
}
```

**问题分析**：
1. 接口返回的`detail`是JSON字符串格式
2. Quill编辑器需要的是解析后的对象格式
3. 可能存在DOM更新时机问题

**解决方案**：
1. 添加了`parseDetailContent()`方法，正确解析接口返回的detail数据
2. 添加了`processDetailForSubmission()`方法，确保提交时数据格式正确
3. 使用`nextTick()`确保DOM更新后再设置编辑器内容
4. 支持Quill编辑器的JSON格式数据自动解析和回显

**修复内容**：
- 在`loadCourseDetail()`中使用`parseDetailContent()`解析数据
- 使用`nextTick()`等待DOM更新后再设置`courseForm.detail`
- 在`submitCourseForm()`中使用`processDetailForSubmission()`处理提交数据
- 自动识别Quill编辑器数据格式并正确处理

**技术细节**：
- 检测`detail`字段是否包含`ops`数组（Quill编辑器特征）
- 如果是Quill格式，返回解析后的对象（不是字符串）
- 使用`nextTick()`确保DOM完全更新后再设置编辑器内容
- 提交时确保数据格式的一致性

**调试信息**：
添加了详细的控制台日志，包括：
- 原始detail数据及其类型
- 解析后的detail数据及其类型
- 赋值后的courseForm.detail数据及其类型

**修复步骤**：
1. 修复`parseDetailContent()`方法，返回解析后的对象
2. 在`loadCourseDetail()`中分离detail字段的设置
3. 使用`nextTick()`确保DOM更新后再设置编辑器内容
4. 添加详细的调试日志帮助排查问题

### ElInput组件rows属性类型问题
**问题描述**：页面出现"Invalid prop: type check failed for prop 'rows'. Expected Number with value 4, got String with value '4'"错误。

**错误原因**：Element Plus的ElInput组件的`rows`属性期望数字类型，但代码中传递的是字符串。

**解决方案**：将所有`rows="4"`改为`:rows="4"`，使用动态绑定传递数字类型。

**修复内容**：
- 课程简介textarea：`rows="4"` → `:rows="4"`
- 章节描述textarea：`rows="4"` → `:rows="4"`
- 课时描述textarea：`rows="3"` → `:rows="3"`
- 测验内容textarea：`rows="4"` → `:rows="4"`

**技术细节**：
- `rows="4"` 传递字符串"4"
- `:rows="4"` 传递数字4
- Element Plus组件期望数字类型的rows属性
- 修复后页面不再出现类型检查错误

## 建议的后续优化
1. 修复类型定义不一致问题
2. 添加多种预设的测试数据模板
3. 支持用户自定义测试数据
4. 添加随机数据生成功能
5. 优化表单验证和错误处理
6. 支持保存用户自定义的填充模板

## 文件修改记录
- 修改文件：`src/views/course/teacher/CreateCourse.vue`
- 新增功能：自动填充测试数据按钮和方法
- 新增方法：`fillTestData()`
- 功能位置：课程基本信息表单底部按钮区域
- 按钮样式：绿色主题色（`type="success"`）

## 与CourseManage.vue的区别
- CourseManage.vue：弹窗表单中的填充功能
- CreateCourse.vue：独立页面的表单填充功能
- 两者功能相似但使用场景不同
- 都提供便捷的测试数据填充服务
