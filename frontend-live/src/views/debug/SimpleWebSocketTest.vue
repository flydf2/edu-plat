<template>
  <div class="simple-websocket-test">
    <div class="test-header">
      <h1>简单WebSocket连接测试</h1>
      <p>用于快速测试WebSocket观看端点连接</p>
    </div>

    <div class="test-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>测试配置</span>
          </template>
          <el-form :model="testConfig" label-width="120px">
            <el-form-item label="房间ID">
              <el-input v-model="testConfig.roomId" placeholder="请输入房间ID" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="startTest" :loading="isTesting">开始测试</el-button>
              <el-button type="danger" @click="stopTest" :disabled="!isTesting">停止测试</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 状态面板 -->
      <div class="status-panel">
        <el-card>
          <template #header>
            <span>测试状态</span>
          </template>
          <div class="status-info">
            <el-tag :type="getTestStatusType()">
              {{ getTestStatusText() }}
            </el-tag>
            <div class="status-details">
              <p><strong>房间ID:</strong> {{ testConfig.roomId }}</p>
              <p><strong>测试时间:</strong> {{ testTime }}</p>
              <p><strong>连接状态:</strong> {{ connectionStatus }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 日志面板 -->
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
import { ref, reactive, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { testWebSocketConnection } from '@/utils/simpleWebSocketTest.js'

// 响应式数据
const testConfig = reactive({
  roomId: '1756192783_9bf75d38'
})

const isTesting = ref(false)
const testTime = ref('')
const connectionStatus = ref('未连接')
const logs = ref<Array<{ time: string; message: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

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

// 清空日志
const clearLogs = () => {
  logs.value = []
}

// 获取测试状态类型
const getTestStatusType = () => {
  if (isTesting.value) {
    return 'success'
  }
  return 'info'
}

// 获取测试状态文本
const getTestStatusText = () => {
  if (isTesting.value) {
    return '测试中'
  }
  return '未测试'
}

// 开始测试
const startTest = async () => {
  try {
    if (!testConfig.roomId) {
      addLog('请输入房间ID', 'error')
      ElMessage.error('请输入房间ID')
      return
    }
    
    isTesting.value = true
    testTime.value = new Date().toLocaleString()
    connectionStatus.value = '连接中...'
    addLog(`开始测试WebSocket连接，房间ID: ${testConfig.roomId}`)
    
    // 使用简单的WebSocket测试函数
    const success = await testWebSocketConnection(testConfig.roomId)
    
    if (success) {
      connectionStatus.value = '连接成功'
      addLog('WebSocket连接测试成功!', 'success')
      ElMessage.success('WebSocket连接测试成功!')
    } else {
      connectionStatus.value = '连接失败'
      addLog('WebSocket连接测试失败', 'error')
      ElMessage.error('WebSocket连接测试失败')
    }
  } catch (error: any) {
    isTesting.value = false
    connectionStatus.value = '连接失败'
    addLog(`测试失败: ${error.message}`, 'error')
    ElMessage.error(`测试失败: ${error.message}`)
  } finally {
    isTesting.value = false
  }
}

// 停止测试
const stopTest = () => {
  try {
    isTesting.value = false
    connectionStatus.value = '已停止'
    addLog('测试已停止', 'info')
    ElMessage.info('测试已停止')
  } catch (error: any) {
    addLog(`停止测试失败: ${error.message}`, 'error')
    ElMessage.error(`停止测试失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  stopTest()
})
</script>

<style lang="scss" scoped>
.simple-websocket-test {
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
  .simple-websocket-test {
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