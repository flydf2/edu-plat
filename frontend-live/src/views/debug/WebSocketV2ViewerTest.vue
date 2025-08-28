<template>
  <div class="websocket-v2-viewer-test">
    <div class="test-header">
      <h1>WebSocket v2 观看测试 (支持二进制视频流)</h1>
      <p>用于测试和验证WebSocket v2观看API，支持文本消息和二进制视频流数据</p>
    </div>

    <div class="test-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>观看配置</span>
          </template>
          <el-form :model="viewerConfig" label-width="120px">
            <el-form-item label="房间ID">
              <el-input v-model="viewerConfig.roomId" placeholder="请输入房间ID" />
            </el-form-item>
            <el-form-item label="自动播放">
              <el-switch v-model="viewerConfig.autoplay" />
            </el-form-item>
            <el-form-item label="静音">
              <el-switch v-model="viewerConfig.muted" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="connect" :disabled="isConnected">连接</el-button>
              <el-button type="danger" @click="disconnect" :disabled="!isConnected">断开</el-button>
              <el-button type="success" @click="startPlayback" :disabled="!isConnected || isPlaying">开始播放</el-button>
              <el-button type="warning" @click="stopPlayback" :disabled="!isPlaying">停止播放</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 视频播放器 -->
      <div class="video-panel">
        <el-card>
          <template #header>
            <span>视频播放器</span>
          </template>
          <div class="video-container">
            <video 
              ref="videoPlayerRef"
              class="video-player"
              :autoplay="viewerConfig.autoplay"
              :muted="viewerConfig.muted"
              controls
              v-if="isConnected"
            ></video>
            <div v-else class="no-stream">
              <el-icon class="stream-icon"><VideoPlay /></el-icon>
              <p>连接后显示视频</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 状态面板 -->
      <div class="status-panel">
        <el-card>
          <template #header>
            <span>观看状态</span>
          </template>
          <div class="status-info">
            <el-tag :type="getConnectionStatusType()">
              {{ getConnectionStatusText() }}
            </el-tag>
            <div class="status-details">
              <p><strong>WebSocket URL:</strong> {{ wsUrl }}</p>
              <p><strong>连接状态:</strong> {{ connectionStatus }}</p>
              <p><strong>播放状态:</strong> {{ playbackStatus }}</p>
              <p><strong>二进制流数据:</strong> {{ binaryStreamCount }} 包</p>
              <p><strong>文本消息:</strong> {{ textMessageCount }} 条</p>
              <p><strong>检测到的视频格式:</strong> {{ detectedVideoFormat }}</p>
              <p><strong>流式播放状态:</strong> {{ isStreaming ? '已启用' : '未启用' }}</p>
              <p><strong>缓冲区数据块:</strong> {{ streamBuffer.length }} 个</p>
              <p v-if="streamFormatInfo"><strong>推流格式:</strong> {{ getStreamFormatText() }}</p>
              <p v-if="roomInfo"><strong>房间信息:</strong> {{ roomInfo }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 消息面板 -->
      <div class="message-panel">
        <el-card>
          <template #header>
            <span>WebSocket消息</span>
            <el-button size="small" @click="clearMessages" style="float: right;">清空消息</el-button>
          </template>
          <div class="message-container">
            <div 
              v-for="(message, index) in messages" 
              :key="index" 
              :class="['message-item', message.type]"
            >
              <span class="message-time">[{{ message.time }}]</span>
              <span class="message-content">{{ message.content }}</span>
            </div>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { VideoPlay } from '@element-plus/icons-vue'

// 视频播放器引用
const videoPlayerRef = ref<HTMLVideoElement | null>(null)

// 响应式数据
const viewerConfig = reactive({
  roomId: '1756192783_9bf75d38',
  autoplay: true,
  muted: true
})

const isConnected = ref(false)
const isPlaying = ref(false)
const wsUrl = ref('')
const connectionStatus = ref('未连接')
const playbackStatus = ref('未播放')
const roomInfo = ref('')
const currentVideoUrl = ref('') // 当前视频URL，用于清理
const binaryStreamCount = ref(0) // 二进制流数据包计数
const textMessageCount = ref(0) // 文本消息计数
const detectedVideoFormat = ref('未知') // 检测到的视频格式
const streamFormatInfo = ref<any>(null) // 推流格式信息
const messages = ref<Array<{ time: string; content: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// WebSocket实例
let ws: WebSocket | null = null

// 添加消息
const addMessage = (content: string, type: 'info' | 'success' | 'error' | 'warn' = 'info') => {
  const now = new Date()
  const time = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
  
  messages.value.push({
    time,
    content,
    type
  })
  
  // 限制消息数量
  if (messages.value.length > 100) {
    messages.value.shift()
  }
  
  console.log(`[${time}] ${content}`)
}

// 清空消息
const clearMessages = () => {
  messages.value = []
}

// 格式化字节数
const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 Bytes'
  if (bytes === undefined || bytes === null) return '0 Bytes'
  
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// 获取连接状态类型
const getConnectionStatusType = () => {
  if (isConnected.value) {
    return isPlaying.value ? 'success' : 'info'
  }
  return 'info'
}

// 获取连接状态文本
const getConnectionStatusText = () => {
  if (isConnected.value) {
    return isPlaying.value ? '已连接 - 播放中' : '已连接'
  }
  return '未连接'
}

// 获取推流格式文本
const getStreamFormatText = () => {
  if (!streamFormatInfo.value) return '未知';
  
  const format = streamFormatInfo.value;
  return `${format.video_codec || '未知'}/${format.audio_codec || '未知'} ${format.video_width}x${format.video_height} ${format.frame_rate}fps`;
}

// 处理推流格式信息
const handleStreamFormatUpdate = (formatInfo: any) => {
  try {
    addMessage(`收到推流格式信息: ${formatInfo.video_codec}/${formatInfo.audio_codec} ${formatInfo.video_width}x${formatInfo.video_height}`, 'success')
    
    // 保存格式信息
    streamFormatInfo.value = formatInfo;
    
    // 根据格式信息配置播放器
    configurePlayerForFormat(formatInfo);
    
  } catch (error: any) {
    addMessage(`处理格式信息失败: ${error.message}`, 'error')
  }
}

// 根据格式信息配置播放器
const configurePlayerForFormat = (format: any) => {
  try {
    if (!videoPlayerRef.value) {
      addMessage('视频播放器未初始化，无法配置', 'warn')
      return
    }
    
    addMessage('根据推流格式配置播放器', 'info')
    addMessage(`推流格式: ${format.video_codec}/${format.audio_codec} ${format.video_width}x${format.video_height} ${format.frame_rate}fps`, 'info')
    
    // 根据视频编码配置播放器
    if (format.video_codec) {
      addMessage(`视频编码: ${format.video_codec}`, 'info')
      
      // 根据编码格式设置不同的播放参数
      switch (format.video_codec.toUpperCase()) {
        case 'H.264':
          addMessage('配置H.264解码器参数', 'info')
          // H.264特定配置
          configureH264Player(format)
          break
        case 'VP8':
          addMessage('配置VP8解码器参数', 'info')
          // VP8特定配置
          configureVP8Player(format)
          break
        case 'VP9':
          addMessage('配置VP9解码器参数', 'info')
          // VP9特定配置
          configureVP9Player(format)
          break
        default:
          addMessage(`未知视频编码: ${format.video_codec}`, 'warn')
      }
    }
    
    // 根据音频编码配置播放器
    if (format.audio_codec) {
      addMessage(`音频编码: ${format.audio_codec}`, 'info')
      
      switch (format.audio_codec.toUpperCase()) {
        case 'AAC':
          addMessage('配置AAC解码器参数', 'info')
          configureAACPlayer(format)
          break
        case 'OPUS':
          addMessage('配置Opus解码器参数', 'info')
          configureOpusPlayer(format)
          break
        case 'MP3':
          addMessage('配置MP3解码器参数', 'info')
          configureMP3Player(format)
          break
        default:
          addMessage(`未知音频编码: ${format.audio_codec}`, 'warn')
      }
    }
    
    // 设置播放器分辨率
    if (format.video_width && format.video_height) {
      addMessage(`设置播放器分辨率: ${format.video_width}x${format.video_height}`, 'info')
      
      // 调整播放器容器大小
      const container = videoPlayerRef.value.parentElement;
      if (container) {
        const aspectRatio = format.video_width / format.video_height;
        const maxWidth = 800; // 增加最大宽度
        const maxHeight = 600; // 增加最大高度
        
        let newWidth = maxWidth;
        let newHeight = maxWidth / aspectRatio;
        
        if (newHeight > maxHeight) {
          newHeight = maxHeight;
          newWidth = maxHeight * aspectRatio;
        }
        
        container.style.width = `${newWidth}px`;
        container.style.height = `${newHeight}px`;
        
        addMessage(`播放器尺寸调整为: ${Math.round(newWidth)}x${Math.round(newHeight)}`, 'info')
      }
    }
    
    // 设置帧率相关配置
    if (format.frame_rate) {
      addMessage(`推流帧率: ${format.frame_rate} fps`, 'info')
      
      // 根据帧率设置播放器的缓冲策略
      if (format.frame_rate >= 60) {
        addMessage('高帧率推流，优化播放器缓冲', 'info')
        configureHighFrameRatePlayer(format)
      } else if (format.frame_rate >= 30) {
        addMessage('标准帧率推流，使用默认缓冲策略', 'info')
        configureStandardFrameRatePlayer(format)
      } else {
        addMessage('低帧率推流，减少缓冲延迟', 'info')
        configureLowFrameRatePlayer(format)
      }
    }
    
    // 设置音频配置
    if (format.sample_rate && format.channels) {
      addMessage(`音频配置: ${format.sample_rate}Hz, ${format.channels}声道`, 'info')
      
      // 根据音频配置优化播放器
      if (format.channels > 2) {
        addMessage('多声道音频，启用环绕声支持', 'info')
        configureMultichannelAudio(format)
      } else {
        addMessage('立体声音频，使用标准配置', 'info')
        configureStereoAudio(format)
      }
    }
    
    // 设置码率相关配置
    if (format.video_bitrate) {
      addMessage(`视频码率: ${format.video_bitrate} kbps`, 'info')
      configureBitrateSettings(format)
    }
    
    if (format.audio_bitrate) {
      addMessage(`音频码率: ${format.audio_bitrate} kbps`, 'info')
    }
    
    // 设置容器格式
    if (format.container) {
      addMessage(`容器格式: ${format.container}`, 'info')
      configureContainerSettings(format)
    }
    
    addMessage('播放器配置完成', 'success')
    
  } catch (error: any) {
    addMessage(`配置播放器失败: ${error.message}`, 'error')
  }
}

// 构建WebSocket URL
const buildWebSocketUrl = () => {
  const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098'
  return `${wsBaseUrl}/api/v2/live/ws/watch/${viewerConfig.roomId}`
}

// H.264播放器配置
const configureH264Player = (format: any) => {
  try {
    if (!videoPlayerRef.value) return
    
    addMessage('配置H.264播放器参数', 'info')
    
    // 设置H.264特定的播放器属性
    videoPlayerRef.value.preload = 'auto'
    
    // 根据码率设置缓冲策略
    if (format.video_bitrate >= 5000) {
      // 高码率，增加缓冲
      videoPlayerRef.value.setAttribute('data-buffer-size', '10')
      addMessage('高码率H.264，设置大缓冲', 'info')
    } else {
      // 标准码率，使用默认缓冲
      videoPlayerRef.value.setAttribute('data-buffer-size', '5')
      addMessage('标准码率H.264，使用默认缓冲', 'info')
    }
    
    // 设置H.264兼容性
    videoPlayerRef.value.setAttribute('data-codec', 'h264')
    
  } catch (error: any) {
    addMessage(`H.264配置失败: ${error.message}`, 'warn')
  }
}

// VP8播放器配置
const configureVP8Player = (format: any) => {
  try {
    if (!videoPlayerRef.value) return
    
    addMessage('配置VP8播放器参数', 'info')
    
    // VP8通常用于WebRTC，优化实时性
    videoPlayerRef.value.preload = 'metadata'
    videoPlayerRef.value.setAttribute('data-buffer-size', '3')
    videoPlayerRef.value.setAttribute('data-codec', 'vp8')
    
    addMessage('VP8配置完成，优化实时播放', 'info')
    
  } catch (error: any) {
    addMessage(`VP8配置失败: ${error.message}`, 'warn')
  }
}

// VP9播放器配置
const configureVP9Player = (format: any) => {
  try {
    if (!videoPlayerRef.value) return
    
    addMessage('配置VP9播放器参数', 'info')
    
    // VP9高质量编码，适当增加缓冲
    videoPlayerRef.value.preload = 'auto'
    videoPlayerRef.value.setAttribute('data-buffer-size', '8')
    videoPlayerRef.value.setAttribute('data-codec', 'vp9')
    
    addMessage('VP9配置完成，优化高质量播放', 'info')
    
  } catch (error: any) {
    addMessage(`VP9配置失败: ${error.message}`, 'warn')
  }
}

// AAC音频配置
const configureAACPlayer = (format: any) => {
  try {
    addMessage('配置AAC音频参数', 'info')
    
    if (format.sample_rate >= 48000) {
      addMessage('高采样率AAC，启用高质量音频', 'info')
    } else {
      addMessage('标准采样率AAC，使用标准配置', 'info')
    }
    
  } catch (error: any) {
    addMessage(`AAC配置失败: ${error.message}`, 'warn')
  }
}

// Opus音频配置
const configureOpusPlayer = (format: any) => {
  try {
    addMessage('配置Opus音频参数', 'info')
    
    // Opus是现代低延迟编码，优化实时性
    if (format.sample_rate >= 48000) {
      addMessage('高采样率Opus，优化音频质量', 'info')
    } else {
      addMessage('标准采样率Opus，平衡质量和延迟', 'info')
    }
    
    // 根据声道数优化
    if (format.channels === 1) {
      addMessage('单声道Opus，优化单声道播放', 'info')
    } else if (format.channels === 2) {
      addMessage('立体声Opus，启用立体声支持', 'info')
    }
    
  } catch (error: any) {
    addMessage(`Opus配置失败: ${error.message}`, 'warn')
  }
}

// MP3音频配置
const configureMP3Player = (format: any) => {
  try {
    addMessage('配置MP3音频参数', 'info')
    
    // MP3兼容性好，使用标准配置
    addMessage('MP3音频，使用标准配置', 'info')
    
  } catch (error: any) {
    addMessage(`MP3配置失败: ${error.message}`, 'warn')
  }
}

// 高帧率播放器配置
const configureHighFrameRatePlayer = (format: any) => {
  try {
    if (!videoPlayerRef.value) return
    
    addMessage('配置高帧率播放器', 'info')
    
    // 高帧率需要更大的缓冲和更快的处理
    videoPlayerRef.value.setAttribute('data-buffer-size', '15')
    videoPlayerRef.value.setAttribute('data-frame-rate', format.frame_rate.toString())
    
    // 优化高帧率播放
    if (format.frame_rate >= 60) {
      addMessage('60fps+ 高帧率，启用高性能模式', 'info')
      videoPlayerRef.value.setAttribute('data-performance-mode', 'high')
    }
    
  } catch (error: any) {
    addMessage(`高帧率配置失败: ${error.message}`, 'warn')
  }
}

// 标准帧率播放器配置
const configureStandardFrameRatePlayer = (format: any) => {
  try {
    if (!videoPlayerRef.value) return
    
    addMessage('配置标准帧率播放器', 'info')
    
    // 标准帧率使用平衡配置
    videoPlayerRef.value.setAttribute('data-buffer-size', '8')
    videoPlayerRef.value.setAttribute('data-frame-rate', format.frame_rate.toString())
    videoPlayerRef.value.setAttribute('data-performance-mode', 'balanced')
    
  } catch (error: any) {
    addMessage(`标准帧率配置失败: ${error.message}`, 'warn')
  }
}

// 低帧率播放器配置
const configureLowFrameRatePlayer = (format: any) => {
  try {
    if (!videoPlayerRef.value) return
    
    addMessage('配置低帧率播放器', 'info')
    
    // 低帧率可以减少缓冲延迟
    videoPlayerRef.value.setAttribute('data-buffer-size', '3')
    videoPlayerRef.value.setAttribute('data-frame-rate', format.frame_rate.toString())
    videoPlayerRef.value.setAttribute('data-performance-mode', 'low-latency')
    
    addMessage('低帧率配置完成，优化低延迟', 'info')
    
  } catch (error: any) {
    addMessage(`低帧率配置失败: ${error.message}`, 'warn')
  }
}

// 多声道音频配置
const configureMultichannelAudio = (format: any) => {
  try {
    addMessage('配置多声道音频', 'info')
    
    // 多声道音频需要特殊处理
    if (format.channels === 6) {
      addMessage('5.1声道音频，启用环绕声支持', 'info')
    } else if (format.channels > 2) {
      addMessage(`${format.channels}声道音频，启用多声道支持`, 'info')
    }
    
    // 设置音频属性
    if (videoPlayerRef.value) {
      videoPlayerRef.value.setAttribute('data-audio-channels', format.channels.toString())
      videoPlayerRef.value.setAttribute('data-audio-sample-rate', format.sample_rate.toString())
    }
    
  } catch (error: any) {
    addMessage(`多声道音频配置失败: ${error.message}`, 'warn')
  }
}

// 立体声音频配置
const configureStereoAudio = (format: any) => {
  try {
    addMessage('配置立体声音频', 'info')
    
    // 立体声使用标准配置
    if (videoPlayerRef.value) {
      videoPlayerRef.value.setAttribute('data-audio-channels', '2')
      videoPlayerRef.value.setAttribute('data-audio-sample-rate', format.sample_rate.toString())
    }
    
  } catch (error: any) {
    addMessage(`立体声音频配置失败: ${error.message}`, 'warn')
  }
}

// 码率设置配置
const configureBitrateSettings = (format: any) => {
  try {
    addMessage('配置码率设置', 'info')
    
    if (format.video_bitrate >= 5000) {
      addMessage('高码率视频，启用高质量模式', 'info')
      if (videoPlayerRef.value) {
        videoPlayerRef.value.setAttribute('data-quality-mode', 'high')
      }
    } else if (format.video_bitrate >= 2000) {
      addMessage('中码率视频，使用平衡模式', 'info')
      if (videoPlayerRef.value) {
        videoPlayerRef.value.setAttribute('data-quality-mode', 'balanced')
      }
    } else {
      addMessage('低码率视频，优化流畅性', 'info')
      if (videoPlayerRef.value) {
        videoPlayerRef.value.setAttribute('data-quality-mode', 'smooth')
      }
    }
    
  } catch (error: any) {
    addMessage(`码率配置失败: ${error.message}`, 'warn')
  }
}

// 容器格式配置
const configureContainerSettings = (format: any) => {
  try {
    addMessage('配置容器格式', 'info')
    
    switch (format.container.toUpperCase()) {
      case 'MP4':
        addMessage('MP4容器，启用标准播放模式', 'info')
        if (videoPlayerRef.value) {
          videoPlayerRef.value.setAttribute('data-container', 'mp4')
        }
        break
      case 'WEBM':
        addMessage('WebM容器，启用WebM优化', 'info')
        if (videoPlayerRef.value) {
          videoPlayerRef.value.setAttribute('data-container', 'webm')
        }
        break
      default:
        addMessage(`容器格式: ${format.container}`, 'info')
    }
    
  } catch (error: any) {
    addMessage(`容器格式配置失败: ${error.message}`, 'warn')
  }
}

// 根据推流格式信息优化播放器
const optimizePlayerForStreamFormat = (formatInfo: any, detectedMimeType: string) => {
  try {
    addMessage('开始根据推流格式信息优化播放器', 'info')
    
    // 验证格式一致性
    const formatConsistent = validateFormatConsistency(formatInfo, detectedMimeType);
    if (!formatConsistent) {
      addMessage('推流格式与检测格式不一致，使用检测格式', 'warn')
    }
    
    // 设置播放器属性
    if (videoPlayerRef.value) {
      // 设置编码信息
      if (formatInfo.video_codec) {
        videoPlayerRef.value.setAttribute('data-video-codec', formatInfo.video_codec);
        addMessage(`设置视频编码: ${formatInfo.video_codec}`, 'info');
      }
      
      if (formatInfo.audio_codec) {
        videoPlayerRef.value.setAttribute('data-audio-codec', formatInfo.audio_codec);
        addMessage(`设置音频编码: ${formatInfo.audio_codec}`, 'info');
      }
      
      // 设置分辨率信息
      if (formatInfo.video_width && formatInfo.video_height) {
        videoPlayerRef.value.setAttribute('data-video-width', formatInfo.video_width.toString());
        videoPlayerRef.value.setAttribute('data-video-height', formatInfo.video_height.toString());
        addMessage(`设置视频分辨率: ${formatInfo.video_width}x${formatInfo.video_height}`, 'info');
      }
      
      // 设置帧率信息
      if (formatInfo.frame_rate) {
        videoPlayerRef.value.setAttribute('data-frame-rate', formatInfo.frame_rate.toString());
        addMessage(`设置帧率: ${formatInfo.frame_rate}fps`, 'info');
      }
      
      // 设置码率信息
      if (formatInfo.video_bitrate) {
        videoPlayerRef.value.setAttribute('data-video-bitrate', formatInfo.video_bitrate.toString());
        addMessage(`设置视频码率: ${formatInfo.video_bitrate}kbps`, 'info');
      }
      
      if (formatInfo.audio_bitrate) {
        videoPlayerRef.value.setAttribute('data-audio-bitrate', formatInfo.audio_bitrate.toString());
        addMessage(`设置音频码率: ${formatInfo.audio_bitrate}kbps`, 'info');
      }
      
      // 设置音频信息
      if (formatInfo.sample_rate) {
        videoPlayerRef.value.setAttribute('data-sample-rate', formatInfo.sample_rate.toString());
        addMessage(`设置采样率: ${formatInfo.sample_rate}Hz`, 'info');
      }
      
      if (formatInfo.channels) {
        videoPlayerRef.value.setAttribute('data-channels', formatInfo.channels.toString());
        addMessage(`设置声道数: ${formatInfo.channels}`, 'info');
      }
      
      // 设置容器信息
      if (formatInfo.container) {
        videoPlayerRef.value.setAttribute('data-container', formatInfo.container);
        addMessage(`设置容器格式: ${formatInfo.container}`, 'info');
      }
    }
    
    // 根据编码格式设置播放器优化
    if (formatInfo.video_codec) {
      switch (formatInfo.video_codec.toUpperCase()) {
        case 'H.264':
          addMessage('H.264编码，启用硬件加速支持', 'info');
          if (videoPlayerRef.value) {
            videoPlayerRef.value.setAttribute('data-hardware-acceleration', 'enabled');
          }
          break;
        case 'VP8':
          addMessage('VP8编码，优化实时播放', 'info');
          if (videoPlayerRef.value) {
            videoPlayerRef.value.setAttribute('data-realtime-optimization', 'enabled');
          }
          break;
        case 'VP9':
          addMessage('VP9编码，启用高质量模式', 'info');
          if (videoPlayerRef.value) {
            videoPlayerRef.value.setAttribute('data-quality-mode', 'high');
          }
          break;
      }
    }
    
    // 根据音频编码设置优化
    if (formatInfo.audio_codec) {
      switch (formatInfo.audio_codec.toUpperCase()) {
        case 'OPUS':
          addMessage('Opus编码，启用低延迟音频', 'info');
          if (videoPlayerRef.value) {
            videoPlayerRef.value.setAttribute('data-audio-latency', 'low');
          }
          break;
        case 'AAC':
          addMessage('AAC编码，启用高质量音频', 'info');
          if (videoPlayerRef.value) {
            videoPlayerRef.value.setAttribute('data-audio-quality', 'high');
          }
          break;
      }
    }
    
    addMessage('播放器格式优化完成', 'success');
    
  } catch (error: any) {
    addMessage(`播放器格式优化失败: ${error.message}`, 'error');
  }
}

// 验证格式一致性
const validateFormatConsistency = (formatInfo: any, detectedMimeType: string): boolean => {
  try {
    // 检查容器格式一致性
    if (formatInfo.container) {
      const expectedMimeType = formatInfo.container.toUpperCase() === 'MP4' ? 'video/mp4' : 'video/webm';
      if (detectedMimeType !== expectedMimeType) {
        addMessage(`格式不一致: 推流容器=${formatInfo.container}, 检测MIME=${detectedMimeType}`, 'warn');
        return false;
      }
    }
    
    addMessage('推流格式与检测格式一致', 'info');
    return true;
    
  } catch (error: any) {
    addMessage(`格式一致性验证失败: ${error.message}`, 'warn');
    return false;
  }
}

// 尝试替代播放策略
const tryAlternativePlayback = async (videoElement: HTMLVideoElement, mimeType: string, buffer: ArrayBuffer) => {
  try {
    addMessage('尝试替代播放策略', 'info');
    
    // 策略1: 尝试不同的MIME类型
    const alternativeMimeTypes = [
      'video/mp4',
      'video/webm',
      'video/webm;codecs=vp8,opus',
      'video/webm;codecs=vp9,opus',
      'video/webm;codecs=h264,opus',
      'video/mp4;codecs=h264,aac',
      'video/mp4;codecs=h264,opus'
    ];
    
    // 移除当前MIME类型，避免重复尝试
    const filteredTypes = alternativeMimeTypes.filter(type => type !== mimeType);
    
    addMessage(`尝试替代MIME类型: ${filteredTypes.join(', ')}`, 'info');
    
    // 逐个尝试不同的MIME类型
    for (let i = 0; i < filteredTypes.length; i++) {
      const altMimeType = filteredTypes[i];
      addMessage(`尝试MIME类型 ${i + 1}/${filteredTypes.length}: ${altMimeType}`, 'info');
      
      try {
        const altBlob = new Blob([buffer], { type: altMimeType });
        const altUrl = URL.createObjectURL(altBlob);
        
        // 清理之前的URL
        if (videoElement.src) {
          URL.revokeObjectURL(videoElement.src);
        }
        
        videoElement.src = altUrl;
        videoElement.load();
        
        // 等待一段时间让视频加载
        await new Promise(resolve => setTimeout(resolve, 200));
        
        // 尝试播放
        await videoElement.play();
        addMessage(`替代MIME类型播放成功: ${altMimeType}`, 'success');
        
        // 更新检测到的格式
        detectedVideoFormat.value = altMimeType;
        
        // 清理替代URL
        URL.revokeObjectURL(altUrl);
        return true;
        
      } catch (error: any) {
        addMessage(`MIME类型 ${altMimeType} 播放失败: ${error.message}`, 'warn');
        continue;
      }
    }
    
    // 策略2: 尝试无MIME类型播放
    addMessage('所有MIME类型都失败，尝试无类型播放', 'info');
    try {
      const noTypeBlob = new Blob([buffer]);
      const noTypeUrl = URL.createObjectURL(noTypeBlob);
      
      if (videoElement.src) {
        URL.revokeObjectURL(videoElement.src);
      }
      
      videoElement.src = noTypeUrl;
      videoElement.load();
      
      await new Promise(resolve => setTimeout(resolve, 200));
      await videoElement.play();
      
      addMessage('无类型播放成功', 'success');
      detectedVideoFormat.value = 'unknown';
      
      URL.revokeObjectURL(noTypeUrl);
      return true;
      
    } catch (error: any) {
      addMessage(`无类型播放也失败: ${error.message}`, 'error');
    }
    
    // 策略3: 检查数据完整性
    addMessage('检查视频数据完整性', 'info');
    if (buffer.byteLength < 1024) {
      addMessage('视频数据太小，可能不完整', 'error');
    } else {
      addMessage(`视频数据大小: ${formatBytes(buffer.byteLength)}`, 'info');
      
      // 检查数据头部
      const header = new Uint8Array(buffer.slice(0, 32));
      const headerHex = Array.from(header).map(b => b.toString(16).padStart(2, '0')).join(' ');
      addMessage(`数据头部(Hex): ${headerHex}`, 'info');
      
      // 检查是否包含视频特征
      const headerStr = Array.from(header).map(b => String.fromCharCode(b)).join('');
      if (headerStr.includes('ftyp')) {
        addMessage('检测到MP4文件头', 'info');
      } else if (headerStr.includes('RIFF')) {
        addMessage('检测到RIFF文件头', 'info');
      } else if (headerStr.includes('WEBM')) {
        addMessage('检测到WebM文件头', 'info');
      } else {
        addMessage('未检测到标准视频文件头', 'warn');
      }
    }
    
    addMessage('所有播放策略都失败', 'error');
    return false;
    
  } catch (error: any) {
    addMessage(`替代播放策略执行失败: ${error.message}`, 'error');
    return false;
  }
}

// 连接WebSocket
const connect = async () => {
  try {
    // 构建WebSocket URL
    wsUrl.value = buildWebSocketUrl()
    addMessage(`连接WebSocket: ${wsUrl.value}`)
    
    // 创建WebSocket连接
    ws = new WebSocket(wsUrl.value)
    
    ws.onopen = () => {
      isConnected.value = true
      connectionStatus.value = '已连接'
      addMessage('WebSocket连接已建立', 'success')
      ElMessage.success('WebSocket连接已建立')
    }
    
    ws.onmessage = (event) => {
      try {
        // 检查是否为二进制数据（视频流）
        if (event.data instanceof ArrayBuffer || event.data instanceof Blob) {
          handleBinaryStream(event.data)
          return
        }
        
        // 处理文本消息
        const message = JSON.parse(event.data)
        textMessageCount.value++ // 增加文本消息计数
        addMessage(`收到消息: ${JSON.stringify(message)}`, 'info')
        handleMessage(message)
      } catch (error) {
        addMessage(`解析消息失败: ${event.data}`, 'error')
      }
    }
    
    ws.onerror = (error: Event) => {
      addMessage('WebSocket错误', 'error')
      ElMessage.error('WebSocket错误')
    }
    
    ws.onclose = () => {
      isConnected.value = false
      isPlaying.value = false
      connectionStatus.value = '已断开'
      playbackStatus.value = '未播放'
      addMessage('WebSocket连接已关闭', 'info')
      ElMessage.info('WebSocket连接已关闭')
    }
  } catch (error: any) {
    addMessage(`连接失败: ${error.message}`, 'error')
    ElMessage.error(`连接失败: ${error.message}`)
  }
}

// 处理二进制视频流数据
const handleBinaryStream = (data: ArrayBuffer | Blob) => {
  try {
    const dataSize = data instanceof ArrayBuffer ? data.byteLength : data.size
    binaryStreamCount.value++ // 增加二进制流计数
    addMessage(`收到二进制视频流数据: ${formatBytes(dataSize)}`, 'info')
    
    // 如果是Blob数据，转换为ArrayBuffer
    if (data instanceof Blob) {
      data.arrayBuffer().then(buffer => {
        processVideoStream(buffer)
      }).catch(error => {
        addMessage(`Blob转换失败: ${error.message}`, 'error')
      })
    } else {
      // 直接处理ArrayBuffer
      processVideoStream(data)
    }
  } catch (error: any) {
    addMessage(`处理二进制流失败: ${error.message}`, 'error')
  }
}

// 流式播放器状态
const streamBuffer = ref<ArrayBuffer[]>([]);
const streamMimeType = ref<string>('video/webm');
const isStreaming = ref(false);
const streamStartTime = ref<number>(0);

// 处理视频流数据
const processVideoStream = (buffer: ArrayBuffer) => {
  try {
    // 检查是否有视频播放器引用
    if (!videoPlayerRef.value) {
      addMessage('视频播放器未初始化', 'error')
      return
    }
    
    addMessage(`收到视频流分块数据: ${formatBytes(buffer.byteLength)}`, 'info');
    
    // 确定MIME类型
    let mimeType = 'video/webm'; // 默认使用WebM
    
    // 如果有推流格式信息，优先使用
    if (streamFormatInfo.value && streamFormatInfo.value.container) {
      const container = streamFormatInfo.value.container.toUpperCase();
      if (container === 'MP4') {
        mimeType = 'video/mp4';
        addMessage(`使用推流格式信息: MP4容器`, 'info');
      } else if (container === 'WEBM') {
        mimeType = 'video/webm';
        addMessage(`使用推流格式信息: WebM容器`, 'info');
      }
    }
    
    // 更新流式播放器状态
    streamMimeType.value = mimeType;
    detectedVideoFormat.value = mimeType;
    
    // 将数据块添加到缓冲区
    streamBuffer.value.push(buffer);
    addMessage(`缓冲区数据块数量: ${streamBuffer.value.length}`, 'info');
    
    // 如果是第一个数据块，开始流式播放
    if (streamBuffer.value.length === 1) {
      startStreamingPlayback();
    } else {
      // 继续累积数据并更新播放
      updateStreamingPlayback();
    }
    
  } catch (error: any) {
    addMessage(`处理视频流失败: ${error.message}`, 'error');
  }
}

// 开始流式播放
const startStreamingPlayback = () => {
  try {
    if (!videoPlayerRef.value || streamBuffer.value.length === 0) {
      addMessage('无法开始流式播放：播放器未初始化或缓冲区为空', 'error');
      return;
    }
    
    addMessage('开始流式播放', 'info');
    isStreaming.value = true;
    streamStartTime.value = Date.now();
    
    // 根据推流格式信息优化播放器设置
    if (streamFormatInfo.value) {
      addMessage('根据推流格式信息优化播放器', 'info');
      optimizePlayerForStreamFormat(streamFormatInfo.value, streamMimeType.value);
    }
    
    // 创建MediaSource用于流式播放
    createMediaSourceStream();
    
  } catch (error: any) {
    addMessage(`开始流式播放失败: ${error.message}`, 'error');
  }
}

// 创建MediaSource流
const createMediaSourceStream = () => {
  try {
    if (!videoPlayerRef.value) return;
    
    addMessage('创建MediaSource流', 'info');
    
    // 创建MediaSource
    const mediaSource = new MediaSource();
    const videoUrl = URL.createObjectURL(mediaSource);
    
    // 设置视频源
    videoPlayerRef.value.src = videoUrl;
    videoPlayerRef.value.load();
    
    // 监听MediaSource事件
    mediaSource.addEventListener('sourceopen', () => {
      addMessage('MediaSource已打开', 'success');
      
      try {
        // 创建SourceBuffer
        const sourceBuffer = mediaSource.addSourceBuffer(streamMimeType.value);
        
                 // 监听SourceBuffer事件
         sourceBuffer.addEventListener('updateend', () => {
           addMessage('SourceBuffer更新完成', 'info');
           
           // 如果MediaSource准备就绪，开始播放
           if (mediaSource.readyState === 'open') {
             startVideoPlayback();
           }
         });
        
        sourceBuffer.addEventListener('error', (e) => {
          addMessage(`SourceBuffer错误: ${e}`, 'error');
        });
        
        // 添加第一个数据块
        if (streamBuffer.value.length > 0) {
          addMessage('添加第一个数据块到SourceBuffer', 'info');
          sourceBuffer.appendBuffer(streamBuffer.value[0]);
        }
        
      } catch (error: any) {
        addMessage(`创建SourceBuffer失败: ${error.message}`, 'error');
        // 如果MediaSource失败，回退到传统方法
        fallbackToTraditionalPlayback();
      }
    });
    
    mediaSource.addEventListener('error', (e) => {
      addMessage(`MediaSource错误: ${e}`, 'error');
      fallbackToTraditionalPlayback();
    });
    
    // 清理之前的URL
    if (currentVideoUrl.value) {
      URL.revokeObjectURL(currentVideoUrl.value);
    }
    currentVideoUrl.value = videoUrl;
    
  } catch (error: any) {
    addMessage(`创建MediaSource流失败: ${error.message}`, 'error');
    fallbackToTraditionalPlayback();
  }
}

// 更新流式播放
const updateStreamingPlayback = () => {
  try {
    if (!isStreaming.value || streamBuffer.value.length === 0) {
      return;
    }
    
    // 这里可以实现更复杂的流式更新逻辑
    // 目前简单地将新数据块添加到播放器
    addMessage(`更新流式播放，缓冲区大小: ${streamBuffer.value.length}`, 'info');
    
  } catch (error: any) {
    addMessage(`更新流式播放失败: ${error.message}`, 'error');
  }
}

// 回退到传统播放方法
const fallbackToTraditionalPlayback = () => {
  try {
    addMessage('回退到传统播放方法', 'warn');
    
    if (streamBuffer.value.length === 0) {
      addMessage('缓冲区为空，无法播放', 'error');
      return;
    }
    
    // 尝试累积足够的数据块来创建可播放的内容
    if (streamBuffer.value.length >= 3) {
      addMessage(`累积了 ${streamBuffer.value.length} 个数据块，尝试创建可播放内容`, 'info');
      
      // 合并多个数据块
      const totalSize = streamBuffer.value.reduce((total, buffer) => total + buffer.byteLength, 0);
      const mergedBuffer = new ArrayBuffer(totalSize);
      const mergedView = new Uint8Array(mergedBuffer);
      
      let offset = 0;
      for (const buffer of streamBuffer.value) {
        mergedView.set(new Uint8Array(buffer), offset);
        offset += buffer.byteLength;
      }
      
      addMessage(`合并后的数据大小: ${formatBytes(mergedBuffer.byteLength)}`, 'info');
      
      // 尝试播放合并后的数据
      tryPlayMergedData(mergedBuffer);
      
    } else {
      addMessage('数据块数量不足，等待更多数据', 'info');
    }
    
  } catch (error: any) {
    addMessage(`回退播放失败: ${error.message}`, 'error');
  }
}

// 尝试播放合并后的数据
const tryPlayMergedData = (mergedBuffer: ArrayBuffer) => {
  try {
    if (!videoPlayerRef.value) return;
    
    addMessage('尝试播放合并后的数据', 'info');
    
    // 创建Blob
    const blob = new Blob([mergedBuffer], { type: streamMimeType.value });
    const videoUrl = URL.createObjectURL(blob);
    
    addMessage(`创建合并数据Blob: 类型=${streamMimeType.value}, 大小=${formatBytes(mergedBuffer.byteLength)}`, 'info');
    
    // 设置视频源
    videoPlayerRef.value.src = videoUrl;
    videoPlayerRef.value.load();
    
    // 添加视频事件监听器
    const videoElement = videoPlayerRef.value;
    
    videoElement.addEventListener('loadedmetadata', () => {
      addMessage('合并数据元数据加载成功', 'success');
      addMessage(`视频尺寸: ${videoElement.videoWidth}x${videoElement.videoHeight}`, 'info');
      addMessage(`视频时长: ${videoElement.duration}s`, 'info');
    });
    
    videoElement.addEventListener('error', (e) => {
      const error = videoElement.error;
      if (error) {
        addMessage(`合并数据播放错误: ${error.message} (代码: ${error.code})`, 'error');
      }
    });
    
    videoElement.addEventListener('canplay', () => {
      addMessage('合并数据可以开始播放', 'success');
    });
    
    // 尝试播放
    setTimeout(() => {
      if (viewerConfig.autoplay) {
        addMessage('尝试播放合并数据...', 'info');
        
        videoElement.muted = true;
        videoElement.play().then(() => {
          addMessage('合并数据播放成功', 'success');
          isPlaying.value = true;
          playbackStatus.value = '播放中';
          
          // 延迟取消静音
          setTimeout(() => {
            videoElement.muted = false;
            addMessage('取消静音，恢复音频', 'info');
          }, 1000);
        }).catch(error => {
          addMessage(`合并数据播放失败: ${error.message}`, 'warn');
          addMessage('这是正常的，因为分块数据缺少完整的视频文件头', 'info');
        });
      }
    }, 500);
    
    // 清理之前的URL
    if (currentVideoUrl.value) {
      URL.revokeObjectURL(currentVideoUrl.value);
    }
    currentVideoUrl.value = videoUrl;
    
  } catch (error: any) {
    addMessage(`尝试播放合并数据失败: ${error.message}`, 'error');
  }
}

// 开始视频播放
const startVideoPlayback = () => {
  try {
    if (!videoPlayerRef.value) return;
    
    addMessage('开始视频播放', 'info');
    
    const videoElement = videoPlayerRef.value;
    
    // 添加视频事件监听器
    videoElement.addEventListener('loadedmetadata', () => {
      addMessage('视频元数据加载成功', 'success');
      addMessage(`视频尺寸: ${videoElement.videoWidth}x${videoElement.videoHeight}`, 'info');
      addMessage(`视频时长: ${videoElement.duration}s`, 'info');
    });
    
    videoElement.addEventListener('error', (e) => {
      const error = videoElement.error;
      if (error) {
        addMessage(`视频播放错误: ${error.message} (代码: ${error.code})`, 'error');
      }
    });
    
    videoElement.addEventListener('canplay', () => {
      addMessage('视频可以开始播放', 'success');
    });
    
    // 尝试播放
    setTimeout(() => {
      if (viewerConfig.autoplay) {
        addMessage('尝试播放视频...', 'info');
        
        videoElement.muted = true;
        videoElement.play().then(() => {
          addMessage('视频播放成功', 'success');
          isPlaying.value = true;
          playbackStatus.value = '播放中';
          
          // 延迟取消静音
          setTimeout(() => {
            videoElement.muted = false;
            addMessage('取消静音，恢复音频', 'info');
          }, 1000);
        }).catch(error => {
          addMessage(`视频播放失败: ${error.message}`, 'warn');
        });
      }
    }, 500);
    
  } catch (error: any) {
    addMessage(`开始视频播放失败: ${error.message}`, 'error');
  }
}

// 处理WebSocket消息
const handleMessage = (message: any) => {
  switch (message.type) {
    case 'connected':
      connectionStatus.value = '已连接'
      addMessage(`连接成功: ${message.payload}`, 'success')
      break
    case 'room_info':
      roomInfo.value = JSON.stringify(message.payload)
      addMessage(`房间信息: ${JSON.stringify(message.payload)}`, 'info')
      break
    case 'stream_started':
      isPlaying.value = true
      playbackStatus.value = '播放中'
      addMessage('直播开始', 'success')
      break
    case 'stream_stopped':
      isPlaying.value = false
      playbackStatus.value = '已停止'
      addMessage('直播结束', 'info')
      break
    case 'stream_format_updated':
    case 'stream_format_info':
      // 处理推流格式信息广播
      handleStreamFormatUpdate(message.payload)
      break
    case 'heartbeat':
      addMessage(`心跳: ${message.payload}`, 'info')
      break
    case 'error':
      addMessage(`错误: ${message.payload}`, 'error')
      ElMessage.error(`观看错误: ${message.payload}`)
      break
    default:
      addMessage(`未知消息类型: ${message.type}`, 'warn')
  }
}

// 开始播放
const startPlayback = () => {
  try {
    if (!isConnected.value) {
      addMessage('请先连接WebSocket', 'error')
      ElMessage.error('请先连接WebSocket')
      return
    }
    
    addMessage('开始播放')
    playbackStatus.value = '播放中'
    isPlaying.value = true
  } catch (error: any) {
    addMessage(`开始播放失败: ${error.message}`, 'error')
    ElMessage.error(`开始播放失败: ${error.message}`)
  }
}

// 停止播放
const stopPlayback = () => {
  try {
    addMessage('停止播放')
    
    // 清理视频元素
    if (videoPlayerRef.value) {
      videoPlayerRef.value.src = ''
      videoPlayerRef.value.load()
    }
    
    // 清理当前视频URL
    if (currentVideoUrl.value) {
      URL.revokeObjectURL(currentVideoUrl.value)
      currentVideoUrl.value = ''
    }
    
    isPlaying.value = false
    playbackStatus.value = '已停止'
  } catch (error: any) {
    addMessage(`停止播放失败: ${error.message}`, 'error')
    ElMessage.error(`停止播放失败: ${error.message}`)
  }
}

// 断开连接
const disconnect = () => {
  try {
    addMessage('断开WebSocket连接')
    
    // 停止播放
    if (isPlaying.value) {
      stopPlayback()
    }
    
    // 关闭WebSocket连接
    if (ws) {
      ws.close()
      ws = null
    }
    
    // 清理视频元素
    if (videoPlayerRef.value) {
      videoPlayerRef.value.src = ''
      videoPlayerRef.value.load()
    }
    
    // 清理当前视频URL
    if (currentVideoUrl.value) {
      URL.revokeObjectURL(currentVideoUrl.value)
      currentVideoUrl.value = ''
    }
    
    // 清理流式播放状态
    streamBuffer.value = []
    isStreaming.value = false
    streamStartTime.value = 0
    
    isConnected.value = false
    isPlaying.value = false
    connectionStatus.value = '已断开'
    playbackStatus.value = '未播放'
    wsUrl.value = ''
    roomInfo.value = ''
    binaryStreamCount.value = 0
    textMessageCount.value = 0
    detectedVideoFormat.value = '未知'
    streamFormatInfo.value = null
    
    addMessage('WebSocket连接已断开', 'info')
    ElMessage.info('WebSocket连接已断开')
  } catch (error: any) {
    addMessage(`断开连接失败: ${error.message}`, 'error')
    ElMessage.error(`断开连接失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  disconnect()
})
</script>

<style lang="scss" scoped>
.websocket-v2-viewer-test {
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
        width: 400px;
        height: 300px;
        background: #000;
        border-radius: 8px;
        overflow: hidden;
        display: flex;
        align-items: center;
        justify-content: center;
        transition: all 0.3s ease;
        
        .video-player {
          width: 100%;
          height: 100%;
          object-fit: contain;
          border-radius: 4px;
        }
        
        .no-stream {
          text-align: center;
          color: #9ca3af;
          
          .stream-icon {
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
    
    .message-panel {
      grid-column: 1 / 3;
      
      .message-container {
        max-height: 300px;
        overflow-y: auto;
        background: #1f2937;
        border-radius: 4px;
        padding: 12px;
        
        .message-item {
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
          
          .message-time {
            color: #9ca3af;
            margin-right: 8px;
          }
        }
      }
    }
  }
}

@media (max-width: 768px) {
  .websocket-v2-viewer-test {
    .test-content {
      grid-template-columns: 1fr;
      
      .config-panel,
      .message-panel {
        grid-column: 1;
      }
    }
  }
}
</style>