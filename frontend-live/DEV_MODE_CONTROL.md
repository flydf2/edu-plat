# 开发模式控制说明

## 🎯 问题背景

用户希望能够控制 `import.meta.env.DEV` 的行为，特别是在开发环境中也使用真实API而非模拟数据。

## 💡 解决方案

### 方案1：环境变量控制（推荐）

通过设置 `VITE_USE_REAL_API=true`，即使在开发环境也会使用真实API：

```bash
# .env.development 或 .env.local
VITE_USE_REAL_API=true
```

### 方案2：使用配置函数

```typescript
import { isDevelopmentMode, shouldUseMockData } from '@/config/app'

// 替代 import.meta.env.DEV
if (isDevelopmentMode()) {
  // 开发模式逻辑（可能被VITE_USE_REAL_API影响）
}

// 判断是否使用模拟数据
if (shouldUseMockData()) {
  // 使用模拟数据
} else {
  // 使用真实API
}
```

## 🔧 配置选项

### 环境变量配置

| 变量名 | 默认值 | 说明 |
|-------|--------|------|
| `VITE_USE_REAL_API` | `false` | 强制使用真实API |
| `VITE_MOCK_API` | `false` | 启用模拟数据 |

### 行为矩阵

| 环境 | VITE_USE_REAL_API | VITE_MOCK_API | 结果 |
|-----|------------------|---------------|------|
| 开发 | `false` | `false` | 使用真实API |
| 开发 | `false` | `true` | 使用模拟数据 |
| 开发 | `true` | 任意 | 强制使用真实API |
| 生产 | 任意 | 任意 | 始终使用真实API |

## 📝 使用示例

### 1. 强制在开发环境使用真实API

```bash
# .env.local
VITE_USE_REAL_API=true
```

这相当于将 `import.meta.env.DEV` 设置为 `false` 的效果。

### 2. 在开发环境使用模拟数据

```bash
# .env.local
VITE_USE_REAL_API=false
VITE_MOCK_API=true
```

### 3. 代码中的用法

```typescript
// ❌ 旧方式
if (import.meta.env.DEV) {
  // 开发环境逻辑
}

// ✅ 新方式
if (isDevelopmentMode()) {
  // 可控制的开发环境逻辑
}

// ✅ 更精确的控制
if (shouldUseMockData()) {
  // 使用模拟数据
} else {
  // 使用真实API
}
```

## 🚀 立即生效

修改环境变量后，重启开发服务器即可生效：

```bash
npm run dev
```

## 📋 配置验证

启动后在浏览器控制台会显示当前配置：

```
🚀 应用配置初始化完成
📋 开发环境配置:
- 直播服务: http://localhost:8098/api/v1
- 认证服务: http://localhost:8080/api/v1
- 用户服务: http://localhost:8080/api/v1
- 流媒体服务: http://localhost:8080
- 使用真实API: true
```

## 🔍 故障排除

### Q: 设置了 VITE_USE_REAL_API=true 但还是使用模拟数据

**A**: 检查以下几点：

1. 确认环境变量文件名正确（`.env.local` 或 `.env.development`）
2. 重启开发服务器
3. 检查浏览器控制台的配置输出
4. 确保没有其他地方硬编码了 `import.meta.env.DEV`

### Q: 如何快速切换模式？

**A**: 创建不同的环境文件：

```bash
# .env.mock - 模拟数据模式
VITE_USE_REAL_API=false
VITE_MOCK_API=true

# .env.real - 真实API模式  
VITE_USE_REAL_API=true
VITE_MOCK_API=false

# 使用时复制到 .env.local
cp .env.mock .env.local
npm run dev
```