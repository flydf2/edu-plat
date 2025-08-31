# 配置快速参考

## 🚀 快速启动

```bash
# 1. 设置开发环境配置
./setup-config.sh dev

# 2. 验证配置
./verify-config.sh

# 3. 启动开发服务器
./start.sh
```

## 📋 常用命令

### 环境配置
```bash
./setup-config.sh dev      # 开发环境
./setup-config.sh test     # 测试环境  
./setup-config.sh staging  # 预发布环境
./setup-config.sh prod     # 生产环境
```

### 开发调试
```bash
npm run dev          # 标准开发模式
npm run dev:debug    # 调试模式（详细日志）
npm run dev:fast     # 快速模式（强制重建）
./start.sh --debug   # 使用启动脚本调试模式
./start.sh --fast    # 使用启动脚本快速模式

# 开发模式控制
./switch-mode.sh real   # 切换到真实API模式
./switch-mode.sh mock   # 切换到模拟数据模式
./switch-mode.sh clean  # 清除本地配置
```

### 代码质量
```bash
npm run lint         # 代码检查
npm run lint:fix     # 自动修复
npm run format       # 代码格式化
npm run type-check   # TypeScript类型检查
```

### 构建部署
```bash
npm run build        # 构建生产版本
npm run preview      # 预览构建结果
npm run clean        # 清理缓存
```

## 🔧 配置要点

### 环境变量规则
- 变量名必须以 `VITE_` 开头
- 开发环境优先级: `.env.local` > `.env.development` > `.env`
- 修改环境变量后需要重启开发服务器

### API服务地址
```bash
# 开发环境
VITE_LIVE_SERVICE_URL=http://localhost:8098/api/v1
VITE_AUTH_SERVICE_URL=http://localhost:8080/api/v1  
VITE_USER_SERVICE_URL=http://localhost:8080/api/v1

# 生产环境
VITE_LIVE_SERVICE_URL=/api/v1
VITE_AUTH_SERVICE_URL=/api/v1
VITE_USER_SERVICE_URL=/api/v1
```

### 开发模式控制
```bash
# 强制使用真实API（相当于DEV=false）
VITE_USE_REAL_API=true

# 使用模拟数据（默认开发模式）
VITE_USE_REAL_API=false
VITE_MOCK_API=true
```

### 代理配置
开发环境下自动代理到后端服务：
```
/api/live/* → localhost:8098
/api/auth/* → localhost:8080  
/api/user/* → localhost:8080
```

## 🔍 故障排除

### 常见问题

**Q: 启动失败，提示端口被占用**
```bash
# 检查端口占用
lsof -i :3001
# 杀死进程
kill -9 PID
```

**Q: API请求失败**
```bash
# 检查后端服务状态
./verify-config.sh
# 或手动检查
curl http://localhost:8080/health
curl http://localhost:8098/health
```

**Q: 环境变量未生效**
```bash
# 检查环境变量文件
cat .env.development
# 重启开发服务器
npm run restart
```

**Q: TypeScript类型错误**
```bash
# 重新生成类型文件
npm run type-check
# 删除自动生成的类型文件后重新启动
rm auto-imports.d.ts components.d.ts
npm run dev
```

### 重置配置
如果配置出现问题，可以重置：
```bash
# 删除本地配置文件
rm .env.local

# 重新生成开发配置
./setup-config.sh dev

# 验证配置
./verify-config.sh
```

## 📞 获取帮助

- 查看详细配置说明: [CONFIG_FILES.md](./CONFIG_FILES.md)
- 查看项目文档: [README.md](./README.md)
- 查看API域名配置: [API_DOMAIN_CONFIG.md](./API_DOMAIN_CONFIG.md)

## 🎯 重要提醒

1. **环境变量命名**: 必须以 `VITE_` 开头
2. **后端服务**: 确保相关后端服务已启动
3. **Node.js版本**: 需要 >= 16.0.0
4. **文件权限**: 确保脚本文件有执行权限
5. **网络代理**: 开发环境依赖代理配置