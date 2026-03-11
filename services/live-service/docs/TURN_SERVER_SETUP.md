# TURN服务器本地搭建指南

本文档介绍如何在本地搭建TURN服务器，以支持WebRTC应用的中继功能。

## 什么是TURN服务器？

TURN (Traversal Using Relays around NAT) 服务器是WebRTC技术栈中的重要组件，用于：

- **NAT穿透失败时的数据中继**：当STUN服务器无法建立P2P连接时，TURN服务器作为中继节点
- **防火墙穿透**：帮助位于严格防火墙后的客户端建立连接
- **网络兼容性**：确保在不同网络环境下的WebRTC连接稳定性

## 系统要求

### 操作系统支持
- ✅ Linux (Ubuntu, CentOS, Arch等)
- ✅ macOS (需要Homebrew)
- ⚠️ Windows (建议使用WSL或Docker)

### 依赖工具
- Docker (推荐) 或 coturn 包
- curl
- netcat (nc)
- nmap (可选，用于端口扫描)

## 快速开始

### 1. 一键安装启动

```bash
# 进入scripts目录
cd scripts

# 运行快速启动脚本
./quick-start-turn.sh
```

选择选项1进行完整安装并启动。

### 2. 手动安装步骤

#### 方式一：使用Docker (推荐)

```bash
# 安装脚本
./install-turn-server.sh
```

#### 方式二：使用系统包管理器

```bash
# Ubuntu/Debian
sudo apt update && sudo apt install -y coturn

# CentOS/RHEL
sudo yum install -y coturn

# macOS
brew install coturn
```

## 脚本说明

### 主要脚本

| 脚本名称 | 功能描述 | 使用方式 |
|---------|---------|---------|
| `install-turn-server.sh` | 安装TURN服务器 | `./install-turn-server.sh` |
| `manage-turn-server.sh` | 管理TURN服务器 | `./manage-turn-server.sh [命令]` |
| `test-turn-server.sh` | 测试TURN服务器 | `./test-turn-server.sh [选项]` |
| `quick-start-turn.sh` | 快速启动脚本 | `./quick-start-turn.sh` |

### 管理命令

```bash
# 启动服务
./manage-turn-server.sh start

# 停止服务
./manage-turn-server.sh stop

# 重启服务
./manage-turn-server.sh restart

# 查看状态
./manage-turn-server.sh status

# 查看日志
./manage-turn-server.sh logs

# 查看端口状态
./manage-turn-server.sh ports

# 测试连接
./manage-turn-server.sh test

# 显示配置
./manage-turn-server.sh config

# 清理服务
./manage-turn-server.sh cleanup
```

### 测试选项

```bash
# 执行所有测试
./test-turn-server.sh --all

# 基本连接测试
./test-turn-server.sh --basic

# 端口扫描测试
./test-turn-server.sh --ports

# HTTP连接测试
./test-turn-server.sh --http

# TURN/STUN协议测试
./test-turn-server.sh --protocol

# 网络延迟测试
./test-turn-server.sh --latency

# 带宽测试
./test-turn-server.sh --bandwidth

# 认证测试
./test-turn-server.sh --auth

# 生成测试报告
./test-turn-server.sh --report

# 显示WebRTC配置
./test-turn-server.sh --webrtc
```

## 配置说明

### 默认配置

- **服务器地址**: localhost
- **TURN端口**: 3478 (TCP/UDP)
- **TLS端口**: 5349 (TCP/UDP)
- **用户名**: testuser
- **密码**: testpass
- **Realm**: localhost

### 配置文件位置

- **Docker方式**: `/etc/turnserver/turnserver.conf`
- **系统安装**: `/etc/turnserver/turnserver.conf`

### 自定义配置

编辑配置文件 `/etc/turnserver/turnserver.conf`:

```conf
# 监听配置
listening-port=3478
tls-listening-port=5349
listening-ip=0.0.0.0
external-ip=YOUR_PUBLIC_IP

# 认证配置
realm=yourdomain.com
user=username:password

# 安全配置
allowed-peer-ip=192.168.1.0/24
denied-peer-ip=

# 性能配置
max-allocate-lifetime=3600
default-allocation-lifetime=3600
max-ports-per-user=50
```

## WebRTC集成

### JavaScript配置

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
    ],
    iceCandidatePoolSize: 10
};

const peerConnection = new RTCPeerConnection(configuration);
```

### Go配置

```go
import "github.com/pion/webrtc/v3"

config := webrtc.Configuration{
    ICEServers: []webrtc.ICEServer{
        {
            URLs:       []string{"turn:localhost:3478"},
            Username:   "testuser",
            Credential: "testpass",
        },
        {
            URLs: []string{"stun:localhost:3478"},
        },
    },
}

peerConnection, err := webrtc.NewPeerConnection(config)
```

## 故障排除

### 常见问题

#### 1. 端口被占用

```bash
# 检查端口占用
sudo netstat -tulpn | grep :3478

# 停止占用端口的服务
sudo systemctl stop [service_name]
```

#### 2. 防火墙阻止

```bash
# Ubuntu/Debian
sudo ufw allow 3478/tcp
sudo ufw allow 3478/udp
sudo ufw allow 5349/tcp
sudo ufw allow 5349/udp

# CentOS/RHEL
sudo firewall-cmd --permanent --add-port=3478/tcp
sudo firewall-cmd --permanent --add-port=3478/udp
sudo firewall-cmd --reload
```

#### 3. 服务启动失败

```bash
# 查看详细日志
./manage-turn-server.sh logs

# 检查配置文件
./manage-turn-server.sh config

# 重启服务
./manage-turn-server.sh restart
```

#### 4. 连接测试失败

```bash
# 检查服务状态
./manage-turn-server.sh status

# 检查端口状态
./manage-turn-server.sh ports

# 执行完整测试
./test-turn-server.sh --all
```

### 日志分析

TURN服务器日志位置：
- **Docker方式**: `/var/log/turnserver/`
- **系统安装**: `/var/log/turnserver/`

常见日志信息：
- `Allocation success`: 分配成功
- `Authentication failed`: 认证失败
- `Permission denied`: 权限拒绝
- `Connection timeout`: 连接超时

## 性能优化

### 配置调优

```conf
# 增加并发连接数
max-allocate-lifetime=7200
default-allocation-lifetime=7200
max-ports-per-user=100

# 启用详细日志 (生产环境建议关闭)
# verbose

# 限制带宽 (可选)
# max-bandwidth-per-user=1000000
```

### 系统调优

```bash
# 增加文件描述符限制
echo "* soft nofile 65536" >> /etc/security/limits.conf
echo "* hard nofile 65536" >> /etc/security/limits.conf

# 优化网络参数
echo "net.core.rmem_max = 16777216" >> /etc/sysctl.conf
echo "net.core.wmem_max = 16777216" >> /etc/sysctl.conf
sysctl -p
```

## 安全考虑

### 生产环境配置

1. **修改默认凭据**
   - 更改用户名和密码
   - 使用强密码策略

2. **限制访问范围**
   - 配置 `allowed-peer-ip` 限制允许的IP范围
   - 禁用不必要的功能

3. **启用TLS**
   - 配置SSL证书
   - 启用 `cert` 和 `pkey` 选项

4. **监控和日志**
   - 启用访问日志
   - 配置日志轮转

### 网络安全

```bash
# 只允许必要端口
sudo ufw default deny incoming
sudo ufw allow ssh
sudo ufw allow 3478/tcp
sudo ufw allow 3478/udp
sudo ufw enable
```

## 监控和维护

### 健康检查

```bash
# 定期检查服务状态
./manage-turn-server.sh status

# 监控端口状态
./manage-turn-server.sh ports

# 执行连接测试
./test-turn-server.sh --basic
```

### 日志管理

```bash
# 查看实时日志
./manage-turn-server.sh logs

# 清理旧日志
sudo find /var/log/turnserver -name "*.log" -mtime +7 -delete
```

### 备份配置

```bash
# 备份配置文件
sudo cp /etc/turnserver/turnserver.conf /etc/turnserver/turnserver.conf.backup

# 备份Docker容器
docker commit turnserver turnserver:backup
```

## 扩展功能

### 多实例部署

```bash
# 创建多个TURN服务器实例
docker run -d --name turnserver-1 -p 3478:3478 coturn/coturn
docker run -d --name turnserver-2 -p 3479:3478 coturn/coturn
docker run -d --name turnserver-3 -p 3480:3478 coturn/coturn
```

### 负载均衡

使用Nginx或HAProxy进行负载均衡：

```nginx
upstream turn_servers {
    server localhost:3478;
    server localhost:3479;
    server localhost:3480;
}

server {
    listen 3478;
    proxy_pass turn_servers;
}
```

## 相关资源

### 官方文档
- [coturn官方文档](https://github.com/coturn/coturn)
- [RFC 5766 - TURN协议规范](https://tools.ietf.org/html/rfc5766)
- [RFC 5389 - STUN协议规范](https://tools.ietf.org/html/rfc5389)

### 工具和库
- [coturn](https://github.com/coturn/coturn) - TURN/STUN服务器
- [pion/webrtc](https://github.com/pion/webrtc) - Go WebRTC库
- [WebRTC.org](https://webrtc.org/) - WebRTC官方资源

### 社区支持
- [Stack Overflow](https://stackoverflow.com/questions/tagged/turn-server)
- [GitHub Issues](https://github.com/coturn/coturn/issues)

## 更新日志

| 版本 | 日期 | 更新内容 |
|------|------|---------|
| 1.0.0 | 2024-01-XX | 初始版本，包含基本安装和管理功能 |
| 1.1.0 | 2024-01-XX | 添加测试脚本和快速启动功能 |

---

**注意**: 本文档适用于开发和测试环境。生产环境部署请参考安全配置部分，并根据实际需求调整配置参数。
