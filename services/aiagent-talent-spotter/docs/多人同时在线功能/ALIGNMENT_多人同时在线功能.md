# 多人同时在线功能 - 对齐阶段

## 项目上下文分析

### 现有项目结构
- **项目名称**: aiagent-talent-spotter
- **技术栈**: Go 1.24.7, Hertz 框架, Ollama API, GORM, WebSocket
- **核心模块**:
  - `cmd/ha/main.go`: 项目入口点
  - `internal/apiserver/`: API 服务器实现
  - `internal/apiserver/controller/ai/`: AI 相关控制器
  - `internal/apiserver/service/ai/`: AI 相关服务
  - `internal