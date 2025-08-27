// WebSocket v2 客户端测试脚本
// 用于测试RTMP和WebRTC推流功能

const WebSocket = require('ws');

class WebSocketV2Client {
    constructor(url) {
        this.url = url;
        this.ws = null;
        this.connected = false;
        this.streamKey = 'test_stream_' + Date.now();
    }

    // 连接到WebSocket服务器
    connect() {
        return new Promise((resolve, reject) => {
            try {
                this.ws = new WebSocket(this.url);
                
                this.ws.on('open', () => {
                    console.log('✅ WebSocket连接已建立');
                    this.connected = true;
                    resolve();
                });
                
                this.ws.on('message', (data) => {
                    try {
                        const message = JSON.parse(data.toString());
                        this.handleMessage(message);
                    } catch (error) {
                        console.error('❌ 解析消息失败:', error);
                    }
                });
                
                this.ws.on('error', (error) => {
                    console.error('❌ WebSocket错误:', error);
                    reject(error);
                });
                
                this.ws.on('close', () => {
                    console.log('🔌 WebSocket连接已关闭');
                    this.connected = false;
                });
                
            } catch (error) {
                reject(error);
            }
        });
    }

    // 处理接收到的消息
    handleMessage(message) {
        console.log('📨 收到消息:', message);
        
        switch (message.type) {
            case 'rtmp_push_started':
                console.log('🎬 RTMP推流已开始:', message.data);
                break;
                
            case 'webrtc_push_started':
                console.log('🌐 WebRTC推流已准备就绪:', message.data);
                break;
                
            case 'webrtc_connected':
                console.log('🔗 WebRTC连接已建立:', message.data);
                break;
                
            case 'webrtc_answer':
                console.log('📝 WebRTC应答已收到:', message.data);
                break;
                
            case 'error':
                console.error('❌ 错误:', message.data);
                break;
                
            case 'pong':
                console.log('🏓 收到Pong响应');
                break;
                
            default:
                console.log('❓ 未知消息类型:', message.type);
        }
    }

    // 发送消息
    sendMessage(message) {
        if (!this.connected) {
            console.error('❌ WebSocket未连接');
            return false;
        }
        
        try {
            this.ws.send(JSON.stringify(message));
            return true;
        } catch (error) {
            console.error('❌ 发送消息失败:', error);
            return false;
        }
    }

    // 开始RTMP推流
    startRTMPPush(streamKey = null) {
        const key = streamKey || this.streamKey;
        const message = {
            type: 'rtmp_push',
            data: {
                stream_key: key,
                action: 'start'
            }
        };
        
        console.log('🚀 开始RTMP推流:', key);
        return this.sendMessage(message);
    }

    // 停止RTMP推流
    stopRTMPPush(streamKey = null) {
        const key = streamKey || this.streamKey;
        const message = {
            type: 'rtmp_push',
            data: {
                stream_key: key,
                action: 'stop'
            }
        };
        
        console.log('🛑 停止RTMP推流:', key);
        return this.sendMessage(message);
    }

    // 开始WebRTC推流
    startWebRTCPush(streamKey = null) {
        const key = streamKey || this.streamKey;
        const message = {
            type: 'webrtc_push',
            data: {
                stream_key: key,
                action: 'start'
            }
        };
        
        console.log('🌐 开始WebRTC推流:', key);
        return this.sendMessage(message);
    }

    // 发送WebRTC Offer
    sendWebRTCOffer(streamKey = null, sdp = null) {
        const key = streamKey || this.streamKey;
        const offerSDP = sdp || this.generateMockSDP();
        
        const message = {
            type: 'webrtc_push',
            data: {
                stream_key: key,
                action: 'offer',
                sdp: offerSDP
            }
        };
        
        console.log('📤 发送WebRTC Offer:', key);
        return this.sendMessage(message);
    }

    // 停止WebRTC推流
    stopWebRTCPush(streamKey = null) {
        const key = streamKey || this.streamKey;
        const message = {
            type: 'webrtc_push',
            data: {
                stream_key: key,
                action: 'stop'
            }
        };
        
        console.log('🛑 停止WebRTC推流:', key);
        return this.sendMessage(message);
    }

    // 生成模拟SDP
    generateMockSDP() {
        return `v=0
o=- 0 2 IN IP4 127.0.0.1
s=-
t=0 0
a=group:BUNDLE 0
a=extmap-extension: urn:ietf:params:rtp-hdrext:toffset
a=extmap-extension: urn:ietf:params:rtp-hdrext:sdes:mid
a=extmap-extension: urn:ietf:params:rtp-hdrext:sdes:rtp-stream-id
a=extmap-extension: urn:ietf:params:rtp-hdrext:sdes:repaired-rtp-stream-id
a=sendonly
a=ice-ufrag:test
a=ice-pwd:test
a=ice-options:trickle
a=fingerprint:sha-256 test
a=setup:actpass
a=mid:0
a=rtpmap:96 H264/90000
a=rtcp-fb:96 goog-remb
a=rtcp-fb:96 transport-cc
a=fmtp:96 level-asymmetry-allowed=1;packetization-mode=1;profile-level-id=42001f
a=rtpmap:97 rtx/90000
a=fmtp:97 apt=96
a=rtpmap:98 opus/48000/2
a=rtcp-fb:98 transport-cc
a=fmtp:98 minptime=10;useinbandfec=1
a=rtpmap:99 rtx/48000
a=fmtp:99 apt=98
a=ssrc-group:FID 1234567890 1234567891
a=ssrc:1234567890 cname:test
a=ssrc:1234567890 msid:test test
a=ssrc:1234567890 mslabel:test
a=ssrc:1234567890 label:test
a=ssrc:1234567891 cname:test
a=ssrc:1234567891 msid:test test
a=ssrc:1234567891 mslabel:test
a=ssrc:1234567891 label:test
a=ssrc-group:FID 1234567892 1234567893
a=ssrc:1234567892 cname:test
a=ssrc:1234567892 msid:test test
a=ssrc:1234567892 mslabel:test
a=ssrc:1234567892 label:test
a=ssrc:1234567893 cname:test
a=ssrc:1234567893 msid:test test
a=ssrc:1234567893 mslabel:test
a=ssrc:1234567893 label:test`;
    }

    // 发送Ping
    ping() {
        const message = { type: 'ping' };
        console.log('🏓 发送Ping');
        return this.sendMessage(message);
    }

    // 断开连接
    disconnect() {
        if (this.ws) {
            this.ws.close();
            this.connected = false;
            console.log('🔌 已断开连接');
        }
    }
}

// 测试函数
async function runTests() {
    console.log('🚀 开始WebSocket v2客户端测试');
    console.log('=====================================');
    
    const client = new WebSocketV2Client('ws://localhost:8080/ws/v2');
    
    try {
        // 连接测试
        console.log('\n📡 测试1: 连接WebSocket服务器');
        await client.connect();
        
        // 等待连接稳定
        await new Promise(resolve => setTimeout(resolve, 1000));
        
        // Ping测试
        console.log('\n🏓 测试2: Ping/Pong测试');
        client.ping();
        await new Promise(resolve => setTimeout(resolve, 1000));
        
        // RTMP推流测试
        console.log('\n🎬 测试3: RTMP推流测试');
        client.startRTMPPush();
        await new Promise(resolve => setTimeout(resolve, 2000));
        
        // WebRTC推流测试
        console.log('\n🌐 测试4: WebRTC推流测试');
        client.startWebRTCPush();
        await new Promise(resolve => setTimeout(resolve, 2000));
        
        // WebRTC Offer测试
        console.log('\n📤 测试5: WebRTC Offer测试');
        client.sendWebRTCOffer();
        await new Promise(resolve => setTimeout(resolve, 2000));
        
        // 停止推流测试
        console.log('\n🛑 测试6: 停止推流测试');
        client.stopRTMPPush();
        client.stopWebRTCPush();
        await new Promise(resolve => setTimeout(resolve, 1000));
        
        console.log('\n✅ 所有测试完成');
        
    } catch (error) {
        console.error('❌ 测试失败:', error);
    } finally {
        // 等待一段时间后断开连接
        await new Promise(resolve => setTimeout(resolve, 2000));
        client.disconnect();
    }
}

// 如果直接运行此文件，则执行测试
if (require.main === module) {
    runTests().catch(console.error);
}

module.exports = WebSocketV2Client;
