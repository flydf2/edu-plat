<template>
  <div class="improved-realtime-stream-test">
    <div class="test-header">
      <h1>改进的实时推流测试 (RTMP/WebRTC)</h1>
      <p>用于测试和调试改进的实时RTMP和WebRTC推流功能，支持WebSocket v2协议</p>
    </div>

    <div class="test-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>推流配置</span>
          </template>
          <el-form :model="streamConfig" label-width="120px">
            <el-form-item label="推流类型">
              <el-select v-model="streamConfig.streamType" placeholder="选择推流类型">
                <el-option label="RTMP推流" value="rtmp" />
                <el-option label="WebRTC推流" value="webrtc" />
                <el-option label="FFmpeg推流" value="ffmpeg" />
                <el-option label="Redis队列推流" value="redis" />
              </el-select>
            </el-form-item>
            <el-form-item label="房间ID">
              <el-input v-model="streamConfig.roomId" placeholder="请输入房间ID" />
            </el-form-item>
            <el-form-item label="推流地址" v-if="streamConfig.streamType === 'rtmp'">
              <el-input v-model="streamConfig.pushUrl" placeholder="请输入RTMP推流地址" />
            </el-form-item>
            <el-form-item label="推流密钥">
              <el-input v-model="streamConfig.streamKey" placeholder="请输入推流密钥" />
            </el-form-item>
            <el-form-item label="使用WebSocket">
              <el-switch v-model="streamConfig.useWebSocket" />
            </el-form-item>
            <el-form-item label="数据块间隔(ms)">
              <el-slider 
                v-model="streamConfig.chunkInterval" 
                :min="10" 
                :max="500" 
                :step="10"
                show-input
              />
            </el-form-item>
            <el-form-item label="视频码率(bps)">
              <el-slider 
                v-model="streamConfig.videoBitrate" 
                :min="500000" 
                :max="8000000" 
                :step="100000"
                show-input
              />
            </el-form-item>
            <el-form-item label="音频码率(bps)">
              <el-slider 
                v-model="streamConfig.audioBitrate" 
                :min="64000" 
                :max="320000" 
                :step="32000"
                show-input
              />
            </el-form-item>
            <el-form-item label="视频分辨率">
              <el-select v-model="streamConfig.videoResolution" placeholder="选择视频分辨率">
                <el-option label="720p (1280x720)" value="720p" />
                <el-option label="1080p (1920x1080)" value="1080p" />
                <el-option label="1440p (2560x1440)" value="1440p" />
                <el-option label="4K (3840x2160)" value="4k" />
              </el-select>
            </el-form-item>
            <el-form-item label="帧率(fps)">
              <el-select v-model="streamConfig.frameRate" placeholder="选择帧率">
                <el-option label="24 fps" value="24" />
                <el-option label="30 fps" value="30" />
                <el-option label="60 fps" value="60" />
              </el-select>
            </el-form-item>
            <el-form-item label="音频采样率(Hz)">
              <el-select v-model="streamConfig.sampleRate" placeholder="选择音频采样率">
                <el-option label="44.1 kHz" value="44100" />
                <el-option label="48 kHz" value="48000" />
                <el-option label="96 kHz" value="96000" />
              </el-select>
            </el-form-item>
            <el-form-item label="音频声道数">
              <el-select v-model="streamConfig.channels" placeholder="选择音频声道数">
                <el-option label="单声道" value="1" />
                <el-option label="立体声" value="2" />
                <el-option label="5.1声道" value="6" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="startTest">开始测试</el-button>
              <el-button type="danger" @click="stopTest" :disabled="!isStreaming">停止测试</el-button>
              <el-button type="warning" @click="pauseTest" :disabled="!isStreaming || isPaused">暂停</el-button>
              <el-button type="success" @click="resumeTest" :disabled="!isPaused">恢复</el-button>
              <el-button type="info" @click="sendHeartbeat" :disabled="!isStreaming || !streamConfig.useWebSocket">发送心跳</el-button>
              <el-button type="warning" @click="leaveRoom" :disabled="!isStreaming || !streamConfig.useWebSocket">离开房间</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 视频预览 -->
      <div class="video-panel">
        <el-card>
          <template #header>
            <span>视频预览</span>
          </template>
          <div class="video-container">
            <video 
              ref="previewVideoRef"
              class="preview-video"
              autoplay
              muted
              playsinline
              v-if="isStreaming"
            ></video>
            <div v-else class="no-preview">
              <el-icon class="preview-icon"><VideoCamera /></el-icon>
              <p>开始推流后显示预览</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 状态面板 -->
      <div class="status-panel">
        <el-card>
          <template #header>
            <span>推流状态</span>
          </template>
          <div class="status-info">
            <el-tag :type="getStatusType()">
              {{ getStatusText() }}
            </el-tag>
            <div class="status-details">
              <p><strong>推流类型:</strong> {{ getStreamTypeText() }}</p>
              <p><strong>WebSocket连接:</strong> {{ wsStatus }}</p>
              <p><strong>MediaRecorder状态:</strong> {{ mediaRecorderStatus }}</p>
              <p><strong>录制状态:</strong> {{ isRecording ? '正在录制' : '未录制' }}</p>
              <p><strong>推流状态:</strong> {{ isStreaming ? '正在推流' : '未推流' }}</p>
              <p><strong>暂停状态:</strong> {{ isPaused ? '已暂停' : '未暂停' }}</p>
              <p><strong>数据块间隔:</strong> {{ streamConfig.chunkInterval }}ms</p>
              <p><strong>视频码率:</strong> {{ formatBitrate(streamConfig.videoBitrate) }}</p>
              <p><strong>音频码率:</strong> {{ formatBitrate(streamConfig.audioBitrate) }}</p>
              <p v-if="streamConfig.useWebSocket"><strong>WebSocket URL:</strong> {{ wsUrl }}</p>
              <p v-if="streamConfig.useWebSocket"><strong>心跳状态:</strong> {{ heartbeatTimer ? '活跃' : '未启动' }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 日志面板 -->
      <div class="log-panel">
        <el-card>
          <template #header>
            <span>推流日志</span>
            <el-button size="small" @click="clearLogs" style="float: right;">清空日志</el-button>
          </template>
          <div class="log-container">
            <div 
              v-for="(log, index) in logs" 
              :key="index" 
              :class="['log-item', log.type]"
            >
              <span class="log-time">[{{ log.time }}]</span>
              <span class="log-message">{{ log.message }}</span>
            </div>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onUnmounted, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { VideoCamera } from '@element-plus/icons-vue'
import { ImprovedRealtimeRTMPStreamer as RTMPStreamer } from '@/utils/improvedRealtimeRTMPStreamer'

// 视频预览引用
const previewVideoRef = ref<HTMLVideoElement | null>(null)

// 响应式数据
const streamConfig = reactive({
  streamType: 'rtmp', // 'rtmp' or 'webrtc'
  roomId: '1756192783_9bf75d38',
  pushUrl: 'rtmp://localhost:1935/live/1756192783_9bf75d38_10_1e76d60919da9f2b41421ff38c9d1511',
  streamKey: '10_1e76d60919da9f2b41421ff38c9d1511',
  useWebSocket: true,
  chunkInterval: 50, // 50ms间隔，提高实时性
  videoBitrate: 3000000, // 3Mbps视频码率
  audioBitrate: 128000, // 128kbps音频码率
  videoResolution: '720p', // 视频分辨率
  frameRate: '30', // 帧率
  sampleRate: '44100', // 音频采样率
  channels: '2' // 音频声道数
})

const isStreaming = ref(false)
const isPaused = ref(false)
const isRecording = ref(false) // 新增：录制状态
const wsStatus = ref('未连接')
const mediaRecorderStatus = ref('未初始化')
const wsUrl = ref('') // WebSocket URL显示
const logs = ref<Array<{ time: string; message: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// RTMP推流器
const rtmpStreamerRef = ref<RTMPStreamer | null>(null)
const mediaStreamRef = ref<MediaStream | null>(null)

// 添加日志
const addLog = (message: string, type: 'info' | 'success' | 'error' | 'warn' = 'info') => {
  const now = new Date()
  const time = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
  
  logs.value.push({
    time,
    message,
    type
  })
  
  // 限制日志数量
  if (logs.value.length > 100) {
    logs.value.shift()
  }
  
  console.log(`[${time}] ${message}`)
}

// 监听推流类型变化
watch(() => streamConfig.streamType, (newType, oldType) => {
  if (rtmpStreamerRef.value) {
    rtmpStreamerRef.value.setStreamType(newType);
    addLog(`推流类型已从 ${oldType} 更改为 ${newType}`, 'info');
  }
});

// 清空日志
const clearLogs = () => {
  logs.value = []
}

// 获取状态类型
const getStatusType = () => {
  if (isStreaming.value) {
    return isPaused.value ? 'warning' : 'success'
  } else if (isRecording.value) {
    return 'warning' // 录制中但未推流，显示警告色
  }
  return 'info'
}

// 获取状态文本
const getStatusText = () => {
  if (isStreaming.value) {
    return isPaused.value ? '已暂停' : '正在推流'
  } else if (isRecording.value) {
    return '正在录制，等待推流确认'
  }
  return '未推流'
}

// 获取推流类型文本
const getStreamTypeText = () => {
  const typeMap = {
    rtmp: 'RTMP推流',
    webrtc: 'WebRTC推流',
    ffmpeg: 'FFmpeg推流',
    redis: 'Redis队列推流'
  }
  return typeMap[streamConfig.streamType as keyof typeof typeMap] || '未知类型'
}



// 格式化码率
const formatBitrate = (bitrate: number) => {
  if (bitrate >= 1000000) {
    return `${(bitrate / 1000000).toFixed(1)} Mbps`
  }
  if (bitrate >= 1000) {
    return `${(bitrate / 1000).toFixed(1)} kbps`
  }
  return `${bitrate} bps`
}

// 构建WebSocket URL
const buildWebSocketUrl = () => {
  const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8080'
  // 根据文档使用正确的WebSocket V2 API端点
  return `${wsBaseUrl}/api/v2/live/ws/publish/${streamConfig.streamKey}`
}

// 获取媒体流
const getMediaStream = async (): Promise<MediaStream | null> => {
  try {
    if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
      addLog('浏览器不支持媒体设备访问', 'error')
      ElMessage.error('您的浏览器不支持摄像头访问')
      return null
    }

    // 根据配置设置视频参数
    const videoConstraints = getVideoConstraints();
    const audioConstraints = getAudioConstraints();

    const stream = await navigator.mediaDevices.getUserMedia({
      video: videoConstraints,
      audio: audioConstraints
    })

    addLog('成功获取媒体流', 'success')
    return stream
  } catch (error: any) {
    addLog(`获取媒体流失败: ${error.message}`, 'error')
    ElMessage.error(`获取媒体流失败: ${error.message}`)
    return null
  }
}

// 获取视频约束参数
const getVideoConstraints = () => {
  const resolutionMap = {
    '720p': { width: 1280, height: 720 },
    '1080p': { width: 1920, height: 1080 },
    '1440p': { width: 2560, height: 1440 },
    '4k': { width: 3840, height: 2160 }
  };
  
  const resolution = resolutionMap[streamConfig.videoResolution as keyof typeof resolutionMap] || { width: 1280, height: 720 };
  
  return {
    width: { ideal: resolution.width },
    height: { ideal: resolution.height },
    frameRate: { ideal: parseInt(streamConfig.frameRate) }
  };
}

// 获取音频约束参数
const getAudioConstraints = () => {
  return {
    sampleRate: { ideal: parseInt(streamConfig.sampleRate) },
    channelCount: { ideal: parseInt(streamConfig.channels) }
  };
}

// 上报推流格式信息
const reportStreamFormat = async () => {
  try {
    if (!streamConfig.useWebSocket) {
      addLog('WebSocket未启用，跳过格式上报', 'warn')
      return
    }

    // 获取实际的分辨率信息
    const resolutionMap = {
      '720p': { width: 1280, height: 720 },
      '1080p': { width: 1920, height: 1080 },
      '1440p': { width: 2560, height: 1440 },
      '4k': { width: 3840, height: 2160 }
    };
    
    const resolution = resolutionMap[streamConfig.videoResolution as keyof typeof resolutionMap] || { width: 1280, height: 720 };
    
    // 获取推流器的消息类型
    let messageType = 'ffmpeg';
    if (rtmpStreamerRef.value) {
      // 通过反射获取私有方法getMessageType的值（这里简化处理）
      switch (streamConfig.streamType) {
        case 'webrtc':
          messageType = 'webrtc';
          break;
        case 'redis':
          messageType = 'redis';
          break;
        case 'ffmpeg':
        case 'rtmp':
        default:
          messageType = 'ffmpeg';
      }
    }
    
    // 构建格式上报消息 - 符合WebSocket V2 API规范
    const formatMessage = {
      type: messageType, // 使用与推流器一致的消息类型
      action: 'stream_format',
      stream_key: streamConfig.streamKey,
      video_codec: getVideoCodec(),
      audio_codec: getAudioCodec(),
      video_bitrate: Math.round(streamConfig.videoBitrate / 1000), // 转换为kbps
      audio_bitrate: Math.round(streamConfig.audioBitrate / 1000), // 转换为kbps
      video_width: resolution.width,
      video_height: resolution.height,
      frame_rate: parseInt(streamConfig.frameRate),
      sample_rate: parseInt(streamConfig.sampleRate),
      channels: parseInt(streamConfig.channels),
      container: getContainerFormat(),
      timestamp: Date.now()
    };

    addLog('上报推流格式信息', 'info')
    addLog(`格式信息: ${JSON.stringify(formatMessage)}`, 'info')
    
    // 通过推流器发送格式消息
    rtmpStreamerRef.value?.sendFormatMessage(JSON.stringify(formatMessage))
    
  } catch (error: any) {
    addLog(`格式上报失败: ${error.message}`, 'error')
  }
}

// 获取视频编码格式
const getVideoCodec = () => {
  // 根据推流类型和浏览器支持情况返回编码格式
  if (streamConfig.streamType === 'webrtc') {
    return 'VP8'; // WebRTC通常使用VP8
  } else if (streamConfig.streamType === 'redis') {
    return 'H.264'; // Redis队列推流使用H.264
  } else {
    return 'H.264'; // RTMP和FFmpeg通常使用H.264
  }
}

// 获取音频编码格式
const getAudioCodec = () => {
  if (streamConfig.streamType === 'redis') {
    return 'AAC'; // Redis队列推流使用AAC
  }
  return 'Opus'; // 现代浏览器通常使用Opus
}

// 获取容器格式
const getContainerFormat = () => {
  if (streamConfig.streamType === 'webrtc') {
    return 'WebM'; // WebRTC通常使用WebM容器
  } else if (streamConfig.streamType === 'redis') {
    return 'MP4'; // Redis队列推流使用MP4容器
  } else {
    return 'MP4'; // RTMP和FFmpeg通常使用MP4容器
  }
}

// 开始测试
const startTest = async () => {
  try {
    addLog(`开始${getStreamTypeText()}测试`)
    addLog(`推流配置: ${JSON.stringify({
      streamType: streamConfig.streamType,
      roomId: streamConfig.roomId,
      pushUrl: streamConfig.pushUrl,
      streamKey: streamConfig.streamKey,
      chunkInterval: streamConfig.chunkInterval,
      videoBitrate: streamConfig.videoBitrate,
      audioBitrate: streamConfig.audioBitrate
    })}`)
    
    // 获取媒体流
    const stream = await getMediaStream()
    if (!stream) {
      return
    }
    
    mediaStreamRef.value = stream
    
    // 设置视频预览
    if (previewVideoRef.value) {
      previewVideoRef.value.srcObject = stream
    }
    
    // 构建WebSocket URL并显示
    if (streamConfig.useWebSocket) {
      wsUrl.value = buildWebSocketUrl()
      addLog(`WebSocket推流URL: ${wsUrl.value}`, 'info')
    }
    
    // 创建改进的实时RTMP推流器
    rtmpStreamerRef.value = new RTMPStreamer(
      streamConfig.roomId,
      streamConfig.pushUrl,
      streamConfig.streamKey,
      (streaming: boolean) => {
        isStreaming.value = streaming;
        isRecording.value = rtmpStreamerRef.value?.isCurrentlyRecording() || false;
        addLog(streaming ? '推流已开始' : '推流已停止', streaming ? 'success' : 'info');
        
        // 更新MediaRecorder状态显示
        if (rtmpStreamerRef.value) {
          const status = rtmpStreamerRef.value.getStreamStatus();
          mediaRecorderStatus.value = status.isRecording ? '正在录制' : (status.isPaused ? '已暂停' : '未录制');
        }
      },
      streamConfig.streamType // 传递推流类型
    );
    
    // 设置配置
    if (rtmpStreamerRef.value) {
      rtmpStreamerRef.value.setUseWebSocket(streamConfig.useWebSocket);
      rtmpStreamerRef.value.setChunkInterval(streamConfig.chunkInterval);
      rtmpStreamerRef.value.setVideoBitrate(streamConfig.videoBitrate);
      rtmpStreamerRef.value.setAudioBitrate(streamConfig.audioBitrate);
    }
    
    // 监听录制和推流状态变化
    if (rtmpStreamerRef.value) {
      // 定期检查所有状态
      const checkStreamStatus = () => {
        if (rtmpStreamerRef.value) {
          const status = rtmpStreamerRef.value.getStreamStatus();
          isRecording.value = status.isRecording;
          isStreaming.value = status.isStreaming;
          isPaused.value = status.isPaused;
          
          // 更新MediaRecorder状态显示
          if (status.isRecording) {
            mediaRecorderStatus.value = status.isPaused ? '已暂停' : '正在录制';
          } else {
            mediaRecorderStatus.value = '未录制';
          }
          
          // 更新WebSocket连接状态
          if (status.useWebSocket) {
            const ws = (rtmpStreamerRef.value as any).ws;
            if (ws) {
              switch (ws.readyState) {
                case WebSocket.CONNECTING:
                  wsStatus.value = '连接中';
                  break;
                case WebSocket.OPEN:
                  wsStatus.value = '已连接';
                  break;
                case WebSocket.CLOSING:
                  wsStatus.value = '关闭中';
                  break;
                case WebSocket.CLOSED:
                  wsStatus.value = '已关闭';
                  break;
                default:
                  wsStatus.value = '未知状态';
              }
            } else {
              wsStatus.value = '未初始化';
            }
          } else {
            wsStatus.value = '未启用';
          }
        }
      };
      
      // 每200ms检查一次状态，提高响应性
      const streamStatusTimer = setInterval(checkStreamStatus, 200);
      
      // 在组件卸载时清理定时器
      onUnmounted(() => {
        clearInterval(streamStatusTimer);
      });
    }
    
    // 启动推流
    const success = await rtmpStreamerRef.value.startStreamingWithStream(stream);
    
    if (success) {
      // 上报推流格式信息
      await reportStreamFormat();
      
      var msg = getStatusType();
      addLog(msg, 'info');
      ElMessage.success(msg);
      wsStatus.value = '已连接';
      isStreaming.value = true;
      isPaused.value = false;
      mediaRecorderStatus.value = '正在录制';
      addLog('改进的实时RTMP推流启动成功', 'success');
      ElMessage.success('改进的实时RTMP推流启动成功');
      
      // 启动心跳检测
      if (streamConfig.useWebSocket) {
        startHeartbeat();
      }
    } else {
      wsStatus.value = '连接失败';
      mediaRecorderStatus.value = '启动失败';
      addLog('改进的实时RTMP推流启动失败', 'error');
      ElMessage.error('改进的实时RTMP推流启动失败');
    }
  } catch (error: any) {
    wsStatus.value = '连接失败';
    mediaRecorderStatus.value = '启动失败';
    addLog(`启动测试失败: ${error.message}`, 'error');
    ElMessage.error(`启动测试失败: ${error.message}`);
  }
}

// 心跳检测定时器
let heartbeatTimer: number | null = null

// 启动心跳检测
const startHeartbeat = () => {
  if (heartbeatTimer) {
    clearInterval(heartbeatTimer)
  }
  
  // 每30秒发送一次心跳
  heartbeatTimer = setInterval(() => {
    if (rtmpStreamerRef.value && isStreaming.value) {
      rtmpStreamerRef.value.sendHeartbeat()
      addLog('发送心跳消息', 'info')
    }
  }, 30000)
  
  addLog('心跳检测已启动', 'info')
}

// 停止心跳检测
const stopHeartbeat = () => {
  if (heartbeatTimer) {
    clearInterval(heartbeatTimer)
    heartbeatTimer = null
    addLog('心跳检测已停止', 'info')
  }
}

// 停止测试
const stopTest = () => {
  try {
    addLog('停止改进的实时RTMP推流测试');
    
    // 停止心跳检测
    stopHeartbeat();
    
    // 发送离开房间消息
    if (rtmpStreamerRef.value && streamConfig.useWebSocket) {
      rtmpStreamerRef.value.leaveRoom();
      addLog('发送离开房间消息', 'info');
    }
    
    // 停止推流
    if (rtmpStreamerRef.value) {
      rtmpStreamerRef.value.stopStreaming();
      rtmpStreamerRef.value = null;
    }
    
    // 停止媒体流
    if (mediaStreamRef.value) {
      mediaStreamRef.value.getTracks().forEach(track => track.stop());
      mediaStreamRef.value = null;
    }
    
    // 清除视频预览
    if (previewVideoRef.value) {
      previewVideoRef.value.srcObject = null;
    }
    
    // 重置所有状态
    isStreaming.value = false;
    isPaused.value = false;
    isRecording.value = false;
    wsStatus.value = '未连接';
    mediaRecorderStatus.value = '未初始化';
    wsUrl.value = '';
    
    addLog(`${getStreamTypeText()}测试已停止`, 'info');
    ElMessage.info(`${getStreamTypeText()}测试已停止`);
  } catch (error: any) {
    addLog(`停止测试失败: ${error.message}`, 'error');
    ElMessage.error(`停止测试失败: ${error.message}`);
  }
}

// 暂停测试
const pauseTest = () => {
  try {
    if (rtmpStreamerRef.value) {
      rtmpStreamerRef.value.pauseStreaming()
      isPaused.value = true
      mediaRecorderStatus.value = '已暂停'
      addLog(`${getStreamTypeText()}已暂停`, 'info')
      ElMessage.info(`${getStreamTypeText()}已暂停`)
    }
  } catch (error: any) {
    addLog(`暂停测试失败: ${error.message}`, 'error')
    ElMessage.error(`暂停测试失败: ${error.message}`)
  }
}

// 恢复测试
const resumeTest = () => {
  try {
    if (rtmpStreamerRef.value) {
      rtmpStreamerRef.value.resumeStreaming()
      isPaused.value = false
      mediaRecorderStatus.value = '正在录制'
      addLog(`${getStreamTypeText()}已恢复`, 'info')
      ElMessage.info(`${getStreamTypeText()}已恢复`)
    }
  } catch (error: any) {
    addLog(`恢复测试失败: ${error.message}`, 'error')
    ElMessage.error(`恢复测试失败: ${error.message}`)
  }
}

// 手动发送心跳
const sendHeartbeat = () => {
  try {
    if (rtmpStreamerRef.value && streamConfig.useWebSocket) {
      rtmpStreamerRef.value.sendHeartbeat()
      addLog('手动发送心跳消息', 'info')
      ElMessage.info('心跳消息已发送')
    }
  } catch (error: any) {
    addLog(`发送心跳失败: ${error.message}`, 'error')
    ElMessage.error(`发送心跳失败: ${error.message}`)
  }
}

// 离开房间
const leaveRoom = () => {
  try {
    if (rtmpStreamerRef.value && streamConfig.useWebSocket) {
      rtmpStreamerRef.value.leaveRoom()
      addLog('发送离开房间消息', 'info')
      ElMessage.info('离开房间消息已发送')
    }
  } catch (error: any) {
    addLog(`离开房间失败: ${error.message}`, 'error')
    ElMessage.error(`离开房间失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  stopTest()
})
</script>

<style lang="scss" scoped>
.improved-realtime-stream-test {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
  
  .test-header {
    text-align: center;
    margin-bottom: 30px;
    
    h1 {
      color: #1f2937;
      margin-bottom: 8px;
    }
    
    p {
      color: #6b7280;
    }
  }
  
  .test-content {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
    
    .config-panel {
      grid-column: 1 / 3;
    }
    
    .video-panel {
      .video-container {
        height: 300px;
        background: #000;
        border-radius: 8px;
        overflow: hidden;
        display: flex;
        align-items: center;
        justify-content: center;
        
        .preview-video {
          width: 100%;
          height: 100%;
          object-fit: cover;
        }
        
        .no-preview {
          text-align: center;
          color: #9ca3af;
          
          .preview-icon {
            font-size: 48px;
            margin-bottom: 16px;
          }
        }
      }
    }
    
    .status-panel {
      .status-info {
        .el-tag {
          margin-bottom: 16px;
        }
        
        .status-details {
          p {
            margin: 8px 0;
            font-size: 14px;
            
            strong {
              color: #374151;
            }
          }
        }
      }
    }
    
    .log-panel {
      grid-column: 1 / 3;
      
      .log-container {
        max-height: 300px;
        overflow-y: auto;
        background: #1f2937;
        border-radius: 4px;
        padding: 12px;
        
        .log-item {
          margin-bottom: 4px;
          font-family: monospace;
          font-size: 12px;
          color: #e5e7eb;
          
          &.success {
            color: #4ade80;
          }
          
          &.error {
            color: #f87171;
          }
          
          &.warn {
            color: #fbbf24;
          }
          
          .log-time {
            color: #9ca3af;
            margin-right: 8px;
          }
        }
      }
    }
  }
}

@media (max-width: 768px) {
  .improved-realtime-stream-test {
    .test-content {
      grid-template-columns: 1fr;
      
      .config-panel,
      .log-panel {
        grid-column: 1;
      }
    }
  }
}
</style>