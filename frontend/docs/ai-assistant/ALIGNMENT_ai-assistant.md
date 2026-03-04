# AI助手项目对齐文档

## 1. 项目上下文分析

### 1.1 现有项目结构
- **项目位置**：`/System/Volumes/Data/webcode/service-edt-plat/frontend/uniapp-ai`
- **项目类型**：Vue 3 + TypeScript + Vite 前端项目
- **技术栈**：
  - Vue 3.5.25
  - TypeScript 5.9.3
  - Vite 7.3.1
  - Pinia 3.0.4
  - Element Plus 2.13.3
  - Axios 1.13.6

### 1.2 现有代码结构
- `src/api/ai/`：API服务目录，包含ai.ts和websocket.ts
- `src/components/ai-assistant/`：AI助手相关组件
- `src/store/modules/`：Pinia状态管理模块
- `src/views/ai-assistant/`：AI助手页面

### 1.3 后端API文档分析
- **服务地址**：`localhost:9680`
- **基础路径**：`/ha/v1`
- **主要AI接口**：
  - `POST /ai/session`：创建会话
  - `GET /ai/session/:session_id`：获取会话历史
  - `POST /ai/chat`：AI对话
  - `GET /ai/ws`：WebSocket连接

## 2. 需求理解确认

### 2.1 原始需求
- 开发一个全新的AI助手前端项目
- 功能代码放在`/System/Volumes/Data/webcode/service-edt-plat/frontend/uniapp-ai`
- 要求使用API接口而非WebSocket进行通信

### 2.2 边界确认
- **任务范围**：
  - 仅开发前端项目，不涉及后端开发
  - 使用REST API替代WebSocket进行通信
  - 实现AI助手的核心功能：会话管理、消息发送接收、用户类型选择
  - 不包括用户认证功能

### 2.3 需求理解
- 基于现有项目结构，需要修改API服务、Pinia store和组件，移除WebSocket相关代码
- 使用REST API实现与后端的通信
- 保持现有组件结构，仅修改通信方式

## 3. 智能决策策略

### 3.1 识别歧义
- 未明确是否需要支持多个会话管理
- 未明确消息历史的存储方式
- 未明确错误处理的具体要求

### 3.2 决策点
1. **会话管理**：使用Pinia store管理会话状态，支持单个会话的创建和消息历史管理
2. **消息存储**：消息历史存储在Pinia store中，可通过API获取历史记录
3. **错误处理**：实现基本的错误处理，包括网络错误和API错误的提示
4. **UI交互**：保持现有UI组件结构，仅修改通信逻辑

## 4. 最终共识

### 4.1 技术方案
- 使用Vue 3 + TypeScript + Vite构建前端项目
- 使用Pinia进行状态管理
- 使用Axios进行HTTP请求
- 使用Element Plus作为UI库
- 使用REST API替代WebSocket进行通信

### 4.2 功能范围
- 会话创建和管理
- 消息发送和接收
- 消息历史记录
- 基本错误处理
- 用户类型选择

### 4.3 验收标准
- 能够成功创建AI会话
- 能够发送消息并接收AI回复
- 能够查看消息历史
- 错误处理机制正常工作
- 页面UI美观、交互流畅