<template>
  <div class="video-preview-test">
    <div class="test-header">
      <h1>📹 视频预览测试</h1>
      <p>测试摄像头权限和视频预览功能</p>
    </div>

    <div class="test-content">
      <!-- 控制面板 -->
      <div class="control-panel">
        <el-card>
          <template #header>
            <span>控制面板</span>
          </template>
          <div class="controls">
            <el-button 
              type="primary" 
              @click="startPreview"
              :loading="loading"
              :disabled="isPreviewing"
            >
              开始预览
            </el-button>
            <el-button 
              type="danger" 
              @click="stopPreview"
              :disabled="!isPreviewing"
            >
              停止预览
            </el-button>
            <el-button @click="checkPermission">
              检查权限
            </el-button>
          </div>
          
          <div class="status-info">
            <el-alert
              v-if="permissionStatus"
              :title="`权限状态: ${permissionStatus}`"
              :type="permissionStatus === 'granted' ? 'success' : permissionStatus === 'denied' ? 'error' : 'warning'"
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
              v-show="isPreviewing"
            ></video>
            <div v-show="!isPreviewing" class="preview-placeholder">
              <el-icon class="placeholder-icon"><VideoCamera /></el-icon>
              <p>点击"开始预览"按钮启动摄像头</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 设备信息 -->
      <div class="device-info">
        <el-card>
          <template #header>
            <span>设备信息</span>
          </template>
          <div class="device-details">
            <p><strong>浏览器支持:</strong> {{ browserSupport }}</p>
            <p><strong>媒体设备API:</strong> {{ mediaDevicesSupport }}</p>
            <div v-if="devices.length > 0">
              <p><strong>可用设备:</strong></p>
              <ul>
                <li v-for="device in devices" :key="device.deviceId">
                  {{ device.label || `设备 ${device.kind}` }} ({{ device.kind }})
                </li>
              </ul>
            </div>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { VideoCamera } from '@element-plus/icons-vue'

// 响应式数据
const videoRef = ref<HTMLVideoElement | null>(null)
const isPreviewing = ref(false)
const loading = ref(false)
const permissionStatus = ref<string>('')
const error = ref<string>('')
const devices = ref<MediaDeviceInfo[]>([])

// 浏览器支持信息
const browserSupport = ref('未知')
const mediaDevicesSupport = ref('未知')

// 检查浏览器支持情况
const checkBrowserSupport = () => {
  browserSupport.value = navigator.mediaDevices ? '支持' : '不支持'
  mediaDevicesSupport.value = typeof navigator.mediaDevices?.getUserMedia === 'function' ? '支持' : '不支持'
}

// 检查权限状态
const checkPermission = async () => {
  try {
    if (navigator.permissions) {
      const permission = await navigator.permissions.query({ name: 'camera' as PermissionName })
      permissionStatus.value = permission.state
      permission.onchange = () => {
        permissionStatus.value = permission.state
      }
    } else {
      permissionStatus.value = '无法检测权限状态'
    }
  } catch (err) {
    console.error('检查权限失败:', err)
    permissionStatus.value = '检查失败'
  }
}

// 获取设备列表
const getDevices = async () => {
  try {
    if (navigator.mediaDevices?.enumerateDevices) {
      devices.value = await navigator.mediaDevices.enumerateDevices()
    }
  } catch (err) {
    console.error('获取设备列表失败:', err)
  }
}

// 开始视频预览
const startPreview = async () => {
  try {
    loading.value = true
    error.value = ''

    if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
      throw new Error('您的浏览器不支持摄像头访问，请使用最新版本的Chrome、Firefox或Edge浏览器')
    }

    // 获取媒体流
    const stream = await navigator.mediaDevices.getUserMedia({ 
      video: { 
        width: { ideal: 1280 },
        height: { ideal: 720 }
      }, 
      audio: false 
    })

    // 将媒体流设置到video元素
    if (videoRef.value) {
      videoRef.value.srcObject = stream
      isPreviewing.value = true
      ElMessage.success('视频预览已启动')
    }
  } catch (err: any) {
    console.error('启动视频预览失败:', err)
    error.value = err.message || '启动视频预览失败'
    ElMessage.error(error.value)
  } finally {
    loading.value = false
  }
}

// 停止视频预览
const stopPreview = () => {
  if (videoRef.value && videoRef.value.srcObject) {
    const stream = videoRef.value.srcObject as MediaStream
    stream.getTracks().forEach(track => track.stop())
    videoRef.value.srcObject = null
    isPreviewing.value = false
    ElMessage.info('视频预览已停止')
  }
}

// 生命周期
onMounted(() => {
  checkBrowserSupport()
  checkPermission()
  getDevices()
})

onUnmounted(() => {
  // 确保在组件卸载时停止所有媒体流
  stopPreview()
})
</script>

<style lang="scss" scoped>
.video-preview-test {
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

    .control-panel,
    .device-info {
      grid-column: 1 / -1;
    }

    .preview-section {
      grid-column: 1 / -1;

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
  }

  .controls {
    display: flex;
    gap: 12px;
    flex-wrap: wrap;
    margin-bottom: 20px;
  }

  .status-info {
    .el-alert {
      margin-bottom: 12px;
    }
  }

  .device-details {
    p {
      margin: 8px 0;
    }

    ul {
      margin: 8px 0 0;
      padding-left: 20px;
    }

    li {
      margin-bottom: 4px;
    }
  }
}

@media (max-width: 768px) {
  .video-preview-test {
    padding: 16px;

    .test-content {
      grid-template-columns: 1fr;

      .control-panel,
      .device-info,
      .preview-section {
        grid-column: 1;
      }
    }
  }
}
</style>