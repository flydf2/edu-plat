# SystemSettings 类型导入错误修复

## 问题描述

在 `src/views/admin/SystemSettings.vue` 中遇到以下运行时错误：
```
SyntaxError: The requested module 'http://localhost:3000/src/types/system.ts' doesn't provide an export named: 'SecuritySettings'
```

## 问题原因

在 Vue 3 + TypeScript 项目中，当导入仅用于类型声明的接口时，应该使用 `type` 关键字进行类型导入，而不是普通的值导入。

## 解决方案

### 修改前：
```javascript
import { SiteSettings, SecuritySettings, EmailSettings } from '@/types/system'
```

### 修改后：
```javascript
import type { SiteSettings, SecuritySettings, EmailSettings } from '@/types/system'
```

## 修改文件

- `src/views/admin/SystemSettings.vue` - 第108行，将普通导入改为类型导入

## 技术说明

- 使用 `import type` 关键字可以确保这些导入在编译时被处理为纯类型，不会在运行时产生实际的模块依赖
- 这样可以避免 Vite 在开发环境中的模块解析错误
- 符合 TypeScript 最佳实践，将类型导入和值导入明确区分

## 修复时间

2025-01-17

## 相关文件

- `src/views/admin/SystemSettings.vue`
- `src/types/system.ts` 
- `src/api/system-wrapper.ts`
- `src/api/system.ts`
- `src/api/mock/system-mock.ts`
