# AI Agent Talent Spotter

## 🌱1 基本介绍
### 1.1 项目简介
基于`Golang`最强`http`框架：字节跳动`hertz` 开发的AI代理项目，集成本地 Ollama 模型，提供智能会话管理和AI交互功能。  
整体架构布局采用 `53.7k` Star的 [Go项目标准布局](https://github.com/golang-standards/project-layout) 规范。

## 🚀 核心功能
- **AI 代理服务**：集成本地 Ollama 模型，支持多模型随机选择
- **会话管理**：创建会话、获取会话历史、会话列表按最后使用时间倒序排列
- **模型管理**：支持 `Hituzip/gemma3-tools:4b`、`gemma3:latest`、`llama3.2:latest` 等模型，每10次请求随机使用一次 `minimax-m2.5:cloud`
- **服务器故障转移**：自动检测服务器可用性，主服务不可用时切换到备用服务
- **记忆系统**：提取和存储重要对话信息到记忆系统
- **响应时间记录**：记录AI响应时间，优化性能

## 📝2. 使用说明
### 2.1 目录结构
```shell
├── build # 接口文档
|   ├── ci # 持续集成打包脚本
|   └── docker # Dockerfile
├── cmd 
|   └── ha # 主程序入口
├── configs # 配置文件
├── deployments # 项目部署文件
|   ├── docker-compose  # 以docker-compose形式部署相关配置文件
|   ├── jenkins # Jenkins-DevOps相关配置文件
|   └── k8s # 以k8s运行deployment配置文件
├── docs # 文档
├── internal # 项目核心内部模块
|   ├── apiserver # api接口：MVCSS结构,路由、模型、数据库、缓存、控制器、服务等
|   └── pkg # 内部公共模块：中间件、日志、配置等
├── pkg # 公共模块：错误、工具等
├── scripts # 脚本
├── version # 版本信息
|    └── version.sh # 版本信息脚本
└── Makefile # 项目构建脚本
```

### 2.2 API 接口
| 接口 | 方法 | 功能 |
|------|------|------|
| `/ha/v1/ai/session` | POST | 创建新会话 |
| `/ha/v1/ai/session/:session_id` | GET | 获取会话历史 |
| `/ha/v1/ai/sessions` | GET | 获取所有会话列表（按最后使用时间倒序） |
| `/ha/v1/ai/chat` | POST | 与AI模型对话 |
| `/ha/v1/ai/ws` | GET | WebSocket连接（实时对话） |

### 2.3 请求示例
#### 创建会话
```shell
curl -X POST http://localhost:9680/ha/v1/ai/session -H "Content-Type: application/json" -d "{}"
```

#### 与AI对话
```shell
curl -X POST http://localhost:9680/ha/v1/ai/chat -H "Content-Type: application/json" -d '{
  "session_id": "session_id",
  "message": "你好，测试一下AI响应",
  "model": ""
}'
```

### 2.4 配置说明
- **Ollama 服务器地址**：
  - 主服务：`http://192.168.1.11:11434/api/generate`
  - 备用服务：`http://127.0.0.1:11434/api/generate`

- **默认模型**：当未指定模型时，系统会随机选择以下模型：
  - `Hituzip/gemma3-tools:4b`
  - `gemma3:latest`
  - `llama3.2:latest`
  - 每10次请求随机使用一次 `minimax-m2.5:cloud`

### 2.5 关于error处理
所有error转换为可观测的错误码，统一处理
具体可参考`pkg/errorcode`目录下的错误码定义

### 2.6 关于日志
所有日志使用`github.com/sirupsen/logrus`封装日志处理
具体可参考`internal/pkg/functions`目录下的日志处理

### 2.7 关于版本控制
- 版本控制定义在`version/version.go`文件中
- 版本信息在打包时将git版本信息通过传参形式构建到二进制文件中，方便后续版本控制，具体可查看`Makefile`
- 本项目使用`git tag`进行版本控制，若需要使用git分支版本，请修改`version/version.sh`和`Makefile`中`GIT_VERSION`。

### 2.8 Docker打包
- 采用当下最新`Docker`打包技术，利于缓存加速减少层级，在i5 13600kf下，打包时间为10s左右
- 支持多架构打包、具体可查看`build/docker/Dockerfile`

## ⚡️3. 打包方式
建议直接使用Makefile进行打包，具体可查看`Makefile`

### 运行程序
```shell
make run
```
借鉴k8s版本控制，在编译时将git版本信息写入二进制文件，方便后续版本控制

### 编译为二进制可执行程序
```shell
make build
```

### 打包为docker并导出镜像
```shell
make docker
```

### 推送到镜像仓库
```shell
make push_docker
```

## 📖4. 其他说明
### 4.1 生成swag 
```shell
swag init -g ./cmd/ha/main.go
```

## 📞5. 关于我
- 主要从事后端开发，兼具前端、运维及全栈工程师，热爱`Golang`、`Docker`、`kubernetes`、`KubeSphere`。
- 信创服务器`k8s`&`KubeSphere`布道者、`KubeSphere`离线部署布道者
- 公众号：`编码如写诗`，作者：`天行1st`，微信：`sd_zdhr`

可扫描下方二维码，添加我微信或关注公众号，添加好友请备注 **`ha`**

| <img src="https://s21.ax1x.com/2025/04/22/pE55UBR.png" width="600px" align="left"/> |
| ------------------------------------------------------------ |
