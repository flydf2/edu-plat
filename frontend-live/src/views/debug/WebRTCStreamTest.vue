<template>
  <div class="webrtc-stream-test">
    <div class="test-header">
      <h1>📡 WebRTC推流测试</h1>
      <p>测试浏览器端到服务器的实时视频流推送功能</p>
    </div>

    <div class="test-content">
      <!-- 控制面板 -->
      <div class="control-panel">
        <el-card>
          <template #header>
            <span>控制面板</span>
          </template>
          <div class="controls">
            <el-form :model="streamSettings" label-width="80px">
              <el-form-item label="房间ID">
                <el-input v-model="roomId" placeholder="请输入房间ID" />
              </el-form-item>
              <el-form-item label="视频质量">
                <el-select v-model="streamSettings.resolution" size="small">
                  <el-option label="720p" value="1280x720" />
                  <el-option label="1080p" value="1920x1080" />
                  <el-option label="480p" value="854x480" />
                </el-select>
              </el-form-item>
              <el-form-item label="帧率">
                <el-select v-model="streamSettings.framerate" size="small">
                  <el-option label="30fps" value="30" />
                  <el-option label="60fps" value="60" />
                </el-select>
              </el-form-item>
              <el-form-item label="音频">
                <el-switch v-model="streamSettings.audio" />
              </el-form-item>
            </el-form>
            
            <div class="action-buttons">
              <el-button 
                type="primary" 
                @click="startStream"
                :loading="loading"
                :disabled="isStreaming"
              >
                开始推流
              </el-button>
              <el-button 
                type="danger" 
                @click="stopStream"
                :disabled="!isStreaming"
              >
                停止推流
              </el-button>
            </div>
          </div>
          
          <div class="status-info">
            <el-alert
              v-if="streamStatus"
              :title="`推流状态: ${streamStatus}`"
              :type="streamStatus === '推流中' ? 'success' : streamStatus === '错误' ? 'error' : 'info'"
              show-icon
            />
            <el-alert
              v-if="error"
              :title="`错误: ${error}`"
              type="error"
              show-icon
              closable
              @close="error = ''"
            />
          </div>
        </el-card>
      </div>

      <!-- 视频预览区域 -->
      <div class="preview-section">
        <el-card>
          <template #header>
            <span>视频预览</span>
          </template>
          <div class="preview-container">
            <video
              ref="videoRef"
              class="preview-video"
              autoplay
              muted
              playsinline
              v-show="isStreaming"
            ></video>
            <div v-show="!isStreaming" class="preview-placeholder">
              <el-icon class="placeholder-icon"><VideoCamera /></el-icon>
              <p>推流开始后将显示视频预览</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 日志信息 -->
      <div class="log-section">
        <el-card>
          <template #header>
            <span>推流日志</span>
          </template>
          <div class="log-container">
            <div 
              v-for="(log, index) in logs" 
              :key="index" 
              :class="['log-entry', log.type]"
            >
              <span class="timestamp">[{{ log.timestamp }}]</span>
              <span class="message">{{ log.message }}</span>
            </div>
          </div>
          <div class="log-actions">
            <el-button @click="clearLogs" size="small">清空日志</el-button>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { VideoCamera } from '@element-plus/icons-vue'
import { WebRTCStreamer } from '@/utils/webrtcStreamer'

// 响应式数据
const videoRef = ref<HTMLVideoElement | null>(null)
const roomId = ref('')
const isStreaming = ref(false)
const loading = ref(false)
const streamStatus = ref('')
const error = ref('')
const logs = ref<Array<{timestamp: string, type: string, message: string}>>([])

// 推流设置
const streamSettings = ref({
  resolution: '1280x720',
  framerate: '30',
  audio: true
})

// WebRTC推流器实例
let webrtcStreamer: WebRTCStreamer | null = null

// 添加日志
const addLog = (type: string, message: string) => {
  const now = new Date()
  const timestamp = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
  
  logs.value.unshift({
    timestamp,
    type,
    message
  })
  
  // 限制日志数量
  if (logs.value.length > 100) {
    logs.value = logs.value.slice(0, 100)
  }
}

// 清空日志
const clearLogs = () => {
  logs.value = []
}

// 开始推流
const startStream = async () => {
  try {
    if (!roomId.value) {
      ElMessage.error('请输入房间ID')
      return
    }
    
    loading.value = true
    error.value = ''
    streamStatus.value = '连接中'
    addLog('info', `开始推流到房间: ${roomId.value}`)
    
    // 创建WebRTC推流器实例
    webrtcStreamer = new WebRTCStreamer(roomId.value, (streaming) => {
      isStreaming.value = streaming
      streamStatus.value = streaming ? '推流中' : '已停止'
      addLog(streaming ? 'success' : 'info', streaming ? '推流已开始' : '推流已停止')
    })
    
    // 获取媒体流约束
    const [width, height] = streamSettings.value.resolution.split('x').map(Number)
    const constraints = {
      video: {
        width: { ideal: width },
        height: { ideal: height },
        frameRate: { ideal: parseInt(streamSettings.value.framerate) }
      },
      audio: streamSettings.value.audio
    }
    
    // 启动推流
    const success = await webrtcStreamer.startStreaming(constraints)
    
    if (success) {
      // 将本地媒体流显示在预览区域
      const localStream = webrtcStreamer.getLocalStream()
      if (localStream && videoRef.value) {
        videoRef.value.srcObject = localStream
      }
      
      streamStatus.value = '推流中'
      ElMessage.success('推流已开始')
      addLog('success', '推流已成功启动')
    } else {
      throw new Error('推流启动失败')
    }
  } catch (err: any) {
    console.error('启动推流失败:', err)
    error.value = err.message || '启动推流失败'
    streamStatus.value = '错误'
    ElMessage.error(error.value)
    addLog('error', `推流失败: ${error.value}`)
  } finally {
    loading.value = false
  }
}

// 停止推流
const stopStream = () => {
  try {
    if (webrtcStreamer) {
      webrtcStreamer.stopStreaming()
      webrtcStreamer = null
    }
    
    // 清理视频预览
    if (videoRef.value) {
      videoRef.value.srcObject = null
    }
    
    isStreaming.value = false
    streamStatus.value = '已停止'
    ElMessage.info('推流已停止')
    addLog('info', '推流已停止')
  } catch (err: any) {
    console.error('停止推流失败:', err)
    error.value = err.message || '停止推流失败'
    ElMessage.error(error.value)
    addLog('error', `停止推流失败: ${error.value}`)
  }
}

// 生命周期
onUnmounted(() => {
  // 确保在组件卸载时停止推流
  stopStream()
})
</script>

<style lang="scss" scoped>
.webrtc-stream-test {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;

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

    .control-panel {
      grid-column: 1 / -1;
    }

    .preview-section {
      grid-column: 1;

      .preview-container {
        position: relative;
        background: #000;
        border-radius: 8px;
        overflow: hidden;
        min-height: 400px;

        .preview-video {
          width: 100%;
          height: 100%;
          object-fit: cover;
        }

        .preview-placeholder {
          position: absolute;
          top: 0;
          left: 0;
          width: 100%;
          height: 100%;
          display: flex;
          flex-direction: column;
          align-items: center;
          justify-content: center;
          color: #9ca3af;

          .placeholder-icon {
            font-size: 48px;
            margin-bottom: 16px;
          }

          p {
            margin: 0;
          }
        }
      }
    }

    .log-section {
      grid-column: 2;
      display: flex;
      flex-direction: column;

      .log-container {
        flex: 1;
        max-height: 400px;
        overflow-y: auto;
        background: #1e1e1e;
        border-radius: 4px;
        padding: 12px;
        font-family: monospace;
        font-size: 12px;

        .log-entry {
          margin-bottom: 8px;
          padding: 4px 0;
          border-bottom: 1px solid #333;

          .timestamp {
            color: #888;
            margin-right: 8px;
          }

          .message {
            color: #fff;
          }

          &.error {
            .message {
              color: #f88;
            }
          }

          &.success {
            .message {
              color: #8f8;
            }
          }

          &.info {
            .message {
              color: #88f;
            }
          }
        }
      }

      .log-actions {
        margin-top: 12px;
        text-align: right;
      }
    }
  }

  .controls {
    .action-buttons {
      display: flex;
      gap: 12px;
      margin-top: 20px;
    }
  }

  .status-info {
    margin-top: 20px;

    .el-alert {
      margin-bottom: 12px;
    }
  }
}

@media (max-width: 768px) {
  .webrtc-stream-test {
    padding: 16px;

    .test-content {
      grid-template-columns: 1fr;

      .control-panel,
      .preview-section,
      .log-section {
        grid-column: 1;
      }
    }
  }
}
</style>