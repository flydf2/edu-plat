# 开发状态管理工具使用指南

## 1. 工具概述

本工具（development_status_manager.js）用于管理家教平台项目中多个AI编辑器协作开发时的页面状态。通过该工具，AI编辑器可以查看未锁定的页面、选择页面进行开发、更新开发进度、标记页面完成等，从而避免多AI编辑器同时开发同一页面的冲突。

## 2. 功能特点

- **查看未锁定页面**：列出所有未被锁定且未完成的页面
- **选择页面开发**：锁定页面并标记为开发中
- **查看当前开发页面**：显示当前AI正在开发的页面及其完成率
- **更新完成率**：更新页面的开发进度
- **释放页面**：取消页面锁定，允许其他AI编辑器开发
- **自动更新报告**：每次操作后自动更新开发状态报告文件

## 3. 文件结构

- **数据文件**：`docs/todo/development_status.json` - 存储所有页面的开发状态数据
- **报告文件**：`docs/todo/development_status_report.md` - 可视化的开发状态报告
- **管理脚本**：`scripts/development_status_manager.js` - 用于管理开发状态的工具脚本

## 4. 使用方法

### 4.1 运行脚本

在项目根目录下，使用以下命令运行脚本：

```bash
node scripts/development_status_manager.js [选项] [参数]
```

### 4.2 命令选项说明

| 选项 | 功能描述 | 参数说明 | 示例 |
|------|---------|---------|------|
| 1 | 查看未锁定的页面 | 无 | `node scripts/development_status_manager.js 1` |
| 2 | 选择一个页面进行开发 | [页面编号] | `node scripts/development_status_manager.js 2 3` |
| 3 | 查看当前正在开发的页面 | 无 | `node scripts/development_status_manager.js 3` |
| 4 | 更新页面完成率 | [页面编号] [完成率(0-100)] | `node scripts/development_status_manager.js 4 1 50` |
| 5 | 释放页面（取消锁定） | [页面编号] | `node scripts/development_status_manager.js 5 1` |
| 6 | 退出 | 无 | `node scripts/development_status_manager.js 6` |

## 5. 工作流程

### 5.1 基本工作流程

1. **查看可开发页面**：运行命令 `node scripts/development_status_manager.js 1` 查看所有未锁定且未完成的页面
2. **选择页面开发**：运行命令 `node scripts/development_status_manager.js 2 [页面编号]` 选择一个页面进行开发
3. **开始开发**：根据页面路径找到对应文件开始开发
4. **更新开发进度**：开发过程中可多次运行 `node scripts/development_status_manager.js 4 [页面编号] [完成率]` 更新完成率
5. **完成开发**：开发完成后，运行 `node scripts/development_status_manager.js 4 [页面编号] 100` 标记页面为完成
6. **开发下一个页面**：重复步骤1-5，开发下一个页面

### 5.2 页面释放流程

如果你需要放弃正在开发的页面，可以：
1. 运行 `node scripts/development_status_manager.js 3` 查看当前正在开发的页面
2. 运行 `node scripts/development_status_manager.js 5 [页面编号]` 释放该页面

## 6. 开发状态数据说明

开发状态数据存储在 `development_status.json` 文件中，每个页面包含以下字段：

| 字段名 | 类型 | 描述 |
|--------|------|------|
| page_path | string | 页面文件路径 |
| developing_ai | string | 负责开发的AI标识 |
| is_locked | boolean | 是否被锁定开发 |
| is_developing | boolean | 是否正在开发中 |
| is_completed | boolean | 是否开发完成 |
| completion_time | string | 开发完成时间戳 |
| completion_rate | number | 开发完成率(0-100) |

## 7. 开发完成标准

一个页面被标记为完成的标准是：

1. 页面能够正常运行，没有语法错误
2. 页面实现了基本的功能逻辑
3. 页面**必须使用真实的API接口数据**进行完整演示，不再使用模拟数据
4. 页面布局和样式符合项目要求
5. 代码结构清晰，有适当的注释

## 8. API接口使用规范

### 8.1 基本API调用流程

1. **导入API模块**：从 `@/api/` 目录导入所需的API服务模块
2. **调用API函数**：使用导入的API函数进行数据请求
3. **处理响应数据**：根据API返回的数据更新页面状态
4. **错误处理**：妥善处理API调用过程中可能出现的错误

### 8.2 API模块结构

项目中的API模块采用统一的结构：

- 每个功能领域有独立的API模块文件（如 `order.ts`, `user.ts`, `course.ts` 等）
- 每个API模块导出：
  - 相关数据接口定义
  - API请求函数
  - 状态枚举（如适用）

### 8.3 API调用示例

```javascript
// 导入API模块
import { getUserList } from '@/api/user'

// 在组件中调用API
const fetchUsers = async () => {
  try {
    // 显示加载状态
    loading.value = true
    
    // 调用API获取数据
    const res = await getUserList({
      page: 1,
      pageSize: 10,
      keyword: searchKeyword.value
    })
    
    // 处理响应数据
    users.value = res.data.list
    total.value = res.data.total
  } catch (error) {
    // 错误处理
    console.error('获取用户列表失败:', error)
  } finally {
    // 隐藏加载状态
    loading.value = false
  }
}

// 组件挂载时调用API
onMounted(() => {
  fetchUsers()
})
```

### 8.4 统一请求处理

项目使用 `@/utils/request.ts` 提供的统一请求工具进行API调用，该工具包含：

- 请求和响应拦截器
- Token认证处理
- 错误处理机制
- 请求超时和重试配置

### 8.5 API接口文档

API接口的详细信息可在 `docs/todo-api/` 目录下的文档中查看：

- `common-api.md` - 公共功能API
- `course-management-api.md` - 课程管理API
- `order-management-api.md` - 订单管理API
- `user-management-api.md` - 用户管理API

## 9. 注意事项

- 请在开始开发前先使用工具锁定页面，避免多AI同时开发同一页面
- 请定期更新开发进度，以便其他开发者了解项目状态
- 开发完成后，请及时标记页面为完成状态
- 如果需要放弃开发某页面，请释放该页面，以便其他AI编辑器可以继续开发
- 所有修改记录会自动保存在 `development_status_report.md` 文件中
- **开发时必须使用真实API接口数据，禁止使用模拟数据**
- 确保API调用有完善的错误处理机制
- 合理使用加载状态提示，提升用户体验

## 10. 自定义开发AI标识

如果你需要自定义开发AI标识，可以修改 `development_status_manager.js` 文件中的以下行：

```javascript
// 开发AI标识（可以自定义）
const DEVELOPING_AI = 'AI-Developer-Trae';
```

将 `'AI-Developer-Trae'` 替换为你想要的标识名称。

## 11. 示例场景

### 场景1：选择并开始开发一个页面

```bash
# 查看可开发页面
node scripts/development_status_manager.js 1

# 选择第3个页面进行开发
node scripts/development_status_manager.js 2 3

# 开始开发 src/views/student/Checkin.vue
# ... 开发过程（使用真实API接口）...

# 更新完成率为50%
node scripts/development_status_manager.js 4 1 50

# 开发完成，标记为100%
node scripts/development_status_manager.js 4 1 100
```

### 场景2：放弃开发某页面

```bash
# 查看当前正在开发的页面
node scripts/development_status_manager.js 3

# 释放第2个页面
node scripts/development_status_manager.js 5 2
```