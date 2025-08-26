<template>
  <div class="video-player-container">
    <div ref="videoContainer" class="video-wrapper">
      <!-- Video.js 播放器容器 -->
      <video
        ref="videoElement"
        class="video-js vjs-default-skin"
        :id="playerId"
        playsinline
        controls
        preload="none"
        :poster="poster"
      >
        <p class="vjs-no-js">
          要观看此视频，请启用JavaScript，并考虑升级到支持HTML5视频的Web浏览器
        </p>
      </video>
      
      <!-- 加载状态 -->
      <div v-if="loading" class="player-loading">
        <el-icon class="loading-icon"><Loading /></el-icon>
        <span>加载中...</span>
      </div>
      
      <!-- 错误状态 -->
      <div v-if="error" class="player-error">
        <el-icon class="error-icon"><WarningFilled /></el-icon>
        <h3>播放出错</h3>
        <p>{{ error }}</p>
        <el-button @click="retry" type="primary">重试</el-button>
      </div>
      
      <!-- 清晰度选择 -->
      <div v-if="qualityOptions.length > 1" class="quality-selector">
        <el-select
          v-model="currentQuality"
          @change="handleQualityChange"
          size="small"
        >
          <el-option
            v-for="quality in qualityOptions"
            :key="quality.value"
            :label="quality.label"
            :value="quality.value"
          />
        </el-select>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { Loading, WarningFilled } from '@element-plus/icons-vue'

interface QualityOption {
  label: string
  value: string
  url: string
}

interface Props {
  src: string
  type?: string
  poster?: string
  autoplay?: boolean
  muted?: boolean
  qualityOptions?: QualityOption[]
  options?: any
}

const props = withDefaults(defineProps<Props>(), {
  type: 'hls',
  autoplay: false,
  muted: false,
  qualityOptions: () => [],
  options: () => ({})
})

const emit = defineEmits<{
  ready: [player: any]
  play: []
  pause: []
  ended: []
  error: [error: string]
}>()

// 响应式数据
const videoElement = ref<HTMLVideoElement>()
const videoContainer = ref<HTMLDivElement>()
const loading = ref(false)
const error = ref('')
const currentQuality = ref('')

// 播放器实例
let player: any = null
const playerId = `video-player-${Date.now()}`

// 初始化播放器
const initPlayer = async () => {
  if (!videoElement.value) return
  
  loading.value = true
  error.value = ''
  
  try {
    // 动态导入 video.js
    const { default: videojs } = await import('video.js')
    await import('video.js/dist/video-js.css')
    
    player = videojs(videoElement.value, {
      fluid: true,
      responsive: true,
      controls: true,
      autoplay: props.autoplay,
      muted: props.muted,
      ...props.options
    })
    
    bindPlayerEvents()
    await setSource(props.src, props.type)
    emit('ready', player)
  } catch (err: any) {
    console.error('播放器初始化失败:', err)
    error.value = '播放器初始化失败'
    emit('error', error.value)
  } finally {
    loading.value = false
  }
}

// 设置播放源
const setSource = async (src: string, type: string) => {
  if (!player || !src) return
  
  try {
    if (type === 'hls') {
      await setupHlsPlayer(src)
    } else {
      player.src({ src, type: `video/${type}` })
    }
  } catch (err: any) {
    error.value = '加载视频失败'
    emit('error', error.value)
  }
}

// 设置HLS播放器
const setupHlsPlayer = async (src: string) => {
  try {
    // 动态导入 HLS.js
    const { default: Hls } = await import('hls.js')
    
    if (Hls.isSupported()) {
      const hls = new Hls()
      hls.loadSource(src)
      hls.attachMedia(videoElement.value!)
    } else if (videoElement.value!.canPlayType('application/vnd.apple.mpegurl')) {
      player.src({ src, type: 'application/vnd.apple.mpegurl' })
    } else {
      throw new Error('您的浏览器不支持HLS播放')
    }
  } catch (err) {
    // 回退到普通video标签
    player.src({ src, type: 'application/vnd.apple.mpegurl' })
  }
}

// 绑定播放器事件
const bindPlayerEvents = () => {
  if (!player) return
  
  player.on('play', () => emit('play'))
  player.on('pause', () => emit('pause'))
  player.on('ended', () => emit('ended'))
  player.on('loadstart', () => { loading.value = true })
  player.on('loadeddata', () => { loading.value = false })
  player.on('error', () => {
    error.value = '播放器错误'
    emit('error', error.value)
  })
}

// 清晰度切换
const handleQualityChange = (quality: string) => {
  const option = props.qualityOptions.find(q => q.value === quality)
  if (option && option.url !== props.src) {
    setSource(option.url, props.type)
  }
}

// 重试播放
const retry = () => {
  error.value = ''
  setSource(props.src, props.type)
}

// 监听props变化
watch(() => props.src, (newSrc) => {
  if (newSrc && player) {
    setSource(newSrc, props.type)
  }
})

watch(() => props.qualityOptions, (newOptions) => {
  if (newOptions.length > 0 && !currentQuality.value) {
    currentQuality.value = newOptions[0].value
  }
}, { immediate: true })

// 组件挂载和卸载
onMounted(async () => {
  await nextTick()
  initPlayer()
})

onUnmounted(() => {
  if (player) {
    player.dispose()
  }
})

// 暴露播放器方法
defineExpose({
  play: () => player?.play(),
  pause: () => player?.pause(),
  currentTime: () => player?.currentTime(),
  volume: (val?: number) => val !== undefined ? player?.volume(val) : player?.volume()
})
</script>

<style lang="scss" scoped>
.video-player-container {
  position: relative;
  width: 100%;
  background: #000;
  border-radius: 8px;
  overflow: hidden;
}

.video-wrapper {
  position: relative;
  width: 100%;
  height: 100%;
}

.video-js {
  width: 100%;
  height: 100%;
  
  &.vjs-fluid {
    padding-top: 56.25%; // 16:9 宽高比
  }
}

.player-loading {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  color: white;
  z-index: 10;
  
  .loading-icon {
    font-size: 32px;
    animation: rotate 1s linear infinite;
  }
}

.player-error {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  color: white;
  z-index: 10;
  
  .error-icon {
    font-size: 48px;
    color: #f56c6c;
    margin-bottom: 16px;
  }
  
  h3 {
    margin: 0 0 8px;
    font-size: 18px;
  }
  
  p {
    margin: 0 0 20px;
    font-size: 14px;
    opacity: 0.8;
  }
}

.quality-selector {
  position: absolute;
  top: 12px;
  right: 12px;
  z-index: 15;
  
  :deep(.el-select) {
    width: 80px;
    
    .el-input__wrapper {
      background: rgba(0, 0, 0, 0.6);
      border: none;
      
      .el-input__inner {
        color: white;
        font-size: 12px;
      }
    }
  }
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>