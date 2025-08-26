<template>
  <div class="publish-debug">
    <el-card>
      <template #header>
        <div class="debug-header">
          <h3>推流API调试页面</h3>
          <el-tag :type="useRealAPI ? 'success' : 'warning'">
            {{ useRealAPI ? '真实API模式' : '开发模式' }}
          </el-tag>
        </div>
      </template>

      <!-- 房间ID输入 -->
      <div class="input-section">
        <el-form :model="debugForm" label-width="120px">
          <el-form-item label="房间ID">
            <el-input 
              v-model="debugForm.roomId" 
              placeholder="请输入房间ID"
              style="width: 300px"
            />
          </el-form-item>
        </el-form>
      </div>

      <!-- 操作按钮 -->
      <div class="action-section">
        <el-button 
          type="primary" 
          @click="getPublishInfo"
          :loading="loading.info"
        >
          获取推流信息
        </el-button>
        
        <el-button 
          type="success" 
          @click="startPublish"
          :loading="loading.start"
          :disabled="!debugForm.roomId"
        >
          开始推流
        </el-button>
        
        <el-button 
          type="warning" 
          @click="getPublishStatus"
          :loading="loading.status"
          :disabled="!debugForm.roomId"
        >
          获取推流状态
        </el-button>
        
        <el-button 
          type="info" 
          @click="testDevice"
          :loading="loading.device"
          :disabled="!debugForm.roomId"
        >
          测试设备
        </el-button>
        
        <el-button 
          type="danger" 
          @click="stopPublish"
          :loading="loading.stop"
          :disabled="!debugForm.roomId"
        >
          停止推流
        </el-button>
        
        <el-button @click="clearLogs">清空日志</el-button>
        <el-button type="primary" @click="runDiagnostics" :loading="loading.diagnostics">
          运行完整诊断
        </el-button>
      </div>

      <!-- 推流设置 -->
      <div class="settings-section">
        <el-divider content-position="left">推流设置</el-divider>
        <el-form :model="streamSettings" label-width="120px">
          <el-row :gutter="16">
            <el-col :span="8">
              <el-form-item label="分辨率">
                <el-select v-model="streamSettings.resolution">
                  <el-option label="1920x1080" value="1920x1080" />
                  <el-option label="1280x720" value="1280x720" />
                  <el-option label="854x480" value="854x480" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="码率(kbps)">
                <el-input-number v-model="streamSettings.bitrate" :min="500" :max="5000" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="帧率">
                <el-input-number v-model="streamSettings.frame_rate" :min="15" :max="60" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row>
            <el-col :span="8">
              <el-form-item label="音频码率(kbps)">
                <el-input-number v-model="streamSettings.audio_bitrate" :min="64" :max="320" />
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </div>
    </el-card>

    <!-- 响应信息显示 -->
    <el-card v-if="responseData" style="margin-top: 20px;">
      <template #header>
        <span>最新响应信息</span>
      </template>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="API路径">{{ responseData.apiPath }}</el-descriptions-item>
        <el-descriptions-item label="HTTP状态">{{ responseData.status }}</el-descriptions-item>
        <el-descriptions-item label="响应时间">{{ responseData.timestamp }}</el-descriptions-item>
        <el-descriptions-item label="是否成功">
          <el-tag :type="responseData.success ? 'success' : 'danger'">
            {{ responseData.success ? '成功' : '失败' }}
          </el-tag>
        </el-descriptions-item>
      </el-descriptions>
      
      <el-divider content-position="left">响应数据</el-divider>
      <pre class="json-display">{{ JSON.stringify(responseData.data, null, 2) }}</pre>
    </el-card>

    <!-- 控制台日志 -->
    <el-card style="margin-top: 20px;">
      <template #header>
        <div class="log-header">
          <span>控制台日志</span>
          <el-badge :value="logs.length" type="primary" />
        </div>
      </template>
      
      <div class="log-container">
        <div 
          v-for="(log, index) in logs" 
          :key="index"
          :class="['log-item', `log-${log.level}`]"
        >
          <span class="log-time">{{ formatTime(log.timestamp) }}</span>
          <span class="log-level">[{{ log.level.toUpperCase() }}]</span>
          <span class="log-message">{{ log.message }}</span>
          <pre v-if="log.data" class="log-data">{{ JSON.stringify(log.data, null, 2) }}</pre>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { publishAPI, type StreamSettings } from '@/api/publish'
import { PublishDiagnostics } from '@/utils/publishDiagnostics'
import { isDevelopmentMode } from '@/config/app'

const diagnostics = new PublishDiagnostics()

// 调试表单
const debugForm = reactive({
  roomId: '123456'
})

// 推流设置
const streamSettings = reactive<StreamSettings>({
  resolution: '1280x720',
  bitrate: 2000,
  frame_rate: 30,
  audio_bitrate: 128
})

// 加载状态
const loading = reactive({
  info: false,
  start: false,
  stop: false,
  status: false,
  device: false,
  diagnostics: false
})

// 环境检测
const useRealAPI = ref(import.meta.env.VITE_USE_REAL_API === 'true' || !isDevelopmentMode())

// 响应数据
const responseData = ref<{
  apiPath: string
  status: number
  success: boolean
  timestamp: string
  data: any
} | null>(null)

// 日志系统
interface LogEntry {
  timestamp: Date
  level: 'info' | 'warn' | 'error' | 'success'
  message: string
  data?: any
}

const logs = ref<LogEntry[]>([])

const addLog = (level: LogEntry['level'], message: string, data?: any) => {
  logs.value.unshift({
    timestamp: new Date(),
    level,
    message,
    data
  })
  
  // 限制日志数量
  if (logs.value.length > 100) {
    logs.value = logs.value.slice(0, 100)
  }
}

const clearLogs = () => {
  logs.value = []
  responseData.value = null
  addLog('info', '日志已清空')
}

const formatTime = (timestamp: Date) => {
  return timestamp.toLocaleTimeString()
}

// API调用包装器
const apiWrapper = async (
  apiCall: () => Promise<any>,
  apiPath: string,
  loadingKey: keyof typeof loading
) => {
  loading[loadingKey] = true
  const startTime = Date.now()
  
  addLog('info', `开始调用 ${apiPath}`, { roomId: debugForm.roomId })
  
  try {
    const response = await apiCall()
    const endTime = Date.now()
    const duration = endTime - startTime
    
    responseData.value = {
      apiPath,
      status: 200,
      success: true,
      timestamp: new Date().toLocaleString(),
      data: response.data || response
    }
    
    addLog('success', `${apiPath} 调用成功 (${duration}ms)`, response)
    ElMessage.success(`${apiPath} 调用成功`)
    
    return response
  } catch (error: any) {
    const endTime = Date.now()
    const duration = endTime - startTime
    
    responseData.value = {
      apiPath,
      status: error.response?.status || 500,
      success: false,
      timestamp: new Date().toLocaleString(),
      data: error.response?.data || { message: error.message }
    }
    
    addLog('error', `${apiPath} 调用失败 (${duration}ms)`, {
      error: error.message,
      status: error.response?.status,
      data: error.response?.data
    })
    
    ElMessage.error(`${apiPath} 调用失败: ${error.message}`)
    throw error
  } finally {
    loading[loadingKey] = false
  }
}

// 运行诊断
const runDiagnostics = async () => {
  loading.diagnostics = true
  addLog('info', '开始运行推流API诊断')
  
  try {
    diagnostics.setRoomId(debugForm.roomId)
    const results = await diagnostics.runAll()
    
    // 显示诊断结果
    const successCount = results.filter(r => r.success).length
    const totalCount = results.length
    
    addLog('info', `诊断完成: ${successCount}/${totalCount} 个步骤成功`)
    ElMessage.success(`诊断完成: ${successCount}/${totalCount} 个步骤成功`)
    
    // 详细显示每个步骤的结果
    results.forEach((result, index) => {
      if (result.success) {
        addLog('success', `步骤 ${index + 1}: ${result.message}`)
      } else {
        addLog('error', `步骤 ${index + 1}: ${result.message}`, result.error)
      }
    })
  } catch (error: any) {
    addLog('error', '诊断过程中发生错误', error)
    ElMessage.error(`诊断失败: ${error.message}`)
  } finally {
    loading.diagnostics = false
  }
}

// API调试方法
const getPublishInfo = async () => {
  if (!debugForm.roomId) {
    addLog('warn', '房间ID不能为空')
    ElMessage.warning('请输入房间ID')
    return
  }
  
  await apiWrapper(
    () => publishAPI.getPublishInfo(debugForm.roomId),
    `/api/v1/live/publish/${debugForm.roomId}/info`,
    'info'
  )
}

const startPublish = async () => {
  if (!debugForm.roomId) {
    addLog('warn', '房间ID不能为空')
    ElMessage.warning('请输入房间ID')
    return
  }
  
  await apiWrapper(
    () => publishAPI.startPublish(debugForm.roomId, streamSettings),
    `/api/v1/live/publish/${debugForm.roomId}/start`,
    'start'
  )
}

const stopPublish = async () => {
  if (!debugForm.roomId) {
    addLog('warn', '房间ID不能为空')
    ElMessage.warning('请输入房间ID')
    return
  }
  
  await apiWrapper(
    () => publishAPI.stopPublish(debugForm.roomId),
    `/api/v1/live/publish/${debugForm.roomId}/stop`,
    'stop'
  )
}

const getPublishStatus = async () => {
  if (!debugForm.roomId) {
    addLog('warn', '房间ID不能为空')
    ElMessage.warning('请输入房间ID')
    return
  }
  
  await apiWrapper(
    () => publishAPI.getPublishStatus(debugForm.roomId),
    `/api/v1/live/publish/${debugForm.roomId}/status`,
    'status'
  )
}

const testDevice = async () => {
  if (!debugForm.roomId) {
    addLog('warn', '房间ID不能为空')
    ElMessage.warning('请输入房间ID')
    return
  }
  
  await apiWrapper(
    () => publishAPI.testDevice(debugForm.roomId, {
      device_type: 'camera',
      test_duration: 5
    }),
    `/api/v1/live/publish/${debugForm.roomId}/device/test`,
    'device'
  )
}

onMounted(() => {
  addLog('info', '推流API调试页面已加载', {
    useRealAPI: useRealAPI.value,
    environment: isDevelopmentMode() ? 'development' : 'production'
  })
})
</script>

<style scoped>
.publish-debug {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
}

.debug-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.debug-header h3 {
  margin: 0;
}

.input-section,
.action-section,
.settings-section {
  margin-bottom: 20px;
}

.action-section .el-button {
  margin-right: 10px;
  margin-bottom: 10px;
}

.json-display {
  background: #f5f5f5;
  padding: 15px;
  border-radius: 4px;
  overflow-x: auto;
  max-height: 400px;
  border: 1px solid #e0e0e0;
}

.log-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.log-container {
  max-height: 500px;
  overflow-y: auto;
  border: 1px solid #e0e0e0;
  border-radius: 4px;
}

.log-item {
  padding: 8px 12px;
  border-bottom: 1px solid #f0f0f0;
  font-family: 'Courier New', monospace;
  font-size: 13px;
}

.log-item:last-child {
  border-bottom: none;
}

.log-info {
  background-color: #f8f9fa;
}

.log-success {
  background-color: #f0f9ff;
  color: #059669;
}

.log-warn {
  background-color: #fffbeb;
  color: #d97706;
}

.log-error {
  background-color: #fef2f2;
  color: #dc2626;
}

.log-time {
  color: #6b7280;
  margin-right: 8px;
}

.log-level {
  font-weight: bold;
  margin-right: 8px;
}

.log-message {
  margin-right: 8px;
}

.log-data {
  margin-top: 8px;
  background: rgba(0, 0, 0, 0.05);
  padding: 8px;
  border-radius: 4px;
  overflow-x: auto;
  font-size: 12px;
}
</style>