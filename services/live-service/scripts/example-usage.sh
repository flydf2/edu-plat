#!/bin/bash

# TURN服务器使用示例脚本
# 演示如何使用TURN服务器进行WebRTC连接

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置变量
TURN_SERVER="localhost"
TURN_PORT=3478
TURN_USERNAME="testuser"
TURN_PASSWORD="testpass"

# 日志函数
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 显示WebRTC配置示例
show_webrtc_examples() {
    log_info "WebRTC配置示例:"
    echo "=================================="
    
    echo "1. JavaScript WebRTC配置:"
    echo "----------------------------------"
    cat << 'EOF'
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

// 监听ICE候选
peerConnection.onicecandidate = (event) => {
    if (event.candidate) {
        console.log('ICE候选:', event.candidate);
    }
};

// 监听ICE连接状态
peerConnection.oniceconnectionstatechange = () => {
    console.log('ICE连接状态:', peerConnection.iceConnectionState);
};
EOF

    echo ""
    echo "2. Go WebRTC配置:"
    echo "----------------------------------"
    cat << 'EOF'
package main

import (
    "github.com/pion/webrtc/v3"
)

func main() {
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
    if err != nil {
        panic(err)
    }
    defer peerConnection.Close()

    // 监听ICE候选
    peerConnection.OnICECandidate(func(candidate *webrtc.ICECandidate) {
        if candidate != nil {
            fmt.Printf("ICE候选: %+v\n", candidate)
        }
    })

    // 监听ICE连接状态
    peerConnection.OnICEConnectionStateChange(func(state webrtc.ICEConnectionState) {
        fmt.Printf("ICE连接状态: %s\n", state.String())
    })
}
EOF

    echo ""
    echo "3. Python WebRTC配置 (使用aiortc):"
    echo "----------------------------------"
    cat << 'EOF'
import asyncio
from aiortc import RTCPeerConnection, RTCSessionDescription
from aiortc.contrib.media import MediaPlayer

async def main():
    pc = RTCPeerConnection()
    
    # 配置ICE服务器
    pc.addIceServer("turn:localhost:3478", username="testuser", credential="testpass")
    pc.addIceServer("stun:localhost:3478")
    
    @pc.on("icecandidate")
    def on_icecandidate(candidate):
        if candidate:
            print(f"ICE候选: {candidate}")
    
    @pc.on("iceconnectionstatechange")
    async def on_iceconnectionstatechange():
        print(f"ICE连接状态: {pc.iceConnectionState}")
    
    # 创建offer
    offer = await pc.createOffer()
    await pc.setLocalDescription(offer)
    
    print(f"Offer: {offer}")
    
    # 等待连接建立
    await asyncio.sleep(10)
    
    await pc.close()

if __name__ == "__main__":
    asyncio.run(main())
EOF

    echo "=================================="
}

# 显示HTML测试页面
show_html_example() {
    log_info "HTML测试页面示例:"
    echo "=================================="
    
    local html_file="/tmp/webrtc_test.html"
    
    cat > "$html_file" << 'EOF'
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>WebRTC TURN服务器测试</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 800px;
            margin: 0 auto;
            padding: 20px;
            background-color: #f5f5f5;
        }
        .container {
            background: white;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .status {
            padding: 10px;
            margin: 10px 0;
            border-radius: 4px;
        }
        .success { background-color: #d4edda; color: #155724; }
        .error { background-color: #f8d7da; color: #721c24; }
        .info { background-color: #d1ecf1; color: #0c5460; }
        button {
            background-color: #007bff;
            color: white;
            border: none;
            padding: 10px 20px;
            border-radius: 4px;
            cursor: pointer;
            margin: 5px;
        }
        button:hover { background-color: #0056b3; }
        button:disabled { background-color: #6c757d; cursor: not-allowed; }
        .log {
            background-color: #f8f9fa;
            border: 1px solid #dee2e6;
            border-radius: 4px;
            padding: 10px;
            max-height: 300px;
            overflow-y: auto;
            font-family: monospace;
            font-size: 12px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>WebRTC TURN服务器测试</h1>
        
        <div class="status info">
            <strong>配置信息:</strong><br>
            服务器: localhost:3478<br>
            用户名: testuser<br>
            密码: testpass
        </div>
        
        <div>
            <button id="startBtn" onclick="startTest()">开始测试</button>
            <button id="stopBtn" onclick="stopTest()" disabled>停止测试</button>
            <button onclick="clearLog()">清空日志</button>
        </div>
        
        <div id="status" class="status info">准备就绪，点击"开始测试"按钮</div>
        
        <h3>测试日志:</h3>
        <div id="log" class="log"></div>
    </div>

    <script>
        let peerConnection = null;
        let dataChannel = null;
        
        function log(message) {
            const logDiv = document.getElementById('log');
            const timestamp = new Date().toLocaleTimeString();
            logDiv.innerHTML += `[${timestamp}] ${message}\n`;
            logDiv.scrollTop = logDiv.scrollHeight;
        }
        
        function updateStatus(message, type = 'info') {
            const statusDiv = document.getElementById('status');
            statusDiv.className = `status ${type}`;
            statusDiv.innerHTML = message;
        }
        
        function startTest() {
            log('开始WebRTC测试...');
            updateStatus('正在创建PeerConnection...', 'info');
            
            // 配置ICE服务器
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
            
            try {
                peerConnection = new RTCPeerConnection(configuration);
                log('PeerConnection创建成功');
                
                // 监听ICE候选
                peerConnection.onicecandidate = (event) => {
                    if (event.candidate) {
                        log(`ICE候选: ${event.candidate.candidate}`);
                    } else {
                        log('ICE候选收集完成');
                    }
                };
                
                // 监听ICE连接状态
                peerConnection.oniceconnectionstatechange = () => {
                    const state = peerConnection.iceConnectionState;
                    log(`ICE连接状态: ${state}`);
                    
                    if (state === 'connected' || state === 'completed') {
                        updateStatus('ICE连接成功！', 'success');
                    } else if (state === 'failed') {
                        updateStatus('ICE连接失败', 'error');
                    } else if (state === 'disconnected') {
                        updateStatus('ICE连接断开', 'error');
                    }
                };
                
                // 监听连接状态
                peerConnection.onconnectionstatechange = () => {
                    const state = peerConnection.connectionState;
                    log(`连接状态: ${state}`);
                };
                
                // 创建数据通道
                dataChannel = peerConnection.createDataChannel('test');
                dataChannel.onopen = () => {
                    log('数据通道已打开');
                    dataChannel.send('Hello from TURN test!');
                };
                
                dataChannel.onmessage = (event) => {
                    log(`收到消息: ${event.data}`);
                };
                
                dataChannel.onclose = () => {
                    log('数据通道已关闭');
                };
                
                // 创建offer
                peerConnection.createOffer()
                    .then(offer => {
                        log('创建offer成功');
                        return peerConnection.setLocalDescription(offer);
                    })
                    .then(() => {
                        log('设置本地描述成功');
                        updateStatus('测试进行中，查看日志了解详情', 'info');
                    })
                    .catch(error => {
                        log(`错误: ${error.message}`);
                        updateStatus('测试失败', 'error');
                    });
                
                // 启用停止按钮
                document.getElementById('startBtn').disabled = true;
                document.getElementById('stopBtn').disabled = false;
                
            } catch (error) {
                log(`创建PeerConnection失败: ${error.message}`);
                updateStatus('创建PeerConnection失败', 'error');
            }
        }
        
        function stopTest() {
            if (peerConnection) {
                peerConnection.close();
                peerConnection = null;
                log('测试已停止');
            }
            
            if (dataChannel) {
                dataChannel.close();
                dataChannel = null;
            }
            
            updateStatus('测试已停止', 'info');
            document.getElementById('startBtn').disabled = false;
            document.getElementById('stopBtn').disabled = true;
        }
        
        function clearLog() {
            document.getElementById('log').innerHTML = '';
        }
        
        // 页面加载完成后的初始化
        window.onload = function() {
            log('页面加载完成，WebRTC测试工具已就绪');
        };
    </script>
</body>
</html>
EOF

    log_success "HTML测试页面已创建: $html_file"
    echo "您可以在浏览器中打开此文件来测试TURN服务器"
    echo "或者使用以下命令在浏览器中打开:"
    echo "open $html_file  # macOS"
    echo "xdg-open $html_file  # Linux"
    echo "start $html_file  # Windows"
}

# 显示curl测试命令
show_curl_examples() {
    log_info "curl测试命令示例:"
    echo "=================================="
    
    echo "1. 测试TCP连接:"
    echo "curl -v telnet://localhost:3478"
    echo ""
    
    echo "2. 测试HTTP连接:"
    echo "curl -v http://localhost:3478"
    echo ""
    
    echo "3. 测试TLS连接:"
    echo "curl -v --insecure https://localhost:5349"
    echo ""
    
    echo "4. 测试网络延迟:"
    echo "curl -w 'DNS: %{time_namelookup}s, Connect: %{time_connect}s, Total: %{time_total}s' -o /dev/null -s http://localhost:3478"
    echo ""
}

# 显示netcat测试命令
show_netcat_examples() {
    log_info "netcat测试命令示例:"
    echo "=================================="
    
    echo "1. 测试TCP端口:"
    echo "nc -zv localhost 3478"
    echo ""
    
    echo "2. 测试UDP端口:"
    echo "nc -zu localhost 3478"
    echo ""
    
    echo "3. 测试TLS端口:"
    echo "nc -zv localhost 5349"
    echo ""
    
    echo "4. 发送测试数据:"
    echo "echo 'test' | nc localhost 3478"
    echo ""
}

# 显示Go测试代码
show_go_examples() {
    log_info "Go测试代码示例:"
    echo "=================================="
    
    local go_file="/tmp/turn_test.go"
    
    cat > "$go_file" << 'EOF'
package main

import (
    "fmt"
    "log"
    "net"
    "time"
)

func main() {
    fmt.Println("TURN服务器连接测试")
    fmt.Println("==================")
    
    // 测试端口
    ports := []int{3478, 5349}
    
    for _, port := range ports {
        fmt.Printf("\n测试端口 %d:\n", port)
        
        // 测试TCP连接
        testTCPConnection(port)
        
        // 测试UDP连接
        testUDPConnection(port)
    }
}

func testTCPConnection(port int) {
    fmt.Printf("  TCP端口 %d: ", port)
    
    conn, err := net.DialTimeout("tcp", fmt.Sprintf("localhost:%d", port), 5*time.Second)
    if err != nil {
        fmt.Printf("失败 - %v\n", err)
        return
    }
    defer conn.Close()
    
    fmt.Println("成功")
    
    // 发送测试数据
    _, err = conn.Write([]byte("test"))
    if err != nil {
        fmt.Printf("    发送数据失败: %v\n", err)
    } else {
        fmt.Printf("    发送数据成功\n")
    }
}

func testUDPConnection(port int) {
    fmt.Printf("  UDP端口 %d: ", port)
    
    conn, err := net.DialTimeout("udp", fmt.Sprintf("localhost:%d", port), 5*time.Second)
    if err != nil {
        fmt.Printf("失败 - %v\n", err)
        return
    }
    defer conn.Close()
    
    fmt.Println("成功")
    
    // 发送测试数据
    _, err = conn.Write([]byte("test"))
    if err != nil {
        fmt.Printf("    发送数据失败: %v\n", err)
    } else {
        fmt.Printf("    发送数据成功\n")
    }
}
EOF

    log_success "Go测试代码已创建: $go_file"
    echo "运行测试:"
    echo "go run $go_file"
}

# 显示帮助信息
show_help() {
    echo "TURN服务器使用示例脚本"
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  --webrtc        显示WebRTC配置示例"
    echo "  --html          创建HTML测试页面"
    echo "  --curl          显示curl测试命令"
    echo "  --netcat        显示netcat测试命令"
    echo "  --go            显示Go测试代码"
    echo "  --all           显示所有示例"
    echo "  --help          显示此帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 --webrtc     # 显示WebRTC配置"
    echo "  $0 --html       # 创建HTML测试页面"
    echo "  $0 --all        # 显示所有示例"
}

# 主函数
main() {
    local show_webrtc=false
    local show_html=false
    local show_curl=false
    local show_netcat=false
    local show_go=false
    local show_all=false
    
    # 解析命令行参数
    while [[ $# -gt 0 ]]; do
        case $1 in
            --webrtc)
                show_webrtc=true
                shift
                ;;
            --html)
                show_html=true
                shift
                ;;
            --curl)
                show_curl=true
                shift
                ;;
            --netcat)
                show_netcat=true
                shift
                ;;
            --go)
                show_go=true
                shift
                ;;
            --all)
                show_all=true
                shift
                ;;
            --help|-h)
                show_help
                exit 0
                ;;
            *)
                log_error "未知选项: $1"
                show_help
                exit 1
                ;;
        esac
    done
    
    # 如果没有指定选项，默认显示所有
    if [ "$show_webrtc" = false ] && [ "$show_html" = false ] && \
       [ "$show_curl" = false ] && [ "$show_netcat" = false ] && \
       [ "$show_go" = false ] && [ "$show_all" = false ]; then
        show_all=true
    fi
    
    echo "=================================="
    echo "    TURN服务器使用示例"
    echo "=================================="
    echo ""
    
    if [ "$show_all" = true ] || [ "$show_webrtc" = true ]; then
        show_webrtc_examples
        echo ""
    fi
    
    if [ "$show_all" = true ] || [ "$show_html" = true ]; then
        show_html_example
        echo ""
    fi
    
    if [ "$show_all" = true ] || [ "$show_curl" = true ]; then
        show_curl_examples
        echo ""
    fi
    
    if [ "$show_all" = true ] || [ "$show_netcat" = true ]; then
        show_netcat_examples
        echo ""
    fi
    
    if [ "$show_all" = true ] || [ "$show_go" = true ]; then
        show_go_examples
        echo ""
    fi
    
    log_success "示例显示完成！"
    echo ""
    log_info "提示: 使用 --help 查看所有可用选项"
}

# 执行主函数
main "$@"
