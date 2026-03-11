# AI助手项目待办事项

## 1. 待办事项

### 1.1 功能增强
- [ ] 添加消息导出功能（支持导出为PDF、Word等格式）
- [ ] 支持多会话管理（同时管理多个AI会话）
- [ ] 添加AI模型切换功能（支持切换不同的AI模型）
- [ ] 实现消息搜索功能（搜索历史消息）
- [ ] 添加消息分类和标签功能

### 1.2 用户体验优化
- [ ] 添加主题切换功能（深色/浅色主题）
- [ ] 支持字体大小调整
- [ ] 实现快捷键自定义功能
- [ ] 添加消息提醒功能
- [ ] 优化移动端适配

### 1.3 性能优化
- [ ] 实现虚拟滚动（对于长消息列表）
- [ ] 添加消息缓存机制
- [ ] 实现图片懒加载（如果消息中包含图片）
- [ ] 优化API请求频率
- [ ] 添加请求取消机制

## 2. 缺少的配置

### 2.1 环境配置
- [ ] 创建`.env`文件（用于存储环境变量）
- [ ] 创建`.env.development`文件（开发环境配置）
- [ ] 创建`.env.production`文件（生产环境配置）
- [ ] 配置API基础URL（目前硬编码在api.ts中）

### 2.2 构建配置
- [ ] 配置生产环境的构建优化
- [ ] 配置代码分割策略
- [ ] 配置资源压缩
- [ ] 配置CDN加速

### 2.3 代码质量配置
- [ ] 配置ESLint规则（目前缺少.eslintrc文件）
- [ ] 配置Prettier规则（目前缺少.prettierrc文件）
- [ ] 配置Git提交规范（使用Husky和lint-staged）
- [ ] 配置单元测试（使用Vitest）

### 2.4 CI/CD配置
- [ ] 配置GitHub Actions（用于自动化构建和部署）
- [ ] 配置自动化测试
- [ ] 配置代码质量检查
- [ ] 配置自动化部署

## 3. 待修复的问题

### 3.1 已知问题
- [ ] 无严重问题（项目运行稳定）

### 3.2 潜在问题
- [ ] 长消息列表可能存在性能问题（建议实现虚拟滚动）
- [ ] 频繁的API调用可能影响性能（建议实现请求节流）
- [ ] 缺少错误日志收集机制（建议集成Sentry等错误监控工具）

## 4. 需要添加的依赖

### 4.1 开发依赖
- [ ] `eslint`：代码质量检查
- [ ] `prettier`：代码格式化
- [ ] `husky`：Git钩子管理
- [ ] `lint-staged`：Git提交前的代码检查
- [ ] `vitest`：单元测试框架
- [ ] `@vue/test-utils`：Vue组件测试工具

### 4.2 生产依赖
- [ ] `@vueuse/core`：Vue组合式工具库
- [ ] `dayjs`：日期处理库
- [ ] `lodash-es`：工具函数库
- [ ] `@sentry/vue`：错误监控工具

## 5. 操作指引

### 5.1 添加环境配置
1. 在项目根目录创建`.env`文件：
```env
VITE_API_BASE_URL=http://localhost:9680
```

2. 在项目根目录创建`.env.development`文件：
```env
VITE_API_BASE_URL=http://localhost:9680
```

3. 在项目根目录创建`.env.production`文件：
```env
VITE_API_BASE_URL=https://api.example.com
```

4. 更新`src/api/ai/ai.ts`，使用环境变量：
```typescript
const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/ha/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json'
  }
});
```

### 5.2 添加ESLint配置
1. 安装ESLint：
```bash
npm install -D eslint @typescript-eslint/parser @typescript-eslint/eslint-plugin eslint-plugin-vue
```

2. 创建`.eslintrc.js`文件：
```javascript
module.exports = {
  root: true,
  env: {
    node: true,
    browser: true,
    es2021: true
  },
  extends: [
    'eslint:recommended',
    'plugin:vue/vue3-recommended',
    'plugin:@typescript-eslint/recommended'
  ],
  parser: 'vue-eslint-parser',
  parserOptions: {
    parser: '@typescript-eslint/parser',
    ecmaVersion: 2021,
    sourceType: 'module'
  },
  rules: {
    'vue/multi-word-component-names': 'off',
    '@typescript-eslint/no-explicit-any': 'warn'
  }
};
```

3. 在`package.json`中添加lint脚本：
```json
{
  "scripts": {
    "lint": "eslint . --ext .vue,.js,.jsx,.cjs,.mjs,.ts,.tsx,.cts,.mts --fix"
  }
}
```

### 5.3 添加Prettier配置
1. 安装Prettier：
```bash
npm install -D prettier eslint-config-prettier eslint-plugin-prettier
```

2. 创建`.prettierrc`文件：
```json
{
  "semi": false,
  "singleQuote": true,
  "printWidth": 100,
  "trailingComma": "none"
}
```

3. 更新`.eslintrc.js`，添加Prettier配置：
```javascript
module.exports = {
  extends: [
    'eslint:recommended',
    'plugin:vue/vue3-recommended',
    'plugin:@typescript-eslint/recommended',
    'plugin:prettier/recommended'
  ]
};
```

### 5.4 添加Git提交规范
1. 安装Husky和lint-staged：
```bash
npm install -D husky lint-staged
npx husky install
npm pkg set scripts.prepare="husky install"
npx husky add .husky/pre-commit "npx lint-staged"
```

2. 在`package.json`中添加lint-staged配置：
```json
{
  "lint-staged": {
    "*.{js,jsx,ts,tsx,vue}": [
      "eslint --fix",
      "prettier --write"
    ]
  }
}
```

### 5.5 添加单元测试
1. 安装Vitest和Vue Test Utils：
```bash
npm install -D vitest @vue/test-utils jsdom
```

2. 创建`vitest.config.ts`文件：
```typescript
import { defineConfig } from 'vitest/config';
import vue from '@vitejs/plugin-vue';

export default defineConfig({
  plugins: [vue()],
  test: {
    globals: true,
    environment: 'jsdom'
  }
});
```

3. 在`package.json`中添加test脚本：
```json
{
  "scripts": {
    "test": "vitest",
    "test:ui": "vitest --ui"
  }
}
```

4. 创建测试文件示例`src/components/__tests__/ChatMessage.spec.ts`：
```typescript
import { describe, it, expect } from 'vitest';
import { mount } from '@vue/test-utils';
import ChatMessage from '@/components/ai-assistant/ChatMessage.vue';

describe('ChatMessage', () => {
  it('renders message content', () => {
    const message = {
      id: '1',
      content: 'Hello',
      sender: 'user' as const,
      timestamp: Date.now()
    };
    const wrapper = mount(ChatMessage, {
      props: { message, isUser: true }
    });
    expect(wrapper.text()).toContain('Hello');
  });
});
```

## 6. 部署相关

### 6.1 Docker部署
- [ ] 创建`Dockerfile`文件
- [ ] 创建`.dockerignore`文件
- [ ] 创建`docker-compose.yml`文件（用于本地开发和测试）

### 6.2 Nginx配置
- [ ] 创建Nginx配置文件（用于生产环境部署）
- [ ] 配置反向代理
- [ ] 配置HTTPS

### 6.3 云服务部署
- [ ] 配置Vercel部署
- [ ] 配置Netlify部署
- [ ] 配置阿里云OSS部署

## 7. 监控和日志

### 7.1 错误监控
- [ ] 集成Sentry错误监控
- [ ] 配置错误上报
- [ ] 配置用户反馈收集

### 7.2 性能监控
- [ ] 集成Google Analytics
- [ ] 配置性能指标收集
- [ ] 配置用户行为分析

### 7.3 日志管理
- [ ] 配置前端日志收集
- [ ] 配置日志分析工具
- [ ] 配置日志告警

## 8. 安全性

### 8.1 安全配置
- [ ] 配置CORS策略
- [ ] 配置XSS防护
- [ ] 配置CSRF防护
- [ ] 配置内容安全策略（CSP）

### 8.2 依赖安全
- [ ] 定期更新依赖包
- [ ] 使用npm audit检查安全漏洞
- [ ] 使用Snyk进行依赖安全扫描

## 9. 文档完善

### 9.1 开发文档
- [ ] 添加开发指南
- [ ] 添加组件使用文档
- [ ] 添加API文档

### 9.2 用户文档
- [ ] 添加用户使用手册
- [ ] 添加常见问题解答
- [ ] 添加视频教程

### 9.3 维护文档
- [ ] 添加部署文档
- [ ] 添加故障排查文档
- [ ] 添加更新日志

## 10. 其他

### 10.1 国际化
- [ ] 添加国际化支持（i18n）
- [ ] 添加多语言翻译

### 10.2 无障碍访问
- [ ] 添加ARIA标签
- [ ] 优化键盘导航
- [ ] 添加屏幕阅读器支持

### 10.3 SEO优化
- [ ] 添加meta标签
- [ ] 优化页面标题
- [ ] 添加结构化数据

---

**文档更新日期**：2026-03-04  
**文档版本**：v1.0.0