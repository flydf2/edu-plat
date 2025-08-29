//go:build example

package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/handler"
)

func main() {
	fmt.Println("🚀 启动WebSocket v2 推流服务器")
	fmt.Println("=====================================")

	// 创建WebSocket v2处理器（使用nil参数，因为新版本需要依赖注入）
	// 注意：这里为了演示，我们使用nil参数，实际使用时应该注入真实的依赖
	wsHandler := handler.NewWebSocketV2Handler()

	// 设置WebSocket路由
	http.HandleFunc("/ws/v2", wsHandler.HandleWebSocket)

	// 设置统计信息路由
	http.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		stats := wsHandler.GetStats()
		fmt.Fprintf(w, "📊 连接统计:\n")
		fmt.Fprintf(w, "   WebSocket客户端: %d\n", stats["websocket_clients"])
		fmt.Fprintf(w, "   RTMP推流: %d\n", stats["rtmp_streams"])
		fmt.Fprintf(w, "   WebRTC推流: %d\n", stats["webrtc_streams"])
		fmt.Fprintf(w, "   时间戳: %d\n", stats["timestamp"])
	})

	// 设置根路径
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
    <title>WebSocket v2 推流服务器</title>
    <meta charset="utf-8">
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .container { max-width: 800px; margin: 0 auto; }
        .section { margin: 20px 0; padding: 20px; border: 1px solid #ddd; border-radius: 5px; }
        .endpoint { background: #f5f5f5; padding: 10px; margin: 10px 0; border-radius: 3px; }
        .example { background: #e8f4f8; padding: 15px; margin: 10px 0; border-radius: 3px; }
        code { background: #f0f0f0; padding: 2px 4px; border-radius: 3px; }
        .status { color: #28a745; font-weight: bold; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🎬 WebSocket v2 推流服务器</h1>
        
        <div class="section">
            <h2>📋 服务器状态</h2>
            <p class="status">✅ 服务器运行中</p>
            <p>启动时间: %s</p>
        </div>
        
        <div class="section">
            <h2>🔗 可用端点</h2>
            <div class="endpoint">
                <strong>WebSocket连接:</strong> <code>ws://localhost:8080/ws/v2</code>
            </div>
            <div class="endpoint">
                <strong>统计信息:</strong> <code>http://localhost:8080/stats</code>
            </div>
        </div>
        
        <div class="section">
            <h2>🎯 SRS服务器信息</h2>
            <ul>
                <li><strong>RTMP推流端口:</strong> 1935</li>
                <li><strong>WebRTC端口:</strong> 8000</li>
                <li><strong>HLS播放端口:</strong> 7080</li>
                <li><strong>API管理端口:</strong> 1985</li>
            </ul>
        </div>
        
        <div class="section">
            <h2>📱 使用示例</h2>
            <div class="example">
                <h3>1. 连接WebSocket</h3>
                <code>ws://localhost:8080/ws/v2</code>
            </div>
            
            <div class="example">
                <h3>2. 开始RTMP推流</h3>
                <pre><code>{
    "type": "rtmp_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "start"
    }
}</code></pre>
            </div>
            
            <div class="example">
                <h3>3. 开始WebRTC推流</h3>
                <pre><code>{
    "type": "webrtc_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "start"
    }
}</code></pre>
            </div>
            
            <div class="example">
                <h3>4. 发送WebRTC Offer</h3>
                <pre><code>{
    "type": "webrtc_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "offer",
        "sdp": "v=0\\r\\no=- 0 2 IN IP4 127.0.0.1\\r\\n..."
    }
}</code></pre>
            </div>
        </div>
        
        <div class="section">
            <h2>🧪 测试客户端</h2>
            <p>可以使用提供的JavaScript测试客户端进行测试：</p>
            <code>node test-websocketv2-client.js</code>
        </div>
    </div>
</body>
</html>`, time.Now().Format("2006-01-02 15:04:05"))
	})

	// 启动HTTP服务器
	port := ":8080"
	fmt.Printf("🌐 启动HTTP服务器，端口: %s\n", port)
	fmt.Printf("📱 访问地址: http://localhost%s\n", port)
	fmt.Printf("🔌 WebSocket地址: ws://localhost%s/ws/v2\n", port)
	fmt.Printf("📊 统计信息: http://localhost%s/stats\n", port)
	fmt.Println("")
	fmt.Println("🎬 推流地址:")
	fmt.Printf("   RTMP: rtmp://localhost:1935/live/{stream_key}\n")
	fmt.Printf("   WebRTC: webrtc://localhost:8000/live/{stream_key}\n")
	fmt.Printf("   HLS: http://localhost:7080/live/{stream_key}.m3u8\n")
	fmt.Println("")
	fmt.Println("按 Ctrl+C 停止服务器")

	// 启动定时统计任务
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			stats := wsHandler.GetStats()
			log.Printf("📊 连接统计: WebSocket=%d, RTMP=%d, WebRTC=%d",
				stats["websocket_clients"],
				stats["rtmp_streams"],
				stats["webrtc_streams"])
		}
	}()

	// 启动服务器
	go func() {
		if err := http.ListenAndServe(port, nil); err != nil {
			log.Fatal("服务器启动失败:", err)
		}
	}()

	// 等待中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n🛑 正在关闭服务器...")

	// 关闭WebSocket处理器
	wsHandler.Close()

	fmt.Println("✅ 服务器已关闭")
}
