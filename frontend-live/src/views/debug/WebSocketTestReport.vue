<template>
  <div class="websocket-test-report">
    <div class="report-header">
      <h1>WebSocket连接和二进制数据传输测试报告</h1>
      <p>全面展示WebSocket连接状态、二进制数据传输情况和问题诊断结果</p>
    </div>

    <div class="report-content">
      <!-- 测试概览 -->
      <div class="overview-panel">
        <el-card>
          <template #header>
            <span>测试概览</span>
          </template>
          <div class="overview-info">
            <el-row :gutter="20">
              <el-col :span="6">
                <div class="overview-item">
                  <h3>连接状态</h3>
                  <el-tag :type="getConnectionStatusType()">{{ getConnectionStatusText() }}</el-tag>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="overview-item">
                  <h3>二进制数据包</h3>
                  <p class="overview-value">{{ binaryPacketCount }}</p>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="overview-item">
                  <h3>文本消息</h3>
                  <p class="overview-value">{{ textMessageCount }}</p>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="overview-item">
                  <h3>总接收数据</h3>
                  <p class="overview-value">{{ formatBytes(totalReceivedBytes) }}</p>
                </div>
              </el-col>
            </el-row>
          </div>
        </el-card>
      </div>

      <!-- 连接配置 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>连接配置</span>
          </template>
          <el-form :model="connectionConfig" label-width="120px">
            <el-row :gutter="20">
              <el-col :span="12">
                <el-form-item label="房间ID">
                  <el-input v-model="connectionConfig.roomId" placeholder="请输入房间ID" />
                </el-form-item>
              </el-col>
              <el-col :span="12">
                <el-form-item label="WebSocket URL">
                  <el-input v-model="connectionConfig.wsUrl" placeholder="请输入WebSocket URL" />
                </el-form-item>
              </el-col>
            </el-row>
            <el-form-item>
              <el-button type="primary" @click="connect" :disabled="isConnected">连接</el-button>
              <el-button type="danger" @click="disconnect" :disabled="!isConnected">断开连接</el-button>
              <el-button type="warning" @click="resetTest">重置测试</el-button>
              <el-button type="info" @click="generateReport">生成报告</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 详细状态信息 -->
      <div class="status-panel">
        <el-card>
          <template #header>
            <span>详细状态信息</span>
          </template>
          <div class="status-details">
            <el-row :gutter="20">
              <el-col :span="8">
                <div class="status-item">
                  <h3>连接信息</h3>
                  <p><strong>状态:</strong> {{ connectionStatus }}</p>
                  <p><strong>连接时间:</strong> {{ connectionTime }}</p>
                  <p><strong>WebSocket URL:</strong> {{ buildWebSocketUrl() }}</p>
                </div>
              </el-col>
              <el-col :span="8">
                <div class="status-item">
                  <h3>数据统计</h3>
                  <p><strong>二进制数据包:</strong> {{ binaryPacketCount }}</p>
                  <p><strong>文本消息:</strong> {{ textMessageCount }}</p>
                  <p><strong>总接收数据:</strong> {{ formatBytes(totalReceivedBytes) }}</p>
                  <p><strong>平均包大小:</strong> {{ formatBytes(averagePacketSize) }}</p>
                </div>
              </el-col>
              <el-col :span="8">
                <div class="status-item">
                  <h3>性能指标</h3>
                  <p><strong>当前数据率:</strong> {{ formatBytes(currentDataRate) }}/s</p>
                  <p><strong>峰值数据率:</strong> {{ formatBytes(peakDataRate) }}/s</p>
                  <p><strong>连接时长:</strong> {{ connectionDuration }}</p>
                </div>
              </el-col>
            </el-row>
          </div>
        </el-card>
      </div>

      <!-- 消息类型统计 -->
      <div class="message-stats-panel">
        <el-card>
          <template #header>
            <span>消息类型统计</span>
          </template>
          <div class="message-stats">
            <el-row :gutter="20">
              <el-col :span="6" v-for="(count, type) in messageTypeCounts" :key="type">
                <div class="message-type-item">
                  <h3>{{ type }}</h3>
                  <p class="message-count">{{ count }}</p>
                </div>
              </el-col>
            </el-row>
          </div>
        </el-card>
      </div>

      <!-- 二进制数据大小分布 -->
      <div class="size-distribution-panel">
        <el-card>
          <template #header>
            <span>二进制数据大小分布</span>
          </template>
          <div class="size-distribution">
            <el-row :gutter="20">
              <el-col :span="6">
                <div class="size-item">
                  <h3>小包 (&lt; 1KB)</h3>
                  <p class="size-count">{{ sizeDistribution.small }}</p>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="size-item">
                  <h3>中包 (1KB - 10KB)</h3>
                  <p class="size-count">{{ sizeDistribution.medium }}</p>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="size-item">
                  <h3>大包 (10KB - 100KB)</h3>
                  <p class="size-count">{{ sizeDistribution.large }}</p>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="size-item">
                  <h3>超大包 (&gt; 100KB)</h3>
                  <p class="size-count">{{ sizeDistribution.extraLarge }}</p>
                </div>
              </el-col>
            </el-row>
          </div>
        </el-card>
      </div>

      <!-- 实时数据流 -->
      <div class="realtime-panel">
        <el-card>
          <template #header>
            <span>实时数据流</span>
          </template>
          <div class="realtime-data">
            <div 
              v-for="(data, index) in recentData" 
              :key="index" 
              class="data-item"
            >
              <span class="data-time">[{{ data.time }}]</span>
              <span class="data-type">{{ data.type }}</span>
              <span class="data-size">{{ formatBytes(data.size) }}</span>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 问题诊断 -->
      <div class="diagnosis-panel">
        <el-card>
          <template #header>
            <span>问题诊断</span>
          </template>
          <div class="diagnosis-info">
            <h3>诊断结果</h3>
            <div v-if="diagnosisIssues.length === 0" class="no-issues">
              <el-icon class="success-icon"><SuccessFilled /></el-icon>
              <p>未发现明显问题</p>
            </div>
            <div v-else class="issues-list">
              <div 
                v-for="(issue, index) in diagnosisIssues" 
                :key="index" 
                class="issue-item"
                :class="issue.severity"
              >
                <el-icon v-if="issue.severity === 'error'"><CircleCloseFilled /></el-icon>
                <el-icon v-else-if="issue.severity === 'warning'"><WarningFilled /></el-icon>
                <el-icon v-else><InfoFilled /></el-icon>
                <span class="issue-message">{{ issue.message }}</span>
              </div>
            </div>
            <h3>建议措施</h3>
            <div class="recommendations">
              <div 
                v-for="(recommendation, index) in recommendations" 
                :key="index" 
                class="recommendation-item"
              >
                <el-icon><Lightning /></el-icon>
                <span class="recommendation-message">{{ recommendation }}</span>
              </div>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 测试日志 -->
      <div class="log-panel">
        <el-card>
          <template #header>
            <span>测试日志</span>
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
import { SuccessFilled, CircleCloseFilled, WarningFilled, InfoFilled, Lightning } from '@element-plus/icons-vue'

// 响应式数据
const connectionConfig = reactive({
  roomId: '1756192783_9bf75d38',
  wsUrl: ''
})

const isConnected = ref(false)
const connectionStatus = ref('未连接')
const binaryPacketCount = ref(0)
const textMessageCount = ref(0)
const totalReceivedBytes = ref(0)
const connectionTime = ref('')
const logs = ref<Array<{ time: string; message: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])
const recentData = ref<Array<{ time: string; type: string; size: number }>>([])
const diagnosisIssues = ref<Array<{ message: string; severity: 'info' | 'warning' | 'error' }>>([])
const recommendations = ref<string[]>([])

// 数据统计
const messageTypeCounts = reactive<Record<string, number>>({})
const sizeDistribution = reactive({
  small: 0, // < 1KB
  medium: 0, // 1KB - 10KB
  large: 0, // 10KB - 100KB
  extraLarge: 0 // > 100KB
})

// 性能指标
const currentDataRate = ref(0)
const peakDataRate = ref(0)
const connectionDuration = ref('00:00:00')

// WebSocket实例
let ws: WebSocket | null = null
let dataRateTimer: number | null = null
let lastDataTimestamp = 0
let lastByteCount = 0
let connectionStartTime = 0
let connectionTimer: number | null = null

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

// 计算平均包大小
const averagePacketSize = computed(() => {
  if (binaryPacketCount.value === 0) return 0
  return totalReceivedBytes.value / binaryPacketCount.value
})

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
      const byteDiff = totalReceivedBytes.value - lastByteCount
      currentDataRate.value = byteDiff / timeDiff
      if (currentDataRate.value > peakDataRate.value) {
        peakDataRate.value = currentDataRate.value
      }
    }
  }
  lastDataTimestamp = now
  lastByteCount = totalReceivedBytes.value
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

// 更新连接时长
const updateConnectionDuration = () => {
  if (connectionStartTime > 0) {
    const elapsed = Math.floor((Date.now() - connectionStartTime) / 1000)
    const hours = Math.floor(elapsed / 3600).toString().padStart(2, '0')
    const minutes = Math.floor((elapsed % 3600) / 60).toString().padStart(2, '0')
    const seconds = (elapsed % 60).toString().padStart(2, '0')
    connectionDuration.value = `${hours}:${minutes}:${seconds}`
  }
}

// 开始连接时长统计
const startConnectionTimer = () => {
  stopConnectionTimer()
  connectionStartTime = Date.now()
  connectionTimer = window.setInterval(() => {
    updateConnectionDuration()
  }, 1000)
}

// 停止连接时长统计
const stopConnectionTimer = () => {
  if (connectionTimer) {
    clearInterval(connectionTimer)
    connectionTimer = null
  }
  connectionDuration.value = '00:00:00'
  connectionStartTime = 0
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

// 更新消息类型统计
const updateMessageTypeCount = (type: string) => {
  if (!messageTypeCounts[type]) {
    messageTypeCounts[type] = 0
  }
  messageTypeCounts[type]++
}

// 更新实时数据
const updateRecentData = (type: string, size: number) => {
  const now = new Date()
  const time = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
  
  recentData.value.push({
    time,
    type,
    size
  })
  
  // 限制实时数据数量
  if (recentData.value.length > 50) {
    recentData.value.shift()
  }
}

// 进行问题诊断
const performDiagnosis = () => {
  diagnosisIssues.value = []
  recommendations.value = []
  
  // 检查连接状态
  if (!isConnected.value) {
    diagnosisIssues.value.push({
      message: 'WebSocket连接未建立',
      severity: 'error'
    })
    recommendations.value.push('检查网络连接和WebSocket服务器状态')
  }
  
  // 检查数据接收情况
  if (isConnected.value && binaryPacketCount.value === 0 && textMessageCount.value === 0) {
    diagnosisIssues.value.push({
      message: '连接建立但未收到任何数据',
      severity: 'warning'
    })
    recommendations.value.push('检查推流端是否正常工作')
    recommendations.value.push('确认房间ID和推流密钥是否正确')
  }
  
  // 检查二进制数据大小
  if (binaryPacketCount.value > 0 && averagePacketSize.value < 100) {
    diagnosisIssues.value.push({
      message: '二进制数据包平均大小过小',
      severity: 'warning'
    })
    recommendations.value.push('检查视频编码设置是否正确')
  }
  
  // 如果没有发现问题，添加成功信息
  if (diagnosisIssues.value.length === 0 && isConnected.value) {
    diagnosisIssues.value.push({
      message: 'WebSocket连接和数据传输正常',
      severity: 'info'
    })
  }
}

// 连接
const connect = () => {
  try {
    if (!connectionConfig.roomId) {
      addLog('请输入房间ID', 'error')
      ElMessage.error('请输入房间ID')
      return
    }
    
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
    }, 10000) // 10秒超时
    
    ws = new WebSocket(wsUrl)
    
    ws.onopen = () => {
      clearTimeout(timeout)
      isConnected.value = true
      connectionStatus.value = '已连接'
      connectionTime.value = new Date().toLocaleString()
      startDataRateTracking()
      startConnectionTimer()
      addLog('WebSocket连接已建立', 'success')
      ElMessage.success('WebSocket连接已建立')
      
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
    }
    
    ws.onerror = (error) => {
      clearTimeout(timeout)
      connectionStatus.value = '连接错误'
      addLog(`WebSocket连接错误: ${JSON.stringify(error)}`, 'error')
      ElMessage.error('WebSocket连接错误')
    }
    
    ws.onmessage = (event) => {
      try {
        // 处理二进制数据
        if (event.data instanceof ArrayBuffer || event.data instanceof Blob) {
          const dataSize = event.data instanceof ArrayBuffer ? event.data.byteLength : 
                          event.data instanceof Blob ? event.data.size : 0
          binaryPacketCount.value++
          totalReceivedBytes.value += dataSize
          updateMessageTypeCount('binary')
          analyzeSizeDistribution(dataSize)
          updateRecentData('binary', dataSize)
          addLog(`收到二进制数据: ${formatBytes(dataSize)}`, 'info')
          return
        }
        
        // 处理文本数据
        const data = JSON.parse(event.data)
        textMessageCount.value++
        updateMessageTypeCount(data.type)
        updateRecentData(data.type, 0)
        addLog(`收到消息: ${data.type}`, 'info')
      } catch (error) {
        // 如果不是JSON格式，记录原始数据
        const dataStr = typeof event.data === 'string' ? event.data.substring(0, 100) : '[非字符串数据]'
        addLog(`收到原始数据: ${dataStr}`, 'info')
      }
    }
    
    ws.onclose = (event) => {
      clearTimeout(timeout)
      isConnected.value = false
      connectionStatus.value = '已断开'
      stopDataRateTracking()
      stopConnectionTimer()
      addLog(`WebSocket连接已关闭: ${event.code} ${event.reason}`, 'info')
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
    
    // 关闭WebSocket
    if (ws) {
      ws.close()
      ws = null
    }
    
    // 停止统计
    stopDataRateTracking()
    stopConnectionTimer()
    
    // 重置状态
    isConnected.value = false
    connectionStatus.value = '未连接'
    connectionTime.value = ''
    
    addLog('连接已断开', 'info')
    ElMessage.info('连接已断开')
  } catch (error: any) {
    addLog(`断开连接失败: ${error.message}`, 'error')
    ElMessage.error(`断开连接失败: ${error.message}`)
  }
}

// 重置测试
const resetTest = () => {
  disconnect()
  binaryPacketCount.value = 0
  textMessageCount.value = 0
  totalReceivedBytes.value = 0
  currentDataRate.value = 0
  peakDataRate.value = 0
  sizeDistribution.small = 0
  sizeDistribution.medium = 0
  sizeDistribution.large = 0
  sizeDistribution.extraLarge = 0
  Object.keys(messageTypeCounts).forEach(key => delete messageTypeCounts[key])
  recentData.value = []
  clearLogs()
  addLog('测试已重置', 'info')
  ElMessage.info('测试已重置')
}

// 生成报告
const generateReport = () => {
  performDiagnosis()
  addLog('测试报告已生成', 'success')
  ElMessage.success('测试报告已生成')
}

// 组件卸载时清理资源
onUnmounted(() => {
  if (ws) {
    ws.close()
    ws = null
  }
  stopDataRateTracking()
  stopConnectionTimer()
})
</script>

<style lang="scss" scoped>
.websocket-test-report {
  padding: 20px;
  max-width: 1400px;
  margin: 0 auto;
  
  .report-header {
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
  
  .report-content {
    display: grid;
    grid-template-columns: 1fr;
    gap: 20px;
    
    .overview-panel {
      .overview-info {
        .overview-item {
          text-align: center;
          
          h3 {
            margin: 0 0 8px 0;
            color: #374151;
            font-size: 14px;
          }
          
          .overview-value {
            font-size: 24px;
            font-weight: bold;
            color: #1f2937;
          }
        }
      }
    }
    
    .config-panel {
      .el-form {
        .el-form-item {
          margin-bottom: 16px;
        }
      }
    }
    
    .status-panel {
      .status-details {
        .status-item {
          h3 {
            margin: 0 0 12px 0;
            color: #374151;
            font-size: 16px;
          }
          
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
    
    .message-stats-panel {
      .message-stats {
        .message-type-item {
          text-align: center;
          
          h3 {
            margin: 0 0 8px 0;
            color: #374151;
            font-size: 14px;
          }
          
          .message-count {
            font-size: 24px;
            font-weight: bold;
            color: #1f2937;
          }
        }
      }
    }
    
    .size-distribution-panel {
      .size-distribution {
        .size-item {
          text-align: center;
          
          h3 {
            margin: 0 0 8px 0;
            color: #374151;
            font-size: 14px;
          }
          
          .size-count {
            font-size: 24px;
            font-weight: bold;
            color: #1f2937;
          }
        }
      }
    }
    
    .realtime-panel {
      .realtime-data {
        max-height: 200px;
        overflow-y: auto;
        
        .data-item {
          display: flex;
          justify-content: space-between;
          padding: 8px 12px;
          border-bottom: 1px solid #e5e7eb;
          font-family: monospace;
          font-size: 12px;
          
          .data-time {
            color: #9ca3af;
          }
          
          .data-type {
            color: #3b82f6;
          }
          
          .data-size {
            color: #10b981;
          }
        }
      }
    }
    
    .diagnosis-panel {
      .diagnosis-info {
        h3 {
          margin: 0 0 16px 0;
          color: #374151;
          font-size: 18px;
        }
        
        .no-issues {
          text-align: center;
          padding: 20px;
          
          .success-icon {
            font-size: 48px;
            color: #10b981;
            margin-bottom: 16px;
          }
          
          p {
            font-size: 16px;
            color: #6b7280;
          }
        }
        
        .issues-list {
          margin-bottom: 24px;
          
          .issue-item {
            display: flex;
            align-items: center;
            padding: 12px;
            margin-bottom: 8px;
            border-radius: 4px;
            
            &.error {
              background: #fee2e2;
              color: #b91c1c;
            }
            
            &.warning {
              background: #fef3c7;
              color: #d97706;
            }
            
            &.info {
              background: #dbeafe;
              color: #2563eb;
            }
            
            .issue-message {
              margin-left: 8px;
              font-size: 14px;
            }
          }
        }
        
        .recommendations {
          .recommendation-item {
            display: flex;
            align-items: center;
            padding: 8px 0;
            
            .recommendation-message {
              margin-left: 8px;
              font-size: 14px;
            }
          }
        }
      }
    }
    
    .log-panel {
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
  .websocket-test-report {
    .report-content {
      .overview-panel,
      .message-stats-panel,
      .size-distribution-panel {
        .el-row {
          .el-col {
            width: 100%;
            margin-bottom: 16px;
          }
        }
      }
    }
  }
}
</style>