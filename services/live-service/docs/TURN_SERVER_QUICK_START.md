# TURN服务器快速开始指南

## 🚀 一键启动

```bash
cd scripts
./quick-start-turn.sh
```

选择选项1进行完整安装并启动。

## 📋 脚本列表

| 脚本 | 功能 | 使用方法 |
|------|------|----------|
| `quick-start-turn.sh` | 🎯 一键启动 | `./quick-start-turn.sh` |
| `install-turn-server.sh` | 📦 安装服务 | `./install-turn-server.sh` |
| `manage-turn-server.sh` | ⚙️ 管理服务 | `./manage-turn-server.sh [命令]` |
| `test-turn-server.sh` | 🧪 测试服务 | `./test-turn-server.sh [选项]` |
| `example-usage.sh` | 📚 使用示例 | `./example-usage.sh [选项]` |

## ⚡ 常用命令

### 启动服务
```bash
./manage-turn-server.sh start
```

### 查看状态
```bash
./manage-turn-server.sh status
```

### 查看日志
```bash
./manage-turn-server.sh logs
```

### 停止服务
```bash
./manage-turn-server.sh stop
```

### 测试连接
```bash
./test-turn-server.sh --basic
```

## 🔧 配置信息

- **服务器**: localhost
- **端口**: 3478 (TCP/UDP)
- **TLS端口**: 5349 (TCP/UDP)
- **用户名**: testuser
- **密码**: testpass

## 🌐 WebRTC配置

```javascript
const configuration = {
    iceServers: [
        {
            urls: 'turn:localhost:3478',
            username: 'testuser',
            credential: 'testpass'
        },
        {
            urls: 'stun:localhost:3478'
        }
    ]
};
```

## 📖 详细文档

完整文档请查看: [TURN_SERVER_SETUP.md](./TURN_SERVER_SETUP.md)

## 🆘 获取帮助

```bash
# 查看所有可用选项
./manage-turn-server.sh help
./test-turn-server.sh --help
./example-usage.sh --help
```
