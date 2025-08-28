<template>
  <div class="websocket-test">
    <div class="test-header">
      <h1>WebSocket端点测试</h1>
      <p>用于测试推流和观看WebSocket端点连接 (支持V1/V2协议)</p>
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
            <el-form-item label="推流密钥">
              <el-input v-model="testConfig.streamKey" placeholder="请输入推流密钥" />
            </el-form-item>
            <el-form-item label="协议版本">
              <el-radio-group v-model="testConfig.protocolVersion">
                <el-radio label="v1">V1</el-radio>
                <el-radio label="v2">V2 (推荐)</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="testPublishEndpoint">测试推流端点</el-button>
              <el-button type="primary" @click="testWatchEndpoint">测试观看端点</el-button>
              <el-button type="info" @click="testBothEndpoints">同时测试两个端点</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 测试结果 -->
      <div class="results-panel">
        <el-card>
          <template #header>
            <span>测试结果</span>
          </template>
          <div class="results-content">
            <div class="result-item">
              <el-tag :type="publishResult === 'success' ? 'success' : publishResult === 'error' ? 'danger' : 'info'">
                推流端点: {{ getResultText(publishResult) }}
              </el-tag>
            </div>
            <div class="result-item">
              <el-tag :type="watchResult === 'success' ? 'success' : watchResult === 'error' ? 'danger' : 'info'">
                观看端点: {{ getResultText(watchResult) }}
              </el-tag>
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
import { ref, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { websocketTester } from '@/utils/websocketTest'

// 测试配置
const testConfig = reactive({
  roomId: '1756192783_9bf75d38',
  streamKey: '10_1e76d60919da9f2b41421ff38c9d1511',
  protocolVersion: 'v2'
})

// 测试结果
const publishResult = ref<'pending' | 'success' | 'error'>('pending')
const watchResult = ref<'pending' | 'success' | 'error'>('pending')

// 日志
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

// 获取结果文本
const getResultText = (result: 'pending' | 'success' | 'error') => {
  switch (result) {
    case 'pending': return '待测试'
    case 'success': return '成功'
    case 'error': return '失败'
    default: return '未知'
  }
}

// 测试推流端点
const testPublishEndpoint = async () => {
  try {
    addLog('开始测试推流端点...')
    publishResult.value = 'pending'
    
    const result = await websocketTester.testPublishEndpoint(testConfig.streamKey, testConfig.protocolVersion)
    
    publishResult.value = result ? 'success' : 'error'
    addLog(`推流端点测试${result ? '成功' : '失败'}`, result ? 'success' : 'error')
    ElMessage[result ? 'success' : 'error'](`推流端点测试${result ? '成功' : '失败'}`)
  } catch (error: any) {
    publishResult.value = 'error'
    addLog(`推流端点测试失败: ${error.message}`, 'error')
    ElMessage.error(`推流端点测试失败: ${error.message}`)
  }
}

// 测试观看端点
const testWatchEndpoint = async () => {
  try {
    addLog('开始测试观看端点...')
    watchResult.value = 'pending'
    
    const result = await websocketTester.testWatchEndpoint(testConfig.roomId, testConfig.protocolVersion)
    
    watchResult.value = result ? 'success' : 'error'
    addLog(`观看端点测试${result ? '成功' : '失败'}`, result ? 'success' : 'error')
    ElMessage[result ? 'success' : 'error'](`观看端点测试${result ? '成功' : '失败'}`)
  } catch (error: any) {
    watchResult.value = 'error'
    addLog(`观看端点测试失败: ${error.message}`, 'error')
    ElMessage.error(`观看端点测试失败: ${error.message}`)
  }
}

// 同时测试两个端点
const testBothEndpoints = async () => {
  try {
    addLog('开始同时测试两个端点...')
    publishResult.value = 'pending'
    watchResult.value = 'pending'
    
    const results = await websocketTester.testBothEndpoints(testConfig.streamKey, testConfig.roomId, testConfig.protocolVersion)
    
    publishResult.value = results.publish ? 'success' : 'error'
    watchResult.value = results.watch ? 'success' : 'error'
    
    addLog(`推流端点测试${results.publish ? '成功' : '失败'}`, results.publish ? 'success' : 'error')
    addLog(`观看端点测试${results.watch ? '成功' : '失败'}`, results.watch ? 'success' : 'error')
    
    const allSuccess = results.publish && results.watch
    ElMessage[allSuccess ? 'success' : 'error'](
      `端点测试完成: 推流${results.publish ? '成功' : '失败'}, 观看${results.watch ? '成功' : '失败'}`
    )
  } catch (error: any) {
    publishResult.value = 'error'
    watchResult.value = 'error'
    addLog(`端点测试失败: ${error.message}`, 'error')
    ElMessage.error(`端点测试失败: ${error.message}`)
  }
}
</script>

<style lang="scss" scoped>
.websocket-test {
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
    
    .results-panel {
      .results-content {
        .result-item {
          margin-bottom: 16px;
          
          .el-tag {
            font-size: 14px;
            padding: 8px 16px;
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
  .websocket-test {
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