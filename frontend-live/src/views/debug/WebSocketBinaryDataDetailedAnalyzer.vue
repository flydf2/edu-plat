<template>
  <div class="websocket-binary-data-detailed-analyzer">
    <div class="analyzer-header">
      <h1>WebSocket二进制数据详细分析工具</h1>
      <p>用于深入分析和诊断WebSocket接收的二进制数据内容和特征</p>
    </div>

    <div class="analyzer-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>连接配置</span>
          </template>
          <el-form :model="connectionConfig" label-width="120px">
            <el-form-item label="房间ID">
              <el-input v-model="connectionConfig.roomId" placeholder="请输入房间ID" />
            </el-form-item>
            <el-form-item label="WebSocket URL">
              <el-input v-model="connectionConfig.wsUrl" placeholder="请输入WebSocket URL" />
            </el-form-item>
            <el-form-item label="自动分析">
              <el-switch v-model="connectionConfig.autoAnalyze" />
            </el-form-item>
            <el-form-item label="详细日志">
              <el-switch v-model="connectionConfig.verboseLogging" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="startConnection">开始连接</el-button>
              <el-button type="danger" @click="disconnect" :disabled="!isConnected">断开连接</el-button>
              <el-button type="warning" @click="clearData">清空数据</el-button>
              <el-button type="info" @click="analyzeCurrentData" :disabled="binaryDataList.length === 0">分析数据</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 连接状态面板 -->
      <div class="status-panel">
        <el-card>
          <template #header>
            <span>连接状态</span>
          </template>
          <div class="status-info">
            <el-tag :type="getConnectionStatusType()">
              {{ getConnectionStatusText() }}
            </el-tag>
            <div class="status-details">
              <p><strong>连接状态:</strong> {{ connectionStatus }}</p>
              <p><strong>接收数据包:</strong> {{ packetCount }}</p>
              <p><strong>总数据量:</strong> {{ formatBytes(totalBytes) }}</p>
              <p><strong>平均包大小:</strong> {{ formatBytes(averagePacketSize) }}</p>
              <p><strong>连接时间:</strong> {{ connectionTime }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 数据统计面板 -->
      <div class="statistics-panel">
        <el-card>
          <template #header>
            <span>数据统计</span>
          </template>
          <div class="statistics-info">
            <div class="statistic-item">
              <h3>数据包大小分布</h3>
              <div class="size-distribution">
                <p><strong>小包 (&lt; 1KB):</strong> {{ sizeDistribution.small }} 个</p>
                <p><strong>中包 (1KB - 10KB):</strong> {{ sizeDistribution.medium }} 个</p>
                <p><strong>大包 (10KB - 100KB):</strong> {{ sizeDistribution.large }} 个</p>
                <p><strong>超大包 (&gt; 100KB):</strong> {{ sizeDistribution.extraLarge }} 个</p>
              </div>
            </div>
            <div class="statistic-item">
              <h3>数据类型分析</h3>
              <div class="type-analysis">
                <p><strong>音频数据:</strong> {{ dataTypeAnalysis.audio }} 个</p>
                <p><strong>视频数据:</strong> {{ dataTypeAnalysis.video }} 个</p>
                <p><strong>未知类型:</strong> {{ dataTypeAnalysis.unknown }} 个</p>
              </div>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 实时数据面板 -->
      <div class="realtime-panel">
        <el-card>
          <template #header>
            <span>实时数据流</span>
            <el-switch 
              v-model="showRealtimeData" 
              active-text="显示实时数据" 
              style="float: right;"
            />
          </template>
          <div class="realtime-info">
            <div class="data-rate">
              <p><strong>当前数据率:</strong> {{ formatBytes(currentDataRate) }}/s</p>
              <p><strong>峰值数据率:</strong> {{ formatBytes(peakDataRate) }}/s</p>
            </div>
            <div v-if="showRealtimeData" class="realtime-data">
              <div 
                v-for="(data, index) in recentData" 
                :key="index" 
                class="data-item"
              >
                <span class="data-time">[{{ data.time }}]</span>
                <span class="data-size">{{ formatBytes(data.size) }}</span>
                <span class="data-type">{{ data.type }}</span>
              </div>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 二进制数据列表面板 -->
      <div class="data-list-panel">
        <el-card>
          <template #header>
            <span>二进制数据列表</span>
            <el-button size="small" @click="clearDataList" style="float: right;">清空列表</el-button>
          </template>
          <div class="data-list-container">
            <div 
              v-for="(data, index) in binaryDataList" 
              :key="index" 
              class="data-list-item"
              @click="showDataDetail(data)"
            >
              <span class="data-index">#{{ index + 1 }}</span>
              <span class="data-timestamp">{{ data.timestamp }}</span>
              <span class="data-size">{{ formatBytes(data.size) }}</span>
              <span class="data-type">{{ data.type }}</span>
              <span class="data-hex-preview">{{ getHexPreview(data.data) }}</span>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 数据详情面板 -->
      <div class="data-detail-panel" v-if="selectedData">
        <el-card>
          <template #header>
            <span>数据详情</span>
            <el-button size="small" @click="closeDataDetail" style="float: right;">关闭</el-button>
          </template>
          <div class="data-detail-info">
            <div class="detail-header">
              <p><strong>索引:</strong> #{{ selectedData.index }}</p>
              <p><strong>时间戳:</strong> {{ selectedData.timestamp }}</p>
              <p><strong>大小:</strong> {{ formatBytes(selectedData.size) }}</p>
              <p><strong>类型:</strong> {{ selectedData.type }}</p>
            </div>
            <div class="detail-content">
              <h3>十六进制预览</h3>
              <pre class="hex-preview">{{ getFullHexPreview(selectedData.data) }}</pre>
              <h3>数据分析</h3>
              <div class="analysis-results">
                <p><strong>可能的编解码器:</strong> {{ analyzeCodec(selectedData.data) }}</p>
                <p><strong>数据特征:</strong> {{ analyzeDataCharacteristics(selectedData.data) }}</p>
              </div>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 日志面板 -->
      <div class="log-panel">
        <el-card>
          <template #header>
            <span>分析日志</span>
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
import { ref, reactive, computed, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'

// 响应式数据
const connectionConfig = reactive({
  roomId: '1756192783_9bf75d38',
  wsUrl: '',
  autoAnalyze: true,
  verboseLogging: true
})

const isConnected = ref(false)
const connectionStatus = ref('未连接')
const packetCount = ref(0)
const totalBytes = ref(0)
const averagePacketSize = ref(0)
const connectionTime = ref('')
const showRealtimeData = ref(true)
const selectedData = ref<any>(null)
const logs = ref<Array<{ time: string; message: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// 数据统计
const sizeDistribution = reactive({
  small: 0, // < 1KB
  medium: 0, // 1KB - 10KB
  large: 0, // 10KB - 100KB
  extraLarge: 0 // > 100KB
})

const dataTypeAnalysis = reactive({
  audio: 0,
  video: 0,
  unknown: 0
})

// 实时数据
const recentData = ref<Array<{ time: string; size: number; type: string }>>([])
const currentDataRate = ref(0)
const peakDataRate = ref(0)

// 二进制数据列表
const binaryDataList = ref<Array<any>>([])

// WebSocket实例
let ws: WebSocket | null = null
let dataRateTimer: number | null = null
let lastDataTimestamp = 0
let lastByteCount = 0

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
  if (logs.value.length > 500) {
    logs.value.shift()
  }
  
  console.log(`[${time}] ${message}`)
}

// 清空日志
const clearLogs = () => {
  logs.value = []
}

// 清空数据
const clearData = () => {
  packetCount.value = 0
  totalBytes.value = 0
  averagePacketSize.value = 0
  sizeDistribution.small = 0
  sizeDistribution.medium = 0
  sizeDistribution.large = 0
  sizeDistribution.extraLarge = 0
  dataTypeAnalysis.audio = 0
  dataTypeAnalysis.video = 0
  dataTypeAnalysis.unknown = 0
  recentData.value = []
  currentDataRate.value = 0
  peakDataRate.value = 0
  clearDataList()
  addLog('数据已清空', 'info')
  ElMessage.info('数据已清空')
}

// 清空数据列表
const clearDataList = () => {
  binaryDataList.value = []
}

// 获取连接状态类型
const getConnectionStatusType = () => {
  if (isConnected.value) {
    return 'success'
  }
  return 'info'
}

// 获取连接状态文本
const getConnectionStatusText = () => {
  if (isConnected.value) {
    return '已连接'
  }
  return '未连接'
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

// 构建WebSocket URL
const buildWebSocketUrl = () => {
  // 如果用户手动输入了WebSocket URL，则使用用户输入的
  if (connectionConfig.wsUrl) {
    return connectionConfig.wsUrl
  }
  
  // 否则自动构建
  const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098'
  // 修复WebSocket URL构建逻辑
  const baseUrlWithoutWs = wsBaseUrl.replace('/ws', '')
  return `${baseUrlWithoutWs}/api/v1/live/ws/watch/${connectionConfig.roomId}`
}

// 更新数据率统计
const updateDataRate = () => {
  const now = Date.now()
  if (lastDataTimestamp > 0) {
    const timeDiff = (now - lastDataTimestamp) / 1000 // 转换为秒
    if (timeDiff > 0) {
      const byteDiff = totalBytes.value - lastByteCount
      currentDataRate.value = byteDiff / timeDiff
      if (currentDataRate.value > peakDataRate.value) {
        peakDataRate.value = currentDataRate.value
      }
    }
  }
  lastDataTimestamp = now
  lastByteCount = totalBytes.value
}

// 开始数据率统计
const startDataRateTracking = () => {
  stopDataRateTracking()
  dataRateTimer = window.setInterval(() => {
    updateDataRate()
  }, 1000)
}

// 停止数据率统计
const stopDataRateTracking = () => {
  if (dataRateTimer) {
    clearInterval(dataRateTimer)
    dataRateTimer = null
  }
  currentDataRate.value = 0
  lastDataTimestamp = 0
  lastByteCount = 0
}

// 分析数据包大小分布
const analyzeSizeDistribution = (size: number) => {
  if (size < 1024) {
    sizeDistribution.small++
  } else if (size < 10240) {
    sizeDistribution.medium++
  } else if (size < 102400) {
    sizeDistribution.large++
  } else {
    sizeDistribution.extraLarge++
  }
}

// 分析数据类型
const analyzeDataType = (data: ArrayBuffer | Blob) => {
  // 简单的数据类型分析
  // 实际应用中可以根据数据内容进行更复杂的分析
  if (data instanceof ArrayBuffer) {
    const view = new Uint8Array(data)
    // 检查是否包含音频或视频标记
    if (view.length > 4) {
      // 简单检查H.264 NAL单元起始码
      if (view[0] === 0x00 && view[1] === 0x00 && view[2] === 0x00 && view[3] === 0x01) {
        dataTypeAnalysis.video++
        return 'H.264视频'
      }
      // 检查AAC音频标记
      if (view[0] === 0xFF && (view[1] & 0xF0) === 0xF0) {
        dataTypeAnalysis.audio++
        return 'AAC音频'
      }
    }
  }
  
  dataTypeAnalysis.unknown++
  return '未知'
}

// 获取十六进制预览
const getHexPreview = (data: ArrayBuffer | Blob): string => {
  try {
    if (data instanceof ArrayBuffer) {
      const view = new Uint8Array(data)
      const previewLength = Math.min(16, view.length)
      let hex = ''
      for (let i = 0; i < previewLength; i++) {
        hex += view[i].toString(16).padStart(2, '0').toUpperCase() + ' '
      }
      return hex.trim() + (view.length > 16 ? '...' : '')
    } else if (data instanceof Blob) {
      return `[Blob数据: ${data.size} bytes]`
    } else {
      return '[未知数据类型]'
    }
  } catch (error) {
    return '[无法预览]'
  }
}

// 获取完整十六进制预览
const getFullHexPreview = (data: ArrayBuffer | Blob): string => {
  try {
    if (data instanceof ArrayBuffer) {
      const view = new Uint8Array(data)
      let hex = ''
      for (let i = 0; i < view.length; i++) {
        if (i > 0 && i % 16 === 0) hex += '\n'
        hex += view[i].toString(16).padStart(2, '0').toUpperCase() + ' '
      }
      return hex.trim()
    } else if (data instanceof Blob) {
      return `[Blob数据 - 无法显示十六进制内容，大小: ${data.size} bytes]`
    } else {
      return '[未知数据类型 - 无法显示十六进制内容]'
    }
  } catch (error) {
    return '[无法显示十六进制内容]'
  }
}

// 分析编解码器
const analyzeCodec = (data: ArrayBuffer | Blob): string => {
  try {
    if (data instanceof ArrayBuffer) {
      const view = new Uint8Array(data)
      if (view.length < 4) return '未知'
      
      // H.264 NAL单元检查
      if (view[0] === 0x00 && view[1] === 0x00 && view[2] === 0x00 && view[3] === 0x01) {
        if (view.length > 4) {
          const nalType = view[4] & 0x1F
          switch (nalType) {
            case 1: return 'H.264 非IDR图像片'
            case 5: return 'H.264 IDR图像片'
            case 6: return 'H.264 SEI'
            case 7: return 'H.264 SPS'
            case 8: return 'H.264 PPS'
            default: return 'H.264 NAL单元'
          }
        }
        return 'H.264'
      }
      
      // AAC音频检查
      if (view[0] === 0xFF && (view[1] & 0xF0) === 0xF0) {
        return 'AAC音频'
      }
      
      // VP8检查
      if (view.length > 10 && view[0] === 0x9D && view[1] === 0x01 && view[2] === 0x2A) {
        return 'VP8视频'
      }
    }
    return '未知编解码器'
  } catch (error) {
    return '分析失败'
  }
}

// 分析数据特征
const analyzeDataCharacteristics = (data: ArrayBuffer | Blob): string => {
  try {
    if (data instanceof ArrayBuffer) {
      const view = new Uint8Array(data)
      const characteristics = []
      
      // 数据大小特征
      if (view.length < 1024) {
        characteristics.push('小数据包')
      } else if (view.length < 10240) {
        characteristics.push('中等数据包')
      } else {
        characteristics.push('大数据包')
      }
      
      // 数据内容特征
      let zeroCount = 0
      for (let i = 0; i < Math.min(100, view.length); i++) {
        if (view[i] === 0) zeroCount++
      }
      if (zeroCount > 50) {
        characteristics.push('高零字节率')
      }
      
      return characteristics.join(', ') || '无明显特征'
    }
    return 'Blob数据'
  } catch (error) {
    return '分析失败'
  }
}

// 显示数据详情
const showDataDetail = (data: any) => {
  selectedData.value = {
    ...data,
    index: binaryDataList.value.indexOf(data) + 1
  }
}

// 关闭数据详情
const closeDataDetail = () => {
  selectedData.value = null
}

// 处理二进制数据
const handleBinaryData = (data: ArrayBuffer | Blob) => {
  // 修复二进制数据大小显示为undefined的问题
  let dataSize = 0;
  if (data instanceof ArrayBuffer) {
    dataSize = data.byteLength;
  } else if (data instanceof Blob) {
    dataSize = data.size;
  } else {
    dataSize = 0;
  }
  
  // 更新统计信息
  packetCount.value++
  totalBytes.value += dataSize
  averagePacketSize.value = totalBytes.value / packetCount.value
  
  // 分析数据包大小分布
  analyzeSizeDistribution(dataSize)
  
  // 分析数据类型
  const dataType = analyzeDataType(data)
  
  // 添加到二进制数据列表
  const now = new Date()
  const timestamp = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
  
  binaryDataList.value.push({
    timestamp,
    size: dataSize,
    type: dataType,
    data: data instanceof ArrayBuffer ? data : null // 只保存ArrayBuffer用于分析
  })
  
  // 限制数据列表大小
  if (binaryDataList.value.length > 1000) {
    binaryDataList.value.shift()
  }
  
  // 更新实时数据
  if (showRealtimeData.value) {
    recentData.value.push({
      time: timestamp,
      size: dataSize,
      type: dataType
    })
    
    // 限制实时数据数量
    if (recentData.value.length > 50) {
      recentData.value.shift()
    }
  }
  
  // 自动分析
  if (connectionConfig.autoAnalyze && packetCount.value % 10 === 0) {
    // 每10个数据包进行一次分析
    // 这里可以添加更复杂的分析逻辑
  }
  
  if (connectionConfig.verboseLogging) {
    addLog(`收到二进制数据: ${formatBytes(dataSize)}`, 'info')
  }
}

// 初始化WebSocket连接
const initWebSocket = (): Promise<boolean> => {
  return new Promise((resolve, reject) => {
    try {
      const wsUrl = buildWebSocketUrl()
      addLog(`尝试连接WebSocket: ${wsUrl}`, 'info')
      connectionStatus.value = '连接中'
      
      // 设置连接超时
      const timeout = setTimeout(() => {
        addLog('WebSocket连接超时', 'error')
        connectionStatus.value = '连接超时'
        if (ws) {
          ws.close()
          ws = null
        }
        reject(new Error('连接超时'))
      }, 10000) // 10秒超时
      
      ws = new WebSocket(wsUrl)
      
      ws.onopen = () => {
        clearTimeout(timeout)
        isConnected.value = true
        connectionStatus.value = '已连接'
        connectionTime.value = new Date().toLocaleString()
        startDataRateTracking()
        addLog('WebSocket连接已建立', 'success')
        ElMessage.success('WebSocket连接已建立')
        resolve(true)
      }
      
      ws.onerror = (error) => {
        clearTimeout(timeout)
        connectionStatus.value = '连接错误'
        addLog(`WebSocket连接错误: ${JSON.stringify(error)}`, 'error')
        ElMessage.error('WebSocket连接错误')
        reject(new Error('WebSocket连接错误'))
      }
      
      ws.onmessage = (event) => {
        try {
          // 处理二进制数据
          if (event.data instanceof ArrayBuffer || event.data instanceof Blob) {
            handleBinaryData(event.data)
            return
          }
          
          // 处理文本数据（JSON格式）
          const data = JSON.parse(event.data)
          
          if (connectionConfig.verboseLogging) {
            addLog(`收到WebSocket消息: ${data.type}`, 'info')
          }
          
          // 处理不同类型的消息（根据整理的WebSocket消息类型）
          switch (data.type) {
            // 系统连接相关类型
            case 'connected':
              addLog('观看者已连接', 'success')
              break
            case 'error':
              addLog(`服务端错误: ${data.payload}`, 'error')
              ElMessage.error(`服务端错误: ${data.payload}`)
              break
            case 'heartbeat':
              addLog('收到心跳消息', 'info')
              break
              
            // 房间信息相关类型
            case 'room_info':
              addLog(`房间信息: ${JSON.stringify(data.payload)}`, 'info')
              break
              
            // 推流控制相关类型
            case 'init':
              addLog('推流初始化', 'info')
              break
            case 'start':
              addLog('开始推流', 'info')
              break
            case 'stop':
              addLog('停止推流', 'info')
              break
            case 'pause':
              addLog('暂停推流', 'info')
              break
            case 'resume':
              addLog('恢复推流', 'info')
              break
            case 'watcher_join':
              addLog('观看者加入', 'info')
              break
            case 'watcher_leave':
              addLog('观看者离开', 'info')
              break
              
            // 推流状态相关类型
            case 'stream-ready':
              addLog('推流服务准备就绪', 'success')
              break
            case 'stream-started':
              addLog('推流已开始', 'success')
              break
            case 'stream-stopped':
              addLog('推流已停止', 'warn')
              break
            case 'stream-paused':
              addLog('推流已暂停', 'warn')
              break
            case 'stream-resumed':
              addLog('推流已恢复', 'success')
              break
              
            // 直播状态相关类型
            case 'stream_started':
              addLog('直播开始', 'success')
              break
            case 'stream_stopped':
              addLog('直播结束', 'warn')
              break
              
            // WebRTC相关类型
            case 'offer':
              addLog('收到SDP Offer', 'info')
              break
            case 'answer':
              addLog('收到SDP Answer', 'info')
              break
            case 'ice-candidate':
              addLog('收到ICE候选', 'info')
              break
              
            default:
              addLog(`未知消息类型: ${data.type}`, 'warn')
          }
        } catch (error) {
          // 如果不是JSON格式，记录原始数据
          const dataStr = typeof event.data === 'string' ? event.data.substring(0, 100) : '[非字符串数据]'
          if (connectionConfig.verboseLogging) {
            addLog(`收到WebSocket原始数据: ${dataStr}`, 'info')
          }
        }
      }
      
      ws.onclose = (event) => {
        clearTimeout(timeout)
        isConnected.value = false
        connectionStatus.value = '已断开'
        stopDataRateTracking()
        addLog(`WebSocket连接已关闭: ${event.code} ${event.reason}`, 'info')
        
        // 清理资源
        cleanup()
      }
    } catch (error: any) {
      addLog(`初始化WebSocket失败: ${error.message}`, 'error')
      ElMessage.error(`初始化WebSocket失败: ${error.message}`)
      reject(error)
    }
  })
}

// 开始连接
const startConnection = async () => {
  try {
    if (!connectionConfig.roomId) {
      addLog('请输入房间ID', 'error')
      ElMessage.error('请输入房间ID')
      return
    }
    
    addLog('开始WebSocket连接', 'info')
    
    // 初始化WebSocket连接
    await initWebSocket()
    
    // 发送加入消息
    if (ws && ws.readyState === WebSocket.OPEN) {
      const joinMessage = {
        type: 'watcher_join',
        roomId: connectionConfig.roomId,
        timestamp: Date.now()
      }
      ws.send(JSON.stringify(joinMessage))
      addLog('观看者加入消息已发送', 'success')
    }
  } catch (error: any) {
    addLog(`连接失败: ${error.message}`, 'error')
    ElMessage.error(`连接失败: ${error.message}`)
  }
}

// 断开连接
const disconnect = () => {
  try {
    addLog('断开连接', 'info')
    
    // 发送离开消息
    if (ws && ws.readyState === WebSocket.OPEN) {
      const leaveMessage = {
        type: 'watcher_leave',
        roomId: connectionConfig.roomId,
        timestamp: Date.now()
      }
      ws.send(JSON.stringify(leaveMessage))
    }
    
    // 清理资源
    cleanup()
    
    addLog('连接已断开', 'info')
    ElMessage.info('连接已断开')
  } catch (error: any) {
    addLog(`断开连接失败: ${error.message}`, 'error')
    ElMessage.error(`断开连接失败: ${error.message}`)
  }
}

// 清理资源
const cleanup = () => {
  try {
    // 关闭WebSocket
    if (ws) {
      ws.close()
      ws = null
    }
    
    // 停止数据率统计
    stopDataRateTracking()
    
    // 重置状态
    isConnected.value = false
    connectionStatus.value = '未连接'
    connectionTime.value = ''
  } catch (error: any) {
    addLog(`清理资源失败: ${error.message}`, 'error')
  }
}

// 分析当前数据
const analyzeCurrentData = () => {
  try {
    addLog(`开始分析当前数据: ${packetCount.value} 个数据包, 总计 ${formatBytes(totalBytes.value)}`, 'info')
    
    // 这里可以添加更复杂的分析逻辑
    // 例如：数据包大小趋势分析、异常数据包检测等
    
    ElMessage.success('数据分析完成')
  } catch (error: any) {
    addLog(`数据分析失败: ${error.message}`, 'error')
    ElMessage.error(`数据分析失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  cleanup()
  stopDataRateTracking()
})
</script>

<style lang="scss" scoped>
.websocket-binary-data-detailed-analyzer {
  padding: 20px;
  max-width: 1400px;
  margin: 0 auto;
  
  .analyzer-header {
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
  
  .analyzer-content {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
    
    .config-panel {
      grid-column: 1 / 3;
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
    
    .statistics-panel {
      .statistics-info {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 20px;
        
        .statistic-item {
          h3 {
            margin: 0 0 12px 0;
            color: #374151;
            font-size: 16px;
          }
          
          .size-distribution,
          .type-analysis {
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
    }
    
    .realtime-panel {
      .realtime-info {
        .data-rate {
          p {
            margin: 8px 0;
            font-size: 14px;
            
            strong {
              color: #374151;
            }
          }
        }
        
        .realtime-data {
          max-height: 150px;
          overflow-y: auto;
          margin-top: 12px;
          border-top: 1px solid #e5e7eb;
          padding-top: 12px;
          
          .data-item {
            display: flex;
            justify-content: space-between;
            padding: 4px 0;
            font-family: monospace;
            font-size: 12px;
            
            .data-time {
              color: #9ca3af;
            }
            
            .data-size {
              color: #3b82f6;
            }
            
            .data-type {
              color: #10b981;
            }
          }
        }
      }
    }
    
    .data-list-panel {
      grid-column: 1 / 3;
      
      .data-list-container {
        max-height: 300px;
        overflow-y: auto;
        
        .data-list-item {
          display: flex;
          justify-content: space-between;
          padding: 8px 12px;
          border-bottom: 1px solid #e5e7eb;
          cursor: pointer;
          transition: background-color 0.2s;
          
          &:hover {
            background-color: #f9fafb;
          }
          
          .data-index {
            font-weight: bold;
            color: #374151;
          }
          
          .data-timestamp {
            color: #9ca3af;
          }
          
          .data-size {
            color: #3b82f6;
          }
          
          .data-type {
            color: #10b981;
          }
          
          .data-hex-preview {
            font-family: monospace;
            font-size: 12px;
            color: #6b7280;
          }
        }
      }
    }
    
    .data-detail-panel {
      grid-column: 1 / 3;
      
      .data-detail-info {
        .detail-header {
          display: grid;
          grid-template-columns: 1fr 1fr;
          gap: 12px;
          margin-bottom: 20px;
          
          p {
            margin: 4px 0;
            font-size: 14px;
            
            strong {
              color: #374151;
            }
          }
        }
        
        .detail-content {
          h3 {
            margin: 0 0 12px 0;
            color: #374151;
            font-size: 16px;
          }
          
          .hex-preview {
            max-height: 200px;
            overflow-y: auto;
            background: #1f2937;
            border-radius: 4px;
            padding: 12px;
            color: #e5e7eb;
            font-family: monospace;
            font-size: 12px;
            white-space: pre-wrap;
          }
          
          .analysis-results {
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
  .websocket-binary-data-detailed-analyzer {
    .analyzer-content {
      grid-template-columns: 1fr;
      
      .config-panel,
      .statistics-panel,
      .data-list-panel,
      .data-detail-panel,
      .log-panel {
        grid-column: 1;
      }
      
      .statistics-info {
        grid-template-columns: 1fr;
      }
    }
  }
}
</style>